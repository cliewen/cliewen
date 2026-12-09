package docscheck

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cliewen/cliewen/internal/setupconfig"
)

func writeDoc(t *testing.T, root, name, content string) {
	t.Helper()
	file := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func runCheck(t *testing.T, root string, config setupconfig.DocumentationChecks, parse ParseDiagram) Report {
	t.Helper()
	report, err := Check(context.Background(), root, config, parse)
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func TestAC261_UnitPositive_DocumentChecksAssessSelectedRelativeLinksAndRules(t *testing.T) {
	root := t.TempDir()
	index := "---\ntype: page\nstatus: active\n---\n# Overview\n\n[Next][next]\n\n[next]: next.md#export\n\n![Asset](../assets/image%20one.svg)\n\n[External](https://example.invalid/)\n\n   [Unrelated example](missing.md)\n"
	writeDoc(t, root, "guide/index.md", index)
	writeDoc(t, root, "guide/next.md", "# Export\n\n# Export\n")
	writeDoc(t, root, "assets/image one.svg", "<svg/>")
	writeDoc(t, root, "guide/private/broken.md", "[Secret](missing.md)")
	cfg := setupconfig.DocumentationChecks{
		Roots: []string{"guide", "guide/index.md"}, Exclude: []string{"guide/PRIVATE"},
		Links: "enforce", Metadata: "advisory", Mermaid: "off",
		MetadataRules: []setupconfig.MetadataRule{
			{Path: "guide/index.md", Required: []string{"type"}},
			{Path: "guide/index.md", Values: map[string][]string{"status": {"active"}}},
		},
	}
	report := runCheck(t, root, cfg, nil)
	if report.Documents != 2 || report.Links.Status != "findings" || report.Links.Checked != 3 ||
		report.Links.Skipped != 1 || report.Metadata.Status != "clean" || !report.Failed() ||
		len(report.Links.Issues) != 1 || !strings.Contains(report.Links.Issues[0].Message, "missing.md") {
		t.Fatalf("unexpected report: %+v", report)
	}
	writeDoc(t, root, "guide/index.md", strings.Replace(index, "   [Unrelated example](missing.md)", "    [Code example](missing.md)", 1))
	report = runCheck(t, root, cfg, nil)
	if report.Failed() || report.Links.Status != "clean" || report.Links.Checked != 2 {
		t.Fatalf("indented code should not be checked as links: %+v", report)
	}
}

func TestAC261_UnitNegative_IncompleteAndEmptyScopeDoNotPassEnforcement(t *testing.T) {
	root := t.TempDir()
	writeDoc(t, root, "docs/index.md", "---\ntype: page\ntype: note\n---\n[Excluded heading](secret.md#target)\n[Outside heading](../outside.md#target)\n")
	writeDoc(t, root, "docs/secret.md", "# Target")
	writeDoc(t, root, "outside.md", "# Target")
	cfg := setupconfig.DocumentationChecks{Exclude: []string{"docs/secret.md"}, Links: "advisory", Metadata: "advisory", Mermaid: "off"}
	report := runCheck(t, root, cfg, nil)
	if report.Failed() || report.Links.Status != "incomplete" || len(report.Links.Issues) != 2 ||
		report.Metadata.Status != "findings" || report.Documents != 1 {
		t.Fatalf("unexpected advisory report: %+v", report)
	}
	cfg.Links = "enforce"
	if report := runCheck(t, root, cfg, nil); !report.Failed() {
		t.Fatalf("incomplete enforcement passed: %+v", report)
	}
	cfg.Metadata = "off"
	cfg.Exclude = []string{"docs"}
	if report := runCheck(t, root, cfg, nil); !report.Failed() || report.Links.Status != "empty" {
		t.Fatalf("empty scope passed enforcement: %+v", report)
	}
	cfg.Exclude = nil
	cfg.Roots = []string{"missing"}
	if report := runCheck(t, root, cfg, nil); !report.Failed() || report.Links.Status != "incomplete" || len(report.ScopeIssues) != 1 {
		t.Fatalf("missing root did not report incomplete: %+v", report)
	}
	cfg.Links = "off"
	if report := runCheck(t, root, cfg, nil); report.Failed() || report.Links.Status != "off" || len(report.ScopeIssues) != 0 {
		t.Fatalf("disabled checks walked scope: %+v", report)
	}
}

func TestAC261_UnitNegative_UnassessedLinksAndTrailingFrontmatterDoNotPass(t *testing.T) {
	root := t.TempDir()
	cfg := setupconfig.DocumentationChecks{Links: "enforce", Metadata: "enforce", Mermaid: "off"}
	for _, sample := range []struct {
		text     string
		category string
		status   string
	}{
		{"<a href='missing.md'>Broken link</a>\n", "links", "incomplete"},
		{"<svg><a xlink:href='missing.md'>Broken link</a></svg>\n", "links", "incomplete"},
		{"The page has an <img SRC=missing.png> here.\n", "links", "incomplete"},
		{"[Broken link][undefined]\n", "links", "incomplete"},
		{"[**Missing**][]\n", "links", "incomplete"},
		{"---\ntype: page\n...\nextra: [broken\n---\n# Page\n", "metadata", "findings"},
	} {
		writeDoc(t, root, "docs/page.md", sample.text)
		report := runCheck(t, root, cfg, nil)
		status := report.Links.Status
		if sample.category == "metadata" {
			status = report.Metadata.Status
		}
		if !report.Failed() || status != sample.status {
			t.Fatalf("%q: %+v", sample.text, report)
		}
	}
	writeDoc(t, root, "docs/page.md", "A standalone [label] and an <a href='https://example.invalid'>external link</a>.\n\n~~~text\n[code][literal]\n~~~\n")
	if report := runCheck(t, root, cfg, nil); report.Failed() {
		t.Fatalf("ordinary text and out-of-scope links failed: %+v", report)
	}
}

func TestAC262_UnitPositive_MermaidReportsSyntaxAndSkipsParserWithoutFences(t *testing.T) {
	root := t.TempDir()
	cfg := setupconfig.DocumentationChecks{Links: "off", Metadata: "off", Mermaid: "advisory"}
	writeDoc(t, root, "docs/design.md", "# Design\n\n~~~go\nmermaid\n~~~\n")
	calls := 0
	parse := func(_ context.Context, data []byte) (string, error) {
		calls++
		if strings.Contains(string(data), "broken") {
			return "invalid diagram", nil
		}
		return "", nil
	}
	if report := runCheck(t, root, cfg, parse); calls != 0 || report.Mermaid.Status != "clean" || report.MermaidVersion != "" {
		t.Fatalf("no Mermaid diagrams: %+v, calls %d", report, calls)
	}
	writeDoc(t, root, "docs/design.md", "~~~mermaid\nflowchart LR\nA --> B\n~~~\n\n~~~mermaid\nbroken\n~~~\n")
	report := runCheck(t, root, cfg, parse)
	if calls != 2 || report.Mermaid.Checked != 2 || report.MermaidVersion != MermaidVersion ||
		report.Mermaid.Status != "findings" || report.Failed() || len(report.Mermaid.Issues) != 1 ||
		report.Mermaid.Issues[0].Path != "docs/design.md" {
		t.Fatalf("unexpected Mermaid report: %+v, calls %d", report, calls)
	}
}

func TestAC262_UnitNegative_UnavailableOrTimedOutMermaidIsIncomplete(t *testing.T) {
	root := t.TempDir()
	writeDoc(t, root, "docs/design.md", "~~~mermaid\nflowchart LR\nA --> B\n~~~\n")
	cfg := setupconfig.DocumentationChecks{Links: "off", Metadata: "off", Mermaid: "enforce"}
	for _, parse := range []ParseDiagram{nil, func(ctx context.Context, _ []byte) (string, error) {
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("parser needs a deadline")
		}
		return "", context.DeadlineExceeded
	}} {
		report := runCheck(t, root, cfg, parse)
		if !report.Failed() || report.Mermaid.Status != "incomplete" || report.Mermaid.Checked != 0 || report.MermaidVersion != "" {
			t.Fatalf("missing or failed Mermaid check passed: %+v", report)
		}
	}
}
