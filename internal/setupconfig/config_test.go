package setupconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanity_ProfileUpdatePreservesAuthoredPlanningSettings(t *testing.T) {
	root := t.TempDir()
	name := filepath.Join(root, Path)
	if err := os.Mkdir(filepath.Dir(name), 0755); err != nil {
		t.Fatal(err)
	}
	original := "# Project settings\nprofile: solo # owner preference\ncontextSelection:\n  # Release records only.\n  roots: [docs/decisions]\n  exclude: [docs/decisions/private]\n  maxFiles: 2\nreadiness: {threshold: 4}\n"
	if err := os.WriteFile(name, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	if changed, err := SaveProfile(root, "team"); err != nil || !changed {
		t.Fatalf("profile update: %v, %v", changed, err)
	}
	cfg, err := Load(root)
	if err != nil || cfg.Profile != "team" || cfg.Readiness.Threshold != 4 ||
		cfg.ContextSelection.MaxFiles != 2 || !cfg.Present || len(cfg.ContextSelection.Exclude) != 1 {
		t.Fatalf("saved config: %+v, %v", cfg, err)
	}
	after, err := os.ReadFile(name)
	if err != nil || !strings.Contains(string(after), "# owner preference") || !strings.Contains(string(after), "# Release records only.") {
		t.Fatalf("configuration comments were lost: %q, %v", after, err)
	}
}

func TestAC263_UnitPositive_WritingDefaultsAndOverridesSurviveProfileSave(t *testing.T) {
	root := t.TempDir()
	defaults, err := Load(root)
	if err != nil || !defaults.Features.Documentation || !defaults.Features.Decisions || !defaults.Features.Mermaid ||
		defaults.Writing.Humanizer != "auto" || defaults.ReleaseNotes.Mode != "auto" || defaults.ReleaseNotes.Path != nil ||
		defaults.DocumentationChecks.Links != "advisory" || defaults.DocumentationChecks.Mermaid != "off" {
		t.Fatalf("writing defaults: %+v, %v", defaults, err)
	}
	file := filepath.Join(root, Path)
	if err := os.Mkdir(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	text := "features: {documentation: false, decisions: false, mermaid: false}\n" +
		"writing: {humanizer: off}\nreleaseNotes: {mode: off, path: notes/release.md}\n" +
		"documentationChecks:\n  roots: [guide]\n  mermaid: enforce\n  metadataRules:\n    - path: guide\n      required: [type]\n      values: {status: [active]}\n"
	if err := os.WriteFile(file, []byte(text), 0644); err != nil {
		t.Fatal(err)
	}
	if changed, err := SaveProfile(root, "team"); err != nil || !changed {
		t.Fatalf("profile update: %v, %v", changed, err)
	}
	got, err := Load(root)
	if err != nil || got.Profile != "team" || got.Features.Documentation || got.Features.Decisions || got.Features.Mermaid ||
		got.Writing.Humanizer != "off" || got.ReleaseNotes.Mode != "off" || got.ReleaseNotes.Path == nil ||
		*got.ReleaseNotes.Path != "notes/release.md" || got.DocumentationChecks.Mermaid != "enforce" ||
		len(got.DocumentationChecks.MetadataRules) != 1 || got.DocumentationChecks.MetadataRules[0].Values["status"][0] != "active" {
		t.Fatalf("writing settings were not preserved: %+v, %v", got, err)
	}
}

func TestAC263_UnitNegative_InvalidWritingSettingsDoNotRewriteConfiguration(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, Path)
	if err := os.Mkdir(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{
		"writing: {humanizer: sometimes}", "releaseNotes: {mode: enforce}", "releaseNotes: {path: ../outside.md}",
		"features: {documentation: \"false\"}", "documentationChecks: {links: warn}",
		"documentationChecks: {metadataRules: [{path: docs, values: {status: []}}]}",
	} {
		if err := os.WriteFile(file, []byte(invalid), 0644); err != nil {
			t.Fatal(err)
		}
		if changed, err := SaveProfile(root, "solo"); err == nil || changed {
			t.Fatalf("profile update on %q: %v, %v", invalid, changed, err)
		}
		after, err := os.ReadFile(file)
		if err != nil || string(after) != invalid {
			t.Fatalf("invalid settings were rewritten: %q, %v", after, err)
		}
	}
}
