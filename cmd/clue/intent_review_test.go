package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cliewen/cliewen/internal/intentreview"
)

const reviewProposal = "changes/CH-001-review/proposal.md"

func reviewRepository(t *testing.T) (string, func(...string), func(string, string)) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git is required")
	}
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if data, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, data)
		}
	}
	write := func(name, content string) {
		t.Helper()
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-b", "main")
	git("config", "user.name", "Proposal Reviewer")
	git("config", "user.email", "review@example.invalid")
	write("docs/design.md", "Accepted design")
	git("add", ".")
	git("commit", "-m", "Accepted base")
	git("switch", "-c", "proposal")
	write(reviewProposal, "---\nid: CH-001\ntype: change\nstatus: open\n---\nCommitted proposal\n")
	git("add", ".")
	git("commit", "-m", "Propose change")
	return root, git, write
}

func prepareReview(t *testing.T, root string) intentreview.Packet {
	t.Helper()
	var out, diag bytes.Buffer
	if code := runIntentReview([]string{"prepare", "--context", "docs/design.md", root}, nil, &out, &diag); code != 0 {
		t.Fatalf("prepare returned %d: %s", code, &diag)
	}
	var packet intentreview.Packet
	if err := json.Unmarshal(out.Bytes(), &packet); err != nil {
		t.Fatal(err)
	}
	return packet
}

func TestAC256_IntegrationPositive_PrepareReadsCommittedProposalAndBaseContext(t *testing.T) {
	root, _, write := reviewRepository(t)
	write(reviewProposal, "uncommitted proposal")
	write("docs/design.md", "uncommitted design")
	packet := prepareReview(t, root)
	if !strings.Contains(packet.Proposal.Content, "Committed proposal") || len(packet.Context) != 1 ||
		packet.Context[0].Content != "Accepted design" || packet.Brief == "" ||
		packet.Base == packet.Candidate || packet.ResultTemplate.InputSHA256 == "" {
		t.Fatalf("unexpected packet: %+v", packet)
	}
}

func TestAC256_IntegrationNegative_PrepareRejectsInvalidInputs(t *testing.T) {
	root, git, write := reviewRepository(t)
	reject := func(args ...string) {
		t.Helper()
		var out, diag bytes.Buffer
		call := append(append([]string{"prepare"}, args...), root)
		if code := runIntentReview(call, nil, &out, &diag); code != 1 || out.Len() != 0 || diag.Len() == 0 {
			t.Fatalf("%v: code %d, out %q, diagnostic %q", args, code, &out, &diag)
		}
	}
	reject("--proposal", "main")
	reject("--base", "missing")
	reject("--context", "missing.md")
	reject("--context", "../outside.md")
	write("changes/CH-002-other/proposal.md", "another proposal")
	git("add", ".")
	git("commit", "-m", "Add another proposal")
	reject()
	git("switch", "main")
	write("docs/design.md", "Advanced base")
	git("commit", "-am", "Advance accepted base")
	git("switch", "proposal")
	reject()
}

func TestAC257_IntegrationPositive_CheckReportsFindingsOnTheBoundInput(t *testing.T) {
	root, _, _ := reviewRepository(t)
	result := prepareReview(t, root).ResultTemplate
	result.Status = "complete"
	result.Findings = []intentreview.Finding{{Title: "Scope", Source: reviewProposal, Consequence: "Extra maintenance", Action: "Narrow the proposal"}}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	if code := runIntentReview([]string{"check", "--context", "docs/design.md", root}, bytes.NewReader(data), &out, &diag); code != 0 ||
		!strings.Contains(out.String(), "Narrow the proposal") || diag.Len() != 0 {
		t.Fatalf("check: code %d, output %q, diagnostic %q", code, &out, &diag)
	}
}

func TestAC257_IntegrationNegative_CheckRejectsIncompleteMalformedAndStaleResults(t *testing.T) {
	root, git, _ := reviewRepository(t)
	result := prepareReview(t, root).ResultTemplate
	result.Status = "complete"
	complete, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	result.Status = "incomplete"
	result.Limitations = []string{"Missing domain context"}
	incomplete, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	check := func(body []byte, diagnostic string) {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runIntentReview([]string{"check", "--context", "docs/design.md", root}, bytes.NewReader(body), &out, &diag); code != 1 ||
			!strings.Contains(diag.String(), diagnostic) {
			t.Fatalf("check: code %d, output %q, diagnostic %q", code, &out, &diag)
		}
	}
	check(incomplete, "assessment is incomplete")
	check([]byte("{"), "invalid review result")
	check(append(bytes.Clone(complete), []byte(" {}")...), "exactly one")
	check(bytes.Replace(complete, []byte(`"status":"complete"`), []byte(`"status":"incomplete","Status":"complete"`), 1), "duplicate review result field")
	check(bytes.Replace(complete, []byte(`"limitations":[]`), []byte{'"', 'x', '"', ':', '"', 0xff, '"'}, 1), "not UTF-8")
	git("commit", "--allow-empty", "-m", "Advance proposal")
	check(complete, "does not match")
}

func TestAC258_IntegrationPositive_ReviewDirectAndDigestedChanges(t *testing.T) {
	root, git, write := reviewRepository(t)
	git("switch", "-c", "direct", "main")
	write("docs/direct.md", "Direct edit")
	git("add", ".")
	git("commit", "-m", "Describe the existing behavior")
	git("switch", "proposal")
	git("rm", reviewProposal)
	write("docs/delivered.md", "Implemented behavior")
	git("add", ".")
	git("commit", "-m", "Implement and digest the proposal")
	for candidate, file := range map[string]string{"direct": "docs/direct.md", "proposal": "docs/delivered.md"} {
		t.Run(candidate, func(t *testing.T) {
			arguments := []string{"--candidate", candidate, root}
			var out, diag bytes.Buffer
			if code := runIntentReview(append([]string{"prepare"}, arguments...), nil, &out, &diag); code != 0 {
				t.Fatalf("prepare: %d %s", code, &diag)
			}
			var packet intentreview.Packet
			if err := json.Unmarshal(out.Bytes(), &packet); err != nil {
				t.Fatal(err)
			}
			if packet.Mode != "candidate" || packet.Proposal != nil || packet.Files == nil ||
				!slices.Equal(*packet.Files, []string{file}) || !strings.Contains(packet.Brief, "scope creep") {
				t.Fatalf("unexpected packet: %+v", packet)
			}
			report := packet.ResultTemplate
			report.Status = "complete"
			data, err := json.Marshal(report)
			if err != nil {
				t.Fatal(err)
			}
			if code := runIntentReview(append([]string{"check"}, arguments...), bytes.NewReader(data), &out, &diag); code != 0 {
				t.Fatalf("check: %d %s", code, &diag)
			}
		})
	}
}

func TestAC258_IntegrationNegative_CandidateReportCannotCrossModeOrRevision(t *testing.T) {
	root, git, _ := reviewRepository(t)
	var out, diag bytes.Buffer
	args := []string{"--candidate", "HEAD", "--context", "docs/design.md", root}
	if code := runIntentReview(append([]string{"prepare"}, args...), nil, &out, &diag); code != 0 {
		t.Fatalf("prepare: %d %s", code, &diag)
	}
	var packet intentreview.Packet
	if err := json.Unmarshal(out.Bytes(), &packet); err != nil {
		t.Fatal(err)
	}
	result := packet.ResultTemplate
	result.Status = "complete"
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	reject := func(arguments []string) {
		t.Helper()
		out.Reset()
		diag.Reset()
		if code := runIntentReview(arguments, bytes.NewReader(data), &out, &diag); code != 1 ||
			!strings.Contains(diag.String(), "does not match") || out.Len() != 0 {
			t.Fatalf("check: %d %q %q", code, &out, &diag)
		}
	}
	reject([]string{"check", "--proposal", "HEAD", "--context", "docs/design.md", root})
	git("commit", "--allow-empty", "-m", "Advance candidate")
	reject(append([]string{"check"}, args...))
}
