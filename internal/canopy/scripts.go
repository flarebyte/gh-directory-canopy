package canopy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const scriptWaitDelay = 250 * time.Millisecond

type scriptRunner struct {
	root     string
	timeout  int64
	stderr   io.Writer
	prepared map[string]bool
}

func newScriptRunner(root string, timeout int64, stderr io.Writer) *scriptRunner {
	return &scriptRunner{root: root, timeout: timeout, stderr: stderr, prepared: make(map[string]bool)}
}

func (r *scriptRunner) invoke(ctx context.Context, command string, script script, request any) ([]byte, error) {
	entry, err := resolveProjectPath(r.root, script.Path, false)
	if err != nil {
		return nil, fmt.Errorf("script path: %w", err)
	}
	extension := filepath.Ext(entry)
	if script.Runtime == "python3" && extension != ".py" ||
		script.Runtime == "bun" && !slices.Contains([]string{".ts", ".mts", ".cts", ".tsx"}, extension) {
		return nil, fmt.Errorf("script extension %q does not match runtime %s", extension, script.Runtime)
	}
	dependencyRoot, err := r.prepare(ctx, script.Dependencies)
	if err != nil {
		return nil, err
	}
	program, args := scriptCommand(script.Runtime, entry, dependencyRoot)
	input, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("encode %s request: %w", command, err)
	}

	limit := r.timeout
	if script.TimeoutSeconds != 0 {
		limit = script.TimeoutSeconds
	}
	timeout := time.Duration(limit) * time.Second
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = r.root
	cmd.WaitDelay = scriptWaitDelay
	cmd.Stdin = bytes.NewReader(append(input, '\n'))
	cmd.Stderr = r.stderr

	output, err := cmd.Output()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, fmt.Errorf("%s timed out after %s", command, timeout)
	}
	if err != nil {
		return nil, fmt.Errorf("%s using %s: %w", command, program, toolError(program, err))
	}
	return output, nil
}

func scriptCommand(runtime, path, dependencyRoot string) (string, []string) {
	switch {
	case runtime == "bun":
		return "bun", []string{"--no-install", "run", path}
	case dependencyRoot != "":
		return "uv", []string{"run", "--project", dependencyRoot, "--no-sync", "python3", path}
	default:
		return "python3", []string{path}
	}
}

func (r *scriptRunner) prepare(ctx context.Context, deps *dependencies) (string, error) {
	if deps == nil {
		return "", nil
	}
	root, err := resolveProjectPath(r.root, deps.Root, true)
	if err != nil {
		return "", fmt.Errorf("dependency root: %w", err)
	}
	key := deps.Manager + "\x00" + root
	if r.prepared[key] {
		return root, nil
	}
	files := []string{"pyproject.toml", "uv.lock"}
	args := []string{"sync", "--locked"}
	if deps.Manager == "bun" {
		files = []string{"package.json", "bun.lock"}
		args = []string{"install", "--frozen-lockfile", "--ignore-scripts"}
	}
	for _, name := range files {
		if _, err := resolveProjectPath(root, name, false); err != nil {
			return "", fmt.Errorf("%s dependencies require %s: %w", deps.Manager, name, err)
		}
	}
	cmd := exec.CommandContext(ctx, deps.Manager, args...)
	cmd.Dir = root
	cmd.WaitDelay = scriptWaitDelay
	cmd.Stdout, cmd.Stderr = r.stderr, r.stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s dependency preparation: %w", deps.Manager, toolError(deps.Manager, err))
	}
	r.prepared[key] = true
	return root, nil
}

func toolError(program string, err error) error {
	if !errors.Is(err, exec.ErrNotFound) {
		return err
	}
	var installer string
	switch program {
	case "python3":
		installer = "Python 3 (https://www.python.org/downloads/)"
	case "bun":
		installer = "Bun for TypeScript scripts (https://bun.com/docs/installation)"
	case "uv":
		installer = "uv for Python dependency setup (https://docs.astral.sh/uv/getting-started/installation/)"
	default:
		return err
	}
	return fmt.Errorf("%s was not found on PATH. Install %s and verify %s --version runs", program, installer, program)
}

func localProjectPath(name string, allowRoot bool) (string, error) {
	local, err := filepath.Localize(name)
	if err != nil || !allowRoot && name == "." {
		return "", fmt.Errorf("expected a relative project path, got %q", name)
	}
	return local, nil
}

func resolveProjectPath(root, name string, directory bool) (string, error) {
	local, err := localProjectPath(name, directory)
	if err != nil {
		return "", err
	}
	base, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(base, local))
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(base, resolved)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes %s", name, root)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", err
	}
	if directory && !info.IsDir() {
		return "", fmt.Errorf("path %q must be a directory", name)
	}
	if !directory && !info.Mode().IsRegular() {
		return "", fmt.Errorf("path %q must be a regular file", name)
	}
	return resolved, nil
}

func (r *scriptRunner) validateReports(reports []string) error {
	seen := make(map[string]bool)
	for _, name := range reports {
		if seen[name] {
			return fmt.Errorf("duplicate report path %q", name)
		}
		seen[name] = true
		if _, err := resolveProjectPath(r.root, name, false); err != nil {
			return fmt.Errorf("invalid report path %q: %w", name, err)
		}
	}
	return nil
}
