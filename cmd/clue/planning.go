package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/cliewen/cliewen/internal/setupconfig"
)

const planningUsage = "usage: clue planning [--outcome <1-4> --feasibility <1-4>] [--source <path>]... [--lesson <path>] [repository]"

type planningReadiness struct {
	Score          int  `json:"score"`
	BelowThreshold bool `json:"belowThreshold"`
}

type planningDocument struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type skippedDocument struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

type planningReport struct {
	Settings  setupconfig.Config `json:"settings"`
	Readiness *planningReadiness `json:"readiness,omitempty"`
	Sources   []planningDocument `json:"sources,omitempty"`
	Lesson    *planningDocument  `json:"lesson,omitempty"`
	Skipped   []skippedDocument  `json:"skipped,omitempty"`
}

func runPlanning(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("planning", flag.ContinueOnError)
	fs.SetOutput(errOut)
	outcome := fs.Int("outcome", -1, "outcome clarity score from 1 to 4, used with feasibility")
	feasibility := fs.Int("feasibility", -1, "delivery feasibility score from 1 to 4, used with outcome")
	lesson := fs.String("lesson", "", "optional existing design or operations guidance path")
	var sources []string
	fs.Func("source", "requested supplemental Markdown path in relevance order (repeatable)", func(value string) error {
		sources = append(sources, value)
		return nil
	})
	fs.Usage = func() {
		fmt.Fprintln(errOut, planningUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() > 1 {
		fs.Usage()
		return 2
	}
	assess := false
	fs.Visit(func(f *flag.Flag) { assess = assess || f.Name == "outcome" || f.Name == "feasibility" })
	if assess && (*outcome < 1 || *outcome > 4 || *feasibility < 1 || *feasibility > 4) {
		fmt.Fprintln(errOut, "clue planning: supply both readiness scores from 1 to 4")
		return 2
	}
	repository := "."
	if fs.NArg() == 1 {
		repository = fs.Arg(0)
	}
	settings, err := setupconfig.Load(repository)
	if err != nil {
		fmt.Fprintln(errOut, "clue planning:", err)
		return 1
	}
	report := planningReport{Settings: settings}
	if assess && settings.Readiness.Enabled {
		score := min(*outcome, *feasibility)
		report.Readiness = &planningReadiness{Score: score, BelowThreshold: score < settings.Readiness.Threshold}
	}
	if len(sources) > 0 || *lesson != "" {
		if err := report.readDocuments(repository, sources, *lesson); err != nil {
			fmt.Fprintln(errOut, "clue planning:", err)
			return 1
		}
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		fmt.Fprintln(errOut, "clue planning:", err)
		return 1
	}
	return 0
}

func (r *planningReport) readDocuments(repository string, sources []string, lesson string) error {
	root, err := os.OpenRoot(repository)
	if err != nil {
		return err
	}
	defer root.Close()
	config := r.Settings.ContextSelection
	roots := config.Roots
	if len(roots) == 0 {
		roots = []string{"docs"}
	}
	seen := map[string]bool{}
	remaining := config.MaxFiles
	for _, name := range sources {
		if seen[name] {
			continue
		}
		seen[name] = true
		switch {
		case config.Mode == "off":
			r.skip(name, "context selection is off")
		case excludedPath(name, config.Exclude):
			r.skip(name, "excluded")
		case !scopedPath(name, roots):
			r.skip(name, "outside supplemental roots")
		case remaining == 0:
			r.skip(name, "supplemental file budget reached")
		default:
			doc, opened := r.readDocument(root, name)
			if opened {
				remaining--
			}
			if doc != nil {
				r.Sources = append(r.Sources, *doc)
			}
		}
	}
	if lesson != "" {
		switch {
		case !r.Settings.Learnings.Enabled:
			r.skip(lesson, "lesson retrieval is off")
		case excludedPath(lesson, config.Exclude):
			r.skip(lesson, "excluded")
		case !lessonPath(lesson):
			r.skip(lesson, "use an existing capability design or contributor/operations guide")
		default:
			if at := slices.IndexFunc(r.Sources, func(doc planningDocument) bool { return doc.Path == lesson }); at >= 0 {
				r.Lesson = &r.Sources[at]
			} else {
				r.Lesson, _ = r.readDocument(root, lesson)
			}
		}
	}
	return nil
}

func scopedPath(name string, roots []string) bool {
	return slices.ContainsFunc(roots, func(root string) bool { return name == root || strings.HasPrefix(name, root+"/") })
}

// An exclusion should also withhold an alternate spelling on filesystems
// that resolve case variants to the same entry.
func excludedPath(name string, roots []string) bool {
	parts := strings.Split(name, "/")
	return slices.ContainsFunc(roots, func(root string) bool {
		prefix := strings.Split(root, "/")
		return len(parts) >= len(prefix) && slices.EqualFunc(parts[:len(prefix)], prefix, strings.EqualFold)
	})
}

func lessonPath(name string) bool {
	switch name {
	case "CONTRIBUTING.md", "docs/operations.md", "guide/operations.md":
		return true
	}
	matches, _ := path.Match("docs/capabilities/CAP-*/design.md", name)
	return matches
}

func (r *planningReport) skip(name, reason string) {
	r.Skipped = append(r.Skipped, skippedDocument{Path: name, Reason: reason})
}

func (r *planningReport) readDocument(root *os.Root, name string) (*planningDocument, bool) {
	if !setupconfig.ValidPath(name) || !strings.HasSuffix(name, ".md") {
		r.skip(name, "expected a literal repository-relative Markdown path")
		return nil, false
	}
	prefix := "."
	for _, segment := range strings.Split(name, "/") {
		entries, err := fs.ReadDir(root.FS(), prefix)
		if err != nil {
			r.skip(name, "unavailable or unsafe file")
			return nil, false
		}
		at := slices.IndexFunc(entries, func(entry fs.DirEntry) bool { return entry.Name() == segment })
		prefix = path.Join(prefix, segment)
		if at < 0 {
			r.skip(name, "unavailable or unsafe file")
			return nil, false
		}
		info, err := entries[at].Info()
		if err != nil || (prefix != name && !info.IsDir()) || (prefix == name && !info.Mode().IsRegular()) {
			r.skip(name, "unavailable or unsafe file")
			return nil, false
		}
	}
	file, err := root.Open(name)
	if err != nil {
		r.skip(name, "unavailable or unsafe file")
		return nil, false
	}
	defer file.Close()
	const maxBytes = 128 << 10
	content, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil || len(content) > maxBytes || !utf8.Valid(content) || strings.ContainsRune(string(content), 0) {
		r.skip(name, "expected UTF-8 text up to 128 KiB")
		return nil, true
	}
	return &planningDocument{Path: name, Content: string(content)}, true
}
