package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stormaaja/agent-task-management/internal/cli"
	"github.com/stormaaja/agent-task-management/internal/store"
)

// writeStore is the fixture the write commands share: two groups in order, one finished task in
// the first, a todo task depending on it and a task in the second group that depends on the
// todo one.
func writeStore(t *testing.T) *harness {
	t.Helper()
	return newHarness(t, map[string]string{
		"index.md":           projectIndex,
		"phase-one/index.md": groupIndex(1, "Phase one"),
		"phase-two/index.md": groupIndex(2, "Phase two"),
		"phase-one/a-done.md": taskSpec{
			id: "a-done", title: "Store layout and resolution", status: "done",
			tags: []string{"store"},
		}.file(),
		"phase-one/b-todo.md": taskSpec{
			id: "b-todo", title: "Parse the frontmatter", tags: []string{"format", "store"},
			deps: []string{"a-done"}, body: "\n## Context\n\nThe file format.\n",
		}.file(),
		"phase-two/e-waiting.md": taskSpec{
			id: "e-waiting", title: "Write path", deps: []string{"b-todo"},
		}.file(),
	})
}

// read returns a file of the store.
func (h *harness) read(name string) string {
	h.t.Helper()
	data, err := os.ReadFile(filepath.Join(h.dir, filepath.FromSlash(name)))
	if err != nil {
		h.t.Fatalf("read %s: %v", name, err)
	}
	return string(data)
}

// exists reports whether a file of the store exists.
func (h *harness) exists(name string) bool {
	h.t.Helper()
	_, err := os.Stat(filepath.Join(h.dir, filepath.FromSlash(name)))
	return err == nil
}

// snapshot returns every file of the store, so a test can prove a failure changed nothing.
func (h *harness) snapshot() map[string]string {
	h.t.Helper()
	files := make(map[string]string)
	err := filepath.WalkDir(h.dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(h.dir, path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = string(data)
		return nil
	})
	if err != nil {
		h.t.Fatalf("snapshot: %v", err)
	}
	return files
}

// parseTaskFile parses one written task through the store, so a test checks the file the tool
// produced and not the tool's own model. The group is the file's directory, as the loader sets
// it.
func (h *harness) parseTaskFile(name string) *store.Task {
	h.t.Helper()
	path := filepath.Join(h.dir, filepath.FromSlash(name))
	task, err := store.ParseTask(path, []byte(h.read(name)))
	if err != nil {
		h.t.Fatalf("ParseTask(%s): %v", name, err)
	}
	if dir := filepath.ToSlash(filepath.Dir(name)); dir != "." {
		task.Group = dir
	}
	return task
}

func TestNewWritesTheTaskAndRefreshesTheIndexes(t *testing.T) {
	h := writeStore(t)
	h.stdin = "## Context\n\nWhy the task exists.\n"

	stdout, stderr, code := h.run("new", "Parse the frontmatter", "--group", "phase-one", "--body", "-")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if want := "created parse-the-frontmatter (.tasks/phase-one/parse-the-frontmatter.md)\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}

	want := `---
id: parse-the-frontmatter
title: Parse the frontmatter
status: todo
priority: 2
tags: []
deps: []
created: 2026-12-04T16:00:00Z
updated: 2026-12-04T16:00:00Z
---

## Context

Why the task exists.
`
	if got := h.read("phase-one/parse-the-frontmatter.md"); got != want {
		t.Errorf("new wrote\n%q\nwant\n%q", got, want)
	}

	index := h.read("phase-one/index.md")
	wantRow := "| parse-the-frontmatter | Parse the frontmatter | todo |\n"
	if !strings.Contains(index, wantRow) {
		t.Errorf("group index has no row %q:\n%s", wantRow, index)
	}
	if !strings.Contains(index, "<!-- atm:tasks -->") {
		t.Errorf("group index has no tasks block:\n%s", index)
	}

	root := h.read("index.md")
	for _, want := range []string{
		"| phase-one | phase | active | 3 | 1 |\n",
		"| phase-two | phase | active | 1 | 0 |\n",
	} {
		if !strings.Contains(root, want) {
			t.Errorf("root index has no row %q:\n%s", want, root)
		}
	}
}

func TestNewFlags(t *testing.T) {
	h := writeStore(t)
	h.stdin = "## Context\n\nFrom stdin.\n"

	stdout, stderr, code := h.run("new", "Write path", "--id", "write-path", "--group", "phase-two",
		"--priority", "1", "--tag", "CLI", "--tag", "store", "--dep", "b-todo", "--body", "-")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if want := "created write-path (.tasks/phase-two/write-path.md)\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}

	task := h.parseTaskFile("phase-two/write-path.md")
	if task.ID != "write-path" || task.Group != "phase-two" {
		t.Errorf("id, group = %q, %q", task.ID, task.Group)
	}
	if task.Priority != 1 || task.Status != store.StatusTodo {
		t.Errorf("priority, status = %d, %q", task.Priority, task.Status)
	}
	if want := []string{"cli", "store"}; strings.Join(task.Tags, ",") != strings.Join(want, ",") {
		t.Errorf("tags = %v, want %v", task.Tags, want)
	}
	if want := []string{"b-todo"}; strings.Join(task.Deps, ",") != strings.Join(want, ",") {
		t.Errorf("deps = %v, want %v", task.Deps, want)
	}
	if want := "\n## Context\n\nFrom stdin.\n"; task.Body != want {
		t.Errorf("body = %q, want %q", task.Body, want)
	}
}

func TestNewBodyFile(t *testing.T) {
	h := writeStore(t)
	path := filepath.Join(t.TempDir(), "body.md")
	if err := os.WriteFile(path, []byte("## Notes\n\nFrom a file.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, stderr, code := h.run("new", "Body from a file", "--group", "phase-one", "--body-file", path)
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if got, want := h.parseTaskFile("phase-one/body-from-a-file.md").Body, "\n## Notes\n\nFrom a file.\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestNewTimestampsHaveSecondPrecision(t *testing.T) {
	h := writeStore(t)
	h.clock = func() time.Time { return fixedNow.Add(123456789 * time.Nanosecond) }

	if _, stderr, code := h.run("new", "A task", "--group", "phase-one"); code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	for _, name := range []string{"phase-one/a-task.md"} {
		file := h.read(name)
		for _, want := range []string{
			"created: 2026-12-04T16:00:00Z\n",
			"updated: 2026-12-04T16:00:00Z\n",
		} {
			if !strings.Contains(file, want) {
				t.Errorf("%s has no %q:\n%s", name, want, file)
			}
		}
	}

	if _, stderr, code := h.run("update", "b-todo", "--priority", "3"); code != cli.ExitOK {
		t.Fatalf("update: code = %d, stderr = %q", code, stderr)
	}
	if want := "updated: 2026-12-04T16:00:00Z\n"; !strings.Contains(h.read("phase-one/b-todo.md"), want) {
		t.Errorf("update did not truncate the clock to the second:\n%s", h.read("phase-one/b-todo.md"))
	}
}

// crlf turns every LF in s into CRLF, the way a Windows checkout would look.
func crlf(s string) string {
	return strings.ReplaceAll(s, "\n", "\r\n")
}

func TestUpdateKeepsCRLF(t *testing.T) {
	h := newHarness(t, map[string]string{
		"index.md":           projectIndex,
		"phase-one/index.md": crlf(groupIndex(1, "Phase one")),
		"phase-one/b-todo.md": crlf(taskSpec{
			id: "b-todo", title: "Parse the frontmatter", body: "\n## Context\n\nThe file format.\n",
		}.file()),
	})

	if _, stderr, code := h.run("update", "b-todo", "--status", "doing"); code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	file := h.read("phase-one/b-todo.md")
	for i, line := range strings.Split(file, "\n") {
		if line == "" {
			continue
		}
		if !strings.HasSuffix(line, "\r") {
			t.Errorf("line %d lost its CRLF: %q", i+1, line)
		}
	}
	if !strings.Contains(file, "status: doing\r\n") {
		t.Errorf("the status did not change:\n%q", file)
	}
}

func TestMoveToTheProjectRoot(t *testing.T) {
	h := writeStore(t)

	stdout, stderr, code := h.run("move", "e-waiting", "--group", "")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if want := "moved e-waiting to the project root\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
	if !h.exists("e-waiting.md") {
		t.Fatalf("the task did not land at the root")
	}
	if h.exists("phase-two/e-waiting.md") {
		t.Errorf("the old file is still there")
	}
	if want := "| e-waiting | Write path | todo |\n"; !strings.Contains(h.read("index.md"), want) {
		t.Errorf("the root index has no row %q:\n%s", want, h.read("index.md"))
	}
}

func TestNewGroupSelection(t *testing.T) {
	t.Run("the only group", func(t *testing.T) {
		h := newHarness(t, map[string]string{
			"index.md":           projectIndex,
			"phase-one/index.md": groupIndex(1, "Phase one"),
		})
		_, stderr, code := h.run("new", "Only task")
		if code != cli.ExitOK {
			t.Fatalf("code = %d, stderr = %q", code, stderr)
		}
		if !h.exists("phase-one/only-task.md") {
			t.Errorf("the task did not land in the only group")
		}
	})

	t.Run("the root when several groups exist", func(t *testing.T) {
		h := writeStore(t)
		_, stderr, code := h.run("new", "At the root")
		if code != cli.ExitOK {
			t.Fatalf("code = %d, stderr = %q", code, stderr)
		}
		if !h.exists("at-the-root.md") {
			t.Errorf("the task did not land at the root")
		}
		task := h.parseTaskFile("at-the-root.md")
		if task.Group != "" {
			t.Errorf("group = %q, want the root", task.Group)
		}
	})

	t.Run("the root when --group is empty, even with one group", func(t *testing.T) {
		h := newHarness(t, map[string]string{
			"index.md":           projectIndex,
			"phase-one/index.md": groupIndex(1, "Phase one"),
		})
		if _, stderr, code := h.run("new", "At the root", "--group", ""); code != cli.ExitOK {
			t.Fatalf("code = %d, stderr = %q", code, stderr)
		}
		if !h.exists("at-the-root.md") {
			t.Errorf("the task did not land at the root")
		}
	})

	t.Run("no index.md to hold a root task", func(t *testing.T) {
		h := newHarness(t, map[string]string{
			"root-task.md": taskSpec{id: "root-task", title: "Root task"}.file(),
		})
		_, stderr, code := h.run("new", "Somewhere")
		if code != cli.ExitInvalidStore {
			t.Fatalf("code = %d, want %d (stderr %q)", code, cli.ExitInvalidStore, stderr)
		}
		if want := "no index.md to hold a root task"; !strings.Contains(stderr, want) {
			t.Errorf("stderr = %q, want it to contain %q", stderr, want)
		}
	})
}

func TestNewRefusalsWriteNothing(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
		code int
	}{
		{
			name: "taken id suggests the group prefix",
			args: []string{"new", "B todo", "--group", "phase-one"},
			want: `id "b-todo" is taken; try "phase-one-b-todo"`,
			code: cli.ExitInvalidStore,
		},
		{
			name: "taken explicit id",
			args: []string{"new", "Another title", "--id", "b-todo"},
			want: `id "b-todo" is taken`,
			code: cli.ExitInvalidStore,
		},
		{
			name: "unknown group",
			args: []string{"new", "Some task", "--group", "nope"},
			want: `no group "nope"`,
			code: cli.ExitNotFound,
		},
		{
			name: "unknown dependency",
			args: []string{"new", "Some task", "--dep", "nope"},
			want: `no task with id "nope"`,
			code: cli.ExitNotFound,
		},
		{
			name: "self dependency",
			args: []string{"new", "Self", "--group", "phase-one", "--dep", "self"},
			want: "self cannot depend on itself",
			code: cli.ExitInvalidStore,
		},
		{
			name: "no derivable id",
			args: []string{"new", "!!!"},
			want: "cannot derive an id",
			code: cli.ExitUsage,
		},
		{
			name: "id is not a slug",
			args: []string{"new", "Some task", "--group", "phase-one", "--id", "../evil"},
			want: `id "../evil" is not a slug`,
			code: cli.ExitUsage,
		},
		{
			name: "bad status",
			args: []string{"new", "Some task", "--status", "wip"},
			want: `unknown flag "--status"`,
			code: cli.ExitUsage,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := writeStore(t)
			before := h.snapshot()

			_, stderr, code := h.run(tt.args...)
			if code != tt.code {
				t.Fatalf("code = %d, want %d (stderr %q)", code, tt.code, stderr)
			}
			if !strings.Contains(stderr, tt.want) {
				t.Errorf("stderr = %q, want it to contain %q", stderr, tt.want)
			}
			if after := h.snapshot(); !sameFiles(before, after) {
				t.Errorf("a refused write changed the store:\nbefore %v\nafter %v", keys(before), keys(after))
			}
		})
	}
}

func TestUpdateChangesOnlyTheNamedFields(t *testing.T) {
	h := writeStore(t)
	before := h.parseTaskFile("phase-one/b-todo.md")

	stdout, stderr, code := h.run("update", "b-todo", "--status", "doing")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if want := "updated b-todo (.tasks/phase-one/b-todo.md)\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}

	after := h.parseTaskFile("phase-one/b-todo.md")
	if after.Status != store.StatusDoing {
		t.Errorf("status = %q, want doing", after.Status)
	}
	if after.Updated.Format("2006-01-02T15:04:05Z") != "2026-12-04T16:00:00Z" {
		t.Errorf("updated = %s, want the injected clock", after.Updated)
	}
	for _, field := range []string{"Title", "Priority", "Created", "Body"} {
		if got, want := fieldOf(after, field), fieldOf(before, field); got != want {
			t.Errorf("%s changed: %q, want %q", field, got, want)
		}
	}
	if strings.Join(after.Tags, ",") != strings.Join(before.Tags, ",") {
		t.Errorf("tags = %v, want %v", after.Tags, before.Tags)
	}
	if strings.Join(after.Deps, ",") != strings.Join(before.Deps, ",") {
		t.Errorf("deps = %v, want %v", after.Deps, before.Deps)
	}

	index := h.read("phase-one/index.md")
	if want := "| b-todo | Parse the frontmatter | doing |\n"; !strings.Contains(index, want) {
		t.Errorf("group index has no row %q:\n%s", want, index)
	}
}

func TestUpdateFlagSets(t *testing.T) {
	tests := []struct {
		name string
		id   string // defaults to b-todo
		args []string
		tags []string
		deps []string
	}{
		{
			name: "add a tag",
			args: []string{"--add-tag", "extra"},
			tags: []string{"extra", "format", "store"},
			deps: []string{"a-done"},
		},
		{
			name: "remove a tag",
			args: []string{"--remove-tag", "store"},
			tags: []string{"format"},
			deps: []string{"a-done"},
		},
		{
			name: "replace the tags",
			args: []string{"--tags", "One, two"},
			tags: []string{"one", "two"},
			deps: []string{"a-done"},
		},
		{
			name: "clear the tags",
			args: []string{"--tags", ""},
			tags: nil,
			deps: []string{"a-done"},
		},
		{
			// e-waiting depends on b-todo, so adding a-done to it stays acyclic.
			name: "add a dependency",
			id:   "e-waiting",
			args: []string{"--add-dep", "a-done"},
			tags: nil,
			deps: []string{"b-todo", "a-done"},
		},
		{
			name: "remove a dependency",
			args: []string{"--remove-dep", "a-done"},
			tags: []string{"format", "store"},
			deps: nil,
		},
		{
			name: "title and priority",
			args: []string{"--title", "A new title", "--priority", "3"},
			tags: []string{"format", "store"},
			deps: []string{"a-done"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := writeStore(t)
			id, file := "b-todo", "phase-one/b-todo.md"
			if tt.id != "" {
				id, file = tt.id, "phase-two/"+tt.id+".md"
			}
			args := append([]string{"update", id}, tt.args...)
			if _, stderr, code := h.run(args...); code != cli.ExitOK {
				t.Fatalf("code = %d, stderr = %q", code, stderr)
			}
			task := h.parseTaskFile(file)
			if got := strings.Join(task.Tags, ","); got != strings.Join(tt.tags, ",") {
				t.Errorf("tags = %q, want %q", got, strings.Join(tt.tags, ","))
			}
			if got := strings.Join(task.Deps, ","); got != strings.Join(tt.deps, ",") {
				t.Errorf("deps = %q, want %q", got, strings.Join(tt.deps, ","))
			}
		})
	}
}

func TestUpdateBodyFromStdin(t *testing.T) {
	h := writeStore(t)
	h.stdin = "## Notes\n\nReplaced.\n"

	if _, stderr, code := h.run("update", "b-todo", "--body", "-"); code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if got, want := h.parseTaskFile("phase-one/b-todo.md").Body, "\n## Notes\n\nReplaced.\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestUpdateRefusalsWriteNothing(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
		code int
	}{
		{"no fields", []string{"update", "b-todo"}, "nothing to change", cli.ExitUsage},
		{"unknown task", []string{"update", "nope", "--status", "doing"}, `no task with id "nope"`, cli.ExitNotFound},
		{"unknown status", []string{"update", "b-todo", "--status", "wip"}, `unknown status "wip"`, cli.ExitUsage},
		{"unknown priority", []string{"update", "b-todo", "--priority", "9"}, "priority must be", cli.ExitUsage},
		{"empty title", []string{"update", "b-todo", "--title", " "}, "title cannot be empty", cli.ExitUsage},
		{"unknown dependency", []string{"update", "b-todo", "--add-dep", "nope"}, `no task with id "nope"`, cli.ExitNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := writeStore(t)
			before := h.snapshot()
			_, stderr, code := h.run(tt.args...)
			if code != tt.code {
				t.Fatalf("code = %d, want %d (stderr %q)", code, tt.code, stderr)
			}
			if !strings.Contains(stderr, tt.want) {
				t.Errorf("stderr = %q, want it to contain %q", stderr, tt.want)
			}
			if after := h.snapshot(); !sameFiles(before, after) {
				t.Errorf("a refused update changed the store")
			}
		})
	}
}

func TestMoveRenamesTheFileAndRefreshesBothGroups(t *testing.T) {
	h := writeStore(t)
	before := h.read("phase-one/b-todo.md")

	stdout, stderr, code := h.run("move", "b-todo", "--group", "phase-two")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if want := "moved b-todo to phase-two\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
	if h.exists("phase-one/b-todo.md") {
		t.Errorf("the old file is still there")
	}
	if got := h.read("phase-two/b-todo.md"); got != before {
		t.Errorf("move changed the file:\n%q\nwant\n%q", got, before)
	}

	one := h.read("phase-one/index.md")
	if strings.Contains(one, "b-todo") {
		t.Errorf("the old group's index still lists the task:\n%s", one)
	}
	two := h.read("phase-two/index.md")
	if want := "| b-todo | Parse the frontmatter | todo |\n"; !strings.Contains(two, want) {
		t.Errorf("the new group's index has no row %q:\n%s", want, two)
	}
	root := h.read("index.md")
	for _, want := range []string{
		"| phase-one | phase | active | 1 | 1 |\n",
		"| phase-two | phase | active | 2 | 0 |\n",
	} {
		if !strings.Contains(root, want) {
			t.Errorf("root index has no row %q:\n%s", want, root)
		}
	}
}

func TestMoveRefusalsWriteNothing(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
		code int
	}{
		{"no group", []string{"move", "b-todo"}, "usage: atm move", cli.ExitUsage},
		{"unknown group", []string{"move", "b-todo", "--group", "nope"}, `no group "nope"`, cli.ExitNotFound},
		{"unknown task", []string{"move", "nope", "--group", "phase-two"}, `no task with id "nope"`, cli.ExitNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := writeStore(t)
			before := h.snapshot()
			_, stderr, code := h.run(tt.args...)
			if code != tt.code {
				t.Fatalf("code = %d, want %d (stderr %q)", code, tt.code, stderr)
			}
			if !strings.Contains(stderr, tt.want) {
				t.Errorf("stderr = %q, want it to contain %q", stderr, tt.want)
			}
			if after := h.snapshot(); !sameFiles(before, after) {
				t.Errorf("a refused move changed the store")
			}
		})
	}
}

func TestRmRefusesWhileAnotherTaskDependsOnItOnly(t *testing.T) {
	h := writeStore(t)
	before := h.snapshot()

	_, stderr, code := h.run("rm", "b-todo")
	if code != cli.ExitInvalidStore {
		t.Fatalf("code = %d, want %d (stderr %q)", code, cli.ExitInvalidStore, stderr)
	}
	if want := "b-todo is a dependency of e-waiting; use force to remove it anyway"; !strings.Contains(stderr, want) {
		t.Errorf("stderr = %q, want it to contain %q", stderr, want)
	}
	if after := h.snapshot(); !sameFiles(before, after) {
		t.Errorf("a refused rm changed the store")
	}

	stdout, stderr, code := h.run("rm", "b-todo", "--force")
	if code != cli.ExitOK {
		t.Fatalf("rm --force: code = %d, stderr = %q", code, stderr)
	}
	if want := "deleted b-todo\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
	if h.exists("phase-one/b-todo.md") {
		t.Errorf("the file is still there")
	}
	if strings.Contains(h.read("phase-one/index.md"), "b-todo") {
		t.Errorf("the index still lists the deleted task")
	}
}

func TestRmRemovesALeafTask(t *testing.T) {
	h := writeStore(t)

	stdout, stderr, code := h.run("rm", "e-waiting")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if want := "deleted e-waiting\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
	if h.exists("phase-two/e-waiting.md") {
		t.Errorf("the file is still there")
	}
	root := h.read("index.md")
	if want := "| phase-two | phase | active | 0 | 0 |\n"; !strings.Contains(root, want) {
		t.Errorf("root index has no row %q:\n%s", want, root)
	}
}

func TestWriteIntoAGroupWithoutABlock(t *testing.T) {
	h := newHarness(t, map[string]string{
		"index.md": projectIndex,
		"phase-one/index.md": `---
kind: phase
status: active
order: 1
created: 2026-12-04T10:00:00Z
updated: 2026-12-04T10:00:00Z
---

# Phase one

Prose only, no tables yet.
`,
	})

	if _, stderr, code := h.run("new", "The first task"); code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	index := h.read("phase-one/index.md")
	wantTail := `## Tasks

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| the-first-task | The first task | todo |
<!-- /atm:tasks -->
`
	if !strings.HasSuffix(index, wantTail) {
		t.Errorf("index =\n%s\nwant it to end with\n%s", index, wantTail)
	}
}

// runJSON runs a command that must succeed and decodes its JSON object.
func (h *harness) runJSON(args ...string) map[string]any {
	h.t.Helper()
	stdout, stderr, code := h.run(args...)
	if code != cli.ExitOK {
		h.t.Fatalf("%v: code = %d, stderr = %q", args, code, stderr)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		h.t.Fatalf("%v: stdout is not JSON: %v\n%s", args, err, stdout)
	}
	return got
}

func TestWriteCommandsJSON(t *testing.T) {
	h := writeStore(t)
	h.stdin = "## Context\n\nBody.\n"

	t.Run("new", func(t *testing.T) {
		got := h.runJSON("new", "JSON task", "--body", "-", "--json")
		if got["id"] != "json-task" || got["status"] != "todo" || got["body"] != "\n## Context\n\nBody.\n" {
			t.Errorf("json = %v", got)
		}
	})

	t.Run("update", func(t *testing.T) {
		got := h.runJSON("update", "b-todo", "--priority", "1", "--json")
		if got["id"] != "b-todo" || got["priority"] != float64(1) {
			t.Errorf("json = %v", got)
		}
		if _, ok := got["body"]; !ok {
			t.Errorf("update JSON has no body: %v", got)
		}
	})

	t.Run("move", func(t *testing.T) {
		got := h.runJSON("move", "b-todo", "--group", "phase-two", "--json")
		if got["id"] != "b-todo" || got["group"] != "phase-two" {
			t.Errorf("json = %v", got)
		}
		if _, ok := got["body"]; ok {
			t.Errorf("move JSON carries the body: %v", got)
		}
	})

	t.Run("rm", func(t *testing.T) {
		stdout, stderr, code := h.run("rm", "e-waiting", "--json")
		if code != cli.ExitOK {
			t.Fatalf("code = %d, stderr = %q", code, stderr)
		}
		want := "{\n  \"id\": \"e-waiting\",\n  \"deleted\": true\n}\n"
		if stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})
}

// sameFiles compares two snapshots of the store.
func sameFiles(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for name, content := range a {
		if b[name] != content {
			return false
		}
	}
	return true
}

func keys(files map[string]string) []string {
	out := make([]string, 0, len(files))
	for name := range files {
		out = append(out, name)
	}
	return out
}

// fieldOf returns one comparable field of a task.
func fieldOf(task *store.Task, field string) string {
	switch field {
	case "Title":
		return task.Title
	case "Priority":
		return string(rune('0' + task.Priority))
	case "Created":
		return task.Created.Format("2006-01-02T15:04:05Z")
	case "Body":
		return task.Body
	}
	return ""
}
