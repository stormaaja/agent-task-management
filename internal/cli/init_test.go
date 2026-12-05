package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stormaaja/agent-task-management/internal/cli"
)

func TestInitCreatesTheStore(t *testing.T) {
	h := newHarness(t, nil)

	stdout, stderr, code := h.run("init", "Demo")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if want := "initialized .tasks/index.md\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}

	src, err := os.ReadFile(filepath.Join(h.dir, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	want := `---
kind: project
status: active
created: 2026-12-04T16:00:00Z
updated: 2026-12-04T16:00:00Z
---

# Demo
`
	if string(src) != want {
		t.Errorf("index.md = %q, want %q", src, want)
	}
}

func TestInitTitleComesFromTheFlag(t *testing.T) {
	h := newHarness(t, nil)

	_, stderr, code := h.run("init", "--title", "Flagged")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	src, err := os.ReadFile(filepath.Join(h.dir, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "\n# Flagged\n") {
		t.Errorf("index.md = %q, want the --title heading", src)
	}
}

func TestInitTitleFallsBackToTheWorkingDirectoryName(t *testing.T) {
	h := newHarness(t, nil)

	_, stderr, code := h.run("init")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	src, err := os.ReadFile(filepath.Join(h.dir, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	want := "\n# " + filepath.Base(h.work) + "\n"
	if !strings.Contains(string(src), want) {
		t.Errorf("index.md = %q, want %q", src, want)
	}
}

func TestInitRefusesToOverwriteAnIndex(t *testing.T) {
	h := newHarness(t, map[string]string{"index.md": projectIndex})

	stdout, stderr, code := h.run("init", "Again")
	if code != cli.ExitInvalidStore {
		t.Errorf("code = %d, want %d", code, cli.ExitInvalidStore)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "already initialized") {
		t.Errorf("stderr = %q, want the already-initialized error", stderr)
	}

	src, err := os.ReadFile(filepath.Join(h.dir, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(src) != projectIndex {
		t.Errorf("index.md = %q, want it unchanged", src)
	}
}

func TestInitJSON(t *testing.T) {
	h := newHarness(t, nil)

	stdout, stderr, code := h.run("--json", "init", "Demo")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	var got struct {
		Name   string  `json:"name"`
		Kind   string  `json:"kind"`
		Status string  `json:"status"`
		Title  string  `json:"title"`
		Body   *string `json:"body"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if got.Kind != "project" || got.Status != "active" || got.Title != "Demo" {
		t.Errorf("JSON = %+v, want kind project, status active, title Demo", got)
	}
	if got.Body == nil || !strings.Contains(*got.Body, "# Demo") {
		t.Errorf("body = %v, want the H1", got.Body)
	}
}

func TestInitTitleNamesTheStoreDirectoryWhenItIsNotDotTasks(t *testing.T) {
	h := newHarness(t, nil)
	dir := filepath.Join(h.work, "scratch")

	_, stderr, code := h.run("init", "--dir", dir)
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	src, err := os.ReadFile(filepath.Join(dir, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "\n# scratch\n") {
		t.Errorf("index.md = %q, want the store directory's name", src)
	}
}

func TestInitRefusesATitleWithALineBreak(t *testing.T) {
	h := newHarness(t, nil)

	_, _, code := h.run("init", "Demo\n# Injected")
	if code != cli.ExitUsage {
		t.Errorf("code = %d, want %d", code, cli.ExitUsage)
	}
	if _, err := os.Stat(filepath.Join(h.dir, "index.md")); !os.IsNotExist(err) {
		t.Errorf("a refused init wrote index.md (stat err = %v)", err)
	}
}

func TestInitBothTitlesIsAUsageError(t *testing.T) {
	h := newHarness(t, nil)

	_, _, code := h.run("init", "Demo", "--title", "Other")
	if code != cli.ExitUsage {
		t.Errorf("code = %d, want %d", code, cli.ExitUsage)
	}
	if _, err := os.Stat(filepath.Join(h.dir, "index.md")); !os.IsNotExist(err) {
		t.Errorf("a refused init wrote index.md (stat err = %v)", err)
	}
}
