// Package canopy implements the Directory Canopy command and configuration.
package canopy

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
)

const configName = ".gh-directory-canopy.cue"

//go:embed config.cue
var schema string

type config struct {
	Rules                []rule    `json:"rules"`
	DevOutput            devOutput `json:"devOutput"`
	ScriptTimeoutSeconds int64     `json:"scriptTimeoutSeconds"`
}

type devOutput struct {
	Format     string `json:"format"`
	Color      any    `json:"color"`
	Style      string `json:"style"`
	ShowPassed bool   `json:"showPassed"`
}

type ruleMetadata struct {
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	Purpose           string   `json:"purpose"`
	ArchitectureNotes string   `json:"architecture_notes"`
	Responsibilities  []string `json:"responsibilities"`
}

type rule struct {
	ruleMetadata
	Filters filters        `json:"filters"`
	Values  map[string]any `json:"values"`
	Scripts []script       `json:"scripts"`
}

type script struct {
	Name           string        `json:"name"`
	Path           string        `json:"path"`
	Version        int64         `json:"version"`
	Runtime        string        `json:"runtime"`
	TimeoutSeconds int64         `json:"timeoutSeconds"`
	Dependencies   *dependencies `json:"dependencies"`
}

type dependencies struct {
	Manager string `json:"manager"`
	Root    string `json:"root"`
}

type filters struct {
	Include fileFilter `json:"include"`
	Exclude fileFilter `json:"exclude"`
}

type fileFilter struct {
	Extensions   []string `json:"extensions"`
	Names        []string `json:"names"`
	PathPrefixes []string `json:"pathPrefixes"`
	Directories  []string `json:"directories"`
}

func loadConfig(start string) (string, config, error) {
	for dir := start; ; dir = filepath.Dir(dir) {
		filename := filepath.Join(dir, configName)
		info, err := os.Stat(filename)
		if err == nil {
			if !info.Mode().IsRegular() {
				return "", config{}, fmt.Errorf("%s is not a regular file", filename)
			}
			data, err := os.ReadFile(filename)
			if err != nil {
				return "", config{}, err
			}
			cfg, err := parseConfig(data, filename)
			return dir, cfg, err
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", config{}, err
		}
		if dir == filepath.Dir(dir) {
			return "", config{}, fmt.Errorf("could not find %s from %s", configName, start)
		}
	}
}

func parseConfig(data []byte, filename string) (config, error) {
	ctx := cuecontext.New()
	model := ctx.CompileString(schema).LookupPath(cue.ParsePath("#Config"))
	value := model.Unify(ctx.CompileBytes(data, cue.Filename(filename)))
	if err := value.Validate(cue.Concrete(true)); err != nil {
		return config{}, fmt.Errorf("%s: %w", filename, err)
	}
	exported, err := value.MarshalJSON()
	if err != nil {
		return config{}, fmt.Errorf("%s: %w", filename, err)
	}
	var cfg config
	decoder := json.NewDecoder(bytes.NewReader(exported))
	decoder.UseNumber() // Preserve CUE decimals in requests rather than rounding through float64.
	if err := decoder.Decode(&cfg); err != nil {
		return config{}, fmt.Errorf("%s: %w", filename, err)
	}
	seen := make(map[string]bool)
	for _, rule := range cfg.Rules {
		if err := validateName(rule.Name, seen); err != nil {
			return config{}, fmt.Errorf("rule: %w", err)
		}
		if err := rule.validate(); err != nil {
			return config{}, fmt.Errorf("rule %q: %w", rule.Name, err)
		}
	}
	return cfg, nil
}

func validateName(name string, seen map[string]bool) error {
	if strings.TrimSpace(name) == "" || strings.HasPrefix(name, "-") || strings.ContainsFunc(name, unicode.IsControl) {
		return fmt.Errorf("invalid name %q", name)
	}
	if seen[name] {
		return fmt.Errorf("duplicate name %q", name)
	}
	seen[name] = true
	return nil
}

func (r rule) validate() error {
	seen := make(map[string]bool)
	for _, script := range r.Scripts {
		if err := validateName(script.Name, seen); err != nil {
			return fmt.Errorf("script: %w", err)
		}
		manager := "uv"
		if script.Runtime == "bun" {
			manager = "bun"
		}
		if script.Dependencies != nil && script.Dependencies.Manager != manager {
			return fmt.Errorf("script %q with runtime %s requires dependency manager %s", script.Name, script.Runtime, manager)
		}
	}
	for _, category := range []struct {
		name string
		data fileFilter
	}{{"include", r.Filters.Include}, {"exclude", r.Filters.Exclude}} {
		if err := category.data.validate(); err != nil {
			return fmt.Errorf("filters.%s: %w", category.name, err)
		}
	}
	return nil
}

func (f fileFilter) validate() error {
	for _, patterns := range [][]string{f.Names, f.Directories} {
		for _, pattern := range patterns {
			if _, err := path.Match(pattern, ""); err != nil {
				return fmt.Errorf("invalid pattern %q: %w", pattern, err)
			}
		}
	}
	for _, prefix := range f.PathPrefixes {
		dir, ok := strings.CutSuffix(prefix, "/")
		if !ok || !fs.ValidPath(dir) || dir == "." || strings.ContainsAny(dir, `\:`) {
			return fmt.Errorf("invalid relative directory prefix %q", prefix)
		}
	}
	return nil
}
