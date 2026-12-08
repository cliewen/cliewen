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
