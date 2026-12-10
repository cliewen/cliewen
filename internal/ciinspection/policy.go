// Package ciinspection evaluates read-only GitHub branch policy responses.
package ciinspection

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Response carries the status and body of one GitHub REST response. A zero
// status represents a response that could not be collected.
type Response struct {
	Status  int
	Body    []byte
	Problem string
}

// PolicyResponses contains the policy data for a separately confirmed branch.
// RulesComplete indicates that collection reached the final effective-rules page.
type PolicyResponses struct {
	Protected      bool
	Classic        Response
	RulePages      []Response
	RulesComplete  bool
	RulesetDetails map[int64]Response
}

type Check struct {
	Context string `json:"context"`
	AppID   *int64 `json:"appId,omitempty"`
}

type Source struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

type Observation struct {
	Check
	Source string `json:"source"`
}

type Finding struct {
	Expected     Check         `json:"expected"`
	Status       string        `json:"status"`
	Observations []Observation `json:"observations,omitempty"`
}

type Bypass struct {
	Source string `json:"source"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

type Assessment struct {
	Complete bool      `json:"complete"`
	Sources  []Source  `json:"sources"`
	Checks   []Finding `json:"checks"`
	Bypass   []Bypass  `json:"bypass,omitempty"`
}

type ruleset struct {
	id           int64
	source, kind string
}

// Evaluate reports check coverage separately from ruleset bypass visibility.
// One trustworthy source can establish observation while another is unknown.
func Evaluate(expected []Check, policy PolicyResponses) Assessment {
	classic, classicChecks := readClassic(policy.Classic)
	effective, rules, rulesets, ruleCount := readRules(policy.RulePages, policy.RulesComplete)
	if !policy.Protected {
		if policy.Classic.Status == 200 {
			classic.Status, classic.Reason = "unknown", "classic protection conflicts with unprotected branch metadata"
			classicChecks = nil
		}
		if ruleCount > 0 {
			effective.Status, effective.Reason = "unknown", "active rules conflict with unprotected branch metadata"
			rules, rulesets = nil, nil
		}
		if policy.Classic.Status == 404 && effective.Status == "available" && ruleCount == 0 {
			classic.Status, classic.Reason = "absent", "branch metadata and effective rules corroborate absence"
		}
	}
	result := Assessment{
		Complete: classic.Status != "unknown" && effective.Status != "unknown",
		Sources:  []Source{classic, effective},
		Checks:   make([]Finding, 0, len(expected)),
	}
	for _, set := range rulesets {
		result.Bypass = append(result.Bypass, inspectBypass(set, policy.RulesetDetails[set.id]))
	}
	observed := append(classicChecks, rules...)
	for _, check := range expected {
		finding := Finding{Expected: check, Status: "unknown"}
		if result.Complete {
			finding.Status = "missing"
		}
		for _, required := range observed {
			if check.Context == required.Context && (check.AppID == nil || required.AppID != nil && *check.AppID == *required.AppID) {
				finding.Status = "observed"
				finding.Observations = append(finding.Observations, required)
			}
		}
		result.Checks = append(result.Checks, finding)
	}
	return result
}

func readClassic(response Response) (Source, []Observation) {
	source := Source{Name: "classic-protection", Status: "unknown"}
	if response.Status != 200 {
		source.Reason = response.problem()
		return source, nil
	}
	var body struct {
		URL    string           `json:"url"`
		Checks *json.RawMessage `json:"required_status_checks"`
	}
	if json.Unmarshal(response.Body, &body) != nil || body.URL == "" {
		source.Reason = "malformed classic protection response"
		return source, nil
	}
	source.Status = "available"
	if body.Checks == nil {
		return source, nil
	}
	var required struct {
		Contexts []string `json:"contexts"`
		Checks   []struct {
			Context string `json:"context"`
			AppID   *int64 `json:"app_id"`
		} `json:"checks"`
	}
	if json.Unmarshal(*body.Checks, &required) != nil || required.Contexts == nil && required.Checks == nil {
		source.Status, source.Reason = "unknown", "malformed classic status checks"
		return source, nil
	}
	checks := make([]Check, 0, len(required.Contexts)+len(required.Checks))
	for _, check := range required.Checks {
		checks = append(checks, Check(check))
	}
	for _, context := range required.Contexts {
		if !slices.ContainsFunc(checks, func(check Check) bool { return check.Context == context }) {
			checks = append(checks, Check{Context: context})
		}
	}
	observed, valid := observations(source.Name, checks)
	if !valid {
		source.Status, source.Reason = "unknown", "malformed classic status check"
	}
	return source, observed
}

func readRules(pages []Response, complete bool) (Source, []Observation, []ruleset, int) {
	source := Source{Name: "effective-rules", Status: "available"}
	if !complete || len(pages) == 0 {
		source.Status, source.Reason = "unknown", "effective rules collection is incomplete"
	}
	var observed []Observation
	var sets []ruleset
	count := 0
	for _, page := range pages {
		var rules []json.RawMessage
		if page.Status != 200 {
			source.Status, source.Reason = "unknown", page.problem()
			continue
		}
		if json.Unmarshal(page.Body, &rules) != nil || rules == nil {
			source.Status, source.Reason = "unknown", "malformed effective rules page"
			continue
		}
		count += len(rules)
		for _, raw := range rules {
			var rule struct {
				Type       string `json:"type"`
				ID         int64  `json:"ruleset_id"`
				Source     string `json:"ruleset_source"`
				SourceType string `json:"ruleset_source_type"`
				Parameters struct {
					Required []struct {
						Context string `json:"context"`
						AppID   *int64 `json:"integration_id"`
					} `json:"required_status_checks"`
				} `json:"parameters"`
			}
			if json.Unmarshal(raw, &rule) != nil || rule.Type == "" {
				source.Status, source.Reason = "unknown", "malformed effective rule"
				continue
			}
			if rule.Type != "required_status_checks" {
				continue
			}
			if rule.ID <= 0 || rule.Source == "" || rule.SourceType == "" || len(rule.Parameters.Required) == 0 {
				source.Status, source.Reason = "unknown", "malformed effective status-check rule"
				continue
			}
			set := ruleset{rule.ID, rule.Source, rule.SourceType}
			if !slices.Contains(sets, set) {
				sets = append(sets, set)
			}
			checks := make([]Check, 0, len(rule.Parameters.Required))
			for _, required := range rule.Parameters.Required {
				checks = append(checks, Check(required))
			}
			matches, valid := observations(set.name(), checks)
			if !valid {
				source.Status, source.Reason = "unknown", "malformed effective status check"
			}
			observed = append(observed, matches...)
		}
	}
	return source, observed, sets, count
}

func observations(source string, checks []Check) ([]Observation, bool) {
	var result []Observation
	valid := true
	for _, check := range checks {
		if check.Context == "" || strings.TrimSpace(check.Context) != check.Context || check.AppID != nil && (*check.AppID == 0 || *check.AppID < -1) {
			valid = false
			continue
		}
		if check.AppID != nil && *check.AppID == -1 {
			check.AppID = nil
		}
		result = append(result, Observation{Check: check, Source: source})
	}
	return result, valid
}

func (set ruleset) name() string {
	return fmt.Sprintf("ruleset:%s:%s:%d", set.kind, set.source, set.id)
}

func inspectBypass(set ruleset, response Response) Bypass {
	result := Bypass{Source: set.name(), Status: "unknown"}
	if response.Status != 200 {
		result.Reason = response.problem()
		return result
	}
	var detail struct {
		ID          int64  `json:"id"`
		Source      string `json:"source"`
		SourceType  string `json:"source_type"`
		Enforcement string `json:"enforcement"`
		Target      string `json:"target"`
		Actors      []struct {
			ID   *int64          `json:"actor_id"`
			Type string          `json:"actor_type"`
			Mode json.RawMessage `json:"bypass_mode"`
		} `json:"bypass_actors"`
	}
	if json.Unmarshal(response.Body, &detail) != nil || detail.ID != set.id || detail.Source != set.source || detail.Enforcement != "active" ||
		detail.SourceType != "" && detail.SourceType != set.kind || detail.Target != "" && detail.Target != "branch" || detail.Actors == nil {
		result.Reason = "ruleset identity or bypass list could not be confirmed"
		return result
	}
	for _, actor := range detail.Actors {
		mode := "always"
		if len(actor.Mode) > 0 {
			// GitHub defaults an omitted mode to always. A supplied null,
			// empty string or unrecognized mode is incomplete policy data.
			mode = ""
			if json.Unmarshal(actor.Mode, &mode) != nil || !slices.Contains([]string{"always", "pull_request", "exempt"}, mode) {
				result.Reason = "malformed bypass actor mode"
				return result
			}
		}
		valid := false
		switch actor.Type {
		case "Integration", "RepositoryRole", "Team", "User":
			valid = actor.ID != nil && *actor.ID > 0
		case "OrganizationAdmin":
			valid = true // GitHub ignores the ID for organization administrators.
		case "DeployKey":
			valid = actor.ID == nil && mode != "pull_request"
		}
		if !valid {
			result.Reason = "malformed bypass actor"
			return result
		}
	}
	result.Status = "none-observed"
	if len(detail.Actors) > 0 {
		result.Status = "possible"
	}
	return result
}

func (response Response) problem() string {
	if response.Problem != "" {
		return response.Problem
	}
	if response.Status == 0 {
		return "response unavailable"
	}
	return fmt.Sprintf("HTTP %d", response.Status)
}
