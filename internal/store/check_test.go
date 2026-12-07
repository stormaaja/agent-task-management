package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// checkProjectIndex is a project root index without managed blocks; checkStore refreshes them.
const checkProjectIndex = `---
kind: project
status: active
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T11:50:01Z
---

# Project
`

// checkGroupIndex is a group index without managed blocks; checkStore refreshes them.
const checkGroupIndex = `---
kind: phase
status: active
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T11:50:01Z
---

# Phase one
`

// checkTaskSrc is one task file. An empty status is todo; deps is the raw YAML list.
func checkTaskSrc(id, status, deps string) string {
	if status == "" {
		status = "todo"
	}
	if deps == "" {
		deps = "[]"
	}
	return `---
id: ` + id + `
title: Task ` + id + `
status: ` + status + `
priority: 2
tags: []
deps: ` + deps + `
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T11:50:01Z
---

## Context

Body.
`
}

// checkStore writes a small store with one group and one task, refreshes every index and
// returns it loaded. A test that changes a file reloads with reload.
func checkStore(t *testing.T) *Store {
	t.Helper()
	dir := filepath.Join(t.TempDir(), ".tasks")
	writeFile(t, filepath.Join(dir, "index.md"), checkProjectIndex)
	writeFile(t, filepath.Join(dir, "phase-one", "index.md"), checkGroupIndex)
	writeFile(t, filepath.Join(dir, "phase-one", "a-todo.md"), checkTaskSrc("a-todo", "todo", ""))
	s := mustLoad(t, dir)
	refreshAll(t, s)
	return mustLoad(t, dir)
}

// mustLoad loads a store or fails the test.
func mustLoad(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Load(dir)
	if err != nil {
		t.Fatalf("Load(%s): %v", dir, err)
	}
	return s
}

// refreshAll rewrites every index of s, so that a fixture built by hand carries current blocks.
func refreshAll(t *testing.T, s *Store) {
	t.Helper()
	groups := append([]*Group{s.Root}, s.Groups...)
	for _, g := range groups {
		if _, err := s.RefreshIndex(g); err != nil {
			t.Fatalf("RefreshIndex(%s): %v", g.Path, err)
		}
	}
}

// reload loads s's tree again, after a test changed a file.
func reload(t *testing.T, s *Store) *Store {
	t.Helper()
	return mustLoad(t, s.Dir)
}

// assertFindings compares the rendered findings to want, in order.
func assertFindings(t *testing.T, got []Finding, want ...string) {
	t.Helper()
	lines := make([]string, len(got))
	for i, f := range got {
		lines[i] = f.Error()
	}
	if !equalStrings(lines, want) {
		t.Errorf("findings:\n  %s\nwant:\n  %s", strings.Join(lines, "\n  "), strings.Join(want, "\n  "))
	}
}

func TestCheckCleanStore(t *testing.T) {
	s := checkStore(t)
	assertFindings(t, s.Check())
}

func TestCheckMissingRootIndex(t *testing.T) {
	s := checkStore(t)
	if err := os.Remove(filepath.Join(s.Dir, "index.md")); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(s.Dir, "index.md") + ": missing; run atm init"
	assertFindings(t, reload(t, s).Check(), want)
}

func TestCheckRootIndexIsNotAProject(t *testing.T) {
	s := checkStore(t)
	path := filepath.Join(s.Dir, "index.md")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, strings.Replace(string(src), "kind: project", "kind: phase", 1))
	want := path + `: kind "phase"; want "project"`
	assertFindings(t, reload(t, s).Check(), want)
}

func TestCheckDirectoryWithoutIndex(t *testing.T) {
	s := checkStore(t)
	mkdirAll(t, filepath.Join(s.Dir, "phase-two"))
	want := filepath.Join(s.Dir, "phase-two", "index.md") + ": missing; every directory under .tasks is a group"
	assertFindings(t, reload(t, s).Check(), want)
}

func TestCheckGroupDirectoryIsNotASlug(t *testing.T) {
	s := checkStore(t)
	dir := filepath.Join(s.Dir, "Phase Two")
	mkdirAll(t, dir)
	writeFile(t, filepath.Join(dir, "index.md"), checkGroupIndex)
	want := dir + `: group directory "Phase Two" is not a slug`
	s = reload(t, s)
	refreshAll(t, s)
	assertFindings(t, reload(t, s).Check(), want)
}

func TestCheckUnparsableTask(t *testing.T) {
	s := checkStore(t)
	path := filepath.Join(s.Dir, "phase-one", "broken.md")
	writeFile(t, path, "no frontmatter here\n")
	want := path + `: missing frontmatter: the file must start with "---"`
	assertFindings(t, reload(t, s).Check(), want)
}

func TestCheckUnknownStatus(t *testing.T) {
	s := checkStore(t)
	path := filepath.Join(s.Dir, "phase-one", "b-task.md")
	writeFile(t, path, checkTaskSrc("b-task", "nope", ""))
	want := path + `: status: invalid value "nope"`
	assertFindings(t, reload(t, s).Check(), want)
}

func TestCheckUnknownPriority(t *testing.T) {
	s := checkStore(t)
	path := filepath.Join(s.Dir, "phase-one", "b-task.md")
	writeFile(t, path, strings.Replace(checkTaskSrc("b-task", "todo", ""), "priority: 2", "priority: 9", 1))
	want := path + `: priority: invalid value "9"`
	assertFindings(t, reload(t, s).Check(), want)
}

// The loader checks the id against the file name, so the finding arrives with the parse error.
func TestCheckIDDiffersFromFileName(t *testing.T) {
	s := checkStore(t)
	path := filepath.Join(s.Dir, "phase-one", "other.md")
	writeFile(t, path, checkTaskSrc("a-todo", "todo", ""))
	want := path + `: id: "a-todo" does not match the file name "other"`
	assertFindings(t, reload(t, s).Check(), want)
}

func TestCheckDuplicateID(t *testing.T) {
	s := checkStore(t)
	mkdirAll(t, filepath.Join(s.Dir, "phase-two"))
	writeFile(t, filepath.Join(s.Dir, "phase-two", "index.md"), checkGroupIndex)
	first := filepath.Join(s.Dir, "phase-one", "a-todo.md")
	second := filepath.Join(s.Dir, "phase-two", "a-todo.md")
	writeFile(t, second, checkTaskSrc("a-todo", "todo", ""))
	s = reload(t, s)
	refreshAll(t, s)
	assertFindings(t, reload(t, s).Check(),
		first+`: duplicate id "a-todo"`,
		second+`: duplicate id "a-todo"`,
	)
}

func TestCheckDependencies(t *testing.T) {
	s := checkStore(t)
	missing := filepath.Join(s.Dir, "phase-one", "b-task.md")
	self := filepath.Join(s.Dir, "phase-one", "c-task.md")
	writeFile(t, missing, checkTaskSrc("b-task", "todo", "[ghost]"))
	writeFile(t, self, checkTaskSrc("c-task", "todo", "[c-task]"))
	s = reload(t, s)
	refreshAll(t, s)
	assertFindings(t, reload(t, s).Check(),
		missing+`: dependency "ghost" does not exist`,
		self+`: self-dependency`,
	)
}

func TestCheckDependencyCycle(t *testing.T) {
	s := checkStore(t)
	writeFile(t, filepath.Join(s.Dir, "phase-one", "b-task.md"), checkTaskSrc("b-task", "todo", "[c-task]"))
	writeFile(t, filepath.Join(s.Dir, "phase-one", "c-task.md"), checkTaskSrc("c-task", "todo", "[b-task]"))
	s = reload(t, s)
	refreshAll(t, s)
	path := filepath.Join(s.Dir, "phase-one", "b-task.md")
	assertFindings(t, reload(t, s).Check(), path+": dependency cycle: b-task -> c-task -> b-task")
}

func TestCheckGroupBlockerOnADoneGroup(t *testing.T) {
	s := checkStore(t)
	path := filepath.Join(s.Dir, "phase-one", "index.md")
	writeFile(t, path, checkGroupIndexWith("done", "- [ ] a criterion\n- [x] another\n"))
	s = reload(t, s)
	refreshAll(t, s)
	assertFindings(t, reload(t, s).Check(),
		path+": 1 exit criterion unchecked",
		path+": 1 task open (a-todo)",
		path+": no exit review; run atm group review phase-one",
	)
}

func TestCheckDoneGroupWithAFailedReview(t *testing.T) {
	s := checkStore(t)
	path := filepath.Join(s.Dir, "phase-one", "index.md")
	writeFile(t, path, checkGroupIndexWith("done", "- [x] a criterion\n"))
	writeFile(t, filepath.Join(s.Dir, "phase-one", "a-todo.md"), checkTaskSrc("a-todo", "done", ""))
	writeFile(t, filepath.Join(s.Dir, "phase-one", "phase-one-exit-review.md"),
		checkTaskSrc("phase-one-exit-review", "todo", ""))
	s = reload(t, s)
	refreshAll(t, s)
	// The review task is open itself, so it is both a task blocker and the review blocker.
	assertFindings(t, reload(t, s).Check(),
		path+": 1 task open (phase-one-exit-review)",
		path+": newest exit review phase-one-exit-review is todo",
	)
}

func TestCheckDoneGroupWithAClosedReview(t *testing.T) {
	s := checkStore(t)
	path := filepath.Join(s.Dir, "phase-one", "index.md")
	writeFile(t, path, checkGroupIndexWith("done", "- [x] a criterion\n"))
	writeFile(t, filepath.Join(s.Dir, "phase-one", "a-todo.md"), checkTaskSrc("a-todo", "done", ""))
	writeFile(t, filepath.Join(s.Dir, "phase-one", "phase-one-exit-review-2.md"),
		checkTaskSrc("phase-one-exit-review-2", "done", ""))
	s = reload(t, s)
	refreshAll(t, s)
	assertFindings(t, reload(t, s).Check())
}

func TestCheckGroupReadyForReview(t *testing.T) {
	s := checkStore(t)
	path := filepath.Join(s.Dir, "phase-one", "index.md")
	writeFile(t, filepath.Join(s.Dir, "phase-one", "a-todo.md"), checkTaskSrc("a-todo", "done", ""))
	s = reload(t, s)
	refreshAll(t, s)
	assertFindings(t, reload(t, s).Check(), path+": no open tasks; ready for review or close")
}

func TestCheckGroupWithoutTasksIsSilent(t *testing.T) {
	s := checkStore(t)
	mkdirAll(t, filepath.Join(s.Dir, "phase-two"))
	writeFile(t, filepath.Join(s.Dir, "phase-two", "index.md"), checkGroupIndex)
	s = reload(t, s)
	refreshAll(t, s)
	assertFindings(t, reload(t, s).Check())
}

func TestCheckDroppedGroupIsSilent(t *testing.T) {
	s := checkStore(t)
	path := filepath.Join(s.Dir, "phase-one", "index.md")
	writeFile(t, path, checkGroupIndexWith("dropped", ""))
	writeFile(t, filepath.Join(s.Dir, "phase-one", "a-todo.md"), checkTaskSrc("a-todo", "done", ""))
	s = reload(t, s)
	refreshAll(t, s)
	assertFindings(t, reload(t, s).Check())
}

func TestCheckMissingManagedBlock(t *testing.T) {
	s := checkStore(t)
	path := filepath.Join(s.Dir, "phase-one", "index.md")
	writeFile(t, path, strings.Split(checkGroupIndex, "<!--")[0])
	want := path + ": missing managed block <!-- atm:tasks -->"
	assertFindings(t, reload(t, s).Check(), want)
}

func TestCheckStaleManagedBlock(t *testing.T) {
	s := checkStore(t)
	path := filepath.Join(s.Dir, "phase-one", "index.md")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	stale := strings.Replace(string(src), "| a-todo | Task a-todo | todo |", "| a-todo | Task a-todo | done |", 1)
	if stale == string(src) {
		t.Fatalf("fixture has no task row:\n%s", src)
	}
	writeFile(t, path, stale)
	want := path + ": stale managed block <!-- atm:tasks -->; run atm index"
	assertFindings(t, reload(t, s).Check(), want)
}

func TestCheckStaleManagedBlockByOrdering(t *testing.T) {
	s := checkStore(t)
	writeFile(t, filepath.Join(s.Dir, "phase-one", "b-task.md"), checkTaskSrc("b-task", "todo", ""))
	s = reload(t, s)
	refreshAll(t, s)

	path := filepath.Join(s.Dir, "phase-one", "index.md")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	first := "| a-todo | Task a-todo | todo |"
	second := "| b-task | Task b-task | todo |"
	reordered := strings.Replace(string(src), first+"\n"+second, second+"\n"+first, 1)
	if reordered == string(src) {
		t.Fatalf("fixture rows are not adjacent:\n%s", src)
	}
	writeFile(t, path, reordered)
	want := path + ": stale managed block <!-- atm:tasks -->; run atm index"
	assertFindings(t, reload(t, s).Check(), want)
}

func TestCheckBrokenManagedBlock(t *testing.T) {
	s := checkStore(t)
	path := filepath.Join(s.Dir, "phase-one", "index.md")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, strings.Replace(string(src), "<!-- /atm:tasks -->", "", 1))
	want := path + `: "<!-- atm:tasks -->" without its closing marker`
	assertFindings(t, reload(t, s).Check(), want)
}

func TestCloseBlockers(t *testing.T) {
	s := checkStore(t)
	path := filepath.Join(s.Dir, "phase-one", "index.md")
	writeFile(t, path, checkGroupIndexWith("done", "- [x] a criterion\n"))
	writeFile(t, filepath.Join(s.Dir, "phase-one", "a-todo.md"), checkTaskSrc("a-todo", "done", ""))
	writeFile(t, filepath.Join(s.Dir, "phase-one", "phase-one-exit-review.md"),
		checkTaskSrc("phase-one-exit-review", "done", ""))
	s = reload(t, s)
	refreshAll(t, s)
	s = reload(t, s)
	g := s.Group("phase-one")
	if blockers := s.CloseBlockers(g); len(blockers) != 0 {
		t.Fatalf("blockers = %v, want none", blockers)
	}

	// The same predicate, one open task later: `group close` and Check read the same answer.
	writeFile(t, filepath.Join(s.Dir, "phase-one", "b-task.md"), checkTaskSrc("b-task", "todo", ""))
	s = reload(t, s)
	refreshAll(t, s)
	s = reload(t, s)
	g = s.Group("phase-one")
	if blockers := s.CloseBlockers(g); !equalStrings(blockers, []string{"1 task open (b-task)"}) {
		t.Errorf("blockers = %v, want the open task", blockers)
	}
	path = g.Path
	assertFindings(t, s.Check(), path+": 1 task open (b-task)")
}

func TestCheckDoneTaskWithUncheckedAcceptance(t *testing.T) {
	s := checkStore(t)
	writeFile(t, filepath.Join(s.Dir, "phase-one", "index.md"), checkGroupIndexWith("dropped", ""))
	writeFile(t, filepath.Join(s.Dir, "phase-one", "a-todo.md"),
		acceptanceTaskSrc("a-todo", "done", "- [x] one\n- [ ] another\n- [ ] a third\n"))
	s = reload(t, s)
	refreshAll(t, s)
	path := filepath.Join(s.Dir, "phase-one", "a-todo.md")
	// A verdict recorded on a done task before its evidence exists is a finding, the same way a
	// group cannot close over unchecked exit criteria.
	assertFindings(t, reload(t, s).Check(), path+": done with 2 unchecked acceptance criteria")
}

func TestCheckCheckedAcceptanceIsClean(t *testing.T) {
	s := checkStore(t)
	writeFile(t, filepath.Join(s.Dir, "phase-one", "index.md"), checkGroupIndexWith("dropped", ""))
	writeFile(t, filepath.Join(s.Dir, "phase-one", "a-todo.md"),
		acceptanceTaskSrc("a-todo", "done", "- [x] one\n- [X] another\n"))
	s = reload(t, s)
	refreshAll(t, s)
	assertFindings(t, reload(t, s).Check())
}

func TestCheckDroppedTaskWithUncheckedAcceptanceIsSilent(t *testing.T) {
	s := checkStore(t)
	writeFile(t, filepath.Join(s.Dir, "phase-one", "index.md"), checkGroupIndexWith("dropped", ""))
	writeFile(t, filepath.Join(s.Dir, "phase-one", "a-todo.md"),
		acceptanceTaskSrc("a-todo", "dropped", "- [ ] one\n"))
	s = reload(t, s)
	refreshAll(t, s)
	assertFindings(t, reload(t, s).Check())
}

func TestCheckSeveralFindings(t *testing.T) {
	s := checkStore(t)
	mkdirAll(t, filepath.Join(s.Dir, "phase-two"))
	bad := filepath.Join(s.Dir, "phase-one", "b-task.md")
	writeFile(t, bad, checkTaskSrc("b-task", "todo", "[ghost]"))
	// Findings are sorted by path, then message: a task path sorts before a group path here.
	want := []string{
		bad + `: dependency "ghost" does not exist`,
		filepath.Join(s.Dir, "phase-two", "index.md") + ": missing; every directory under .tasks is a group",
	}
	s = reload(t, s)
	refreshAll(t, s)
	assertFindings(t, reload(t, s).Check(), want...)
}

// acceptanceTaskSrc is checkTaskSrc with an Acceptance section: the boxes a verdict has to earn.
func acceptanceTaskSrc(id, status, boxes string) string {
	src := checkTaskSrc(id, status, "")
	body := "## Context\n\nBody.\n\n## Acceptance\n\n" + boxes
	return strings.Replace(src, "## Context\n\nBody.\n", body, 1)
}

// checkGroupIndexWith is checkGroupIndex with another status and an exit criterion section.
func checkGroupIndexWith(status, criteria string) string {
	body := "# Phase one\n"
	if criteria != "" {
		body += "\n## Exit criteria\n\n" + criteria
	}
	return `---
kind: phase
status: ` + status + `
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T11:50:01Z
---

` + body
}

func TestCriteriaSectionKeepsWrappedLines(t *testing.T) {
	body := "## Exit criteria\n\n" +
		"- [ ] every command is tested with a temporary\n      directory and an injected clock\n" +
		"- [x] clean\n\nAfter the list, prose is not a criterion.\n"
	criteria, unchecked, found := criteriaSection(body)
	want := []string{"every command is tested with a temporary directory and an injected clock", "clean"}
	if !found || unchecked != 1 {
		t.Fatalf("criteriaSection = %v/%d/%v, want 2 criteria, 1 unchecked, found", criteria, unchecked, found)
	}
	if !equalStrings(criteria, want) {
		t.Errorf("criteriaSection = %v, want %v", criteria, want)
	}
}

func TestCriteriaSection(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		want        int
		wantFound   bool
		wantCriteri int
	}{
		{"none", "# Group\n", 0, false, 0},
		{"all checked", "## Exit criteria\n\n- [x] one\n- [X] two\n", 0, true, 2},
		{"one open", "## Exit criteria\n\n- [ ] one\n- [x] two\n", 1, true, 2},
		{"case insensitive heading", "## exit CRITERIA\n\n- [ ] one\n", 1, true, 1},
		{"other prose ignored", "## Goal\n\n- [ ] not a criterion\n", 0, false, 0},
		{"section ends at a heading", "## Exit criteria\n\n- [ ] one\n\n## Tasks\n\n- [ ] not a criterion\n", 1, true, 1},
		{"fenced code ignored", "## Exit criteria\n\n```\n- [ ] inside a fence\n```\n\n- [ ] outside\n", 1, true, 1},
		{"empty section", "## Exit criteria\n\n## Tasks\n", 0, true, 0},
		{"indented prose after a blank line", "## Exit criteria\n\n- [ ] one\n\n   prose\n", 1, true, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			criteria, unchecked, found := criteriaSection(tt.body)
			if unchecked != tt.want || found != tt.wantFound || len(criteria) != tt.wantCriteri {
				t.Errorf("criteriaSection = %v/%d/%v, want %d/%d/%v", criteria, unchecked, found, tt.wantCriteri, tt.want, tt.wantFound)
			}
		})
	}
}
