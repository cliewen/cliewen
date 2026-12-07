package setupconfig

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const Path = ".clue/config.yaml"

type Config struct {
	Profile string `yaml:"profile,omitempty"`
	Present bool   `yaml:"-"`
}

func ValidProfile(profile string) bool {
	return profile == "solo" || profile == "team"
}

func Load(root string) (Config, error) {
	var config Config
	name := filepath.Join(root, Path)
	for _, path := range []string{filepath.Dir(name), name} {
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			return config, nil
		}
		if err != nil {
			return config, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return config, fmt.Errorf("%s: settings must be local and cannot use symbolic links", Path)
		}
		if path == name && !info.Mode().IsRegular() {
			return config, fmt.Errorf("%s: expected a regular file", Path)
		}
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return config, err
	}
	d := yaml.NewDecoder(bytes.NewReader(data))
	var document yaml.Node
	if err := d.Decode(&document); err != nil {
		return config, fmt.Errorf("%s: %w", Path, err)
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return config, fmt.Errorf("%s: expected one YAML document", Path)
	}
	settings := document.Content[0]
	if settings.Kind != yaml.MappingNode || settings.ShortTag() != "!!map" {
		return config, fmt.Errorf("%s: expected a YAML mapping", Path)
	}
	config.Present = true
	if len(settings.Content) > 0 {
		key := settings.Content[0]
		if len(settings.Content) != 2 || key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str" || key.Value != "profile" {
			return config, fmt.Errorf("%s: expected at most one profile setting", Path)
		}
		profile := settings.Content[1]
		if profile.Kind != yaml.ScalarNode || profile.Tag != "!!str" || !ValidProfile(profile.Value) {
			return config, fmt.Errorf("%s: profile must be solo or team", Path)
		}
		config.Profile = profile.Value
	}
	return config, nil
}

func SaveProfile(root, profile string) (bool, error) {
	if !ValidProfile(profile) {
		return false, fmt.Errorf("profile must be solo or team")
	}
	config, err := Load(root)
	if err != nil || config.Profile == profile {
		return false, err
	}
	config.Profile = profile
	data, err := yaml.Marshal(config)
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
