package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stormaaja/agent-task-management/internal/cli"
)

// groupHarness is a project with two groups, the first holding one done task, and current
// managed blocks.
func groupHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t, map[string]string{
		"index.md":            projectIndex,
		"phase-one/index.md":  groupIndex(2, "Phase one"),
		"phase-two/index.md":  groupIndex(1, "Phase two"),
		"phase-one/a-task.md": taskSpec{id: "a-task", title: "A task", status: "done"}.file(),
	})
	h.refreshIndexes()
	return h
}

func TestGroupNewAtTheRoot(t *testing.T) {
	h := groupHarness(t)
	stdout, stderr, code := h.run("group", "new", "phase-three", "--kind", "phase")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if want := "created phase-three (.tasks/phase-three/index.md)\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
	src, err := os.ReadFile(filepath.Join(h.dir, "phase-three", "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(src)
	for _, want := range []string{"kind: phase\n", "status: planned\n", "\n# phase-three\n", "<!-- atm:tasks -->", "<!-- atm:groups -->"} {
		if !strings.Contains(doc, want) {
			t.Errorf("new index does not contain %q:\n%s", want, doc)
		}
	}
	root, err := os.ReadFile(filepath.Join(h.dir, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(root), "| phase-three | phase | planned | 0 | 0 |") {
		t.Errorf("root index does not list the new group:\n%s", root)
	}
}

func TestGroupNewNested(t *testing.T) {
	h := groupHarness(t)
	stdout, stderr, code := h.run("group", "new", "sprint-1", "--kind", "sprint",
		"--title", "Sprint one", "--parent", "phase-one", "--order", "3")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if want := "created sprint-1 (.tasks/phase-one/sprint-1/index.md)\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
	src, err := os.ReadFile(filepath.Join(h.dir, "phase-one", "sprint-1", "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "\n# Sprint one\n") || !strings.Contains(string(src), "order: 3\n") {
		t.Errorf("new index lost the title or the order:\n%s", src)
	}
	parent, err := os.ReadFile(filepath.Join(h.dir, "phase-one", "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(parent), "| sprint-1 | sprint | planned | 0 | 0 |") {
		t.Errorf("parent index does not list the child:\n%s", parent)
	}
}

func TestGroupNewJSON(t *testing.T) {
	h := groupHarness(t)
	stdout, stderr, code := h.run("group", "new", "phase-three", "--kind", "phase", "--json")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	var got struct {
		Name   string `json:"name"`
		Dir    string `json:"dir"`
		Kind   string `json:"kind"`
		Status string `json:"status"`
		Order  int    `json:"order"`
		Title  string `json:"title"`
		Tasks  int    `json:"tasks"`
		Done   int    `json:"done"`
		Path   string `json:"path"`
		Body   string `json:"body"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("group new --json printed %q: %v", stdout, err)
	}
	wantPath := filepath.Join(h.dir, "phase-three", "index.md")
	if got.Name != "phase-three" || got.Dir != "phase-three" || got.Kind != "phase" ||
		got.Status != "planned" || got.Title != "phase-three" || got.Tasks != 0 ||
		got.Done != 0 || got.Path != wantPath || !strings.Contains(got.Body, "# phase-three") {
		t.Errorf("group = %+v", got)
	}
}

func TestGroupNewErrors(t *testing.T) {
	h := groupHarness(t)
	tests := map[string]struct {
		args []string
		code int
	}{
		"taken name":     {[]string{"group", "new", "phase-one", "--kind", "phase"}, cli.ExitInvalidStore},
		"unknown parent": {[]string{"group", "new", "sprint-1", "--kind", "sprint", "--parent", "nope"}, cli.ExitNotFound},
		"not a slug":     {[]string{"group", "new", "Phase Three", "--kind", "phase"}, cli.ExitUsage},
		"bad kind":       {[]string{"group", "new", "phase-three", "--kind", "Phase Three"}, cli.ExitUsage},
		"no name":        {[]string{"group", "new", "--kind", "phase"}, cli.ExitUsage},
		"no kind":        {[]string{"group", "new", "phase-three"}, cli.ExitUsage},
		"bad order":      {[]string{"group", "new", "phase-three", "--kind", "phase", "--order", "x"}, cli.ExitUsage},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, stderr, code := h.run(tt.args...)
			if code != tt.code {
				t.Errorf("code = %d, want %d; stderr = %q", code, tt.code, stderr)
			}
			if !strings.HasPrefix(stderr, "error: ") {
				t.Errorf("stderr = %q, want an error line", stderr)
			}
		})
	}
}

func TestGroupList(t *testing.T) {
	h := groupHarness(t)
	stdout, stderr, code := h.run("group", "list")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	want := "phase-two  phase  active  0  0\nphase-one  phase  active  1  1\n"
	if stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
}

func TestGroupListJSON(t *testing.T) {
	h := groupHarness(t)
	stdout, stderr, code := h.run("group", "list", "--json")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	var got []struct {
		Name  string  `json:"name"`
		Kind  string  `json:"kind"`
		Order int     `json:"order"`
		Tasks int     `json:"tasks"`
		Done  int     `json:"done"`
		Path  string  `json:"path"`
		Body  *string `json:"body"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("group list --json printed %q: %v", stdout, err)
	}
	if len(got) != 2 {
		t.Fatalf("groups = %d, want 2", len(got))
	}
	if got[0].Name != "phase-two" || got[0].Order != 1 || got[0].Tasks != 0 || got[0].Done != 0 {
		t.Errorf("first group = %+v", got[0])
	}
	if got[0].Body != nil {
		t.Error("group list carries the body; only show does")
	}
}

func TestGroupShowPrintsTheIndex(t *testing.T) {
	h := groupHarness(t)
	want, err := os.ReadFile(filepath.Join(h.dir, "phase-one", "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := h.run("group", "show", "phase-one")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if stdout != string(want) {
		t.Errorf("group show printed\n%q\nwant the file\n%q", stdout, want)
	}

	_, stderr, code = h.run("group", "show", "nope")
	if code != cli.ExitNotFound {
		t.Errorf("code = %d, want %d; stderr = %q", code, cli.ExitNotFound, stderr)
	}
}

func TestGroupShowJSONHasTheBody(t *testing.T) {
	h := groupHarness(t)
	stdout, stderr, code := h.run("group", "show", "phase-one", "--json")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	var got struct {
		Name string `json:"name"`
		Body string `json:"body"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("group show --json printed %q: %v", stdout, err)
	}
	if got.Name != "phase-one" || !strings.Contains(got.Body, "\n# Phase one\n") {
		t.Errorf("group = %+v", got)
	}
}

func TestGroupUsage(t *testing.T) {
	h := groupHarness(t)
	for _, args := range [][]string{{"group"}, {"group", "nope"}} {
		_, stderr, code := h.run(args...)
		if code != cli.ExitUsage {
			t.Errorf("%v: code = %d, want %d", args, code, cli.ExitUsage)
		}
		if !strings.HasPrefix(stderr, "error: ") {
			t.Errorf("%v: stderr = %q, want an error line", args, stderr)
		}
	}
}
