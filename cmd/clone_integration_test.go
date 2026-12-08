package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/no-yan/wt/internal"
)

func TestAddClonesConfiguredPaths(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	if shouldSkipIntegrationTest() {
		t.Skip("Skipping integration test in problematic environment")
	}

	repo := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		if err := runGitCommand(repo, append([]string{"git"}, args...)...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	git("init")
	git("config", "user.name", "Test User")
	git("config", "user.email", "test@example.com")
	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte("node_modules/\n.cache/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", ".gitignore")
	git("commit", "-m", "init")
	git("config", "--add", "wt.clone", "node_modules")
	git("config", "--add", "wt.clone", ".cache/tool") // parent is ignored too

	pkg := filepath.Join(repo, "node_modules", "pkg")
	if err := os.MkdirAll(filepath.Join(repo, "node_modules", ".bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(pkg, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "index.js"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, ".cache", "tool"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".cache", "tool", "data"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../pkg/index.js", filepath.Join(repo, "node_modules", ".bin", "pkg")); err != nil {
		t.Fatal(err)
	}

	runner := internal.NewExecCommandRunner()
	manager := internal.NewWorktreeManager(internal.NewGitService(runner), runner)
	wt, err := manager.AddWorktree(repo, "feature")
	if err != nil {
		t.Fatalf("AddWorktree: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(wt, "node_modules", "pkg", "index.js"))
	if err != nil || string(got) != "ok" {
		t.Errorf("cloned file = %q, %v; want \"ok\"", got, err)
	}
	// node_modules/.bin entries must stay symlinks.
	if fi, err := os.Lstat(filepath.Join(wt, "node_modules", ".bin", "pkg")); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf(".bin/pkg is not a symlink: %v, %v", fi, err)
	}
	if got, err := os.ReadFile(filepath.Join(wt, ".cache", "tool", "data")); err != nil || string(got) != "ok" {
		t.Errorf("cloned nested file = %q, %v; want \"ok\"", got, err)
	}
}
