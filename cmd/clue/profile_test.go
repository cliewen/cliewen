package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAC254_UnitPositive_ProfileReadsSettingsWithoutWriting(t *testing.T) {
	root := t.TempDir()
	var out, errs bytes.Buffer
	if code := runProfile([]string{"solo", root}, &out, &errs); code != 0 {
		t.Fatalf("profile returned %d: %s", code, &errs)
	}
	for _, want := range []string{"local on main (default)", "Current identity allocation: local", "one writer at a time"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("preview did not include %q: %s", want, &out)
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("preview changed the new directory: %v, %v", entries, err)
	}

	policyDir := filepath.Join(root, ".clue")
	if err := os.Mkdir(policyDir, 0755); err != nil {
		t.Fatal(err)
	}
	policy := filepath.Join(policyDir, "acceptance.yaml")
	contents := []byte("mode: pr\nbranch: integration\n")
	if err := os.WriteFile(policy, contents, 0644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runProfile([]string{"team", root}, &out, &errs); code != 0 {
		t.Fatalf("profile returned %d: %s", code, &errs)
	}
	for _, want := range []string{"pr on integration (repository policy)", "coordinate identity allocation"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("preview did not include %q: %s", want, &out)
		}
	}
	after, err := os.ReadFile(policy)
	if err != nil || !bytes.Equal(after, contents) {
		t.Fatalf("preview changed acceptance policy: %q, %v", after, err)
	}
}

func TestAC254_UnitNegative_ProfileRejectsInvalidInputs(t *testing.T) {
	root := t.TempDir()
	var out, errs bytes.Buffer
	if code := runProfile([]string{"unknown", root}, &out, &errs); code != 2 || out.Len() != 0 {
		t.Fatalf("invalid profile returned %d: %s", code, &out)
	}
	dir := filepath.Join(root, ".clue")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "acceptance.yaml"), []byte("mode: typo\nbranch: main\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if code := runProfile([]string{"team", root}, &out, &errs); code != 1 || out.Len() != 0 {
		t.Fatalf("invalid acceptance policy returned %d: %s", code, &out)
	}
}
