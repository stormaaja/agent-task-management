package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stormaaja/agent-task-management/internal/cli"
)

// staleTasksBlock is a managed block that no longer matches the store: it lists a task that is
// not there and misses the one that is.
const staleTasksBlock = `
## Tasks

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| gone | Gone away | done |
<!-- /atm:tasks -->
`

// indexStore is one group with one task, whose index carries a stale block.
func indexStore(t *testing.T) *harness {
	t.Helper()
	return newHarness(t, map[string]string{
		"index.md":            projectIndex,
		"phase-one/index.md":  groupIndex(1, "Phase one") + staleTasksBlock,
		"phase-one/b-todo.md": taskSpec{id: "b-todo", title: "Parse the frontmatter"}.file(),
	})
}

// readIndex returns a file of the store as a string.
func (h *harness) readIndex(name string) string {
	h.t.Helper()
	data, err := os.ReadFile(filepath.Join(h.dir, filepath.FromSlash(name)))
	if err != nil {
		h.t.Fatal(err)
	}
	return string(data)
}

// TestIndexRepairsStaleBlocks refreshes every index of the store and names what it did.
func TestIndexRepairsStaleBlocks(t *testing.T) {
	h := indexStore(t)
	stdout, stderr, code := h.run("index")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	want := "wrote .tasks/index.md\nwrote .tasks/phase-one/index.md\n"
	if got := h.normalize(stdout); got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	group := h.readIndex("phase-one/index.md")
	if !strings.Contains(group, "| b-todo | Parse the frontmatter | todo |") {
		t.Errorf("task table was not regenerated:\n%s", group)
	}
	if strings.Contains(group, "| gone |") {
		t.Errorf("stale row survived:\n%s", group)
	}
	root := h.readIndex("index.md")
	if !strings.Contains(root, "| phase-one | phase | active | 1 | 0 |") {
		t.Errorf("group table was not regenerated:\n%s", root)
	}
}

// TestIndexLeavesCurrentIndexAlone pins that a run that changes nothing writes nothing and says
// so. The modification time is moved into the past first, so that a rewrite cannot hide behind
// the file system's timestamp resolution.
func TestIndexLeavesCurrentIndexAlone(t *testing.T) {
	h := indexStore(t)
	paths := []string{"index.md", "phase-one/index.md"}
	if _, stderr, code := h.run("index"); code != cli.ExitOK {
		t.Fatalf("first run: code = %d, stderr = %q", code, stderr)
	}
	past := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, name := range paths {
		path := filepath.Join(h.dir, filepath.FromSlash(name))
		if err := os.Chtimes(path, past, past); err != nil {
			t.Fatal(err)
		}
	}

	stdout, stderr, code := h.run("index")
	if code != cli.ExitOK {
		t.Fatalf("second run: code = %d, stderr = %q", code, stderr)
	}
	want := "current .tasks/index.md\ncurrent .tasks/phase-one/index.md\n"
	if got := h.normalize(stdout); got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	for _, name := range paths {
		info, err := os.Stat(filepath.Join(h.dir, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		if !info.ModTime().Equal(past) {
			t.Errorf("%s was rewritten: modification time %s, want %s", name, info.ModTime(), past)
		}
	}
}

// TestIndexAppendsMissingBlock covers the index group new writes: a spec with no table yet.
func TestIndexAppendsMissingBlock(t *testing.T) {
	h := newHarness(t, map[string]string{
		"index.md":            projectIndex,
		"phase-one/index.md":  groupIndex(1, "Phase one"),
		"phase-one/b-todo.md": taskSpec{id: "b-todo", title: "Parse the frontmatter"}.file(),
	})
	stdout, stderr, code := h.run("index", "phase-one")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	want := "wrote .tasks/phase-one/index.md\nwrote .tasks/index.md\n"
	if got := h.normalize(stdout); got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	group := h.readIndex("phase-one/index.md")
	if !strings.Contains(group, "## Tasks\n\n<!-- atm:tasks -->") {
		t.Errorf("block was not appended under a heading:\n%s", group)
	}
	if !strings.Contains(group, "| b-todo | Parse the frontmatter | todo |") {
		t.Errorf("table has no row:\n%s", group)
	}
}

// TestIndexNamedGroupRefreshesAncestors pins that a group's refresh also rewrites the tables that
// count its tasks, all the way to the project root.
func TestIndexNamedGroupRefreshesAncestors(t *testing.T) {
	h := newHarness(t, map[string]string{
		"index.md":                     projectIndex,
		"phase-one/index.md":           groupIndex(1, "Phase one"),
		"phase-one/sprint-1/index.md":  groupIndex(0, "Sprint one"),
		"phase-one/sprint-1/t-todo.md": taskSpec{id: "t-todo", title: "A task"}.file(),
	})
	stdout, stderr, code := h.run("index", "sprint-1")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	want := "wrote .tasks/phase-one/sprint-1/index.md\n" +
		"wrote .tasks/phase-one/index.md\n" +
		"wrote .tasks/index.md\n"
	if got := h.normalize(stdout); got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	if root := h.readIndex("index.md"); !strings.Contains(root, "| phase-one | phase | active | 0 | 0 |") {
		t.Errorf("root table did not count the sub-group's tasks:\n%s", root)
	}
	if parent := h.readIndex("phase-one/index.md"); !strings.Contains(parent, "| sprint-1 | phase | active | 1 | 0 |") {
		t.Errorf("parent table has no sprint row:\n%s", parent)
	}
}

// TestIndexJSON pins the machine-readable form: every index considered, with its path.
func TestIndexJSON(t *testing.T) {
	h := indexStore(t)
	stdout, stderr, code := h.run("--json", "index")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	var got []struct {
		Group   string `json:"group"`
		Path    string `json:"path"`
		Written bool   `json:"written"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if len(got) != 2 {
		t.Fatalf("indexes = %+v, want the root and the group", got)
	}
	if got[0].Group != "" || !got[0].Written || !strings.HasSuffix(filepath.ToSlash(got[0].Path), "/.tasks/index.md") {
		t.Errorf("root = %+v", got[0])
	}
	if got[1].Group != "phase-one" || !got[1].Written || !strings.HasSuffix(filepath.ToSlash(got[1].Path), "/.tasks/phase-one/index.md") {
		t.Errorf("group = %+v", got[1])
	}
}

// TestIndexUnknownGroup writes nothing and reports the group as missing.
func TestIndexUnknownGroup(t *testing.T) {
	h := indexStore(t)
	before := h.readIndex("phase-one/index.md")
	stdout, stderr, code := h.run("index", "nope")
	if code != cli.ExitNotFound {
		t.Fatalf("code = %d, want %d", code, cli.ExitNotFound)
	}
	if !strings.Contains(stderr, `no group "nope"`) {
		t.Errorf("stderr = %q", stderr)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
	if after := h.readIndex("phase-one/index.md"); after != before {
		t.Errorf("the store was written:\n%s", after)
	}
}

// TestIndexInvalidStore covers the stores the command cannot work on: none at all, and one holding
// a file that does not parse.
func TestIndexInvalidStore(t *testing.T) {
	t.Run("no store", func(t *testing.T) {
		h := &harness{t: t, work: t.TempDir()}
		h.dir = filepath.Join(h.work, ".tasks")
		_, stderr, code := h.run("index")
		if code != cli.ExitInvalidStore {
			t.Fatalf("code = %d, want %d", code, cli.ExitInvalidStore)
		}
		if !strings.Contains(stderr, "no store") {
			t.Errorf("stderr = %q", stderr)
		}
	})

	t.Run("unparsable task", func(t *testing.T) {
		h := newHarness(t, map[string]string{
			"index.md":           projectIndex,
			"phase-one/index.md": groupIndex(1, "Phase one") + staleTasksBlock,
			"phase-one/bad.md":   "not a task\n",
		})
		before := h.readIndex("phase-one/index.md")
		_, stderr, code := h.run("index")
		if code != cli.ExitInvalidStore {
			t.Fatalf("code = %d, want %d; stderr = %q", code, cli.ExitInvalidStore, stderr)
		}
		if after := h.readIndex("phase-one/index.md"); after != before {
			t.Errorf("the store was written:\n%s", after)
		}
	})

	t.Run("too many arguments", func(t *testing.T) {
		h := indexStore(t)
		_, _, code := h.run("index", "phase-one", "phase-one")
		if code != cli.ExitUsage {
			t.Fatalf("code = %d, want %d", code, cli.ExitUsage)
		}
	})
}
