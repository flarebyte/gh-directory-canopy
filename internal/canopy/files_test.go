package canopy

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestDiscoverFiles(t *testing.T) {
	repo := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = repo
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, output)
		}
	}
	write := func(name, body string) {
		t.Helper()
		filename := filepath.Join(repo, name)
		if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filename, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q")
	write("outside.txt", "")
	write("project/.gitignore", "*.tmp\n")
	write("project/kept.tmp", "")
	write("project/ignored.tmp", "")
	write("project/deleted.txt", "")
	write("project/new.txt", "")
	write("project/nested-repo/file.txt", "")
	git("-C", "project/nested-repo", "init", "-q")
	git("add", "-f", "project/kept.tmp", "project/deleted.txt")
	if err := os.Remove(filepath.Join(repo, "project/deleted.txt")); err != nil {
		t.Fatal(err)
	}

	files, err := discoverFiles(t.Context(), filepath.Join(repo, "project"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{".gitignore", "kept.tmp", "new.txt"}; !slices.Equal(files, want) {
		t.Fatalf("files = %q, want %q", files, want)
	}
}

func TestRegularCandidateSkipsSymlinkedParent(t *testing.T) {
	root, target := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(target, "file.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, "parent")); err != nil {
		t.Skipf("cannot create symlink: %v", err)
	}
	regular, err := regularCandidate(root, "parent/file.txt")
	if err != nil || regular {
		t.Fatalf("regular = %t, err = %v", regular, err)
	}
}
