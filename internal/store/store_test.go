package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const projectIndexSrc = `---
kind: project
status: active
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T13:40:00Z
---

# Demo project

<!-- atm:groups -->
| group | kind | status | tasks | done |
| --- | --- | --- | --- | --- |
<!-- /atm:groups -->
`

const projectIndexBody = `
# Demo project

<!-- atm:groups -->
| group | kind | status | tasks | done |
| --- | --- | --- | --- | --- |
<!-- /atm:groups -->
`

const sprintIndexSrc = `---
kind: sprint
status: planned
order: 2
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T11:50:01Z
---

# Sprint 1
`

// taskSrc is a minimal valid task file.
func taskSrc(id, title string) string {
	return fmt.Sprintf(`---
id: %s
title: %s
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T11:50:01Z
---

## Context

%s
`, id, title, title)
}

// storeFixture writes a .tasks tree and returns its path.
func storeFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, ".tasks")
	writeFile(t, filepath.Join(dir, "index.md"), projectIndexSrc)
	writeFile(t, filepath.Join(dir, "phase-1-mvp", "index.md"), groupIndexSrc)
	writeFile(t, filepath.Join(dir, "phase-1-mvp", "zeta.md"), taskSrc("zeta", "Zeta"))
	writeFile(t, filepath.Join(dir, "phase-1-mvp", "alpha.md"), taskSrc("alpha", "Alpha"))
	writeFile(t, filepath.Join(dir, "phase-1-mvp", "sprint-1", "index.md"), sprintIndexSrc)
	writeFile(t, filepath.Join(dir, "phase-1-mvp", "sprint-1", "beta.md"), taskSrc("beta", "Beta"))
	writeFile(t, filepath.Join(dir, "phase-1-mvp", "notes.txt"), "not a task")
	return dir
}

func TestLoad(t *testing.T) {
	dir := storeFixture(t)
	s, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(s.Findings) != 0 {
		t.Fatalf("unexpected findings: %v", s.Findings)
	}
	if s.Dir != dir {
		t.Errorf("Dir = %q, want %q", s.Dir, dir)
	}

	if s.Root == nil {
		t.Fatal("Root is nil")
	}
	if s.Root.Kind != "project" || s.Root.Title != "Demo project" {
		t.Errorf("Root = %+v, want the project index", s.Root)
	}
	if s.Root.Name != "" || s.Root.Dir != "" {
		t.Errorf("Root name/dir = %q/%q, want empty", s.Root.Name, s.Root.Dir)
	}

	var gotGroups []string
	for _, g := range s.Groups {
		gotGroups = append(gotGroups, g.Dir)
	}
	if want := []string{"phase-1-mvp", "phase-1-mvp/sprint-1"}; !equalStrings(gotGroups, want) {
		t.Errorf("group order = %v, want %v", gotGroups, want)
	}

	var gotTasks []string
	for _, task := range s.Tasks {
		gotTasks = append(gotTasks, task.ID)
	}
	if want := []string{"alpha", "beta", "zeta"}; !equalStrings(gotTasks, want) {
		t.Errorf("task order = %v, want %v", gotTasks, want)
	}
	if got := taskGroup(s, "beta"); got != "phase-1-mvp/sprint-1" {
		t.Errorf("beta group = %q", got)
	}
	if got := taskGroup(s, "alpha"); got != "phase-1-mvp" {
		t.Errorf("alpha group = %q", got)
	}

	phase := s.Group("phase-1-mvp")
	if phase == nil {
		t.Fatal("Group(phase-1-mvp) = nil")
	}
	if phase.Body != groupIndexBody {
		t.Errorf("group body changed on load:\n%q\nwant\n%q", phase.Body, groupIndexBody)
	}
	if s.Root.Body != projectIndexBody {
		t.Errorf("project body changed on load:\n%q\nwant\n%q", s.Root.Body, projectIndexBody)
	}

	if got := s.Children(""); len(got) != 1 || got[0].Dir != "phase-1-mvp" {
		t.Errorf("Children(\"\") = %v", got)
	}
	if got := s.Children("phase-1-mvp"); len(got) != 1 || got[0].Dir != "phase-1-mvp/sprint-1" {
		t.Errorf("Children(phase-1-mvp) = %v", got)
	}
	if got := s.TasksIn("phase-1-mvp"); len(got) != 2 || got[0].ID != "alpha" || got[1].ID != "zeta" {
		t.Errorf("TasksIn(phase-1-mvp) = %v", got)
	}
	if s.Task("alpha") == nil || s.Task("missing") != nil {
		t.Error("Task lookup is wrong")
	}
}

func taskGroup(s *Store, id string) string {
	if task := s.Task(id); task != nil {
		return task.Group
	}
	return ""
}

func TestLoadKeepsGoingAfterAMalformedTask(t *testing.T) {
	dir := storeFixture(t)
	writeFile(t, filepath.Join(dir, "phase-1-mvp", "broken.md"), "---\nid: broken\n---\n")

	s, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(s.Findings) != 1 {
		t.Fatalf("findings = %v, want one", s.Findings)
	}
	if want := filepath.Join(dir, "phase-1-mvp", "broken.md"); s.Findings[0].Path != want {
		t.Errorf("finding path = %q, want %q", s.Findings[0].Path, want)
	}
	if !strings.Contains(s.Findings[0].Error(), "title") {
		t.Errorf("finding = %q, want a reason", s.Findings[0].Error())
	}
	if s.Task("alpha") == nil || s.Task("beta") == nil {
		t.Error("the rest of the store did not load")
	}
}

func TestLoadKeepsGoingAfterAMalformedIndex(t *testing.T) {
	dir := storeFixture(t)
	writeFile(t, filepath.Join(dir, "no-frontmatter", "index.md"), "# Just prose\n")
	writeFile(t, filepath.Join(dir, "no-frontmatter", "task.md"), taskSrc("task", "Task"))

	s, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(s.Findings) != 1 {
		t.Fatalf("findings = %v, want one", s.Findings)
	}
	if want := filepath.Join(dir, "no-frontmatter", "index.md"); s.Findings[0].Path != want {
		t.Errorf("finding path = %q, want %q", s.Findings[0].Path, want)
	}
	if s.Task("task") == nil {
		t.Fatal("the task of the malformed group did not load")
	}
	if got := s.Task("task").Group; got != "no-frontmatter" {
		t.Errorf("task group = %q, want no-frontmatter", got)
	}
}

func TestLoadMissingStore(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("Load of a missing directory: want an error")
	}
}

func TestLoadSorts(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".tasks")
	writeFile(t, filepath.Join(dir, "index.md"), projectIndexSrc)
	// Walk order is lexical: alpha, tie-a, tie-b, zeta.
	writeFile(t, filepath.Join(dir, "zeta", "index.md"), groupIndexWithOrder("zeta", 1))
	writeFile(t, filepath.Join(dir, "alpha", "index.md"), groupIndexWithOrder("alpha", 2))
	writeFile(t, filepath.Join(dir, "tie-b", "index.md"), groupIndexWithOrder("tie-b", 0))
	writeFile(t, filepath.Join(dir, "tie-a", "index.md"), groupIndexWithOrder("tie-a", 0))
	// The name decides: "b" sorts before the task's directory "a/m" only by base name.
	writeFile(t, filepath.Join(dir, "b", "index.md"), groupIndexWithOrder("b", 0))
	writeFile(t, filepath.Join(dir, "a", "m", "index.md"), groupIndexWithOrder("m", 0))
	// Walk order is zzz then aaa; the ids sort the other way.
	writeFile(t, filepath.Join(dir, "alpha", "zzz.md"), taskSrc("zzz", "Zzz"))
	writeFile(t, filepath.Join(dir, "zeta", "aaa.md"), taskSrc("aaa", "Aaa"))

	s, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(s.Findings) != 0 {
		t.Fatalf("unexpected findings: %v", s.Findings)
	}
	var got []string
	for _, g := range s.Groups {
		got = append(got, g.Dir)
	}
	if want := []string{"b", "a/m", "tie-a", "tie-b", "zeta", "alpha"}; !equalStrings(got, want) {
		t.Errorf("group order = %v, want %v", got, want)
	}
	got = nil
	for _, task := range s.Tasks {
		got = append(got, task.ID)
	}
	if want := []string{"aaa", "zzz"}; !equalStrings(got, want) {
		t.Errorf("task order = %v, want %v", got, want)
	}
}

// groupIndexWithOrder is a group index with the given order.
func groupIndexWithOrder(title string, order int) string {
	return fmt.Sprintf(`---
kind: area
status: planned
order: %d
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T11:50:01Z
---

# %s
`, order, title)
}

func TestInit(t *testing.T) {
	now := time.Date(2026, 12, 4, 16, 0, 0, 0, time.UTC)
	dir := filepath.Join(t.TempDir(), "demo", ".tasks")

	if err := Init(dir, "Demo", now); err != nil {
		t.Fatalf("Init: %v", err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "index.md"))
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	want := `---
kind: project
status: active
created: 2026-12-04T16:00:00Z
updated: 2026-12-04T16:00:00Z
---

# Demo
`
	if string(src) != want {
		t.Errorf("Init wrote:\n%s\nwant:\n%s", src, want)
	}

	s, err := Load(dir)
	if err != nil {
		t.Fatalf("Load after Init: %v", err)
	}
	if s.Root == nil || s.Root.Kind != "project" || s.Root.Title != "Demo" {
		t.Errorf("Root = %+v", s.Root)
	}

	if err := Init(dir, "Again", now); err == nil {
		t.Fatal("second Init: want an error")
	}
	again, _ := os.ReadFile(filepath.Join(dir, "index.md"))
	if string(again) != want {
		t.Error("a failed Init changed the index")
	}
}

func TestInitTitleFallsBackToTheDirectoryName(t *testing.T) {
	now := time.Date(2026, 12, 4, 16, 0, 0, 0, time.UTC)
	dir := filepath.Join(t.TempDir(), "my-project", ".tasks")
	if err := Init(dir, "", now); err != nil {
		t.Fatalf("Init: %v", err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if s.Root == nil || s.Root.Title != "my-project" {
		t.Errorf("Root title = %q, want my-project", s.Root.Title)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestLoadIncludesHiddenGroups(t *testing.T) {
	dir := storeFixture(t)
	writeFile(t, filepath.Join(dir, ".hidden", "index.md"), groupIndexWithOrder("hidden", 0))
	writeFile(t, filepath.Join(dir, ".hidden", "draft.md"), taskSrc("draft", "Draft"))

	s, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := s.Group(".hidden"); got == nil || got.Title != "hidden" {
		t.Errorf("Group(.hidden) = %+v", got)
	}
	if got := taskGroup(s, "draft"); got != ".hidden" {
		t.Errorf("draft group = %q, want .hidden", got)
	}
}

func TestLoadIgnoresSymlinkedTasks(t *testing.T) {
	dir := storeFixture(t)
	target := filepath.Join(t.TempDir(), "target.md")
	writeFile(t, target, taskSrc("link", "Link"))
	if err := os.Symlink(target, filepath.Join(dir, "phase-1-mvp", "link.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	s, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if s.Task("link") != nil {
		t.Error("a symlinked task was loaded")
	}
	if len(s.Findings) != 0 {
		t.Errorf("unexpected findings: %v", s.Findings)
	}
}
