package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// writeStore builds .tasks with one group and one task in it, and returns the loaded store.
func writeStore(t *testing.T) *Store {
	t.Helper()
	dir, _ := groupIndexFile(t, indexSource("phase", "active", "\n# Phase 1\n"))
	groupTask(t, dir, "alpha", "Alpha", "todo")
	return loadNoFindings(t, dir)
}

// newTask is a task the tool would build for a `atm new` call.
func newTask(id, group string) *Task {
	now := time.Date(2026, 12, 4, 16, 0, 0, 0, time.UTC)
	return &Task{
		ID:      id,
		Title:   strings.ToUpper(id),
		Status:  StatusTodo,
		Created: now,
		Updated: now,
		Group:   group,
	}
}

func TestNormalizeBody(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"only newlines", "\n\n", ""},
		{"a body gets one blank line and a final newline", "## Context\n\nWhy.", "\n## Context\n\nWhy.\n"},
		{"extra leading and trailing newlines collapse", "\n\n## Context\n\nWhy.\n\n\n", "\n## Context\n\nWhy.\n"},
		{"CRLF becomes LF", "## Context\r\n\r\nWhy.\r\n", "\n## Context\n\nWhy.\n"},
		{"a body of blank lines keeps its space", "  ", "\n  \n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeBody(tt.in); got != tt.want {
				t.Errorf("NormalizeBody(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestAddTaskWritesTheFileAndTheIndex(t *testing.T) {
	s := writeStore(t)
	if err := s.AddTask(newTask("beta", "phase-1")); err != nil {
		t.Fatalf("AddTask: %v", err)
	}

	path := filepath.Join(s.Dir, "phase-1", "beta.md")
	task, err := ParseTask(path, []byte(readFileString(t, path)))
	if err != nil {
		t.Fatalf("ParseTask: %v", err)
	}
	if task.Group != "" {
		t.Errorf("the file records a group: %q", task.Group)
	}
	if got := s.Task("beta"); got == nil || got.Group != "phase-1" {
		t.Errorf("the model does not hold the new task in phase-1: %+v", got)
	}
	if index := readFileString(t, filepath.Join(s.Dir, "phase-1", "index.md")); !strings.Contains(index, "| beta | BETA | todo |\n") {
		t.Errorf("the index has no row for beta:\n%s", index)
	}
}

func TestAddTaskRefusesATakenID(t *testing.T) {
	s := writeStore(t)
	err := s.AddTask(newTask("alpha", "phase-1"))

	var conflict *Conflict
	if !errors.As(err, &conflict) {
		t.Fatalf("AddTask = %v, want a Conflict", err)
	}
	if want := `id "alpha" is taken; try "phase-1-alpha"`; err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
}

func TestAddTaskRefusesAFileThatIsAlreadyThere(t *testing.T) {
	// A stub file the loader ignores stands in for a write that a hand edit left half-done:
	// the id is free in the model, but the path is taken.
	s := writeStore(t)
	path := filepath.Join(s.Dir, "phase-1", "beta.md")
	writeFile(t, path, "not a task\n")

	err := s.AddTask(newTask("beta", "phase-1"))
	var conflict *Conflict
	if !errors.As(err, &conflict) {
		t.Fatalf("AddTask = %v, want a Conflict", err)
	}
	if !strings.Contains(err.Error(), "is already there") {
		t.Errorf("error = %q, want it to say the file is there", err)
	}
	if got := readFileString(t, path); got != "not a task\n" {
		t.Errorf("the refusal overwrote the file: %q", got)
	}
}

func TestAddTaskRefusesAnUnknownGroup(t *testing.T) {
	s := writeStore(t)
	err := s.AddTask(newTask("beta", "nope"))

	var missing *NotFound
	if !errors.As(err, &missing) {
		t.Fatalf("AddTask = %v, want NotFound", err)
	}
	if _, statErr := os.Stat(filepath.Join(s.Dir, "nope")); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("the refusal created a directory")
	}
}

func TestRemoveTaskRefusalNamesTheRemedy(t *testing.T) {
	s := writeStore(t)
	dependent := newTask("beta", "phase-1")
	dependent.Deps = []string{"alpha"}
	if err := s.AddTask(dependent); err != nil {
		t.Fatalf("AddTask: %v", err)
	}

	err := s.RemoveTask("alpha", false)
	var conflict *Conflict
	if !errors.As(err, &conflict) {
		t.Fatalf("RemoveTask = %v, want a Conflict", err)
	}
	// The remedy is caller-neutral: it names the dependent task and says "force", which both
	// `atm rm --force` and `tasks_rm` with `force: true` read truthfully. It must not name a
	// flag, because the MCP tool has none.
	if want := "alpha is a dependency of beta; use force to remove it anyway"; err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
}

func TestMoveTaskRefusesAFileThatIsAlreadyThere(t *testing.T) {
	// A hand copy left a second alpha behind: the model still loads, but the destination path is
	// taken, so the move must refuse rather than overwrite it.
	s := writeStore(t)
	writeFile(t, filepath.Join(s.Dir, "phase-2", "index.md"), indexSource("phase", "active", "\n# Phase 2\n"))
	writeFile(t, filepath.Join(s.Dir, "phase-2", "alpha.md"), taskWithStatus("alpha", "Alpha", "todo"))
	s = loadNoFindings(t, s.Dir)

	err := s.MoveTask(s.Task("alpha"), "phase-2")
	var conflict *Conflict
	if !errors.As(err, &conflict) {
		t.Fatalf("MoveTask = %v, want a Conflict", err)
	}
	if !strings.Contains(err.Error(), "is already there") {
		t.Errorf("error = %q, want it to say the file is there", err)
	}
	if _, statErr := os.Stat(filepath.Join(s.Dir, "phase-1", "alpha.md")); statErr != nil {
		t.Errorf("the refusal moved the source away: %v", statErr)
	}
	if got := readFileString(t, filepath.Join(s.Dir, "phase-2", "alpha.md")); got != taskWithStatus("alpha", "Alpha", "todo") {
		t.Errorf("the refusal overwrote the destination: %q", got)
	}
}
