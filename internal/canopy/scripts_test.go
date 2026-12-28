package canopy

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestLocalProjectPathHonorsPlatformFileNames(t *testing.T) {
	const name = "notes/chapter:1.md"
	if runtime.GOOS == "windows" {
		if _, err := localProjectPath(name, false); err == nil {
			t.Fatal("expected invalid Windows file name to be rejected")
		}
		return
	}
	if got, err := localProjectPath(name, false); got != name || err != nil {
		t.Fatalf("local project path = %q, %v, want %q", got, err, name)
	}
	if err := validateCheck(checkResult{Test: "chapter", Action: "pass", Location: &checkLocation{File: name}}); err != nil {
		t.Fatal(err)
	}
}

func TestMissingScriptToolsSuggestInstallation(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	tests := []struct {
		name    string
		runtime string
		path    string
		manager string
		files   []string
		url     string
	}{
		{name: "python3", runtime: "python3", path: "check.py", url: "https://www.python.org/downloads/"},
		{name: "bun", runtime: "bun", path: "check.ts", url: "https://bun.com/docs/installation"},
		{name: "uv", runtime: "python3", path: "check.py", manager: "uv",
			files: []string{"pyproject.toml", "uv.lock"}, url: "https://docs.astral.sh/uv/getting-started/installation/"},
		{name: "bun dependency setup", runtime: "bun", path: "check.ts", manager: "bun",
			files: []string{"package.json", "bun.lock"}, url: "https://bun.com/docs/installation"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for _, name := range append(tc.files, tc.path) {
				if err := os.WriteFile(filepath.Join(root, name), nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			entry := script{Name: "check", Path: tc.path, Runtime: tc.runtime, Version: 1}
			tool := tc.runtime
			if tc.manager != "" {
				entry.Dependencies = &dependencies{Manager: tc.manager, Root: "."}
				tool = tc.manager
			}
			runner := newScriptRunner(root, 30, io.Discard)
			result := runner.execute(t.Context(), "validate", entry, validateRequest{
				Command: "validate", Version: 1, Values: map[string]any{},
			})
			if result.Status != "error" || !strings.Contains(result.Error, tool+" was not found on PATH") ||
				!strings.Contains(result.Error, tc.url) || !strings.Contains(result.Error, tool+" --version") {
				t.Fatalf("unexpected missing runtime result: %+v", result)
			}
		})
	}
}

func TestLockedPreparationAndRuntimeCommand(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("dependency stubs use POSIX shell scripts")
	}
	tests := []struct {
		manager string
		files   []string
		prepare string
		runtime string
		run     []string
	}{
		{"uv", []string{"pyproject.toml", "uv.lock"}, "sync --locked", "python3",
			[]string{"run", "--project", "ROOT", "--no-sync", "python3", "entry"}},
		{"bun", []string{"package.json", "bun.lock"}, "install --frozen-lockfile --ignore-scripts", "bun",
			[]string{"--no-install", "run", "entry"}},
	}
	for _, tc := range tests {
		t.Run(tc.manager, func(t *testing.T) {
			root := t.TempDir()
			bin := t.TempDir()
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			stub := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> calls\n"
			if err := os.WriteFile(filepath.Join(bin, tc.manager), []byte(stub), 0o700); err != nil {
				t.Fatal(err)
			}
			runner := newScriptRunner(root, 30, io.Discard)
			deps := &dependencies{Manager: tc.manager, Root: "."}
			if _, err := runner.prepare(t.Context(), deps); err == nil || !strings.Contains(err.Error(), tc.files[0]) {
				t.Fatalf("missing manifest: %v", err)
			}
			for _, file := range tc.files {
				if err := os.WriteFile(filepath.Join(root, file), nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			var prepared string
			for range 2 {
				var err error
				prepared, err = runner.prepare(t.Context(), deps)
				if err != nil {
					t.Fatal(err)
				}
			}
			calls, err := os.ReadFile(filepath.Join(root, "calls"))
			if err != nil || string(calls) != tc.prepare+"\n" {
				t.Fatalf("prepare calls = %q, err = %v", calls, err)
			}
			program, args := scriptCommand(tc.runtime, "entry", prepared)
			want := slices.Clone(tc.run)
			for i, arg := range want {
				if arg == "ROOT" {
					want[i] = prepared
				}
			}
			if program != tc.manager || !slices.Equal(args, want) {
				t.Fatalf("runtime = %s %v, want %s %v", program, args, tc.manager, want)
			}
		})
	}
}
