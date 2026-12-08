// Package docscheck assesses optional Markdown documentation independently of the corpus.
package docscheck

import (
	"context"
	"errors"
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

const (
	maxDocuments     = 1000
	maxEntries       = 10000
	maxDocumentBytes = 1 << 20
	maxScopeBytes    = 32 << 20
)

type Issue struct {
	Path    string `json:"path"`
	Kind    string `json:"kind"`
	Message string `json:"message"`
}

type Category struct {
	Mode    string  `json:"mode"`
	Status  string  `json:"status"`
	Checked int     `json:"checked"`
	Skipped int     `json:"skipped"`
	Issues  []Issue `json:"issues"`
}

type Report struct {
	Documents      int      `json:"documents"`
	ScopeIssues    []Issue  `json:"scopeIssues"`
	Links          Category `json:"links"`
	Metadata       Category `json:"metadata"`
	Mermaid        Category `json:"mermaid"`
	MermaidVersion string   `json:"mermaidVersion,omitempty"`
}

// ParseDiagram returns a syntax finding or an error when parsing was incomplete.
type ParseDiagram func(context.Context, []byte) (string, error)

func Check(ctx context.Context, repository string, config setupconfig.DocumentationChecks, parse ParseDiagram) (Report, error) {
	category := func(mode string) Category { return Category{Mode: mode, Status: "off", Issues: []Issue{}} }
	report := Report{Links: category(config.Links), Metadata: category(config.Metadata), Mermaid: category(config.Mermaid), ScopeIssues: []Issue{}}
	if config.Links == "off" && config.Metadata == "off" && config.Mermaid == "off" {
		return report, nil
	}
	root, err := os.OpenRoot(repository)
	if err != nil {
		return report, err
	}
	defer root.Close()
	s := scope{root: root, exclude: config.Exclude}
	docs := s.collect(config.Roots)
	report.Documents, report.ScopeIssues = len(docs), s.issues
	if report.ScopeIssues == nil {
		report.ScopeIssues = []Issue{}
	}
	if config.Metadata != "off" {
		checkMetadata(&report.Metadata, docs, config.MetadataRules)
	}
	if config.Links != "off" {
		checkLinks(&report.Links, &s, docs)
	}
	if config.Mermaid != "off" {
		checkMermaid(ctx, &report, docs, parse)
	}
	for _, c := range []*Category{&report.Links, &report.Metadata, &report.Mermaid} {
		switch {
		case c.Mode == "off":
		case len(report.ScopeIssues) > 0 || slices.ContainsFunc(c.Issues, func(issue Issue) bool { return issue.Kind == "incomplete" }):
			c.Status = "incomplete"
		case len(docs) == 0:
			c.Status = "empty"
		case len(c.Issues) > 0:
			c.Status = "findings"
		default:
			c.Status = "clean"
		}
	}
	return report, nil
}

func (r Report) Failed() bool {
	for _, category := range []Category{r.Links, r.Metadata, r.Mermaid} {
		if category.Mode == "enforce" && category.Status != "clean" {
			return true
		}
	}
	return false
}

func (c *Category) add(name, kind, message string) {
	c.Issues = append(c.Issues, Issue{Path: name, Kind: kind, Message: message})
}

type scope struct {
	root    *os.Root
	exclude []string
	issues  []Issue
}

func (s *scope) excluded(name string) bool {
	parts := strings.Split(name, "/")
	for _, part := range parts {
		if strings.EqualFold(part, ".git") || strings.EqualFold(part, "node_modules") {
			return true
		}
	}
	return slices.ContainsFunc(s.exclude, func(prefix string) bool {
		dirs := strings.Split(prefix, "/")
		return len(dirs) <= len(parts) && slices.EqualFunc(dirs, parts[:len(dirs)], strings.EqualFold)
	})
}

func markdown(name string) bool {
	ext := strings.ToLower(path.Ext(name))
	return ext == ".md" || ext == ".markdown"
}

// Observe directory entries with their stored spelling and reject links at
// every segment. The repository root also confines subsequent opens.
func (s *scope) info(name string) (fs.FileInfo, error) {
	if !setupconfig.ValidPath(name) || s.excluded(name) {
		return nil, fmt.Errorf("unsafe or excluded path")
	}
	dir := "."
	var info fs.FileInfo
	for _, part := range strings.Split(name, "/") {
		entries, err := fs.ReadDir(s.root.FS(), dir)
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(entries, func(entry fs.DirEntry) bool { return entry.Name() == part })
		if i < 0 {
			return nil, fs.ErrNotExist
		}
		info, err = entries[i].Info()
		if err != nil {
			return nil, err
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return nil, fmt.Errorf("expected a regular file or directory")
		}
		dir = path.Join(dir, part)
	}
	return info, nil
}

func (s *scope) collect(roots []string) []document {
	if len(roots) == 0 {
		roots = []string{"docs"}
	}
	var docs []document
	visited := map[string]bool{}
	entries, totalBytes := 0, 0
	limits := errors.New("documentation scope exceeds collection limits")
	note := func(name string, err error) { s.issues = append(s.issues, Issue{name, "incomplete", err.Error()}) }
	visit := func(name string, entry fs.DirEntry, err error) error {
		if s.excluded(name) || visited[name] {
			if entry != nil && entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		visited[name] = true
		entries++
		if entries > maxEntries {
			return limits
		}
		if err != nil {
			note(name, err)
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			note(name, fmt.Errorf("selected scope contains a symbolic link or non-regular file"))
			return nil
		}
		if !markdown(name) {
			return nil
		}
		if len(docs) == maxDocuments || totalBytes >= maxScopeBytes {
			return limits
		}
		data, err := s.read(name, min(maxDocumentBytes, maxScopeBytes-totalBytes))
		totalBytes += len(data)
		if err != nil {
			note(name, err)
			return nil
		}
		docs = append(docs, parseDocument(name, data))
		return nil
	}
	for _, name := range roots {
		if s.excluded(name) || visited[name] {
			continue
		}
		info, err := s.info(name)
		if err != nil {
			note(name, err)
			continue
		}
		if !info.IsDir() && !markdown(name) {
			note(name, fmt.Errorf("root must be a Markdown file or directory"))
			continue
		}
		if err := fs.WalkDir(s.root.FS(), name, visit); err != nil {
			note(name, err)
			if errors.Is(err, limits) {
				break
			}
		}
	}
	return docs
}

func (s *scope) read(name string, limit int) ([]byte, error) {
	file, err := s.root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > int64(limit) {
		return nil, fmt.Errorf("selected Markdown file is unsafe or exceeds the size limit")
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if err != nil {
		return data, err
	}
	if len(data) > limit || !utf8.Valid(data) || strings.ContainsRune(string(data), 0) {
		return data, fmt.Errorf("expected bounded UTF-8 Markdown")
	}
	return data, nil
}
