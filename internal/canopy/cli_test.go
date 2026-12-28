package canopy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, name, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func testRule(name string, scripts ...script) rule {
	return rule{
		ruleMetadata: ruleMetadata{
			Name: name, Description: "Fixture " + name, Purpose: "Exercise the CLI",
			ArchitectureNotes: "Local fixtures", Responsibilities: []string{"Check fixtures"},
		},
		Scripts: scripts,
	}
}

func writeTestRules(t *testing.T, root string, rules ...rule) {
	t.Helper()
	options := devOutput{Format: "text", Style: "per_test", Color: "true", ShowPassed: true}
	entries := make([]map[string]any, 0, len(rules))
	for _, rule := range rules {
		scripts := make([]map[string]any, 0, len(rule.Scripts))
		for _, script := range rule.Scripts {
			scripts = append(scripts, map[string]any{
				"name": script.Name, "path": script.Path, "version": script.Version, "runtime": script.Runtime,
			})
		}
		entries = append(entries, map[string]any{
			"name": rule.Name, "description": rule.Description, "purpose": rule.Purpose,
			"architecture_notes": rule.ArchitectureNotes, "responsibilities": rule.Responsibilities,
			"values": rule.Values, "scripts": scripts, "filters": map[string]any{
				"include": testFilter(rule.Filters.Include), "exclude": testFilter(rule.Filters.Exclude),
			},
		})
		if rule.Values == nil {
			delete(entries[len(entries)-1], "values")
		}
	}
	data, err := json.Marshal(map[string]any{"rules": entries, "devOutput": options})
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, configName), string(data))
}

func testFilter(filter fileFilter) map[string][]string {
	fields := make(map[string][]string)
	for name, list := range map[string][]string{
		"extensions": filter.Extensions, "names": filter.Names,
		"pathPrefixes": filter.PathPrefixes, "directories": filter.Directories,
	} {
		if list != nil {
			fields[name] = list
		}
	}
	return fields
}

func runCLI(t *testing.T, wantCode int, args ...string) (string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if got := Run(t.Context(), args, &stdout, &stderr); got != wantCode {
		t.Fatalf("Run(%v) exit = %d, want %d\nstdout: %s\nstderr: %s", args, got, wantCode, &stdout, &stderr)
	}
	return stdout.String(), stderr.String()
}

func requireContains(t *testing.T, output string, expected ...string) {
	t.Helper()
	for _, text := range expected {
		if !strings.Contains(output, text) {
			t.Errorf("output %q does not contain %q", output, text)
		}
	}
}

func initTestGit(t *testing.T, root string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", "init", "-q", root)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, output)
	}
}

func TestCLIInspection(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	entry := script{Name: "checker", Path: "check.py", Runtime: "python3", Version: 1}
	goSources := testRule("go-sources", entry)
	goSources.Filters.Include = fileFilter{
		Extensions: []string{".go"}, Names: []string{"*.go"}, PathPrefixes: []string{"src/"}, Directories: []string{"can*"},
	}
	goSources.Filters.Exclude.Names = []string{"*_test.go"}
	textFiles := testRule("text-files", entry)
	textFiles.Filters.Include.Extensions = []string{".txt"}
	writeTestRules(t, root, goSources, textFiles)

	out, _ := runCLI(t, 0, "describe", "--all")
	requireContains(t, out, "go-sources\nDescription: Fixture go-sources", "\n- Check fixtures\n\ntext-files")
	out, _ = runCLI(t, 0, "describe", "--format", "json", "go-sources")
	requireContains(t, out, `"name":"go-sources"`, `"responsibilities":["Check fixtures"]`)
	out, _ = runCLI(t, 0, "describe", "--all", "--format=json")
	requireContains(t, out, `[{"name":"go-sources"`, `{"name":"text-files"`)
	_, stderr := runCLI(t, 1, "filter", "--all")
	requireContains(t, stderr, "discover project files with git")
	_, stderr = runCLI(t, 1, "run", "--all")
	requireContains(t, stderr, "discover project files with git")

	initTestGit(t, root)
	for _, name := range []string{"src/canopy/main.go", "src/canopy/main_test.go", "src/canopy/readme.txt", "other/canopy/file.go", "src/other/file.go"} {
		writeTestFile(t, name, "")
	}
	t.Chdir(filepath.Join(root, "src"))
	out, _ = runCLI(t, 0, "filter", "go-sources", "--format=json")
	if out != "[\"src/canopy/main.go\"]\n" {
		t.Fatalf("unexpected single-rule JSON: %q", out)
	}
	out, _ = runCLI(t, 0, "filter", "--all", "--format=json")
	requireContains(t, out, `"rule":"text-files","files":["src/canopy/readme.txt"]`)
	out, _ = runCLI(t, 0, "filter", "--all")
	requireContains(t, out, "[go-sources]\nsrc/canopy/main.go\n\n[text-files]\nsrc/canopy/readme.txt")
	out, _ = runCLI(t, 0, "filter", "--all", "--count")
	if out != "go-sources\t1\ntext-files\t1\n" {
		t.Fatalf("unexpected counts: %q", out)
	}
	out, _ = runCLI(t, 0, "filter", "--all", "--count", "--format=json")
	requireContains(t, out, `{"rule":"go-sources","count":1}`, `{"rule":"text-files","count":1}`)

	if runtime.GOOS != "windows" {
		writeTestFile(t, filepath.Join(root, "line\nbreak.txt"), "")
		out, stderr := runCLI(t, 1, "filter", "--all")
		if out != "" {
			t.Fatalf("partial filter output: %q", out)
		}
		requireContains(t, stderr, "contains a line break", "--format json")
	}
}

func TestCLIUsageErrors(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	out, _ := runCLI(t, 0, "--help")
	requireContains(t, out, "Usage:", "script-help")
	_, stderr := runCLI(t, 2, "unknown")
	requireContains(t, stderr, "Unexpected argument")
	_, stderr = runCLI(t, 2, "describe", "--all")
	requireContains(t, stderr, "could not find", configName)

	entry := script{Name: "checker", Path: "check.py", Runtime: "python3", Version: 1}
	writeTestRules(t, root, testRule("sample", entry))
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"describe"}, "requires a rule name or --all"},
		{[]string{"filter", "sample", "--count"}, "--count requires --all"},
		{[]string{"filter", "--all", "--all"}, "repeated argument"},
		{[]string{"filter", "--all", "--format", "xml"}, "--format expects"},
		{[]string{"script-help", "sample"}, "requires a rule name and a script name"},
		{[]string{"script-help", "sample", "unknown"}, "unknown script"},
		{[]string{"describe", "unknown"}, "unknown rule"},
	}
	for _, test := range tests {
		t.Run(strings.Join(test.args, " "), func(t *testing.T) {
			_, stderr := runCLI(t, 2, test.args...)
			requireContains(t, stderr, test.want)
		})
	}

	err := errors.New("write failed")
	var diagnostics strings.Builder
	if code := Run(t.Context(), []string{"describe", "sample"}, failingWriter{err}, &diagnostics); code != 1 {
		t.Fatalf("write error exit = %d", code)
	}
	requireContains(t, diagnostics.String(), err.Error())
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

const validatorFixture = `
import json
import pathlib
import sys
request = json.load(sys.stdin)
command = request["command"]
if command == "help":
    print(json.dumps({"command": command, "version": 2, "description": "Review fixtures", "fields": [
        {"name": "mode", "type": "string", "required": False, "description": "Check mode",
         "constraints": ["Known mode"], "default": "pass", "allowedValues": ["pass", "fail"], "examples": ["pass"]},
        {"name": "count", "type": "number", "required": False, "description": "Number", "default": 2},
        {"name": "enabled", "type": "boolean", "required": False, "description": "Enable", "default": True},
        {"name": "paths", "type": "string[]", "required": False, "description": "Paths", "default": ["demo.txt"]},
    ]}))
elif request["version"] != 2:
    print(json.dumps({"command": command, "version": 2, "status": "invalid", "issues": [
        {"field": "/version", "code": "version_mismatch", "message": "Expected version 2, got version 1",
         "migration": {"fromVersion": 1, "toVersion": 2, "instructions": "Set version to 2"}}]}))
elif command == "validate":
    if "files" in request:
        raise ValueError("validate cannot receive files")
    print(json.dumps({"command": command, "version": 2, "status": "valid"}))
else:
    if request["files"] != ["demo.txt"] or not request["rule"]["name"]:
        raise ValueError("wrong file selection or missing rule metadata")
    print("fixture warning", file=sys.stderr)
    pathlib.Path("details.txt").write_text("details", encoding="utf-8")
    checks = [{"test": "matches", "action": "pass"}, {"test": "skipped", "action": "skip"}]
    if request["values"].get("mode") == "fail":
        checks.append({"test": "content", "action": "fail", "message": "Bad content",
                       "location": {"file": "demo.txt", "line": 2, "column": 3}})
    print(json.dumps({"command": command, "version": 2, "status": "completed", "checks": checks, "reports": ["details.txt"]}))
`

func TestCLIScriptReports(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Fatal("Python 3 is required to run the validator fixtures")
	}
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("NO_COLOR", "")
	entry := script{Name: "checker", Path: "check.py", Runtime: "python3", Version: 2}
	success := testRule("success", entry)
	success.Filters.Include.Names = []string{"demo.txt"}
	failure := testRule("failure", entry)
	failure.Filters = success.Filters
	failure.Values = map[string]any{"mode": "fail"}
	old := testRule("old", entry)
	old.Scripts[0].Version = 1
	invalidResponse := testRule("broken", script{Name: "checker", Path: "broken.py", Runtime: "python3", Version: 2})
	writeTestRules(t, root, success, failure, old, invalidResponse)
	writeTestFile(t, "check.py", validatorFixture)
	writeTestFile(t, "broken.py", "print('not a JSON response')\n")
	writeTestFile(t, "demo.txt", "data")

	out, _ := runCLI(t, 0, "script-help", "old", "checker")
	requireContains(t, out, "Version: 2", "mode (string, optional)", "Default: ", "Allowed values:", "Examples:")
	out, _ = runCLI(t, 0, "script-help", "success", "checker", "--format=json")
	requireContains(t, out, `"command":"help"`, `"version":2`)
	_, stderr := runCLI(t, 1, "script-help", "broken", "checker")
	requireContains(t, stderr, "broken / checker", "JSON response")
	out, _ = runCLI(t, 0, "validate", "success", "--format=json")
	requireContains(t, out, `"status":"pass"`, `"checks":[]`, `"tests":0`)
	out, _ = runCLI(t, 2, "validate", "--all")
	requireContains(t, out, "invalid=1", "errors=1", "/version (version_mismatch)", "Migrate 1 → 2: Set version to 2")

	initTestGit(t, root)
	out, stderr = runCLI(t, 1, "run", "failure")
	requireContains(t, out, "\x1b[32m✓\x1b[0m failure / checker / matches", "↷ failure / checker / skipped",
		"\x1b[31m✗\x1b[0m failure / checker / content", "tests=3 failed=1 skipped=1 errors=0",
		"at demo.txt:2:3", "Bad content", "Report: failure / checker — details.txt")
	requireContains(t, stderr, "fixture warning")
	out, _ = runCLI(t, 0, "run", "success", "--format=json")
	requireContains(t, out, `"status":"pass"`, `"reports":["details.txt"]`, `"skipped":1`)
	out, _ = runCLI(t, 2, "run", "--all", "--format", "json")
	var report runReport
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatal(err)
	}
	if report.Tests != 5 || report.Failed != 1 || report.Skipped != 2 || report.Invalid != 1 || report.Errors != 1 {
		t.Fatalf("unexpected combined report: %+v", report)
	}

	t.Setenv("NO_COLOR", "1")
	out, _ = runCLI(t, 1, "run", "failure")
	if strings.Contains(out, "\x1b") {
		t.Fatalf("NO_COLOR was ignored: %q", out)
	}
	if code := Run(t.Context(), []string{"validate", "success"}, failingWriter{fmt.Errorf("output unavailable")}, io.Discard); code != 1 {
		t.Fatalf("report write error exit = %d", code)
	}
}
