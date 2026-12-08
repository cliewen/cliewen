package intentreview

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSanity_CandidateReviewFromSubdirectoryIncludesChangesOutsideIt(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git is required")
	}
	root := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		if _, err := git(root, args...); err != nil {
			t.Fatal(err)
		}
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-b", "main")
	run("config", "user.name", "Intent Reviewer")
	run("config", "user.email", "review@example.invalid")
	run("config", "diff.relative", "true")
	run("config", "diff.ignoreSubmodules", "all")
	subdir := filepath.Join(root, "docs")
	if err := os.Mkdir(subdir, 0755); err != nil {
		t.Fatal(err)
	}
	write("docs/design.md", "# Accepted design")
	write("AGENTS.md", "# Root guidance")
	run("add", ".")
	run("commit", "-m", "Accepted base")
	run("switch", "-c", "candidate")
	write("root.txt", "Root change")
	write("docs/other.md", "# Nested change")
	run("add", ".")
	base, err := revision(root, "main")
	if err != nil {
		t.Fatal(err)
	}
	run("update-index", "--add", "--cacheinfo", "160000,"+base+",module")
	run("commit", "-m", "Candidate change")

	packet, err := Prepare(Options{Root: subdir, Base: "main", Candidate: "HEAD", ReviewCandidate: true, Context: []string{"docs/design.md"}})
	if err != nil {
		t.Fatal(err)
	}
	if packet.Files == nil || !slices.Equal(*packet.Files, []string{"docs/other.md", "module", "root.txt"}) {
		t.Fatalf("changed files: %+v", packet.Files)
	}
	if !strings.Contains(packet.Brief, "git diff --no-relative --ignore-submodules=none ") {
		t.Fatal("review command must include changes outside the current directory and Git submodule entries")
	}
	if len(packet.Context) != 2 || packet.Context[0].Path != "AGENTS.md" || packet.Context[1].Path != "docs/design.md" {
		t.Fatalf("context: %+v", packet.Context)
	}

	report := packet.ResultTemplate
	report.Status = "complete"
	report.Findings = []Finding{{Title: "Scope", Source: "root.txt", Consequence: "Unrelated change", Action: "Remove the file"}}
	report.Limitations = []string{"Design only"}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	orderFile := filepath.Join(root, "review-order")
	write("review-order", "root.txt\n")
	run("config", "diff.orderFile", orderFile)
	reordered, err := Prepare(Options{Root: subdir, Base: "main", Candidate: "HEAD", ReviewCandidate: true, Context: []string{"docs/design.md"}})
	if err != nil {
		t.Fatal(err)
	}
	if checked, err := Check(bytes.NewReader(data), reordered.ResultTemplate); err != nil || len(checked.Findings) != 1 {
		t.Fatalf("check: %+v, %v", checked, err)
	}
}
