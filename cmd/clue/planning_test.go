package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cliewen/cliewen/internal/setupconfig"
)

func writePlanningFixture(t *testing.T, root, name, content string) {
	t.Helper()
	file := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func planningOutput(t *testing.T, root string, args ...string) planningReport {
	t.Helper()
	var out, diag bytes.Buffer
	if code := runPlanning(append(args, root), &out, &diag); code != 0 {
		t.Fatalf("planning returned %d: %s", code, &diag)
	}
	var report planningReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	return report
}

func TestAC259_UnitPositive_PlanningDefaultsAndSavedOptOuts(t *testing.T) {
	root := t.TempDir()
	initial := planningOutput(t, root, "--outcome", "4", "--feasibility", "2")
	if !initial.Settings.Readiness.Enabled || initial.Settings.Readiness.Threshold != 3 ||
		!initial.Settings.Features.Planning || initial.Settings.Learnings.Enabled ||
		initial.Settings.ContextSelection.Mode != "guided" || initial.Settings.ContextSelection.MaxFiles != 8 ||
		initial.Readiness == nil || initial.Readiness.Score != 2 || !initial.Readiness.BelowThreshold {
		t.Fatalf("unexpected defaults: %+v", initial)
	}
	if _, err := os.Stat(filepath.Join(root, setupconfig.Path)); !os.IsNotExist(err) {
		t.Fatalf("read-only defaults changed settings: %v", err)
	}
	writePlanningFixture(t, root, setupconfig.Path, "profile: solo\nreadiness:\n  enabled: false\ncontextSelection:\n  mode: off\nfeatures:\n  planning: false\nlearnings:\n  enabled: true\n")
	writePlanningFixture(t, root, ".clue/acceptance.yaml", "mode: pr\nbranch: integration\n")
	writePlanningFixture(t, root, ".clue/id-coordination.yaml", "mode: git\nremote: upstream\n")
	writePlanningFixture(t, root, ".clue/evidence.yaml", "evidence sentinel\n")
	writePlanningFixture(t, root, ".clue/id-ledger.yaml", "ledger sentinel\n")
	if changed, err := setupconfig.SaveProfile(root, "team"); err != nil || !changed {
		t.Fatalf("save profile: %v %v", changed, err)
	}
	saved := planningOutput(t, root, "--outcome", "2", "--feasibility", "2")
	if saved.Settings.Profile != "team" || saved.Settings.Readiness.Enabled ||
		saved.Settings.ContextSelection.Mode != "off" || saved.Settings.Features.Planning ||
		!saved.Settings.Learnings.Enabled || saved.Readiness != nil {
		t.Fatalf("profile update lost settings: %+v", saved)
	}
	for name, want := range map[string]string{
		"acceptance.yaml":      "mode: pr\nbranch: integration\n",
		"id-coordination.yaml": "mode: git\nremote: upstream\n",
		"evidence.yaml":        "evidence sentinel\n",
		"id-ledger.yaml":       "ledger sentinel\n",
	} {
		got, err := os.ReadFile(filepath.Join(root, ".clue", name))
		if err != nil || string(got) != want {
			t.Fatalf("%s changed: %q, %v", name, got, err)
		}
	}
}

func TestAC259_UnitNegative_InvalidPlanningSettingsArePreserved(t *testing.T) {
	root := t.TempDir()
	for _, invalid := range []string{
		"readiness: {threshold: 5}", "readiness: {enabled: \"false\"}",
		"Readiness: {enabled: false}", "contextSelection: {maxFiles: 0}",
		"contextSelection: {roots: [../elsewhere]}", "contextSelection: {exclude: [\"docs/*\"]}",
		"features: {planning: null}", "learnings: {enabled: true, directory: notes}",
		"readiness: {enabled: false, enabled: true}",
	} {
		writePlanningFixture(t, root, setupconfig.Path, invalid+"\n")
		var out, diag bytes.Buffer
		if code := runPlanning([]string{root}, &out, &diag); code != 1 || out.Len() != 0 || !strings.Contains(diag.String(), setupconfig.Path) {
			t.Fatalf("planning (%s): %d %q %q", invalid, code, &out, &diag)
		}
		if changed, err := setupconfig.SaveProfile(root, "team"); changed || err == nil {
			t.Fatalf("invalid settings accepted: %s (%v, %v)", invalid, changed, err)
		}
		got, err := os.ReadFile(filepath.Join(root, setupconfig.Path))
		if err != nil || string(got) != invalid+"\n" {
			t.Fatalf("configuration was changed: %q, %v", got, err)
		}
	}
}

func TestAC260_UnitPositive_PlanningReadsSelectedSourcesAndOptInLesson(t *testing.T) {
	root := t.TempDir()
	writePlanningFixture(t, root, "docs/design.md", "governing context")
	writePlanningFixture(t, root, "CONTRIBUTING.md", "exceptional recovery procedure")
	flags := []string{"--source", "docs/design.md", "--source", "docs/design.md", "--lesson", "CONTRIBUTING.md"}
	off := planningOutput(t, root, flags...)
	if len(off.Sources) != 1 || off.Sources[0].Content != "governing context" || off.Lesson != nil {
		t.Fatalf("unexpected default reads: %+v", off)
	}
	writePlanningFixture(t, root, setupconfig.Path, "learnings: {enabled: true}\ncontextSelection: {mode: off}\n")
	on := planningOutput(t, root, flags...)
	if len(on.Sources) != 0 || on.Lesson == nil || on.Lesson.Content != "exceptional recovery procedure" {
		t.Fatalf("expected a separate lesson read: %+v", on)
	}
}

func TestAC260_UnitNegative_PlanningSkipsSourcesOutsideSelectionAndBudget(t *testing.T) {
	root := t.TempDir()
	writePlanningFixture(t, root, setupconfig.Path, "contextSelection:\n  roots: [docs]\n  exclude: [docs/private]\n  maxFiles: 1\nlearnings: {enabled: true}\n")
	writePlanningFixture(t, root, "docs/private/skipped.md", "excluded contents")
	writePlanningFixture(t, root, "docs/private-other/first.md", "selected")
	writePlanningFixture(t, root, "docs/later.md", "over budget")
	report := planningOutput(t, root, "--source", "docs/private/skipped.md", "--source", "docs/../other.md", "--source", "docs/missing.md", "--source", "docs/private-other/first.md", "--source", "docs/later.md", "--lesson", "docs/later.md")
	if len(report.Sources) != 1 || report.Sources[0].Content != "selected" || report.Lesson != nil || len(report.Skipped) != 5 {
		t.Fatalf("unexpected reads: %+v", report)
	}
	for i, reason := range []string{"excluded", "expected a literal", "unavailable", "budget", "existing capability"} {
		if !strings.Contains(report.Skipped[i].Reason, reason) {
			t.Fatalf("reason %d: %+v", i, report.Skipped)
		}
	}
	aliases := planningOutput(t, root, "--source", "docs/PRIVATE/skipped.md", "--source", "docs/LATER.md", "--source", "docs/later.md")
	if len(aliases.Sources) != 1 || aliases.Sources[0].Path != "docs/later.md" || len(aliases.Skipped) != 2 ||
		aliases.Skipped[0].Reason != "excluded" || !strings.Contains(aliases.Skipped[1].Reason, "unavailable") {
		t.Fatalf("case aliases affected the selection or budget: %+v", aliases)
	}
	writePlanningFixture(t, root, "docs/too-big.md", strings.Repeat("x", (128<<10)+1))
	opened := planningOutput(t, root, "--source", "docs/too-big.md", "--source", "docs/later.md")
	if len(opened.Sources) != 0 || len(opened.Skipped) != 2 || !strings.Contains(opened.Skipped[1].Reason, "budget") {
		t.Fatalf("invalid content bypassed the read budget: %+v", opened)
	}
	writePlanningFixture(t, root, setupconfig.Path, "contextSelection: {mode: off}\nreadiness: {enabled: false}\n")
	off := planningOutput(t, root, "--source", "docs/later.md", "--outcome", "1", "--feasibility", "1")
	if len(off.Sources) != 0 || off.Readiness != nil || len(off.Skipped) != 1 || !strings.Contains(off.Skipped[0].Reason, "off") {
		t.Fatalf("opt-outs still performed optional work: %+v", off)
	}
}
