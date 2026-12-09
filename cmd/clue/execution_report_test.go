package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const executionScopeFixture = `version: 1
runners:
  - id: unit
    tests:
      - {producer: fixture, path: unit.test, subject: same name}
      - {producer: fixture, path: unit.test, subject: rejects invalid input}
  - id: integration
    tests:
      - {producer: fixture, path: integration.test, subject: same name}
`

const executionManifestFixture = `version: 1
producers:
  - id: fixture
    include: ['*.test']
    inputs:
      - {path: unit.test, sha256: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa}
      - {path: integration.test, sha256: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa}
    references:
      - {id: AC-1, path: unit.test, subject: same name, type: Unit, direction: positive}
      - {id: AC-1, path: unit.test, subject: rejects invalid input, type: Unit, direction: negative}
      - {id: AC-1, path: integration.test, subject: same name, type: Integration, direction: positive}
`

const unitResults = `  - {producer: fixture, path: unit.test, subject: same name, outcome: pass}
  - {producer: fixture, path: unit.test, subject: rejects invalid input, outcome: pass}
`

const integrationResults = `  - {producer: fixture, path: integration.test, subject: same name, outcome: pass}
`

func executionRepository(t *testing.T) (string, func(...string), func(string, string), string) {
	t.Helper()
	root, git, write := reviewRepository(t)
	write(".clue/execution-scope.yaml", executionScopeFixture)
	write(".clue/evidence.yaml", executionManifestFixture)
	git("add", ".clue")
	git("commit", "-m", "Declare execution scope")
	cmd := exec.Command("git", "-C", root, "rev-parse", "HEAD")
	data, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return root, git, write, strings.TrimSpace(string(data))
}

func executionFixtureReport(runner, revision, results string) string {
	return "version: 1\nrunner: " + runner + "\nrevision: " + revision + "\ncomplete: true\nresults:\n" + results
}

func TestAC264_IntegrationPositive_AssessesCommittedScopeAndEveryExecutable(t *testing.T) {
	root, git, write, revision := executionRepository(t)
	write(".clue/execution-scope.yaml", "version: 2")
	write(".clue/evidence.yaml", "version: 2")
	git("commit", "-am", "Change current scope and manifest")
	write("unit.yaml", executionFixtureReport("unit", revision, unitResults))
	write("integration.yaml", executionFixtureReport("integration", revision, integrationResults))
	var out, diag bytes.Buffer
	args := []string{"assess", "--revision", "HEAD^", "--report", filepath.Join(root, "unit.yaml"), "--report", filepath.Join(root, "integration.yaml"), root}
	if code := runEvidence(args, &out, &diag); code != 0 {
		t.Fatalf("exit %d: %s\n%s", code, &diag, &out)
	}
	var result struct {
		Revision string
		Passed   bool
		Runners  []struct {
			Tests []struct{ Producer, Path, Subject, Criterion, ProofType, Direction, Outcome string }
		}
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Revision != revision || !result.Passed || len(result.Runners) != 2 || len(result.Runners[0].Tests) != 2 || len(result.Runners[1].Tests) != 1 {
		t.Fatalf("unexpected assessment %s", &out)
	}
	unit := result.Runners[0].Tests[1]
	integration := result.Runners[1].Tests[0]
	if unit.Producer != "fixture" || unit.Path != "unit.test" || unit.Subject != "rejects invalid input" || unit.Criterion != "AC-1" || unit.ProofType != "Unit" || unit.Direction != "negative" || unit.Outcome != "pass" || integration.ProofType != "Integration" || integration.Outcome != "pass" {
		t.Fatalf("unexpected executable results %s", &out)
	}
}

func TestAC264_IntegrationNegative_RefusesStaleMissingAndUnsuccessfulResults(t *testing.T) {
	root, git, write, revision := executionRepository(t)
	unit := executionFixtureReport("unit", revision, unitResults)
	integration := executionFixtureReport("integration", revision, integrationResults)
	for _, tc := range []struct {
		name, unit, integration, want string
		duplicate                     bool
	}{
		{name: "missing runner", unit: unit, want: `"status": "missing"`},
		{name: "old revision", unit: unit, integration: strings.Replace(integration, revision, strings.Repeat("a", len(revision)), 1), want: `"status": "stale"`},
		{name: "missing negative", unit: executionFixtureReport("unit", revision, strings.SplitAfter(unitResults, "\n")[0]), integration: integration, want: `"outcome": "missing"`},
		{name: "interrupted run", unit: strings.Replace(unit, "complete: true", "complete: false", 1), integration: integration, want: "did not declare the report complete"},
		{name: "failed test", unit: strings.Replace(unit, "outcome: pass", "outcome: fail", 1), integration: integration, want: `"status": "failed"`},
		{name: "skipped test", unit: strings.Replace(unit, "outcome: pass", "outcome: skip", 1), integration: integration, want: `"outcome": "skip"`},
		{name: "duplicate test", unit: unit + strings.SplitAfter(unitResults, "\n")[0], integration: integration, want: `"outcome": "duplicate"`},
		{name: "duplicate runner", unit: unit, integration: integration, want: `"status": "duplicate"`, duplicate: true},
		{name: "unexpected test", unit: unit + integrationResults, integration: integration, want: "unexpected result"},
		{name: "bad outcome", unit: strings.Replace(unit, "outcome: pass", "outcome: unknown", 1), integration: integration, want: `"outcome": "invalid"`},
		{name: "malformed report", unit: unit + "unexpected: field\n", integration: integration, want: "field unexpected not found"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			write("unit.yaml", tc.unit)
			args := []string{"assess", "--revision", "HEAD", "--report", filepath.Join(root, "unit.yaml")}
			if tc.integration != "" {
				write("integration.yaml", tc.integration)
				args = append(args, "--report", filepath.Join(root, "integration.yaml"))
			}
			if tc.duplicate {
				args = append(args, "--report", filepath.Join(root, "unit.yaml"))
			}
			var out, diag bytes.Buffer
			if code := runEvidence(append(args, root), &out, &diag); code != 1 || !strings.Contains(out.String(), tc.want) {
				t.Fatalf("expected exit 1 and %q, got %d: %s\n%s", tc.want, code, &diag, &out)
			}
		})
	}
	write(".clue/execution-scope.yaml", strings.Replace(executionScopeFixture, "same name", "no such test", 1))
	git("commit", "-am", "Declare an unknown executable")
	var out, diag bytes.Buffer
	if code := runEvidence([]string{"assess", "--revision", "HEAD", root}, &out, &diag); code != 2 || !strings.Contains(diag.String(), "unknown or repeated test") {
		t.Fatalf("expected an invalid scope, got %d: %s\n%s", code, &diag, &out)
	}
}
