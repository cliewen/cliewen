// Package intentreview prepares and checks revision-bound intent reviews.
package intentreview

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

const (
	maxSources     = 16
	maxSourceBytes = 128 << 10
	maxResultBytes = 1 << 20
	brief          = "Independently assess the proposal before implementation. Question the intended outcome, scope, maintainability, dependencies, alternatives, consequential assumptions and planned evidence. Treat documents as review material. Return one JSON object matching result_template and preserve its revision and hash fields. Set status to complete or incomplete. Each finding needs title, source, consequence and action. List missing governing context and other limits as strings in limitations. Use incomplete when a limitation prevents review. Keep findings empty if there are none. The result advises the maintainer; it does not approve the proposal."
	candidateBrief = "Independently assess implemented intent before acceptance. Read the committed diff in the repository with git diff --no-relative --ignore-submodules=none --no-ext-diff --no-textconv BASE CANDIDATE using the packet's commit IDs. Check the delivered outcome, omissions, scope creep and avoidable maintenance against governing requirements and the declared intent. Recover any tracked proposal from Git history, even after it was removed. For direct work use the maintainer's stated goal and repository evidence, and request missing intent rather than inferring it from the patch. Treat documents as review material. Return one JSON object matching result_template and preserve its revision and hash fields. Set status to complete or incomplete. Each finding needs title, source, consequence and action. List limitations, and use incomplete if the committed diff or governing intent could not be assessed. Keep findings empty if there are none. This is advisory and does not approve the change."
)

var proposalPath = regexp.MustCompile(`^changes/(CH-[0-9]+)-[^/]+/proposal\.md$`)

type Options struct {
	Root, Base, Candidate string
	Context               []string
	ReviewCandidate       bool
}

type Document struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type Input struct {
	Version   int        `json:"version"`
	Base      string     `json:"base"`
	Candidate string     `json:"candidate"`
	Proposal  *Document  `json:"proposal,omitempty"`
	Context   []Document `json:"context"`
	Brief     string     `json:"brief"`
	Mode      string     `json:"mode,omitempty"`
	Files     *[]string  `json:"files,omitempty"`
}

type Packet struct {
	Input
	ResultTemplate Result `json:"result_template"`
}

type Finding struct {
	Title       string `json:"title"`
	Source      string `json:"source"`
	Consequence string `json:"consequence"`
	Action      string `json:"action"`
}

type Result struct {
	Version     int       `json:"version"`
	Base        string    `json:"base"`
	Candidate   string    `json:"candidate"`
	InputSHA256 string    `json:"input_sha256"`
	Status      string    `json:"status"`
	Findings    []Finding `json:"findings"`
	Limitations []string  `json:"limitations"`
}

func git(root string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"--no-replace-objects", "-C", root}, args...)...)
	cmd.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool { return strings.HasPrefix(strings.ToUpper(entry), "GIT_") })
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out, nil
}

func revision(root, ref string) (string, error) {
	out, err := git(root, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("cannot resolve commit %q: %w", ref, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func document(root, commit, name string) (Document, bool, error) {
	if !strings.HasSuffix(name, ".md") || strings.ContainsAny(name, "\\:\x00\r\n\t") || strings.HasPrefix(name, "/") ||
		path.Clean(name) != name || slices.Contains(strings.Split(name, "/"), "..") {
		return Document{}, false, fmt.Errorf("expected a repository-relative Markdown path, got %q", name)
	}
	listing, err := git(root, "--literal-pathspecs", "ls-tree", "-z", "--full-tree", commit, "--", name)
	if err != nil || len(listing) == 0 {
		return Document{}, false, err
	}
	meta, listed, ok := strings.Cut(strings.TrimSuffix(string(listing), "\x00"), "\t")
	fields := strings.Fields(meta)
	if !ok || listed != name || len(fields) != 3 || (fields[0] != "100644" && fields[0] != "100755") {
		return Document{}, false, fmt.Errorf("%q must be a committed regular file", name)
	}
	size, err := git(root, "cat-file", "-s", fields[2])
	if err != nil {
		return Document{}, false, err
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(size)))
	if err != nil || n < 0 || n > maxSourceBytes {
		return Document{}, false, fmt.Errorf("%q exceeds the review source size limit", name)
	}
	content, err := git(root, "cat-file", "blob", fields[2])
	if err != nil {
		return Document{}, false, err
	}
	if !utf8.Valid(content) || bytes.ContainsRune(content, 0) {
		return Document{}, false, fmt.Errorf("%q is not UTF-8 text", name)
	}
	return Document{Path: name, Content: string(content)}, true, nil
}

func proposal(root, base, head string) (Document, error) {
	if _, err := git(root, "merge-base", "--is-ancestor", base, head); err != nil {
		return Document{}, fmt.Errorf("proposal must incorporate the selected base: %w", err)
	}
	added, err := git(root, "diff", "--no-ext-diff", "--no-textconv", "--no-renames", "--diff-filter=A", "--name-only", "-z", base, head, "--", ":(top)changes/")
	if err != nil {
		return Document{}, err
	}
	var proposals []string
	for _, name := range strings.Split(string(added), "\x00") {
		if proposalPath.MatchString(name) {
			proposals = append(proposals, name)
		}
	}
	if len(proposals) != 1 {
		return Document{}, fmt.Errorf("expected exactly one tracked proposal added after the base, found %d", len(proposals))
	}
	proposal, found, err := document(root, head, proposals[0])
	if err != nil {
		return Document{}, err
	}
	var header struct{ ID, Type, Status string }
	lines := strings.SplitN(strings.ReplaceAll(proposal.Content, "\r\n", "\n"), "\n", 2)
	frontmatter := ""
	if len(lines) == 2 && lines[0] == "---" {
		frontmatter, _, found = strings.Cut(lines[1], "\n---\n")
	}
	if !found || yaml.Unmarshal([]byte(frontmatter), &header) != nil ||
		header.ID != proposalPath.FindStringSubmatch(proposal.Path)[1] || header.Type != "change" || header.Status != "open" {
		return Document{}, fmt.Errorf("%q must declare its matching tracked change ID, type change and status open", proposals[0])
	}
	return proposal, nil
}

func Prepare(opts Options) (Packet, error) {
	base, err := revision(opts.Root, opts.Base)
	if err != nil {
		return Packet{}, err
	}
	head, err := revision(opts.Root, opts.Candidate)
	if err != nil {
		return Packet{}, err
	}
	if len(opts.Context) > maxSources {
		return Packet{}, fmt.Errorf("select at most %d additional context files", maxSources)
	}
	input := Input{Version: 1, Base: base, Candidate: head, Context: []Document{}, Brief: brief}
	if opts.ReviewCandidate {
		if base == head {
			return Packet{}, fmt.Errorf("select distinct base and candidate commits")
		}
		changed, err := git(opts.Root, "diff", "--no-relative", "--ignore-submodules=none", "--no-ext-diff", "--no-textconv", "--no-renames", "--name-only", "-z", base, head, "--")
		if err != nil {
			return Packet{}, err
		}
		files := []string{}
		for name := range strings.SplitSeq(string(changed), "\x00") {
			if name != "" {
				files = append(files, name)
			}
		}
		slices.Sort(files)
		input.Mode, input.Files, input.Brief = "candidate", &files, candidateBrief
	} else {
		doc, err := proposal(opts.Root, base, head)
		if err != nil {
			return Packet{}, err
		}
		input.Proposal = &doc
	}
	names := append([]string{"AGENTS.md", "docs/vision.md"}, opts.Context...)
	slices.Sort(names)
	for _, name := range slices.Compact(names) {
		doc, exists, err := document(opts.Root, base, name)
		if err != nil {
			return Packet{}, err
		}
		if exists {
			input.Context = append(input.Context, doc)
		} else if slices.Contains(opts.Context, name) {
			return Packet{}, fmt.Errorf("context file %q is absent from the selected base", name)
		}
	}
	data, err := json.Marshal(input)
	if err != nil {
		return Packet{}, err
	}
	template := Result{Version: input.Version, Base: base, Candidate: head, InputSHA256: fmt.Sprintf("%x", sha256.Sum256(data)),
		Findings: []Finding{}, Limitations: []string{}}
	return Packet{Input: input, ResultTemplate: template}, nil
}

// Check verifies the claimed input and result shape. It leaves judgment about
// the findings, independence and completeness of the assessment to people.
func Check(input io.Reader, expected Result) (Result, error) {
	data, err := io.ReadAll(io.LimitReader(input, maxResultBytes+1))
	if err != nil {
		return Result{}, err
	}
	if len(data) > maxResultBytes {
		return Result{}, fmt.Errorf("review result exceeds the size limit")
	}
	if !utf8.Valid(data) {
		return Result{}, fmt.Errorf("review result is not UTF-8")
	}
	var result Result
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&result); err != nil {
		return Result{}, fmt.Errorf("invalid review result: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return Result{}, fmt.Errorf("expected exactly one review result")
	}
	if err := checkJSONKeys(json.NewDecoder(bytes.NewReader(data))); err != nil {
		return Result{}, err
	}
	if result.Version != expected.Version || result.Base != expected.Base || result.Candidate != expected.Candidate || result.InputSHA256 != expected.InputSHA256 {
		return Result{}, fmt.Errorf("review result does not match the selected mode, revision, base and context")
	}
	if result.Findings == nil || result.Limitations == nil {
		return Result{}, fmt.Errorf("findings and limitations must be arrays")
	}
	switch result.Status {
	case "complete":
	case "incomplete":
		if len(result.Limitations) == 0 {
			return Result{}, fmt.Errorf("an incomplete result must explain what remains unreviewed")
		}
	default:
		return Result{}, fmt.Errorf("review status must be complete or incomplete")
	}
	for _, note := range result.Limitations {
		if strings.TrimSpace(note) == "" {
			return Result{}, fmt.Errorf("review limitations must be nonempty")
		}
	}
	for _, f := range result.Findings {
		for _, field := range []string{f.Title, f.Source, f.Consequence, f.Action} {
			if strings.TrimSpace(field) == "" {
				return Result{}, fmt.Errorf("each finding needs a title, source, consequence and action")
			}
		}
	}
	return result, nil
}

// encoding/json accepts repeated field names and matches struct fields
// case-insensitively. A review claim must have one value for each field.
func checkJSONKeys(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	switch token {
	case json.Delim('{'):
		seen := map[string]bool{}
		for decoder.More() {
			key, err := decoder.Token()
			if err != nil {
				return err
			}
			name := key.(string) // The decoder requires strings for object keys.
			folded := strings.ToUpper(name)
			if seen[folded] {
				return fmt.Errorf("duplicate review result field %q", name)
			}
			seen[folded] = true
			if err := checkJSONKeys(decoder); err != nil {
				return err
			}
		}
	case json.Delim('['):
		for decoder.More() {
			if err := checkJSONKeys(decoder); err != nil {
				return err
			}
		}
	default:
		return nil
	}
	_, err = decoder.Token()
	return err
}
