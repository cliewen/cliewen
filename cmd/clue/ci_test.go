package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/cliewen/cliewen/internal/ciinspection"
)

type ciTransport func(*http.Request) (*http.Response, error)

func (transport ciTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

type ciReply struct {
	path, body string
	status     int
	header     http.Header
}

func runCIFixture(t *testing.T, args []string, replies []ciReply) ciinspection.Report {
	t.Helper()
	t.Setenv("GH_TOKEN", "fixture-token")
	t.Setenv("GITHUB_TOKEN", "unused-fixture-token")
	calls := 0
	transport := ciTransport(func(req *http.Request) (*http.Response, error) {
		if calls >= len(replies) {
			t.Fatalf("unexpected request %s", req.URL)
		}
		reply := replies[calls]
		calls++
		if req.Method != "GET" || req.URL.String() != "https://api.github.com"+reply.path || req.Body != nil || req.Header.Get("Authorization") != "Bearer fixture-token" {
			t.Fatalf("unexpected request method, URL, body or authorization: %s %s", req.Method, req.URL)
		}
		return &http.Response{StatusCode: reply.status, Header: reply.header, Body: io.NopCloser(strings.NewReader(reply.body))}, nil
	})
	var out, diag bytes.Buffer
	if code := runCI(append([]string{"inspect", "--repo", "example/project"}, args...), &out, &diag, transport); code != 0 {
		t.Fatalf("exit %d: %s", code, &diag)
	}
	if calls != len(replies) {
		t.Fatalf("made %d requests, expected %d", calls, len(replies))
	}
	var report ciinspection.Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	return report
}

const ciRepoRoot = "/repos/example/project"
const ciRepoMetadata = `{"full_name":"Example/Project","default_branch":"main"}`
const ciActiveRule = `[{"type":"required_status_checks","ruleset_id":42,"ruleset_source":"example/project","ruleset_source_type":"Repository","parameters":{"required_status_checks":[{"context":"validate","integration_id":1234}]}}]`

func TestAC265_UnitPositive_CLIConfirmsBranchAndReadsAllPolicyPages(t *testing.T) {
	result := runCIFixture(t, []string{"--branch", "release/next", "--check-app", "validate=1234", "--check", "missing"}, []ciReply{
		{path: ciRepoRoot, status: 200, body: ciRepoMetadata},
		{path: ciRepoRoot + "/branches/release%2Fnext", status: 200, body: `{"name":"release/next","protected":true}`},
		{path: ciRepoRoot + "/branches/release%2Fnext/protection", status: 200, body: `{"url":"fixture"}`},
		{path: ciRepoRoot + "/rules/branches/release%2Fnext?per_page=100&page=1", status: 200, body: `[{"type":"pull_request"}]`, header: http.Header{"Link": {`<https://elsewhere.invalid/>; rel="next"`}}},
		{path: ciRepoRoot + "/rules/branches/release%2Fnext?per_page=100&page=2", status: 200, body: ciActiveRule},
		{path: ciRepoRoot + "/rulesets/42?includes_parents=true", status: 200, body: `{"id":42,"source":"example/project","enforcement":"active","bypass_actors":[]}`},
	})
	if result.Target.Branch != "release/next" || !result.Complete || len(result.Checks) != 2 || result.Checks[0].Status != "observed" || result.Checks[1].Status != "missing" {
		t.Fatalf("unexpected report: %+v", result)
	}
}

func TestAC265_UnitNegative_CLIDoesNotFollowRedirectsOrTrustAnUnconfirmedTarget(t *testing.T) {
	for _, reply := range []ciReply{
		{path: ciRepoRoot, status: 301, header: http.Header{"Location": {"https://elsewhere.invalid/"}}},
		{path: ciRepoRoot, status: 200, body: `{"full_name":"different/project","default_branch":"main"}`},
		{path: ciRepoRoot, status: 200, body: strings.Repeat("x", 1<<20+1)},
	} {
		result := runCIFixture(t, []string{"--check", "validate"}, []ciReply{reply})
		if result.Complete || len(result.Checks) != 1 || result.Checks[0].Status != "unknown" || result.Sources[0].Name != "target" || result.Sources[0].Reason == "" {
			t.Fatalf("unconfirmed target must report unknown: %+v", result)
		}
	}
}

func TestAC265_UnitNegative_CLILimitsPaginationWithoutInferringAbsence(t *testing.T) {
	replies := []ciReply{
		{path: ciRepoRoot, status: 200, body: ciRepoMetadata},
		{path: ciRepoRoot + "/branches/main", status: 200, body: `{"name":"main","protected":false}`},
		{path: ciRepoRoot + "/branches/main/protection", status: 404},
	}
	for page := 1; page <= 10; page++ {
		replies = append(replies, ciReply{
			path: fmt.Sprintf("%s/rules/branches/main?per_page=100&page=%d", ciRepoRoot, page), status: 200,
			body: `[]`, header: http.Header{"Link": {`<ignored>; rel="next"`}},
		})
	}
	result := runCIFixture(t, []string{"--check", "validate"}, replies)
	if result.Complete || result.Checks[0].Status != "unknown" || result.Sources[1].Status != "unknown" {
		t.Fatalf("pagination limit must report unknown: %+v", result)
	}
}

func TestAC266_UnitNegative_CLIReportsUnavailableBypassAlongsideObservedCheck(t *testing.T) {
	result := runCIFixture(t, []string{"--check", "validate", "--check", "lint"}, []ciReply{
		{path: ciRepoRoot, status: 200, body: ciRepoMetadata},
		{path: ciRepoRoot + "/branches/main", status: 200, body: `{"name":"main","protected":true}`},
		{path: ciRepoRoot + "/branches/main/protection", status: 404},
		{path: ciRepoRoot + "/rules/branches/main?per_page=100&page=1", status: 200, body: ciActiveRule, header: http.Header{"Link": {`<ignored>; rel="next"`}}},
		{path: ciRepoRoot + "/rules/branches/main?per_page=100&page=2", status: 403},
		{path: ciRepoRoot + "/rulesets/42?includes_parents=true", status: 200, body: `{"id":42,"source":"example/project","enforcement":"active"}`},
	})
	if result.Target.Branch != "main" || result.Complete || len(result.Checks) != 2 || result.Checks[0].Status != "observed" || result.Checks[1].Status != "unknown" || len(result.Bypass) != 1 || result.Bypass[0].Status != "unknown" {
		t.Fatalf("unexpected partial report: %+v", result)
	}
}
