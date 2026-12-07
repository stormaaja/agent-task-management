package store

import (
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// queryTask is one task file with every field the query tests vary.
func queryTask(id, status string, priority int, tags, deps []string) string {
	return fmt.Sprintf(`---
id: %s
title: Task %s
status: %s
priority: %d
tags: [%s]
deps: [%s]
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T11:50:01Z
---

Body about %s.
`, id, id, status, priority, strings.Join(tags, ", "), strings.Join(deps, ", "), id)
}

// queryGroupIndex is a group index at a given order, so a test can say which group ranks first.
func queryGroupIndex(order int, title string) string {
	return fmt.Sprintf(`---
kind: phase
status: active
order: %d
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T11:50:01Z
---

# %s
`, order, title)
}

// queryStore writes a store with a root task, two groups and a nested group, and returns it
// loaded.
func queryStore(t *testing.T) *Store {
	t.Helper()
	dir := filepath.Join(t.TempDir(), ".tasks")
	writeFile(t, filepath.Join(dir, "index.md"), checkProjectIndex)
	writeFile(t, filepath.Join(dir, "group-a", "index.md"), checkGroupIndex)
	writeFile(t, filepath.Join(dir, "group-a", "sub", "index.md"), checkGroupIndex)
	writeFile(t, filepath.Join(dir, "group-b", "index.md"), checkGroupIndex)

	writeFile(t, filepath.Join(dir, "r-root.md"), queryTask("r-root", "todo", 2, nil, nil))
	writeFile(t, filepath.Join(dir, "group-a", "a1.md"), queryTask("a1", "done", 2, []string{"store"}, nil))
	writeFile(t, filepath.Join(dir, "group-a", "a2.md"), queryTask("a2", "todo", 3, []string{"cli"}, []string{"a1"}))
	writeFile(t, filepath.Join(dir, "group-a", "a3.md"), queryTask("a3", "blocked", 1, []string{"mcp"}, nil))
	writeFile(t, filepath.Join(dir, "group-a", "sub", "s1.md"), queryTask("s1", "todo", 1, nil, nil))
	writeFile(t, filepath.Join(dir, "group-b", "b1.md"), queryTask("b1", "todo", 1, []string{"store"}, nil))
	return mustLoad(t, dir)
}

// ids renders the task ids of a result list.
func ids(tasks []*Task) []string {
	out := make([]string, len(tasks))
	for i, t := range tasks {
		out[i] = t.ID
	}
	return out
}

func TestQueryOrder(t *testing.T) {
	s := queryStore(t)
	want := []string{"r-root", "a1", "a2", "a3", "b1", "s1"}
	if got := ids(s.Query(Query{})); !equalStrings(got, want) {
		t.Errorf("Query() = %v, want %v", got, want)
	}
}

func TestQueryFilters(t *testing.T) {
	s := queryStore(t)
	tests := []struct {
		name  string
		query Query
		want  []string
	}{
		{"group", Query{Group: "group-a", ByGroup: true}, []string{"a1", "a2", "a3"}},
		{"nested group", Query{Group: "group-a/sub", ByGroup: true}, []string{"s1"}},
		{"root", Query{ByGroup: true}, []string{"r-root"}},
		{"unknown group", Query{Group: "nope", ByGroup: true}, nil},
		{"status", Query{Statuses: []Status{StatusTodo}}, []string{"r-root", "a2", "b1", "s1"}},
		{"two statuses", Query{Statuses: []Status{StatusTodo, StatusBlocked}}, []string{"r-root", "a2", "a3", "b1", "s1"}},
		{"tag", Query{Tags: []string{"store"}}, []string{"a1", "b1"}},
		{"two tags", Query{Tags: []string{"store", "cli"}}, nil},
		{"priority", Query{Priority: 1}, []string{"a3", "b1", "s1"}},
		{"group and tag", Query{Group: "group-a", ByGroup: true, Tags: []string{"store"}}, []string{"a1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ids(s.Query(tt.query)); !equalStrings(got, tt.want) {
				t.Errorf("Query() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSearch(t *testing.T) {
	s := queryStore(t)
	if got, want := ids(s.Search(Query{}, []string{"body"})), []string{"a1", "a2", "a3", "b1", "r-root", "s1"}; !equalStrings(got, want) {
		t.Errorf("Search(body) = %v, want %v", got, want)
	}
	// Every keyword must match; the title hits weigh more than the body hits.
	if got, want := ids(s.Search(Query{}, []string{"task", "a2"})), []string{"a2"}; !equalStrings(got, want) {
		t.Errorf("Search(task a2) = %v, want %v", got, want)
	}
	if got := s.Search(Query{}, []string{"nothing"}); len(got) != 0 {
		t.Errorf("Search(nothing) = %v, want none", ids(got))
	}
	if got, want := ids(s.Search(Query{Tags: []string{"store"}}, []string{"body"})), []string{"a1", "b1"}; !equalStrings(got, want) {
		t.Errorf("Search(body, tag store) = %v, want %v", got, want)
	}
}

func TestSearchRanksTitleOverBody(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".tasks")
	writeFile(t, filepath.Join(dir, "index.md"), checkProjectIndex)
	writeFile(t, filepath.Join(dir, "g", "index.md"), checkGroupIndex)
	// The title hit and the body hit both carry "store", but the title weighs 5 and the body 1.
	writeFile(t, filepath.Join(dir, "g", "body.md"), strings.Replace(queryTask("body", "todo", 2, nil, nil), "Body about body.", "Body about store.", 1))
	writeFile(t, filepath.Join(dir, "g", "title.md"), strings.Replace(queryTask("title", "todo", 2, nil, nil), "title: Task title", "title: The store", 1))
	s := mustLoad(t, dir)
	sortIDs := ids(s.Search(Query{}, []string{"store"}))
	if want := []string{"title", "body"}; !equalStrings(sortIDs, want) {
		t.Errorf("Search(store) = %v, want %v", sortIDs, want)
	}
}

func TestReady(t *testing.T) {
	s := queryStore(t)
	tests := map[string]bool{"r-root": true, "a1": false, "a2": true, "a3": false, "s1": true}
	for id, want := range tests {
		if got := s.Ready(s.Task(id)); got != want {
			t.Errorf("Ready(%s) = %v, want %v", id, got, want)
		}
	}
	if s.Ready(nil) {
		t.Error("Ready(nil) = true")
	}
}

func TestNext(t *testing.T) {
	s := queryStore(t)
	// a3 is blocked and a2 waits on a1 being done, so neither is ready. On priority 1, group-b
	// sorts before group-a/sub; then r-root (priority 2) and a2 (priority 3).
	if got, want := ids(s.Next(Query{}, 0)), []string{"b1", "s1", "r-root", "a2"}; !equalStrings(got, want) {
		t.Errorf("Next() = %v, want %v", got, want)
	}
	if got, want := ids(s.Next(Query{}, 2)), []string{"b1", "s1"}; !equalStrings(got, want) {
		t.Errorf("Next(limit 2) = %v, want %v", got, want)
	}
	if got, want := ids(s.Next(Query{Group: "group-b", ByGroup: true}, 0)), []string{"b1"}; !equalStrings(got, want) {
		t.Errorf("Next(group-b) = %v, want %v", got, want)
	}
}

func TestNextSkipsADependencyThatIsNotDone(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".tasks")
	writeFile(t, filepath.Join(dir, "index.md"), checkProjectIndex)
	writeFile(t, filepath.Join(dir, "g", "index.md"), checkGroupIndex)
	writeFile(t, filepath.Join(dir, "g", "a.md"), queryTask("a", "doing", 2, nil, nil))
	writeFile(t, filepath.Join(dir, "g", "b.md"), queryTask("b", "todo", 1, nil, []string{"a"}))
	writeFile(t, filepath.Join(dir, "g", "c.md"), queryTask("c", "todo", 2, nil, []string{"ghost"}))
	s := mustLoad(t, dir)
	if got := s.Next(Query{}, 0); len(got) != 0 {
		t.Errorf("Next() = %v, want none: a is open and c's dependency is missing", ids(got))
	}
}

func TestReviewIsNotReady(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".tasks")
	writeFile(t, filepath.Join(dir, "index.md"), checkProjectIndex)
	writeFile(t, filepath.Join(dir, "g", "index.md"), checkGroupIndex)
	writeFile(t, filepath.Join(dir, "g", "verdict.md"), queryTask("verdict", "review", 1, nil, nil))
	writeFile(t, filepath.Join(dir, "g", "after.md"), queryTask("after", "todo", 2, nil, []string{"verdict"}))
	s := mustLoad(t, dir)

	if s.Ready(s.Task("verdict")) {
		t.Error("Ready(verdict) = true: a task waiting for a verdict is not ready work")
	}
	if got := s.Next(Query{}, 0); len(got) != 0 {
		t.Errorf("Next() = %v, want none: the only todo depends on a review", ids(got))
	}
	if got, want := ids(s.Query(Query{Statuses: []Status{StatusReview}})), []string{"verdict"}; !equalStrings(got, want) {
		t.Errorf("Query(status review) = %v, want %v", got, want)
	}
	if got, want := ids(s.TasksInReview()), []string{"verdict"}; !equalStrings(got, want) {
		t.Errorf("TasksInReview() = %v, want %v", got, want)
	}
}

// TestTasksInReviewOrder pins the order behind the review hints: priority, then group order,
// then id. Removing the priority comparison moves zz-first from the front to the very back:
// group order would then put every group-a task ahead of it, and inside group-b it has the
// greatest id. Removing the group-rank comparison moves aa-after ahead of both aa-second and
// zz-tie, because id alone would decide across the two groups. The single-review
// test that came before this one stayed green under both, which is why the comparison could
// drift from the comment once already. The id key is the last word on a tie rather than a
// reordering: the store loads its tasks in id order, so only priority and group rank can move
// one ahead of another.
func TestTasksInReviewOrder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".tasks")
	writeFile(t, filepath.Join(dir, "index.md"), checkProjectIndex)
	writeFile(t, filepath.Join(dir, "group-a", "index.md"), queryGroupIndex(1, "Group a"))
	writeFile(t, filepath.Join(dir, "group-b", "index.md"), queryGroupIndex(2, "Group b"))

	writeFile(t, filepath.Join(dir, "group-a", "aa-second.md"), queryTask("aa-second", "review", 2, nil, nil))
	writeFile(t, filepath.Join(dir, "group-a", "zz-tie.md"), queryTask("zz-tie", "review", 2, nil, nil))
	writeFile(t, filepath.Join(dir, "group-b", "zz-first.md"), queryTask("zz-first", "review", 1, nil, nil))
	writeFile(t, filepath.Join(dir, "group-b", "aa-after.md"), queryTask("aa-after", "review", 2, nil, nil))
	// mm-tie and nn-tie share a group and a priority: the id is the only key left between them.
	writeFile(t, filepath.Join(dir, "group-b", "mm-tie.md"), queryTask("mm-tie", "review", 3, nil, nil))
	writeFile(t, filepath.Join(dir, "group-b", "nn-tie.md"), queryTask("nn-tie", "review", 3, nil, nil))
	s := mustLoad(t, dir)

	want := []string{"zz-first", "aa-second", "zz-tie", "aa-after", "mm-tie", "nn-tie"}
	if got := ids(s.TasksInReview()); !equalStrings(got, want) {
		t.Errorf("TasksInReview() = %v, want %v", got, want)
	}
}

// TestTagRules keeps the filter rule and the write rule in view together: a filter refuses an
// empty tag because it would match nothing, a write drops one because there it means the field
// was left blank. The difference is deliberate, so it is stated twice.
func TestTagRules(t *testing.T) {
	got, err := FilterTags([]string{" Store ", "CLI"})
	if err != nil {
		t.Fatalf("FilterTags() error = %v", err)
	}
	if want := []string{"store", "cli"}; !equalStrings(got, want) {
		t.Errorf("FilterTags() = %v, want %v", got, want)
	}
	if got, err := FilterTags(nil); err != nil || got != nil {
		t.Errorf("FilterTags(nil) = %v, %v, want nil, nil", got, err)
	}
	if _, err := FilterTags([]string{"store", "  "}); !errors.Is(err, ErrEmptyTag) {
		t.Errorf("FilterTags(empty) error = %v, want ErrEmptyTag", err)
	}
	if got, want := NormalizeTags([]string{" Store ", "", "CLI", "store"}), []string{"cli", "store"}; !equalStrings(got, want) {
		t.Errorf("NormalizeTags() = %v, want %v: the write rule drops an empty tag", got, want)
	}
}

func TestGroupsReadyForReview(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".tasks")
	writeFile(t, filepath.Join(dir, "index.md"), checkProjectIndex)
	writeFile(t, filepath.Join(dir, "ready", "index.md"), checkGroupIndexWith("active", ""))
	writeFile(t, filepath.Join(dir, "open", "index.md"), checkGroupIndexWith("active", ""))
	writeFile(t, filepath.Join(dir, "empty", "index.md"), checkGroupIndexWith("active", ""))
	writeFile(t, filepath.Join(dir, "closed", "index.md"), checkGroupIndexWith("done", ""))
	writeFile(t, filepath.Join(dir, "verdict", "index.md"), checkGroupIndexWith("active", ""))
	writeFile(t, filepath.Join(dir, "ready", "a.md"), queryTask("a", "done", 2, nil, nil))
	writeFile(t, filepath.Join(dir, "open", "b.md"), queryTask("b", "doing", 2, nil, nil))
	writeFile(t, filepath.Join(dir, "closed", "c.md"), queryTask("c", "done", 2, nil, nil))
	writeFile(t, filepath.Join(dir, "verdict", "v.md"), queryTask("v", "review", 2, nil, nil))
	s := mustLoad(t, dir)

	var got []string
	for _, g := range s.GroupsReadyForReview() {
		got = append(got, g.Dir)
	}
	sort.Strings(got)
	if want := []string{"ready"}; !equalStrings(got, want) {
		t.Errorf("GroupsReadyForReview() = %v, want %v: a task in review is still open", got, want)
	}
}

// TestHints pins what `next` cannot offer: the groups whose next step is an exit review, and the
// tasks waiting for a verdict. Both surfaces — the CLI's printed lines and the MCP tool — read
// this list, so they cannot disagree about which.
func TestHints(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".tasks")
	writeFile(t, filepath.Join(dir, "index.md"), checkProjectIndex)
	writeFile(t, filepath.Join(dir, "ready", "index.md"), checkGroupIndexWith("active", ""))
	writeFile(t, filepath.Join(dir, "open", "index.md"), checkGroupIndexWith("active", ""))
	writeFile(t, filepath.Join(dir, "verdict", "index.md"), checkGroupIndexWith("active", ""))
	writeFile(t, filepath.Join(dir, "ready", "a.md"), queryTask("a", "done", 2, nil, nil))
	writeFile(t, filepath.Join(dir, "open", "b.md"), queryTask("b", "todo", 2, nil, nil))
	writeFile(t, filepath.Join(dir, "verdict", "v.md"), queryTask("v", "review", 2, []string{"verdict"}, nil))
	s := mustLoad(t, dir)

	describe := func(hints []Hint) []string {
		out := make([]string, len(hints))
		for i, h := range hints {
			out[i] = h.Kind + " " + h.Group + " " + h.ID
		}
		return out
	}

	want := []string{"group-review ready ", "task-review verdict v"}
	if got := describe(s.Hints(Query{})); !equalStrings(got, want) {
		t.Errorf("Hints() = %v, want %v", got, want)
	}

	// A group filter narrows both kinds the way it narrows the ready list.
	want = []string{"task-review verdict v"}
	if got := describe(s.Hints(Query{Group: "verdict", ByGroup: true})); !equalStrings(got, want) {
		t.Errorf("Hints(group verdict) = %v, want %v", got, want)
	}
	if got := s.Hints(Query{Group: "open", ByGroup: true}); len(got) != 0 {
		t.Errorf("Hints(group open) = %v, want none: its only task is ready work", describe(got))
	}

	// A tag filter narrows the task hints the way it narrows the ready list, and leaves the
	// group hints alone: a group is not a tag, and its hint is about the group.
	want = []string{"group-review ready ", "task-review verdict v"}
	if got := describe(s.Hints(Query{Tags: []string{"verdict"}})); !equalStrings(got, want) {
		t.Errorf("Hints(tag verdict) = %v, want %v", got, want)
	}
	want = []string{"group-review ready "}
	if got := describe(s.Hints(Query{Tags: []string{"other"}})); !equalStrings(got, want) {
		t.Errorf("Hints(tag other) = %v, want %v: v does not carry it", got, want)
	}
}
