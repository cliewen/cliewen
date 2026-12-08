package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/cliewen/cliewen/internal/docscheck"
	"github.com/cliewen/cliewen/internal/setupconfig"
)

func TestSanity_DocsCommandEnforcementIsExplicit(t *testing.T) {
	root := t.TempDir()
	writePlanningFixture(t, root, "docs/page.md", "[Missing](missing.md)\n")
	var out, diag bytes.Buffer
	check := func(want int) docscheck.Report {
		t.Helper()
		out.Reset()
		diag.Reset()
		if code := runDocs([]string{"check", root}, &out, &diag); code != want {
			t.Fatalf("docs check: want %d, got %d: %s %s", want, code, &out, &diag)
		}
		var report docscheck.Report
		if err := json.Unmarshal(out.Bytes(), &report); err != nil {
			t.Fatal(err)
		}
		return report
	}
	if report := check(0); report.Links.Status != "findings" || report.Mermaid.Status != "off" {
		t.Fatalf("default advisory behavior changed: %+v", report)
	}
	writePlanningFixture(t, root, setupconfig.Path, "documentationChecks: {links: enforce}\n")
	if report := check(1); report.Links.Status != "findings" {
		t.Fatalf("enforced finding not reported: %+v", report)
	}
}
