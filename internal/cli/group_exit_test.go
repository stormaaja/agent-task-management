package cli_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stormaaja/agent-task-management/internal/cli"
)

// exitGroupIndex is a group index with exit criteria, for the review and close commands.
func exitGroupIndex(status string, criteria ...string) string {
	body := "# Phase one\n"
	if len(criteria) > 0 {
		body += "\n## Exit criteria\n\n"
		for _, c := range criteria {
			body += "- [ ] " + c + "\n"
		}
	}
	return fmt.Sprintf(`---
kind: phase
status: %s
order: 1
created: 2026-12-04T10:00:00Z
updated: 2026-12-04T10:00:00Z
---

%s`, status, body)
}

// exitHarness is a group with one done task and two exit criteria, with current managed blocks.
func exitHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t, map[string]string{
		"index.md":           projectIndex,
		"phase-one/index.md": exitGroupIndex("active", "one criterion", "another"),
		"phase-one/a-task.md": taskSpec{
			id: "a-task", title: "A task", status: "done",
		}.file(),
	})
	h.refreshIndexes()
	return h
}

func TestGroupReviewCreatesTheReview(t *testing.T) {
	h := exitHarness(t)
	stdout, stderr, code := h.run("group", "review", "phase-one")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if want := "created phase-one-exit-review (.tasks/phase-one/phase-one-exit-review.md)\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}

	src, err := os.ReadFile(filepath.Join(h.dir, "phase-one", "phase-one-exit-review.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(src)
	for _, want := range []string{
		"id: phase-one-exit-review\n",
		"status: review\n",
		"priority: 1\n",
		"deps: [a-task]\n",
		"## Criteria\n\nAs copied when this review was created; [index.md](./index.md) is authoritative.\n\n- one criterion\n- another\n",
		"| criterion | evidence | verdict |",
		"## Verdict",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("review file does not contain %q:\n%s", want, doc)
		}
	}

	// The store it leaves behind is clean: the tables and the group state agree.
	if _, stderr, code := h.run("check"); code != cli.ExitOK {
		t.Errorf("check after review: code = %d, stderr = %q", code, stderr)
	}
}

func TestGroupReviewRefusesWhileAReviewIsOpen(t *testing.T) {
	h := exitHarness(t)
	if _, stderr, code := h.run("group", "review", "phase-one"); code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}

	_, stderr, code := h.run("group", "review", "phase-one")
	if code != cli.ExitInvalidStore {
		t.Fatalf("code = %d, want %d", code, cli.ExitInvalidStore)
	}
	if !strings.Contains(stderr, "phase-one-exit-review is open") {
		t.Errorf("stderr = %q, want it to name the open review", stderr)
	}

	// A closed review makes room for the next one, numbered -2.
	if _, stderr, code := h.run("update", "phase-one-exit-review", "--status", "done"); code != cli.ExitOK {
		t.Fatalf("update: code = %d, stderr = %q", code, stderr)
	}
	stdout, stderr, code := h.run("group", "review", "phase-one")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if want := "created phase-one-exit-review-2 (.tasks/phase-one/phase-one-exit-review-2.md)\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
}

func TestGroupReviewErrors(t *testing.T) {
	h := exitHarness(t)
	tests := map[string]struct {
		args []string
		code int
	}{
		"unknown group": {[]string{"group", "review", "nope"}, cli.ExitNotFound},
		"no group":      {[]string{"group", "review"}, cli.ExitUsage},
		"two groups":    {[]string{"group", "review", "phase-one", "phase-two"}, cli.ExitUsage},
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

func TestGroupCloseCloses(t *testing.T) {
	h := exitHarness(t)
	if _, stderr, code := h.run("group", "review", "phase-one"); code != cli.ExitOK {
		t.Fatalf("review: code = %d, stderr = %q", code, stderr)
	}
	if _, stderr, code := h.run("update", "phase-one-exit-review", "--status", "done"); code != cli.ExitOK {
		t.Fatalf("update: code = %d, stderr = %q", code, stderr)
	}
	// The reviewer edits the index: closing reads the criteria there, not a copy.
	index := filepath.Join(h.dir, "phase-one", "index.md")
	src, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	checked := strings.ReplaceAll(string(src), "- [ ] ", "- [x] ")
	if checked == string(src) {
		t.Fatalf("fixture has no unchecked criteria:\n%s", src)
	}
	if err := os.WriteFile(index, []byte(checked), 0o644); err != nil {
		t.Fatal(err)
	}
	h.refreshIndexes()

	stdout, stderr, code := h.run("group", "close", "phase-one")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if want := "closed phase-one (.tasks/phase-one/index.md)\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}

	closed, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(closed), "status: done\n") {
		t.Errorf("index status did not move:\n%s", closed)
	}
	if !strings.Contains(string(closed), "updated: 2026-12-04T16:00:00Z\n") {
		t.Errorf("index updated did not move:\n%s", closed)
	}
	root, err := os.ReadFile(filepath.Join(h.dir, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(root), "| phase-one | phase | done |") {
		t.Errorf("parent table does not show the group done:\n%s", root)
	}
	if _, stderr, code := h.run("check"); code != cli.ExitOK {
		t.Errorf("check after close: code = %d, stderr = %q", code, stderr)
	}
}

func TestGroupCloseRefusesAndWritesNothing(t *testing.T) {
	h := exitHarness(t)
	h.write("phase-one/b-task.md", taskSpec{id: "b-task", title: "B task"}.file())
	h.refreshIndexes()

	index := filepath.Join(h.dir, "phase-one", "index.md")
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}

	_, stderr, code := h.run("group", "close", "phase-one")
	if code != cli.ExitInvalidStore {
		t.Fatalf("code = %d, want %d", code, cli.ExitInvalidStore)
	}
	for _, want := range []string{
		"error: 1 task open (b-task)",
		"no exit review; run atm group review phase-one",
		"2 exit criteria unchecked",
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr = %q, want it to contain %q", stderr, want)
		}
	}

	after, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Error("a refused close wrote the index")
	}
}

func TestGroupCloseJSON(t *testing.T) {
	h := exitHarness(t)
	if _, stderr, code := h.run("group", "review", "phase-one"); code != cli.ExitOK {
		t.Fatalf("review: code = %d, stderr = %q", code, stderr)
	}
	if _, stderr, code := h.run("update", "phase-one-exit-review", "--status", "done"); code != cli.ExitOK {
		t.Fatalf("update: code = %d, stderr = %q", code, stderr)
	}
	index := filepath.Join(h.dir, "phase-one", "index.md")
	src, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(index, []byte(strings.ReplaceAll(string(src), "- [ ] ", "- [x] ")), 0o644); err != nil {
		t.Fatal(err)
	}
	h.refreshIndexes()

	stdout, stderr, code := h.run("group", "close", "phase-one", "--json")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	var got struct {
		Name   string `json:"name"`
		Status string `json:"status"`
		Tasks  int    `json:"tasks"`
		Done   int    `json:"done"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("group close --json printed %q: %v", stdout, err)
	}
	if got.Name != "phase-one" || got.Status != "done" || got.Tasks != 2 || got.Done != 2 {
		t.Errorf("group = %+v", got)
	}
}

func TestGroupExitIsDocumented(t *testing.T) {
	h := exitHarness(t)
	stdout, _, code := h.run("help")
	if code != cli.ExitOK {
		t.Fatalf("help: code = %d", code)
	}
	for _, want := range []string{"group review NAME", "group close NAME"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("help does not mention %q:\n%s", want, stdout)
		}
	}
}
