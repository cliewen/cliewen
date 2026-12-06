package main

import (
	"bytes"
	"github.com/cliewen/cliewen/internal/ledger"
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

func TestAC255_UnitPositive_ProfileApplyPreservesPolicyAndLedger(t *testing.T) {
	root := t.TempDir()
	var out, errs bytes.Buffer
	if code := runInit([]string{"--acceptance=pr", root}, &out, &errs); code != 0 {
		t.Fatalf("init returned %d: %s", code, &errs)
	}
	ids, err := ledger.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	ids.MarkLive("CH-001")
	if err := ids.Save(); err != nil {
		t.Fatal(err)
	}
	names := []string{".clue/acceptance.yaml", ".clue/id-ledger.yaml"}
	before := make(map[string][]byte)
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		before[name] = data
	}
	for i := 0; i < 2; i++ {
		out.Reset()
		if code := runProfile([]string{"--apply", "team", root}, &out, &errs); code != 0 {
			t.Fatalf("apply returned %d: %s", code, &errs)
		}
	}
	if !strings.Contains(out.String(), "already saved") {
		t.Fatalf("repeat did not report a no-op: %s", &out)
	}
	out.Reset()
	if code := runProfile([]string{"solo", root}, &out, &errs); code != 0 || !strings.Contains(out.String(), "Saved profile: team") {
		t.Fatalf("preview returned %d: %s %s", code, &out, &errs)
	}
	for _, name := range names {
		after, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || !bytes.Equal(after, before[name]) {
			t.Fatalf("%s changed: %v", name, err)
		}
	}
}

func TestAC255_UnitNegative_ProfileApplyPreservesInvalidConfiguration(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".clue")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(dir, "config.yaml")
	data := []byte("profile: invalid\n")
	if err := os.WriteFile(name, data, 0644); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	if code := runProfile([]string{"--apply", "team", root}, &out, &errs); code != 1 {
		t.Fatalf("apply returned %d", code)
	}
	if code := runValidate([]string{root}, &out); code != 1 || !strings.Contains(out.String(), "profile must be solo or team") {
		t.Fatalf("validate returned %d: %s", code, &out)
	}
	after, err := os.ReadFile(name)
	if err != nil || !bytes.Equal(after, data) {
		t.Fatalf("invalid config changed: %q, %v", after, err)
	}
}
