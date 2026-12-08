package version_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// buildVersionScript is the script the Makefile asks for the version a local build reports.
var buildVersionScript = filepath.Join("..", "..", "scripts", "version.sh")

// gitEnv is the environment every git and version.sh invocation gets: a fixed clock and no
// global or system config, so a developer's ~/.gitconfig cannot sign or fail the test.
func gitEnv(dir string) []string {
	return append(os.Environ(),
		"GIT_AUTHOR_DATE=2026-12-08T10:00:00Z",
		"GIT_COMMITTER_DATE=2026-12-08T10:00:00Z",
		"GIT_CONFIG_GLOBAL="+filepath.Join(dir, "gitconfig"),
		"GIT_CONFIG_SYSTEM="+filepath.Join(dir, "gitconfig-system"),
		"HOME="+dir,
	)
}

// runVersionScript runs the script in dir and returns its stdout.
func runVersionScript(t *testing.T, dir string) string {
	t.Helper()
	script, err := filepath.Abs(buildVersionScript)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", script)
	cmd.Dir = dir
	cmd.Env = gitEnv(dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("version.sh: %v\n%s", err, out)
	}
	return strings.TrimSpace(string(out))
}

// git runs git in dir and returns its stdout.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = gitEnv(dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// TestBuildVersionScript pins what a local build claims: a clean exact tag is the version, and
// anything else — no tag, a tag that is not HEAD, a dirty tree — says it is a dev build.
func TestBuildVersionScript(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "config", "user.email", "test@example.com")
	git(t, dir, "config", "user.name", "test")

	commit := func(message string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "f"), []byte(message), 0o644); err != nil {
			t.Fatal(err)
		}
		git(t, dir, "add", "f")
		git(t, dir, "commit", "-q", "-m", message)
	}

	commit("first")
	if got := runVersionScript(t, dir); got != "0.1.0-dev" {
		t.Errorf("no tag: version = %q, want 0.1.0-dev", got)
	}

	git(t, dir, "tag", "-a", "v0.1.0", "-m", "v0.1.0")
	if got := runVersionScript(t, dir); got != "0.1.0" {
		t.Errorf("clean tag: version = %q, want 0.1.0", got)
	}

	commit("second")
	if got := runVersionScript(t, dir); got != "0.1.0-dev" {
		t.Errorf("tag behind HEAD: version = %q, want 0.1.0-dev", got)
	}

	git(t, dir, "tag", "-a", "v0.2.0", "-m", "v0.2.0")
	if got := runVersionScript(t, dir); got != "0.2.0" {
		t.Errorf("clean newer tag: version = %q, want 0.2.0", got)
	}

	if err := os.WriteFile(filepath.Join(dir, "f"), []byte("dirty"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := runVersionScript(t, dir); got != "0.1.0-dev" {
		t.Errorf("dirty tree: version = %q, want 0.1.0-dev", got)
	}
}
