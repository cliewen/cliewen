// Package executionreport assesses declared test runs without starting a runner.
package executionreport

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/cliewen/cliewen/internal/evidence"
	"gopkg.in/yaml.v3"
)

const ScopePath = ".clue/execution-scope.yaml"

type testKey struct {
	Producer string `yaml:"producer" json:"producer"`
	Path     string `yaml:"path" json:"path"`
	Subject  string `yaml:"subject" json:"subject"`
}

type scope struct {
	Version int `yaml:"version"`
	Runners []struct {
		ID    string    `yaml:"id"`
		Tests []testKey `yaml:"tests"`
	} `yaml:"runners"`
}

type runReport struct {
	Version  int    `yaml:"version"`
	Runner   string `yaml:"runner"`
	Revision string `yaml:"revision"`
	Complete bool   `yaml:"complete"`
	Results  []struct {
		testKey `yaml:",inline"`
		Outcome string `yaml:"outcome"`
	} `yaml:"results"`
}

type Assessment struct {
	Revision    string             `json:"revision"`
	Passed      bool               `json:"passed"`
	Runners     []runnerAssessment `json:"runners"`
	Diagnostics []string           `json:"diagnostics,omitempty"`
}

type runnerAssessment struct {
	ID               string           `json:"id"`
	Status           string           `json:"status"`
	ReportedRevision string           `json:"reportedRevision,omitempty"`
	Tests            []testAssessment `json:"tests"`
	Diagnostics      []string         `json:"diagnostics,omitempty"`
}

type testAssessment struct {
	testKey
	Criterion string `json:"criterion"`
	ProofType string `json:"proofType,omitempty"`
	Direction string `json:"direction,omitempty"`
	Outcome   string `json:"outcome"`
}

// Assess reads the scope and reference manifest from the selected commit.
// Report streams are supplied in command-line order so diagnostics are stable.
func Assess(ctx context.Context, root, revision string, reports []io.Reader) (Assessment, error) {
	git := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "git", append([]string{"--no-replace-objects", "-C", root}, args...)...)
		data, err := cmd.Output()
		if exit, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(string(exit.Stderr)))
		}
		return data, err
	}
	resolved, err := git("rev-parse", "--verify", "--end-of-options", revision+"^{commit}")
	if err != nil {
		return Assessment{}, fmt.Errorf("resolve revision %q: %w", revision, err)
	}
	commit := strings.TrimSpace(string(resolved))
	scopeData, err := git("show", commit+":"+ScopePath)
	if err != nil {
		return Assessment{}, fmt.Errorf("read %s at %s: %w", ScopePath, commit, err)
	}
	var expected scope
	if err := decode(strings.NewReader(string(scopeData)), &expected); err != nil {
		return Assessment{}, fmt.Errorf("read %s: %w", ScopePath, err)
	}
	manifestData, err := git("show", commit+":"+evidence.DefaultPath)
	if err != nil {
		return Assessment{}, fmt.Errorf("read reference manifest at %s: %w", commit, err)
	}
	manifest, err := evidence.Parse(manifestData)
	if err != nil {
		return Assessment{}, fmt.Errorf("read reference manifest: %w", err)
	}
	return assess(commit, expected, manifest, reports)
}

func decode(reader io.Reader, target any) error {
	decoder := yaml.NewDecoder(reader)
	decoder.KnownFields(true)
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return fmt.Errorf("expected exactly one YAML or JSON document")
	}
	return nil
}

func assess(commit string, expected scope, manifest evidence.Manifest, reports []io.Reader) (Assessment, error) {
	if expected.Version != 1 || len(expected.Runners) == 0 {
		return Assessment{}, fmt.Errorf("expected version 1 scope with at least one runner")
	}
	refs := make(map[testKey]evidence.Reference)
	for _, producer := range manifest.Producers {
		for _, ref := range producer.References {
			refs[testKey{producer.ID, ref.Path, ref.Subject}] = ref
		}
	}
	assessment := Assessment{Revision: commit, Passed: true}
	known := make(map[string]bool)
	for _, runner := range expected.Runners {
		if strings.TrimSpace(runner.ID) == "" || known[runner.ID] || len(runner.Tests) == 0 {
			return Assessment{}, fmt.Errorf("invalid, duplicate or empty runner scope %q", runner.ID)
		}
		known[runner.ID] = true
	}
	byRunner := make(map[string][]runReport)
	for index, reader := range reports {
		var report runReport
		if err := decode(reader, &report); err != nil {
			assessment.Diagnostics = append(assessment.Diagnostics, fmt.Sprintf("report %d: %v", index+1, err))
			continue
		}
		if report.Version != 1 || !known[report.Runner] || report.Revision == "" {
			assessment.Diagnostics = append(assessment.Diagnostics, fmt.Sprintf("report %d: unsupported version, unknown runner or missing revision (runner %q)", index+1, report.Runner))
			continue
		}
		byRunner[report.Runner] = append(byRunner[report.Runner], report)
	}
	assessment.Passed = len(assessment.Diagnostics) == 0
	for _, expectedRunner := range expected.Runners {
		runner := runnerAssessment{ID: expectedRunner.ID}
		indices := make(map[testKey]int)
		for _, key := range expectedRunner.Tests {
			ref, found := refs[key]
			_, duplicate := indices[key]
			if !found || duplicate {
				return Assessment{}, fmt.Errorf("runner %q: unknown or repeated test %q %q %q", runner.ID, key.Producer, key.Path, key.Subject)
			}
			indices[key] = len(runner.Tests)
			runner.Tests = append(runner.Tests, testAssessment{key, ref.ID, ref.Type, ref.Direction, "unassessed"})
		}
		runner.apply(commit, indices, byRunner[runner.ID])
		assessment.Passed = assessment.Passed && runner.Status == "passed"
		assessment.Runners = append(assessment.Runners, runner)
	}
	return assessment, nil
}

func (runner *runnerAssessment) apply(commit string, indices map[testKey]int, reports []runReport) {
	switch len(reports) {
	case 0:
		runner.Status = "missing"
		return
	case 1:
	default:
		runner.Status = "duplicate"
		return
	}
	report := reports[0]
	runner.ReportedRevision = report.Revision
	if report.Revision != commit {
		runner.Status = "stale"
		return
	}
	for index := range runner.Tests {
		runner.Tests[index].Outcome = "missing"
	}
	for _, result := range report.Results {
		index, expected := indices[result.testKey]
		if !expected {
			runner.Diagnostics = append(runner.Diagnostics, fmt.Sprintf("unexpected result %q %q %q", result.Producer, result.Path, result.Subject))
			continue
		}
		test := &runner.Tests[index]
		if test.Outcome != "missing" {
			test.Outcome = "duplicate"
			continue
		}
		switch result.Outcome {
		case "pass", "fail", "skip":
			test.Outcome = result.Outcome
		default:
			test.Outcome = "invalid"
		}
	}
	runner.Status = "passed"
	if !report.Complete {
		runner.Diagnostics = append(runner.Diagnostics, "runner did not declare the report complete")
	}
	if len(runner.Diagnostics) > 0 {
		runner.Status = "incomplete"
	}
	for _, test := range runner.Tests {
		switch test.Outcome {
		case "pass":
		case "fail":
			if runner.Status == "passed" {
				runner.Status = "failed"
			}
		default:
			runner.Status = "incomplete"
		}
	}
}
