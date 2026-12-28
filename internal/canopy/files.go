package canopy

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

func discoverFiles(ctx context.Context, root string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", ".")
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("discover project files with git: %w: %s", err, strings.TrimSpace(stderr.String()))
	}

	seen := make(map[string]bool)
	var files []string
	for name := range strings.SplitSeq(string(output), "\x00") {
		// Git can list untracked nested repositories as directory entries.
		if name == "" || strings.HasSuffix(name, "/") || seen[name] {
			continue
		}
		seen[name] = true
		regular, err := regularCandidate(root, name)
		if err != nil {
			return nil, err
		}
		if regular {
			files = append(files, name)
		}
	}
	slices.Sort(files)
	return files, nil
}

func regularCandidate(root, name string) (bool, error) {
	if !utf8.ValidString(name) {
		return false, fmt.Errorf("project path is not UTF-8: %q", name)
	}
	local, err := localProjectPath(name, false)
	if err != nil {
		return false, fmt.Errorf("invalid project path from Git: %w", err)
	}
	for rest := local; ; {
		component, remaining, hasParent := strings.Cut(rest, string(filepath.Separator))
		root = filepath.Join(root, component)
		info, err := os.Lstat(root)
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		if err != nil {
			return false, fmt.Errorf("inspect %q: %w", name, err)
		}
		if !hasParent {
			return info.Mode().IsRegular(), nil
		}
		if !info.IsDir() {
			return false, nil
		}
		rest = remaining
	}
}

func selectFiles(files []string, filters filters) []string {
	selected := make([]string, 0)
	for _, name := range files {
		include := filters.Include.matches(name)
		exclude := filters.Exclude.matches(name)
		if include.all() && !exclude.any() {
			selected = append(selected, name)
		}
	}
	return selected
}

type filterMatch struct {
	extensions, names, prefixes, directories bool
	active                                   fileFilter
}

func (m filterMatch) all() bool {
	return (len(m.active.Extensions) == 0 || m.extensions) &&
		(len(m.active.Names) == 0 || m.names) &&
		(len(m.active.PathPrefixes) == 0 || m.prefixes) &&
		(len(m.active.Directories) == 0 || m.directories)
}

func (m filterMatch) any() bool {
	return m.extensions || m.names || m.prefixes || m.directories
}

func (f fileFilter) matches(name string) filterMatch {
	base, parent := path.Base(name), path.Dir(name)
	return filterMatch{
		active:     f,
		extensions: slices.Contains(f.Extensions, path.Ext(name)),
		names:      globMatch(f.Names, base),
		prefixes: slices.ContainsFunc(f.PathPrefixes, func(prefix string) bool {
			return strings.HasPrefix(name, prefix)
		}),
		directories: parent != "." && slices.ContainsFunc(strings.Split(parent, "/"), func(dir string) bool {
			return globMatch(f.Directories, dir)
		}),
	}
}

func globMatch(patterns []string, value string) bool {
	return slices.ContainsFunc(patterns, func(pattern string) bool {
		match, _ := path.Match(pattern, value) // Patterns are validated when loading the configuration.
		return match
	})
}
