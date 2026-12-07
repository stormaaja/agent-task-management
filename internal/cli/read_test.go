package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stormaaja/agent-task-management/internal/cli"
)

// readStore is the fixture the read commands share: two groups in order, a root task, a
// finished dependency, a blocked task, a ready task and a task whose dep is still open.
func readStore(t *testing.T) *harness {
	t.Helper()
	return newHarness(t, map[string]string{
		"index.md":           projectIndex,
		"root-task.md":       taskSpec{id: "root-task", title: "Root task", body: "## Context\n\nSits at the root.\n"}.file(),
		"phase-one/index.md": groupIndex(1, "Phase one"),
		"phase-two/index.md": groupIndex(2, "Phase two"),

		"phase-one/a-done.md": taskSpec{
			id: "a-done", title: "Store layout and resolution", status: "done",
			tags: []string{"store"},
		}.file(),
		"phase-one/b-todo.md": taskSpec{
			id: "b-todo", title: "Parse the frontmatter", deps: []string{"a-done"},
			tags: []string{"store", "format"},
		}.file(),
		"phase-one/c-blocked.md": taskSpec{
			id: "c-blocked", title: "Blocked work", status: "blocked", priority: 1,
		}.file(),
		"phase-two/d-ready.md": taskSpec{
			id: "d-ready", title: "CLI reads", priority: 1, tags: []string{"cli"},
			deps: []string{"a-done"}, body: "## Context\n\nThe store layout is parsed here.\n",
		}.file(),
		"phase-two/e-waiting.md": taskSpec{
			id: "e-waiting", title: "Write path", priority: 3, deps: []string{"b-todo"},
		}.file(),
	})
}

func TestShowPrintsTheFile(t *testing.T) {
	h := readStore(t)
	want := taskSpec{
		id: "b-todo", title: "Parse the frontmatter", deps: []string{"a-done"},
		tags: []string{"store", "format"},
	}.file()

	stdout, stderr, code := h.run("show", "b-todo")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if stdout != want {
		t.Errorf("show printed\n%q\nwant the file\n%q", stdout, want)
	}
}

func TestShowNotFound(t *testing.T) {
	h := readStore(t)
	_, stderr, code := h.run("show", "nope")
	if code != cli.ExitNotFound {
		t.Fatalf("code = %d, want %d", code, cli.ExitNotFound)
	}
	if want := `error: no task with id "nope"`; !strings.HasPrefix(stderr, want) {
		t.Errorf("stderr = %q, want prefix %q", stderr, want)
	}
}

func TestListOrdersByGroupThenID(t *testing.T) {
	h := readStore(t)
	stdout, stderr, code := h.run("list")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	want := strings.Join([]string{
		"root-task  Root task  todo",
		"a-done  Store layout and resolution  done  [store]",
		"b-todo  Parse the frontmatter  todo  [format, store]",
		"c-blocked  Blocked work  blocked",
		"d-ready  CLI reads  todo  [cli]",
		"e-waiting  Write path  todo",
		"",
	}, "\n")
	if stdout != want {
		t.Errorf("list printed\n%s\nwant\n%s", stdout, want)
	}
}

func TestListFilters(t *testing.T) {
	h := readStore(t)
	cases := map[string]struct {
		args []string
		want []string
	}{
		"status":   {[]string{"list", "--status", "todo"}, []string{"root-task", "b-todo", "d-ready", "e-waiting"}},
		"statuses": {[]string{"list", "--status", "todo", "--status", "blocked"}, []string{"root-task", "b-todo", "c-blocked", "d-ready", "e-waiting"}},
		"tag":      {[]string{"list", "--tag", "store"}, []string{"a-done", "b-todo"}},
		"tags":     {[]string{"list", "--tag", "store", "--tag", "format"}, []string{"b-todo"}},
		"priority": {[]string{"list", "--priority", "1"}, []string{"c-blocked", "d-ready"}},
		"group":    {[]string{"list", "--group", "phase-two"}, []string{"d-ready", "e-waiting"}},
		"all":      {[]string{"list", "--group", "phase-one", "--tag", "store", "--status", "done"}, []string{"a-done"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			stdout, stderr, code := h.run(tc.args...)
			if code != cli.ExitOK {
				t.Fatalf("code = %d, stderr = %q", code, stderr)
			}
			got := idsFromLines(stdout)
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("ids = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestNextHintsTasksInReview keeps the way back in view: review tasks are not ready work, so
// `next` names them instead of offering them.
func TestNextHintsTasksInReview(t *testing.T) {
	h := newHarness(t, map[string]string{
		"index.md":              projectIndex,
		"phase-one/index.md":    groupIndex(1, "Phase one"),
		"phase-one/f-review.md": taskSpec{id: "f-review", title: "Finished work", status: "review", body: "## Context\n\nWaiting.\n"}.file(),
	})
	stdout, stderr, code := h.run("next")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "f-review: in review — run atm show f-review") {
		t.Errorf("next does not name the task in review:\n%s", stdout)
	}
	if strings.Contains(stdout, "Finished work") {
		t.Errorf("next offers the task in review as work:\n%s", stdout)
	}
}

// TestNextTagNarrowsHints pins the two filters next accepts against the hints it prints: --tag
// narrows the task hints because a tag is a property of a task, --group narrows both, and a group
// hint survives a tag filter because a group carries no tags.
func TestNextTagNarrowsHints(t *testing.T) {
	h := newHarness(t, map[string]string{
		"index.md":           projectIndex,
		"phase-one/index.md": groupIndex(1, "Phase one"),
		"phase-two/index.md": groupIndex(2, "Phase two"),

		"phase-one/f-flag.md":  taskSpec{id: "f-flag", title: "Flagged work", status: "review", tags: []string{"flag"}, body: "## Context\n\nWaiting.\n"}.file(),
		"phase-one/g-plain.md": taskSpec{id: "g-plain", title: "Plain work", status: "review", tags: []string{"other"}, body: "## Context\n\nWaiting.\n"}.file(),
		"phase-two/d-done.md":  taskSpec{id: "d-done", title: "Closed work", status: "done", body: "## Context\n\nDone.\n"}.file(),
	})
	groupHint := "phase-two: no open tasks — run atm group review phase-two"
	flagHint := "f-flag: in review — run atm show f-flag"
	plainHint := "g-plain: in review — run atm show g-plain"

	cases := []struct {
		name string
		args []string
		want []string
		not  []string
	}{
		{
			name: "tag narrows the task hints only",
			args: []string{"next", "--tag", "flag"},
			want: []string{groupHint, flagHint},
			not:  []string{plainHint},
		},
		{
			name: "tag excludes a review task that does not carry it",
			args: []string{"next", "--tag", "other"},
			want: []string{groupHint, plainHint},
			not:  []string{flagHint},
		},
		{
			name: "no tag hints every review task",
			args: []string{"next", "--group", "phase-one"},
			want: []string{flagHint, plainHint},
			not:  []string{groupHint},
		},
		{
			name: "group and tag combine",
			args: []string{"next", "--group", "phase-two", "--tag", "flag"},
			not:  []string{flagHint, plainHint},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stdout, stderr, code := h.run(tc.args...)
			if code != cli.ExitOK {
				t.Fatalf("code = %d, stderr = %q", code, stderr)
			}
			for _, want := range tc.want {
				if !strings.Contains(stdout, want) {
					t.Errorf("%v does not print %q:\n%s", tc.args, want, stdout)
				}
			}
			for _, not := range tc.not {
				if strings.Contains(stdout, not) {
					t.Errorf("%v prints %q, want it narrowed away:\n%s", tc.args, not, stdout)
				}
			}
		})
	}
}

// TestReviewStatus walks a task into review and out of `next`: the CLI parser, the store's
// readiness rule and the filter all have to agree that a task waiting for a verdict is not work.
func TestReviewStatus(t *testing.T) {
	h := readStore(t)
	if _, stderr, code := h.run("update", "b-todo", "--status", "review"); code != cli.ExitOK {
		t.Fatalf("update --status review: code = %d, stderr = %q", code, stderr)
	}
	stdout, _, code := h.run("list", "--status", "review")
	if code != cli.ExitOK {
		t.Fatalf("list --status review: code = %d", code)
	}
	if got := idsFromLines(stdout); strings.Join(got, ",") != "b-todo" {
		t.Errorf("list --status review = %v, want [b-todo]", got)
	}
	stdout, _, code = h.run("next")
	if code != cli.ExitOK {
		t.Fatalf("next: code = %d", code)
	}
	if strings.Contains(stdout, "b-todo  Parse the frontmatter") {
		t.Errorf("next offers b-todo while it waits for a verdict:\n%s", stdout)
	}
	if !strings.Contains(stdout, "b-todo: in review — run atm show b-todo") {
		t.Errorf("next does not point at the task in review:\n%s", stdout)
	}
	if _, stderr, code := h.run("update", "b-todo", "--status", "reviewing"); code != cli.ExitUsage {
		t.Errorf("unknown status: code = %d, stderr = %q, want %d", code, stderr, cli.ExitUsage)
	}
}

func TestListRefusesAnEmptyTag(t *testing.T) {
	h := readStore(t)
	_, stderr, code := h.run("list", "--tag", "  ")
	if code != cli.ExitUsage {
		t.Fatalf("code = %d, want %d", code, cli.ExitUsage)
	}
	if !strings.Contains(stderr, "empty --tag") {
		t.Errorf("stderr = %q, want an empty-tag usage error", stderr)
	}
}

func TestListUnknownGroup(t *testing.T) {
	h := readStore(t)
	_, stderr, code := h.run("list", "--group", "nope")
	if code != cli.ExitNotFound {
		t.Fatalf("code = %d, want %d", code, cli.ExitNotFound)
	}
	if !strings.Contains(stderr, `no group "nope"`) {
		t.Errorf("stderr = %q, want a not-found error", stderr)
	}
}

func TestSearch(t *testing.T) {
	h := newHarness(t, map[string]string{
		"index.md":           projectIndex,
		"phase-one/index.md": groupIndex(1, "Phase one"),
		// Same keyword in title, a tag and the body: title wins, then tag, then body.
		"phase-one/a-title.md": taskSpec{
			id: "a-title", title: "Store layout", body: "nothing here",
			updated: "2026-12-04T10:00:00Z",
		}.file(),
		"phase-one/b-tag.md": taskSpec{
			id: "b-tag", title: "Something else", tags: []string{"store"},
			updated: "2026-12-04T11:00:00Z",
		}.file(),
		"phase-one/c-body.md": taskSpec{
			id: "c-body", title: "Another task", body: "The store reads files.",
			updated: "2026-12-04T12:00:00Z",
		}.file(),
		// Same score as c-body, newer update: it sorts first.
		"phase-one/d-late.md": taskSpec{
			id: "d-late", title: "Late task", body: "The store again.",
			updated: "2026-12-04T13:00:00Z",
		}.file(),
		"phase-one/e-none.md": taskSpec{
			id: "e-none", title: "Unrelated", body: "no match",
		}.file(),
	})

	stdout, stderr, code := h.run("search", "store")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	want := []string{"a-title", "b-tag", "d-late", "c-body"}
	if got := idsFromLines(stdout); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("ids = %v, want %v", got, want)
	}

	// Every keyword must match and filters narrow the set.
	stdout, _, code = h.run("search", "store", "again")
	if code != cli.ExitOK {
		t.Fatalf("code = %d", code)
	}
	if got := idsFromLines(stdout); strings.Join(got, ",") != "d-late" {
		t.Errorf("two-keyword ids = %v, want [d-late]", got)
	}
	stdout, _, _ = h.run("search", "store", "--tag", "store")
	if got := idsFromLines(stdout); strings.Join(got, ",") != "b-tag" {
		t.Errorf("filtered ids = %v, want [b-tag]", got)
	}
}

func TestNext(t *testing.T) {
	h := readStore(t)

	stdout, stderr, code := h.run("next")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	// d-ready is priority 1, root-task priority 2 in the root group, b-todo priority 2 in
	// phase-one; e-waiting waits on b-todo, and done/blocked tasks are never ready.
	want := "d-ready  CLI reads  todo  [cli]\nroot-task  Root task  todo\nb-todo  Parse the frontmatter  todo  [format, store]\n"
	if stdout != want {
		t.Errorf("next printed\n%q\nwant\n%q", stdout, want)
	}

	stdout, _, code = h.run("next", "--limit", "1")
	if code != cli.ExitOK {
		t.Fatalf("code = %d", code)
	}
	if stdout != "d-ready  CLI reads  todo  [cli]\n" {
		t.Errorf("next --limit 1 printed %q", stdout)
	}

	stdout, _, code = h.run("next", "--group", "phase-one")
	if code != cli.ExitOK {
		t.Fatalf("code = %d", code)
	}
	if stdout != "b-todo  Parse the frontmatter  todo  [format, store]\n" {
		t.Errorf("next --group phase-one printed %q", stdout)
	}
}

func TestNextHintsOpenGroups(t *testing.T) {
	h := newHarness(t, map[string]string{
		"index.md":           projectIndex,
		"phase-one/index.md": groupIndex(1, "Phase one"),
		"phase-two/index.md": groupIndex(2, "Phase two"),
		"phase-one/a-done.md": taskSpec{
			id: "a-done", title: "A done task", status: "done",
		}.file(),
		"phase-two/b-todo.md": taskSpec{id: "b-todo", title: "A todo task"}.file(),
	})

	stdout, stderr, code := h.run("next")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	var want = "b-todo  A todo task  todo\n\nphase-one: no open tasks — run atm group review phase-one\n"
	if stdout != want {
		t.Errorf("next printed\n%q\nwant\n%q", stdout, want)
	}

	// A --group filter also narrows the hints: phase-two still has open work.
	stdout, _, code = h.run("next", "--group", "phase-two")
	if code != cli.ExitOK {
		t.Fatalf("code = %d", code)
	}
	if stdout != "b-todo  A todo task  todo\n" {
		t.Errorf("next --group phase-two printed %q", stdout)
	}

	// JSON mode prints tasks only: a hint would make the output invalid JSON.
	stdout, _, code = h.run("next", "--json")
	if code != cli.ExitOK {
		t.Fatalf("code = %d", code)
	}
	if strings.Contains(stdout, "no open tasks") {
		t.Errorf("next --json printed a hint:\n%s", stdout)
	}
}

func TestJSONOutput(t *testing.T) {
	h := readStore(t)

	cases := []struct {
		name string
		args []string
		want int // number of objects
	}{
		{"list", []string{"list", "--json"}, 6},
		{"search", []string{"--json", "search", "store"}, 3},
		{"next", []string{"next", "--json"}, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stdout, stderr, code := h.run(tc.args...)
			if code != cli.ExitOK {
				t.Fatalf("code = %d, stderr = %q", code, stderr)
			}
			if got := strings.Count(stdout, `"id":`); got != tc.want {
				t.Errorf("objects = %d, want %d\n%s", got, tc.want, stdout)
			}
			if strings.Contains(stdout, `"body"`) {
				t.Errorf("list-shaped JSON must omit body:\n%s", stdout)
			}
		})
	}

	stdout, _, code := h.run("list", "--json", "--full")
	if code != cli.ExitOK {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(stdout, `"body"`) {
		t.Errorf("--full must include body:\n%s", stdout)
	}

	for _, args := range [][]string{
		{"search", "store", "--json", "--full"},
		{"next", "--json", "--full"},
	} {
		stdout, _, code = h.run(args...)
		if code != cli.ExitOK {
			t.Fatalf("%v: code = %d", args, code)
		}
		if !strings.Contains(stdout, `"body"`) {
			t.Errorf("%v: --full must include body:\n%s", args, stdout)
		}
	}

	stdout, _, code = h.run("show", "a-done", "--json")
	if code != cli.ExitOK {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(stdout, `"body"`) {
		t.Errorf("show --json must include body:\n%s", stdout)
	}
}

// idsFromLines returns the first field of every non-empty output line.
func idsFromLines(out string) []string {
	var ids []string
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		fields := strings.SplitN(line, "  ", 2)
		ids = append(ids, fields[0])
	}
	return ids
}

func TestShowReadsTheStoreNotTheCache(t *testing.T) {
	h := readStore(t)
	path := filepath.Join(h.dir, "phase-one", "b-todo.md")
	edited := taskSpec{id: "b-todo", title: "Renamed by hand"}.file()
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, _, code := h.run("show", "b-todo")
	if code != cli.ExitOK {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(stdout, "Renamed by hand") {
		t.Errorf("show printed a stale title:\n%s", stdout)
	}
}
