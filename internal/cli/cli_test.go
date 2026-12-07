package cli_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stormaaja/agent-task-management/internal/cli"
)

// fixedNow is the clock every test injects.
var fixedNow = time.Date(2026, 12, 4, 16, 0, 0, 0, time.UTC)

// harness is a store in a temporary directory plus the process state Run takes from the
// environment.
type harness struct {
	t     *testing.T
	work  string // working directory
	dir   string // the .tasks directory
	env   string // ATM_DIR
	stdin string // what a command reading stdin sees
	clock func() time.Time
}

// newHarness writes files (slash-separated paths under .tasks) and returns the harness.
func newHarness(t *testing.T, files map[string]string) *harness {
	t.Helper()
	work := t.TempDir()
	h := &harness{t: t, work: work, dir: filepath.Join(work, ".tasks")}
	for name, content := range files {
		h.write(name, content)
	}
	return h
}

func (h *harness) write(name, content string) {
	h.t.Helper()
	path := filepath.Join(h.dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		h.t.Fatal(err)
	}
}

// run invokes cli.Run with the injected clock, environment and stdin.
func (h *harness) run(args ...string) (stdout, stderr string, code int) {
	var out, errOut bytes.Buffer
	clock := h.clock
	if clock == nil {
		clock = func() time.Time { return fixedNow }
	}
	env := cli.Env{
		WorkDir: h.work,
		EnvDir:  h.env,
		Now:     clock,
		Stdin:   strings.NewReader(h.stdin),
	}
	code = cli.Run(args, env, &out, &errOut)
	return out.String(), errOut.String(), code
}

// normalize replaces the temporary store path so golden files do not carry a random name.
func (h *harness) normalize(s string) string {
	return strings.ReplaceAll(s, h.dir, "$TASKS")
}

// projectIndex is a minimal project root index.
const projectIndex = `---
kind: project
status: active
created: 2026-12-04T10:00:00Z
updated: 2026-12-04T10:00:00Z
---

# Project
`

// groupIndex is a minimal group index; the body starts with the H1 the group is titled by.
func groupIndex(order int, title string) string {
	return fmt.Sprintf(`---
kind: phase
status: active
order: %d
created: 2026-12-04T10:00:00Z
updated: 2026-12-04T10:00:00Z
---

# %s
`, order, title)
}

// taskSpec describes a task file; the zero value fields take the documented defaults.
type taskSpec struct {
	id       string
	title    string
	status   string
	priority int
	tags     []string
	deps     []string
	body     string
	updated  string
}

func (s taskSpec) file() string {
	if s.status == "" {
		s.status = "todo"
	}
	if s.priority == 0 {
		s.priority = 2
	}
	if s.updated == "" {
		s.updated = "2026-12-04T14:00:00Z"
	}
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "id: %s\n", s.id)
	fmt.Fprintf(&b, "title: %s\n", s.title)
	fmt.Fprintf(&b, "status: %s\n", s.status)
	fmt.Fprintf(&b, "priority: %d\n", s.priority)
	fmt.Fprintf(&b, "tags: %s\n", inlineList(s.tags))
	fmt.Fprintf(&b, "deps: %s\n", inlineList(s.deps))
	b.WriteString("created: 2026-12-04T13:00:00Z\n")
	fmt.Fprintf(&b, "updated: %s\n", s.updated)
	b.WriteString("---\n")
	b.WriteString(s.body)
	if s.body != "" && !strings.HasSuffix(s.body, "\n") {
		b.WriteString("\n")
	}
	return b.String()
}

func inlineList(items []string) string {
	if len(items) == 0 {
		return "[]"
	}
	return "[" + strings.Join(items, ", ") + "]"
}

func TestRunVersion(t *testing.T) {
	h := newHarness(t, nil)
	stdout, stderr, code := h.run("version")
	if want := "0.1.0-dev\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	if code != cli.ExitOK {
		t.Errorf("code = %d, want %d", code, cli.ExitOK)
	}
}

func TestRunHelp(t *testing.T) {
	h := newHarness(t, nil)

	stdout, _, code := h.run("help")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, want %d", code, cli.ExitOK)
	}
	for _, want := range []string{"usage: atm", "init [TITLE]", "show ID", "list ", "search ", "next ", "version"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("help output does not mention %q:\n%s", want, stdout)
		}
	}

	stdout, _, code = h.run("help", "list")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, want %d", code, cli.ExitOK)
	}
	if !strings.Contains(stdout, "list ") || strings.Contains(stdout, "show ID") {
		t.Errorf("help list printed the wrong text:\n%s", stdout)
	}

	_, stderr, code := h.run("help", "nope")
	if code != cli.ExitUsage {
		t.Errorf("code = %d, want %d", code, cli.ExitUsage)
	}
	if !strings.HasPrefix(stderr, "error: ") {
		t.Errorf("stderr = %q, want an error line", stderr)
	}
}

func TestRunUsageErrors(t *testing.T) {
	h := newHarness(t, map[string]string{"index.md": projectIndex})

	cases := map[string][]string{
		"no command":       {},
		"unknown command":  {"nope"},
		"unknown flag":     {"list", "--nope"},
		"missing --dir":    {"list", "--dir"},
		"bad status":       {"list", "--status", "nope"},
		"bad priority":     {"list", "--priority", "9"},
		"search no words":  {"search"},
		"show no id":       {"show"},
		"show two ids":     {"show", "a", "b"},
		"next bad limit":   {"next", "--limit", "-1"},
		"search priority":  {"search", "store", "--priority", "1"},
		"next priority":    {"next", "--priority", "1"},
		"version argument": {"version", "extra"},
		"mcp argument":     {"mcp", "extra"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			_, stderr, code := h.run(args...)
			if code != cli.ExitUsage {
				t.Errorf("code = %d, want %d", code, cli.ExitUsage)
			}
			if !strings.HasPrefix(stderr, "error: ") {
				t.Errorf("stderr = %q, want an error line", stderr)
			}
		})
	}
}

func TestRunMissingStore(t *testing.T) {
	h := newHarness(t, nil)
	_, stderr, code := h.run("list")
	if code != cli.ExitInvalidStore {
		t.Errorf("code = %d, want %d", code, cli.ExitInvalidStore)
	}
	if !strings.Contains(stderr, "no store at") {
		t.Errorf("stderr = %q, want a missing-store error", stderr)
	}
}

func TestRunInvalidStore(t *testing.T) {
	h := newHarness(t, map[string]string{
		"index.md":            projectIndex,
		"phase-one/index.md":  groupIndex(1, "Phase one"),
		"phase-one/broken.md": "no frontmatter here\n",
	})
	_, stderr, code := h.run("list")
	if code != cli.ExitInvalidStore {
		t.Fatalf("code = %d, want %d", code, cli.ExitInvalidStore)
	}
	if !strings.Contains(stderr, "broken.md") {
		t.Errorf("stderr = %q, want the offending path", stderr)
	}
}

func TestRunDirFlagInEitherPosition(t *testing.T) {
	h := newHarness(t, map[string]string{
		"index.md":            projectIndex,
		"phase-one/index.md":  groupIndex(1, "Phase one"),
		"phase-one/a-task.md": taskSpec{id: "a-task", title: "A task"}.file(),
	})

	want := "a-task  A task  todo\n"
	for _, args := range [][]string{
		{"--dir", h.dir, "list"},
		{"list", "--dir", h.dir},
		{"--dir=" + h.dir, "list"},
	} {
		stdout, stderr, code := h.run(args...)
		if code != cli.ExitOK {
			t.Fatalf("%v: code = %d, stderr = %q", args, code, stderr)
		}
		if stdout != want {
			t.Errorf("%v: stdout = %q, want %q", args, stdout, want)
		}
	}
}

func TestRunATMDirInjection(t *testing.T) {
	h := newHarness(t, map[string]string{
		"index.md":            projectIndex,
		"phase-one/index.md":  groupIndex(1, "Phase one"),
		"phase-one/a-task.md": taskSpec{id: "a-task", title: "A task"}.file(),
	})
	h.env = h.dir
	h.work = t.TempDir() // nowhere near the store: ATM_DIR has to win

	_, stderr, code := h.run("list")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
}
