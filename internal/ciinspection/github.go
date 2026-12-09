package ciinspection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	githubAPI       = "https://api.github.com"
	pageSize        = 100
	maxRulePages    = 10
	maxRulesetReads = 32
	maxBodyBytes    = 1 << 20
)

type Target struct {
	Repository string `json:"repository"`
	Branch     string `json:"branch,omitempty"`
}

type Report struct {
	Target Target `json:"target"`
	Assessment
}

var repositoryName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-]*/[a-zA-Z0-9_.-]+$`)

func validBranch(branch string) bool {
	if branch == "" || branch == "@" || strings.HasSuffix(branch, ".") || strings.Contains(branch, "..") || strings.Contains(branch, "@{") {
		return false
	}
	if strings.IndexFunc(branch, func(r rune) bool {
		return r <= ' ' || r == 127 || strings.ContainsRune("~^:?*[\\", r)
	}) >= 0 {
		return false
	}
	for segment := range strings.SplitSeq(branch, "/") {
		if segment == "" || strings.HasPrefix(segment, ".") || strings.HasSuffix(segment, ".lock") {
			return false
		}
	}
	return true
}

// InspectGitHub confirms the target, then issues only bounded GET requests to
// GitHub.com. The caller may supply a transport for controlled responses.
func InspectGitHub(ctx context.Context, transport http.RoundTripper, token string, target Target, expected []Check) (Report, error) {
	if !repositoryName.MatchString(target.Repository) || strings.HasSuffix(target.Repository, "/.") || strings.HasSuffix(target.Repository, "/..") {
		return Report{}, fmt.Errorf("repository must be a GitHub owner/repository name")
	}
	if target.Branch != "" && !validBranch(target.Branch) {
		return Report{}, fmt.Errorf("invalid Git branch name %q", target.Branch)
	}
	if len(expected) == 0 {
		return Report{}, fmt.Errorf("select at least one expected status check")
	}
	for _, check := range expected {
		if strings.TrimSpace(check.Context) == "" || strings.TrimSpace(check.Context) != check.Context || check.AppID != nil && *check.AppID <= 0 {
			return Report{}, fmt.Errorf("invalid expected status check %q", check.Context)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	client := &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	get := func(path string) (Response, bool) {
		return getGitHub(ctx, client, token, path)
	}
	report := Report{Target: target}
	unknownTarget := func(reason string) (Report, error) {
		report.Sources = []Source{{Name: "target", Status: "unknown", Reason: reason}}
		for _, check := range expected {
			report.Checks = append(report.Checks, Finding{Expected: check, Status: "unknown"})
		}
		return report, nil
	}
	repositoryPath := "/repos/" + target.Repository
	metadata, _ := get(repositoryPath)
	if metadata.Status != http.StatusOK {
		return unknownTarget("repository identity could not be confirmed: " + metadata.problem())
	}
	var repository struct {
		Name          string `json:"full_name"`
		DefaultBranch string `json:"default_branch"`
	}
	if json.Unmarshal(metadata.Body, &repository) != nil || !strings.EqualFold(repository.Name, target.Repository) {
		return unknownTarget("repository metadata did not confirm the requested repository")
	}
	if report.Target.Branch == "" {
		report.Target.Branch = repository.DefaultBranch
	}
	if !validBranch(report.Target.Branch) {
		return unknownTarget("repository metadata did not name a valid default branch")
	}
	branch := url.PathEscape(report.Target.Branch)
	branchPath := repositoryPath + "/branches/" + branch
	branchResponse, _ := get(branchPath)
	if branchResponse.Status != http.StatusOK {
		return unknownTarget("branch identity could not be confirmed: " + branchResponse.problem())
	}
	var branchMetadata struct {
		Name      string `json:"name"`
		Protected *bool  `json:"protected"`
	}
	if json.Unmarshal(branchResponse.Body, &branchMetadata) != nil || branchMetadata.Name != report.Target.Branch || branchMetadata.Protected == nil {
		return unknownTarget("branch metadata did not confirm the requested branch and its protection state")
	}
	policy := PolicyResponses{Protected: *branchMetadata.Protected, RulesetDetails: make(map[int64]Response)}
	policy.Classic, _ = get(branchPath + "/protection")
	for page := 1; page <= maxRulePages; page++ {
		response, next := get(fmt.Sprintf("%s/rules/branches/%s?per_page=%d&page=%d", repositoryPath, branch, pageSize, page))
		if response.Status != http.StatusOK {
			policy.RulePages = append(policy.RulePages, response)
			break
		}
		var rules []json.RawMessage
		if json.Unmarshal(response.Body, &rules) != nil || rules == nil || len(rules) > pageSize {
			policy.RulePages = append(policy.RulePages, Response{Problem: "malformed or oversized effective rules page"})
			break
		}
		policy.RulePages = append(policy.RulePages, response)
		if !next && len(rules) < pageSize {
			policy.RulesComplete = true
			break
		}
	}
	_, _, sets, count := readRules(policy.RulePages, policy.RulesComplete)
	if policy.Protected || count == 0 {
		for _, set := range sets {
			if len(policy.RulesetDetails) == maxRulesetReads {
				break
			}
			if _, read := policy.RulesetDetails[set.id]; !read {
				policy.RulesetDetails[set.id], _ = get(fmt.Sprintf("%s/rulesets/%d?includes_parents=true", repositoryPath, set.id))
			}
		}
	}
	report.Assessment = Evaluate(expected, policy)
	return report, nil
}

func getGitHub(ctx context.Context, client *http.Client, token, path string) (Response, bool) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, githubAPI+path, nil)
	if err != nil {
		return Response{Problem: "invalid GitHub request"}, false
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	request.Header.Set("User-Agent", "cliewen-ci-inspection")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := client.Do(request)
	if err != nil {
		problem := "GitHub request failed"
		var timeout interface{ Timeout() bool }
		if errors.As(err, &timeout) && timeout.Timeout() {
			problem = "GitHub request timed out"
		}
		return Response{Problem: problem}, false
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Response{Status: response.StatusCode}, false
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxBodyBytes+1))
	if err != nil {
		return Response{Problem: "GitHub response could not be read"}, false
	}
	if len(body) > maxBodyBytes {
		return Response{Problem: "GitHub response exceeded the size limit"}, false
	}
	for _, header := range response.Header.Values("Link") {
		for link := range strings.SplitSeq(header, ",") {
			if strings.Contains(link, `rel="next"`) {
				return Response{Status: response.StatusCode, Body: body}, true
			}
		}
	}
	return Response{Status: response.StatusCode, Body: body}, false
}
