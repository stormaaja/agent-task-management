package cli_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stormaaja/agent-task-management/internal/cli"
	"github.com/stormaaja/agent-task-management/internal/store"
)

// refreshIndexes rewrites every managed block, so that a fixture written by hand is current.
func (h *harness) refreshIndexes() {
	h.t.Helper()
	s, err := store.Load(h.dir)
	if err != nil {
		h.t.Fatal(err)
	}
	for _, g := range append([]*store.Group{s.Root}, s.Groups...) {
		if _, err := s.RefreshIndex(g); err != nil {
			h.t.Fatal(err)
		}
	}
}

// checkHarness is a store that passes check: a project root, one group and one task, with
// current managed blocks.
func checkHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t, map[string]string{
		"index.md":            projectIndex,
		"phase-one/index.md":  groupIndex(1, "Phase one"),
		"phase-one/a-task.md": taskSpec{id: "a-task", title: "A task"}.file(),
	})
	h.refreshIndexes()
	return h
}

func TestCheckCleanStore(t *testing.T) {
	h := checkHarness(t)
	stdout, stderr, code := h.run("check")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, want %d; stdout = %q, stderr = %q", code, cli.ExitOK, stdout, stderr)
	}
	if stdout != "" || stderr != "" {
		t.Errorf("stdout/stderr = %q/%q, want both empty", stdout, stderr)
	}
}

func TestCheckReportsFindings(t *testing.T) {
	h := checkHarness(t)
	h.write("phase-one/b-task.md", taskSpec{id: "b-task", title: "B task", deps: []string{"ghost"}}.file())
	h.refreshIndexes() // the new row is what a mutating command would have written

	stdout, stderr, code := h.run("check")
	if code != cli.ExitInvalidStore {
		t.Fatalf("code = %d, want %d", code, cli.ExitInvalidStore)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want the findings on stdout only", stderr)
	}
	want := filepath.Join(h.dir, "phase-one", "b-task.md") + `: dependency "ghost" does not exist`
	if !strings.Contains(stdout, want) {
		t.Errorf("stdout = %q, want it to contain %q", stdout, want)
	}
	if lines := strings.Count(strings.TrimSpace(stdout), "\n") + 1; lines != 1 {
		t.Errorf("stdout has %d findings, want 1:\n%s", lines, stdout)
	}
}

func TestCheckJSON(t *testing.T) {
	h := checkHarness(t)
	h.write("phase-one/b-task.md", taskSpec{id: "b-task", title: "B task", deps: []string{"ghost"}}.file())
	h.refreshIndexes()

	stdout, stderr, code := h.run("check", "--json")
	if code != cli.ExitInvalidStore {
		t.Fatalf("code = %d, want %d; stderr = %q", code, cli.ExitInvalidStore, stderr)
	}
	var got struct {
		Findings []struct {
			Path    string `json:"path"`
			Message string `json:"message"`
		} `json:"findings"`
		Tasks  int `json:"tasks"`
		Groups int `json:"groups"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("check --json printed %q: %v", stdout, err)
	}
	if len(got.Findings) != 1 {
		t.Fatalf("findings = %v, want one", got.Findings)
	}
	wantPath := filepath.Join(h.dir, "phase-one", "b-task.md")
	if got.Findings[0].Path != wantPath {
		t.Errorf("finding path = %q, want %q", got.Findings[0].Path, wantPath)
	}
	if want := `dependency "ghost" does not exist`; got.Findings[0].Message != want {
		t.Errorf("finding message = %q, want %q", got.Findings[0].Message, want)
	}
	if got.Tasks != 2 || got.Groups != 1 {
		t.Errorf("tasks/groups = %d/%d, want 2/1", got.Tasks, got.Groups)
	}
}

func TestCheckJSONWithNoFindings(t *testing.T) {
	h := checkHarness(t)
	stdout, stderr, code := h.run("check", "--json")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, want %d; stderr = %q", code, cli.ExitOK, stderr)
	}
	want := "{\n  \"findings\": [],\n  \"tasks\": 1,\n  \"groups\": 1\n}\n"
	if stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
}

func TestCheckFromInsideTheStore(t *testing.T) {
	h := checkHarness(t)
	h.write("root-broken.md", taskSpec{id: "root-broken", title: "Broken", deps: []string{"ghost"}}.file())
	h.work = filepath.Join(h.dir, "phase-one") // deep inside the store, no --dir

	stdout, _, code := h.run("check")
	if code != cli.ExitInvalidStore {
		t.Fatalf("code = %d, want %d", code, cli.ExitInvalidStore)
	}
	if want := "root-broken.md: dependency \"ghost\" does not exist"; !strings.Contains(stdout, want) {
		t.Errorf("stdout = %q, want a finding outside the working directory", stdout)
	}
}

func TestCheckMissingStore(t *testing.T) {
	h := newHarness(t, nil)
	_, stderr, code := h.run("check")
	if code != cli.ExitInvalidStore {
		t.Fatalf("code = %d, want %d", code, cli.ExitInvalidStore)
	}
	if !strings.Contains(stderr, "no store at") {
		t.Errorf("stderr = %q, want a missing-store error", stderr)
	}
}

func TestCheckTakesNoArguments(t *testing.T) {
	h := checkHarness(t)
	_, stderr, code := h.run("check", "extra")
	if code != cli.ExitUsage {
		t.Fatalf("code = %d, want %d", code, cli.ExitUsage)
	}
	if !strings.HasPrefix(stderr, "error: usage: atm check") {
		t.Errorf("stderr = %q, want a usage line", stderr)
	}
}

func TestCheckIsDocumented(t *testing.T) {
	h := checkHarness(t)
	stdout, _, code := h.run("help", "check")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, want %d", code, cli.ExitOK)
	}
	if !strings.Contains(stdout, "check ") {
		t.Errorf("help check = %q, want the command line", stdout)
	}
}
