package docscheck

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/cliewen/cliewen/internal/setupconfig"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
	"gopkg.in/yaml.v3"
)

type document struct {
	name                string
	metadata            map[string]any
	metadataError       error
	headings            map[string]bool
	hasHTML             bool
	rawHTMLLink         bool
	unresolvedReference bool
	links               []string
	diagrams            [][]byte
}

func parseDocument(name string, data []byte) document {
	doc := document{name: name, headings: map[string]bool{}}
	source := bytes.ReplaceAll(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}), []byte("\r\n"), []byte("\n"))
	if header, ok := bytes.CutPrefix(source, []byte("---\n")); ok {
		yamlData, body, found := bytes.Cut(header, []byte("\n---\n"))
		if !found && bytes.HasSuffix(header, []byte("\n---")) {
			yamlData, body, found = bytes.TrimSuffix(header, []byte("\n---")), nil, true
		}
		if bytes.HasPrefix(header, []byte("---\n")) || bytes.Equal(header, []byte("---")) {
			yamlData, body, found = nil, bytes.TrimPrefix(header[3:], []byte("\n")), true
		}
		if found {
			source = body
			decoder := yaml.NewDecoder(bytes.NewReader(yamlData))
			doc.metadataError = decoder.Decode(&doc.metadata)
			if doc.metadataError == nil && doc.metadata == nil {
				doc.metadataError = fmt.Errorf("frontmatter must be a YAML mapping")
			}
			if doc.metadataError == nil && decoder.Decode(new(any)) != io.EOF {
				doc.metadataError = fmt.Errorf("frontmatter must contain exactly one YAML mapping")
			}
		} else {
			doc.metadataError = fmt.Errorf("frontmatter has no closing delimiter")
		}
	}
	inline := parser.DefaultInlineParsers()
	for i, entry := range inline {
		if entry.Value == parser.NewLinkParser() {
			inline[i].Value = &explicitReferences{InlineParser: parser.NewLinkParser(), unresolved: &doc.unresolvedReference}
		}
	}
	md := goldmark.New(goldmark.WithExtensions(extension.Table), goldmark.WithParser(parser.NewParser(
		parser.WithBlockParsers(parser.DefaultBlockParsers()...),
		parser.WithInlineParsers(inline...),
		parser.WithParagraphTransformers(parser.DefaultParagraphTransformers()...),
		parser.WithAutoHeadingID(),
	)))
	tree := md.Parser().Parse(text.NewReader(source))
	_ = ast.Walk(tree, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := node.(type) {
		case *ast.Link:
			doc.links = append(doc.links, linkDestination(n.Destination))
		case *ast.Image:
			doc.links = append(doc.links, linkDestination(n.Destination))
		case *ast.Heading:
			if id, ok := n.AttributeString("id"); ok {
				if value, ok := id.([]byte); ok {
					doc.headings[string(value)] = true
				}
			}
		case *ast.RawHTML:
			doc.hasHTML = true
			doc.rawHTMLLink = doc.rawHTMLLink || hasUnassessedHTMLLink(n.Text(source))
		case *ast.HTMLBlock:
			doc.hasHTML = true
			doc.rawHTMLLink = doc.rawHTMLLink || hasUnassessedHTMLLink(n.Text(source))
		case *ast.FencedCodeBlock:
			if bytes.EqualFold(n.Language(source), []byte("mermaid")) {
				var diagram bytes.Buffer
				for i := 0; i < n.Lines().Len(); i++ {
					line := n.Lines().At(i)
					diagram.Write(line.Value(source))
				}
				doc.diagrams = append(doc.diagrams, diagram.Bytes())
			}
		}
		return ast.WalkContinue, nil
	})
	return doc
}

// Goldmark consumes the second label of an explicit unresolved reference while
// preserving it as text. Notice that decision without changing Markdown's AST.
type explicitReferences struct {
	parser.InlineParser
	unresolved *bool
}

func (p *explicitReferences) Parse(parent ast.Node, input text.Reader, pc parser.Context) ast.Node {
	line, before := input.PeekLine()
	explicit := bytes.HasPrefix(line, []byte("]["))
	node := p.InlineParser.Parse(parent, input, pc)
	if explicit && node == nil {
		_, after := input.Position()
		if after.Start > before.Start+1 {
			*p.unresolved = true
		}
	}
	return node
}

func (p *explicitReferences) CloseBlock(parent ast.Node, input text.Reader, pc parser.Context) {
	p.InlineParser.(parser.CloseBlocker).CloseBlock(parent, input, pc)
}

func hasUnassessedHTMLLink(source []byte) bool {
	tokenizer := html.NewTokenizer(bytes.NewReader(source))
	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			return tokenizer.Err() != io.EOF
		case html.StartTagToken, html.SelfClosingTagToken:
			for _, attribute := range tokenizer.Token().Attr {
				switch attribute.Key {
				case "href", "xlink:href", "src", "poster", "cite", "action", "formaction", "background", "data":
					if attribute.Val != "" {
						target, err := url.Parse(strings.TrimSpace(attribute.Val))
						if err != nil || localDestination(target) {
							return true
						}
					}
				case "srcset":
					if strings.TrimSpace(attribute.Val) != "" {
						return true
					}
				}
			}
		}
	}
}

func localDestination(target *url.URL) bool {
	return !target.IsAbs() && target.Host == "" && !strings.HasPrefix(target.Path, "/")
}

func linkDestination(raw []byte) string {
	return string(util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(raw))))
}

func checkMetadata(result *Category, docs []document, rules []setupconfig.MetadataRule) {
	for _, doc := range docs {
		result.Checked++
		if doc.metadataError != nil {
			result.add(doc.name, "finding", doc.metadataError.Error())
			continue
		}
		for _, rule := range rules {
			if doc.name != rule.Path && !strings.HasPrefix(doc.name, rule.Path+"/") {
				continue
			}
			for _, name := range rule.Required {
				if _, exists := doc.metadata[name]; !exists {
					result.add(doc.name, "finding", fmt.Sprintf("metadata rule %q requires %q", rule.Path, name))
				}
			}
			var fields []string
			for name := range rule.Values {
				fields = append(fields, name)
			}
			slices.Sort(fields)
			for _, name := range fields {
				if value, exists := doc.metadata[name]; exists {
					text, ok := value.(string)
					if !ok || !slices.Contains(rule.Values[name], text) {
						result.add(doc.name, "finding", fmt.Sprintf("metadata rule %q requires an allowed string for %q", rule.Path, name))
					}
				}
			}
		}
	}
}

func checkLinks(result *Category, scope *scope, docs []document) {
	selected := make(map[string]document, len(docs))
	for _, doc := range docs {
		selected[doc.name] = doc
	}
	for _, doc := range docs {
		if doc.rawHTMLLink {
			result.add(doc.name, "incomplete", "local raw HTML links and source sets are outside Markdown link checking")
		}
		if doc.unresolvedReference {
			result.add(doc.name, "incomplete", "explicit Markdown link reference has no resolved definition")
		}
		for _, raw := range doc.links {
			target, err := url.Parse(raw)
			if err != nil {
				result.Checked++
				result.add(doc.name, "finding", fmt.Sprintf("invalid link %q", raw))
				continue
			}
			if !localDestination(target) {
				result.Skipped++
				continue
			}
			result.Checked++
			name := doc.name
			if target.Path != "" {
				name = path.Join(path.Dir(doc.name), target.Path)
			}
			switch {
			case name != "." && !setupconfig.ValidPath(name):
				result.add(doc.name, "finding", fmt.Sprintf("link %q leaves the repository or uses an unsupported path", raw))
			case scope.excluded(name):
				result.add(doc.name, "incomplete", fmt.Sprintf("link %q references an excluded target", raw))
			default:
				checkTarget(result, scope, selected, doc.name, name, raw, target.Fragment)
			}
		}
	}
}

func checkTarget(result *Category, scope *scope, selected map[string]document, from, name, raw, fragment string) {
	target, included := selected[name]
	if !included && name != "." {
		if _, err := scope.info(name); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				result.add(from, "finding", fmt.Sprintf("link %q has no repository target", raw))
			} else {
				result.add(from, "incomplete", fmt.Sprintf("link %q has an unsafe or unreadable target", raw))
			}
			return
		}
	}
	if fragment == "" {
		return
	}
	switch {
	case !included:
		result.add(from, "incomplete", fmt.Sprintf("fragment in link %q needs a selected Markdown target", raw))
	case target.headings[fragment]:
	case target.hasHTML:
		result.add(from, "incomplete", fmt.Sprintf("fragment in link %q could use a custom HTML anchor", raw))
	default:
		result.add(from, "finding", fmt.Sprintf("link %q has no matching Markdown heading", raw))
	}
}
