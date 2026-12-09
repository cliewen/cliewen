package setupconfig

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const Path = ".clue/config.yaml"

type Config struct {
	Profile             string              `json:"profile,omitempty"`
	Present             bool                `json:"-"`
	Readiness           Readiness           `json:"readiness"`
	ContextSelection    ContextSelection    `json:"contextSelection"`
	Features            Features            `json:"features"`
	Learnings           Learnings           `json:"learnings"`
	DocumentationChecks DocumentationChecks `json:"documentationChecks"`
	Writing             Writing             `json:"writing"`
	ReleaseNotes        ReleaseNotes        `json:"releaseNotes"`
}

type Readiness struct {
	Enabled   bool `json:"enabled"`
	Threshold int  `json:"threshold"`
}

type ContextSelection struct {
	Mode     string   `json:"mode"`
	Roots    []string `json:"roots"`
	Exclude  []string `json:"exclude"`
	MaxFiles int      `json:"maxFiles"`
}

type Features struct {
	Planning      bool `json:"planning"`
	Documentation bool `json:"documentation"`
	Decisions     bool `json:"decisions"`
	Mermaid       bool `json:"mermaid"`
}

type Learnings struct {
	Enabled bool `json:"enabled"`
}

type DocumentationChecks struct {
	Roots         []string       `json:"roots"`
	Exclude       []string       `json:"exclude"`
	Links         string         `json:"links"`
	Metadata      string         `json:"metadata"`
	Mermaid       string         `json:"mermaid"`
	MetadataRules []MetadataRule `json:"metadataRules"`
}

type MetadataRule struct {
	Path     string              `json:"path"`
	Required []string            `json:"required"`
	Values   map[string][]string `json:"values"`
}

type Writing struct {
	Humanizer string `json:"humanizer"`
}

type ReleaseNotes struct {
	Mode string  `json:"mode"`
	Path *string `json:"path"`
}

func ValidProfile(profile string) bool {
	return profile == "solo" || profile == "team"
}

func Load(root string) (Config, error) {
	config, _, err := load(root)
	return config, err
}

func load(root string) (Config, *yaml.Node, error) {
	config := Config{
		Readiness:           Readiness{Enabled: true, Threshold: 3},
		ContextSelection:    ContextSelection{Mode: "guided", Roots: []string{}, Exclude: []string{}, MaxFiles: 8},
		Features:            Features{Planning: true, Documentation: true, Decisions: true, Mermaid: true},
		DocumentationChecks: DocumentationChecks{Roots: []string{}, Exclude: []string{}, Links: "advisory", Metadata: "advisory", Mermaid: "off", MetadataRules: []MetadataRule{}},
		Writing:             Writing{Humanizer: "auto"},
		ReleaseNotes:        ReleaseNotes{Mode: "auto"},
	}
	settings := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	name := filepath.Join(root, Path)
	for _, path := range []string{filepath.Dir(name), name} {
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			return config, settings, nil
		}
		if err != nil {
			return config, nil, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return config, nil, fmt.Errorf("%s: settings must be local and cannot use symbolic links", Path)
		}
		if path == name && !info.Mode().IsRegular() {
			return config, nil, fmt.Errorf("%s: expected a regular file", Path)
		}
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return config, nil, err
	}
	d := yaml.NewDecoder(bytes.NewReader(data))
	var document yaml.Node
	if err := d.Decode(&document); err != nil {
		return config, nil, fmt.Errorf("%s: %w", Path, err)
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return config, nil, fmt.Errorf("%s: expected one YAML document", Path)
	}
	settings = document.Content[0]
	if settings.Kind != yaml.MappingNode || settings.ShortTag() != "!!map" {
		return config, nil, fmt.Errorf("%s: expected a YAML mapping", Path)
	}
	if err := decodeSettings(settings, &config); err != nil {
		return config, nil, fmt.Errorf("%s: %w", Path, err)
	}
	config.Present = true
	return config, settings, nil
}

// Reject YAML coercions before applying the typed defaults.
func decodeSettings(settings *yaml.Node, config *Config) error {
	if err := validateNode(settings, ""); err != nil {
		return err
	}
	var values map[string]any
	if err := settings.Decode(&values); err != nil {
		return err
	}
	data, err := json.Marshal(values)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(config); err != nil {
		return err
	}
	if _, has := values["profile"]; has && !ValidProfile(config.Profile) {
		return fmt.Errorf("profile must be solo or team")
	}
	if config.Readiness.Threshold < 2 || config.Readiness.Threshold > 4 {
		return fmt.Errorf("readiness.threshold must be between 2 and 4")
	}
	selection := config.ContextSelection
	if selection.Mode != "guided" && selection.Mode != "off" {
		return fmt.Errorf("contextSelection.mode must be guided or off")
	}
	if selection.MaxFiles < 1 || selection.MaxFiles > 100 {
		return fmt.Errorf("contextSelection.maxFiles must be between 1 and 100")
	}
	for _, list := range [][]string{selection.Roots, selection.Exclude} {
		for _, name := range list {
			if !ValidPath(name) {
				return fmt.Errorf("contextSelection requires literal repository-relative paths, got %q", name)
			}
		}
	}
	return validateWriting(*config)
}

func validateWriting(config Config) error {
	docs := config.DocumentationChecks
	for _, mode := range []string{docs.Links, docs.Metadata, docs.Mermaid} {
		if mode != "advisory" && mode != "enforce" && mode != "off" {
			return fmt.Errorf("documentation check modes must be advisory, enforce or off")
		}
	}
	for _, paths := range [][]string{docs.Roots, docs.Exclude} {
		for _, name := range paths {
			if !ValidPath(name) {
				return fmt.Errorf("documentationChecks requires literal repository-relative paths, got %q", name)
			}
		}
	}
	for _, rule := range docs.MetadataRules {
		if !ValidPath(rule.Path) {
			return fmt.Errorf("metadata rule requires a literal repository-relative path, got %q", rule.Path)
		}
		for _, key := range rule.Required {
			if strings.TrimSpace(key) == "" {
				return fmt.Errorf("metadata rule field names must be nonempty")
			}
		}
		for key, values := range rule.Values {
			if strings.TrimSpace(key) == "" || len(values) == 0 {
				return fmt.Errorf("metadata rule values require a field and at least one allowed value")
			}
		}
	}
	switch config.Writing.Humanizer {
	case "auto", "on", "off":
	default:
		return fmt.Errorf("writing.humanizer must be auto, on or off")
	}
	if config.ReleaseNotes.Mode != "auto" && config.ReleaseNotes.Mode != "off" {
		return fmt.Errorf("releaseNotes.mode must be auto or off")
	}
	if config.ReleaseNotes.Path != nil && !ValidPath(*config.ReleaseNotes.Path) {
		return fmt.Errorf("releaseNotes.path must be a literal repository-relative path")
	}
	return nil
}

func validateNode(node *yaml.Node, group string) error {
	switch node.Kind {
	case yaml.MappingNode:
		if node.ShortTag() != "!!map" {
			return fmt.Errorf("expected a standard YAML mapping")
		}
		fields := map[string][]string{
			"":                    {"profile", "readiness", "contextSelection", "features", "learnings", "documentationChecks", "writing", "releaseNotes"},
			"readiness":           {"enabled", "threshold"},
			"contextSelection":    {"mode", "roots", "exclude", "maxFiles"},
			"features":            {"planning", "documentation", "decisions", "mermaid"},
			"learnings":           {"enabled"},
			"documentationChecks": {"roots", "exclude", "links", "metadata", "mermaid", "metadataRules"},
			"metadataRules":       {"path", "required", "values"},
			"writing":             {"humanizer"},
			"releaseNotes":        {"mode", "path"},
		}
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			if key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str" {
				return fmt.Errorf("setting names must be strings")
			}
			if group != "values" && !slices.Contains(fields[group], key.Value) {
				if group == "" {
					return fmt.Errorf("unknown setting %q", key.Value)
				}
				return fmt.Errorf("unknown setting %q in %s", key.Value, group)
			}
			if group == "releaseNotes" && key.Value == "path" && node.Content[i+1].ShortTag() == "!!null" {
				continue
			}
			if err := validateNode(node.Content[i+1], key.Value); err != nil {
				return err
			}
		}
	case yaml.SequenceNode:
		if node.ShortTag() != "!!seq" {
			return fmt.Errorf("expected a standard YAML sequence")
		}
		for _, item := range node.Content {
			if err := validateNode(item, group); err != nil {
				return err
			}
		}
	case yaml.ScalarNode:
		switch node.ShortTag() {
		case "!!str", "!!bool", "!!int":
			return nil
		default:
			return fmt.Errorf("expected a string, boolean or integer")
		}
	default:
		return fmt.Errorf("expected a mapping, sequence or scalar")
	}
	return nil
}

func ValidPath(name string) bool {
	return name != "" && name != "." && path.Clean(name) == name && filepath.IsLocal(filepath.FromSlash(name)) &&
		!strings.ContainsAny(name, "\\:*?[]<>|\"\x00\r\n\t") && name != ".." && !strings.HasPrefix(name, "../")
}

func SaveProfile(root, profile string) (bool, error) {
	if !ValidProfile(profile) {
		return false, fmt.Errorf("profile must be solo or team")
	}
	config, settings, err := load(root)
	if err != nil || config.Profile == profile {
		return false, err
	}
	value := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: profile}
	index := len(settings.Content)
	for i := 0; i < len(settings.Content); i += 2 {
		if settings.Content[i].Value == "profile" {
			index = i
			break
		}
	}
	if index == len(settings.Content) {
		settings.Content = append(settings.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "profile"}, value)
	} else {
		settings.Content[index+1].Value = profile
	}
	data, err := yaml.Marshal(settings)
	if err != nil {
		return false, err
	}
	name := filepath.Join(root, Path)
	dir := filepath.Dir(name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return false, err
	}
	f, err := os.CreateTemp(dir, ".config-*.yaml")
	if err != nil {
		return false, err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(data)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return false, err
	}
	if err := os.Rename(f.Name(), name); err != nil {
		return false, err
	}
	return true, nil
}
