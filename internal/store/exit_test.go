package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// exitStore is checkStore with a group that has exit criteria and one done task: the fixture the
// review and close rules are exercised on. Managed blocks are current.
func exitStore(t *testing.T) *Store {
	t.Helper()
	dir := filepath.Join(t.TempDir(), ".tasks")
	writeFile(t, filepath.Join(dir, "index.md"), checkProjectIndex)
	writeFile(t, filepath.Join(dir, "phase-one", "index.md"),
		checkGroupIndexWith("active", "- [x] one criterion\n- [x] another\n"))
	writeFile(t, filepath.Join(dir, "phase-one", "a-task.md"), checkTaskSrc("a-task", "done", ""))
	s := mustLoad(t, dir)
	refreshAll(t, s)
	return mustLoad(t, dir)
}

var exitNow = time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC)

func TestReviewGroupCreatesTheFirstReview(t *testing.T) {
	s := exitStore(t)
	task, err := s.ReviewGroup("phase-one", exitNow)
	if err != nil {
		t.Fatalf("ReviewGroup: %v", err)
	}
	if task.ID != "phase-one-exit-review" {
		t.Errorf("id = %q, want phase-one-exit-review", task.ID)
	}
	if task.Group != "phase-one" {
		t.Errorf("group = %q, want phase-one", task.Group)
	}
	if task.Status != StatusReview || task.Priority != PriorityHigh {
		t.Errorf("status/priority = %q/%d, want review/%d", task.Status, task.Priority, PriorityHigh)
	}
	if len(task.Tags) != 0 {
		t.Errorf("tags = %v, want none: the status says review", task.Tags)
	}
	if !task.Created.Equal(exitNow) || !task.Updated.Equal(exitNow) {
		t.Errorf("timestamps = %v/%v, want the injected clock", task.Created, task.Updated)
	}

	// Every other task in the group is a dependency, so next offers the review last.
	var deps []string
	for _, other := range s.TasksIn("phase-one") {
		if other.ID != task.ID {
			deps = append(deps, other.ID)
		}
	}
	if !equalStrings(task.Deps, deps) {
		t.Errorf("deps = %v, want %v", task.Deps, deps)
	}

	for _, want := range []string{
		"## Context",
		"tasks_group_close",
		"atm group close phase-one",
		"Do not fix code in this task",
		"## Criteria",
		"one criterion",
		"another",
		"| criterion | evidence | verdict |",
		"## Verdict",
		"GREEN",
		"BLOCKED",
	} {
		if !strings.Contains(task.Body, want) {
			t.Errorf("review body does not contain %q:\n%s", want, task.Body)
		}
	}
	if findings := reload(t, s).Check(); len(findings) != 0 {
		t.Errorf("store after review has findings: %v", findings)
	}
}

func TestReviewGroupNumbersAndRefusesWhileOpen(t *testing.T) {
	s := exitStore(t)
	first, err := s.ReviewGroup("phase-one", exitNow)
	if err != nil {
		t.Fatalf("ReviewGroup: %v", err)
	}
	_, err = s.ReviewGroup("phase-one", exitNow)
	var conflict *Conflict
	if !errors.As(err, &conflict) {
		t.Fatalf("second review: err = %v, want a Conflict", err)
	}
	if !strings.Contains(err.Error(), first.ID) {
		t.Errorf("refusal does not name %s: %v", first.ID, err)
	}

	first.Status = StatusDone
	if err := reload(t, s).SaveTask(first); err != nil {
		t.Fatalf("close the first review: %v", err)
	}
	s = reload(t, s)

	// A review that is still waiting for its verdict is open: the next one has to wait too.
	first.Status = StatusReview
	if err := s.SaveTask(first); err != nil {
		t.Fatalf("reopen the first review: %v", err)
	}
	s = reload(t, s)
	if _, err := s.ReviewGroup("phase-one", exitNow); !errors.As(err, new(*Conflict)) {
		t.Fatalf("review while the first waits for a verdict: err = %v, want a Conflict", err)
	}
	first.Status = StatusDone
	if err := s.SaveTask(first); err != nil {
		t.Fatalf("close the first review: %v", err)
	}
	s = reload(t, s)

	// A failed review leaves fix tasks behind; the next review depends on them.
	writeFile(t, filepath.Join(s.Dir, "phase-one", "b-fix.md"), checkTaskSrc("b-fix", "done", ""))
	s = reload(t, s)
	refreshAll(t, s)
	s = reload(t, s)

	second, err := s.ReviewGroup("phase-one", exitNow)
	if err != nil {
		t.Fatalf("second review after the first: %v", err)
	}
	if second.ID != "phase-one-exit-review-2" {
		t.Errorf("id = %q, want phase-one-exit-review-2", second.ID)
	}
	if !equalStrings(second.Deps, []string{"a-task", "b-fix", "phase-one-exit-review"}) {
		t.Errorf("deps = %v, want every other task", second.Deps)
	}

	second.Status = StatusDone
	if err := reload(t, s).SaveTask(second); err != nil {
		t.Fatalf("close the second review: %v", err)
	}
	s = reload(t, s)
	third, err := s.ReviewGroup("phase-one", exitNow)
	if err != nil {
		t.Fatalf("third review: %v", err)
	}
	if third.ID != "phase-one-exit-review-3" {
		t.Errorf("id = %q, want phase-one-exit-review-3", third.ID)
	}
}

func TestReviewGroupNamesAMissingGroupAndTheRoot(t *testing.T) {
	s := exitStore(t)
	if _, err := s.ReviewGroup("nope", exitNow); !errors.As(err, new(*NotFound)) {
		t.Errorf("unknown group: err = %v, want a NotFound", err)
	}
	var conflict *Conflict
	if _, err := s.ReviewGroup("", exitNow); !errors.As(err, &conflict) {
		t.Errorf("the project root: err = %v, want a Conflict", err)
	}
}

func TestReviewGroupRefusesAClosedGroup(t *testing.T) {
	s := exitStore(t)
	writeFile(t, filepath.Join(s.Dir, "phase-one", "a-task.md"), checkTaskSrc("a-task", "done", ""))
	writeFile(t, filepath.Join(s.Dir, "phase-one", "phase-one-exit-review.md"),
		checkTaskSrc("phase-one-exit-review", "done", ""))
	s = reload(t, s)
	refreshAll(t, s)
	s = reload(t, s)
	if _, err := s.CloseGroup("phase-one", exitNow); err != nil {
		t.Fatalf("CloseGroup: %v", err)
	}

	var conflict *Conflict
	if _, err := reload(t, s).ReviewGroup("phase-one", exitNow); !errors.As(err, &conflict) {
		t.Errorf("err = %v, want a Conflict", err)
	}
}

func TestReviewGroupWithoutCriteriaSaysSo(t *testing.T) {
	s := groupStore(t) // phase-one has no tasks and no Exit criteria section
	task, err := s.ReviewGroup("phase-one", exitNow)
	if err != nil {
		t.Fatalf("ReviewGroup: %v", err)
	}
	if !strings.Contains(task.Body, "no `## Exit criteria` section") {
		t.Errorf("body does not name the missing section:\n%s", task.Body)
	}
}

func TestReviewGroupCopiesWrappedCriteria(t *testing.T) {
	s := groupStore(t)
	writeFile(t, filepath.Join(s.Dir, "phase-one", "index.md"),
		checkGroupIndexWith("active", "- [ ] long criterion that\n      wraps onto a second line\n"))
	s = reload(t, s)
	task, err := s.ReviewGroup("phase-one", exitNow)
	if err != nil {
		t.Fatalf("ReviewGroup: %v", err)
	}
	if !strings.Contains(task.Body, "long criterion that wraps onto a second line") {
		t.Errorf("body cut the wrapped criterion:\n%s", task.Body)
	}
}

func TestCloseGroupClosesACleanGroup(t *testing.T) {
	s := exitStore(t)
	writeFile(t, filepath.Join(s.Dir, "phase-one", "a-task.md"), checkTaskSrc("a-task", "done", ""))
	writeFile(t, filepath.Join(s.Dir, "phase-one", "phase-one-exit-review.md"),
		checkTaskSrc("phase-one-exit-review", "done", ""))
	s = reload(t, s)
	refreshAll(t, s)
	s = reload(t, s)

	g, err := s.CloseGroup("phase-one", exitNow)
	if err != nil {
		t.Fatalf("CloseGroup: %v", err)
	}
	if g.Status != GroupDone {
		t.Errorf("status = %q, want done", g.Status)
	}
	if !g.Updated.Equal(exitNow) {
		t.Errorf("updated = %v, want the injected clock", g.Updated)
	}

	onDisk := reload(t, s)
	if got := onDisk.Group("phase-one"); got.Status != GroupDone {
		t.Errorf("file status = %q, want done", got.Status)
	}
	if findings := onDisk.Check(); len(findings) != 0 {
		t.Errorf("closed group has findings: %v", findings)
	}
	root, err := os.ReadFile(filepath.Join(s.Dir, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(root), "| phase-one | phase | done | 2 | 2 |") {
		t.Errorf("parent index does not show the group done:\n%s", root)
	}
}

func TestCloseGroupRefusesAndWritesNothing(t *testing.T) {
	tests := []struct {
		name     string
		status   string
		criteria string
		tasks    []string // id/status pairs after a-task
		blocker  string
	}{
		{
			name:     "open task",
			status:   "active",
			criteria: "- [x] a criterion\n",
			tasks:    []string{"b-task", "todo"},
			blocker:  "1 task open (b-task)",
		},
		{
			name:     "no exit review",
			status:   "active",
			criteria: "- [x] a criterion\n",
			blocker:  "no exit review; run atm group review phase-one",
		},
		{
			name:     "open exit review",
			status:   "active",
			criteria: "- [x] a criterion\n",
			tasks:    []string{"phase-one-exit-review", "doing"},
			blocker:  "newest exit review phase-one-exit-review is doing",
		},
		{
			name:     "exit review waiting for a verdict",
			status:   "active",
			criteria: "- [x] a criterion\n",
			tasks:    []string{"phase-one-exit-review", "review"},
			blocker:  "1 task open (phase-one-exit-review)",
		},
		{
			name:     "unchecked criteria",
			status:   "active",
			criteria: "- [ ] a criterion\n- [ ] another\n",
			tasks:    []string{"phase-one-exit-review", "done"},
			blocker:  "2 exit criteria unchecked",
		},
		{
			name:     "no exit criteria",
			status:   "active",
			criteria: "",
			tasks:    []string{"phase-one-exit-review", "done"},
			blocker:  "no exit criteria; nothing to verify",
		},
		{
			name:     "already done",
			status:   "done",
			criteria: "- [x] a criterion\n",
			tasks:    []string{"phase-one-exit-review", "done"},
			blocker:  `group "phase-one" is already done`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), ".tasks")
			writeFile(t, filepath.Join(dir, "index.md"), checkProjectIndex)
			indexPath := filepath.Join(dir, "phase-one", "index.md")
			writeFile(t, indexPath, checkGroupIndexWith(tt.status, tt.criteria))
			writeFile(t, filepath.Join(dir, "phase-one", "a-task.md"), checkTaskSrc("a-task", "done", ""))
			for i := 0; i+1 < len(tt.tasks); i += 2 {
				writeFile(t, filepath.Join(dir, "phase-one", tt.tasks[i]+".md"),
					checkTaskSrc(tt.tasks[i], tt.tasks[i+1], ""))
			}
			s := mustLoad(t, dir)
			refreshAll(t, s)
			s = reload(t, s)
			before, err := os.ReadFile(indexPath)
			if err != nil {
				t.Fatal(err)
			}

			_, err = s.CloseGroup("phase-one", exitNow)
			if err == nil {
				t.Fatal("CloseGroup succeeded, want a refusal")
			}
			var conflict *Conflict
			if !errors.As(err, &conflict) {
				t.Fatalf("err = %v, want a Conflict", err)
			}
			if !strings.Contains(err.Error(), tt.blocker) {
				t.Errorf("err = %v, want it to name %q", err, tt.blocker)
			}
			after, err := os.ReadFile(indexPath)
			if err != nil {
				t.Fatal(err)
			}
			if string(after) != string(before) {
				t.Error("a refused close wrote the index")
			}
		})
	}
}

func TestReviewGroupRefusesATakenReviewID(t *testing.T) {
	s := groupStore(t)
	if _, err := s.CreateGroup("sprint-1", "sprint", "", "phase-one", 0, groupNow); err != nil {
		t.Fatalf("CreateGroup: %v", err)
	}
	// The flattened prefix of phase-one/sprint-1 is the id a top-level task already holds.
	writeFile(t, filepath.Join(s.Dir, "phase-one-sprint-1-exit-review.md"),
		checkTaskSrc("phase-one-sprint-1-exit-review", "done", ""))
	s = reload(t, s)
	refreshAll(t, s)
	s = reload(t, s)
	var conflict *Conflict
	review, err := s.ReviewGroup("phase-one/sprint-1", exitNow)
	if !errors.As(err, &conflict) {
		t.Fatalf("review = %v, err = %v, want a Conflict", review, err)
	}
	if !strings.Contains(err.Error(), "phase-one-sprint-1-exit-review") {
		t.Errorf("refusal does not name the taken id: %v", err)
	}
}

func TestCloseGroupRefusesTheRoot(t *testing.T) {
	s := exitStore(t)
	var conflict *Conflict
	if _, err := s.CloseGroup("", exitNow); !errors.As(err, &conflict) {
		t.Errorf("err = %v, want a Conflict", err)
	}
}

// TestCloseBlockersAndCheckAgree walks the same refusal through both directions: CloseBlockers
// answers close, Check answers a group whose status was set to done by hand, and the two must
// name the same reason.
func TestCloseBlockersAndCheckAgree(t *testing.T) {
	tests := []struct {
		name     string
		criteria string
		tasks    []string
		blocker  string
	}{
		{"open task", "- [x] a criterion\n", []string{"b-task", "todo", "phase-one-exit-review", "done"}, "1 task open (b-task)"},
		{"no review", "- [x] a criterion\n", nil, "no exit review; run atm group review phase-one"},
		{"unchecked criteria", "- [ ] a criterion\n", []string{"phase-one-exit-review", "done"}, "1 exit criterion unchecked"},
		{"no criteria", "", []string{"phase-one-exit-review", "done"}, "no exit criteria; nothing to verify"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), ".tasks")
			writeFile(t, filepath.Join(dir, "index.md"), checkProjectIndex)
			writeFile(t, filepath.Join(dir, "phase-one", "index.md"), checkGroupIndexWith("done", tt.criteria))
			writeFile(t, filepath.Join(dir, "phase-one", "a-task.md"), checkTaskSrc("a-task", "done", ""))
			for i := 0; i+1 < len(tt.tasks); i += 2 {
				writeFile(t, filepath.Join(dir, "phase-one", tt.tasks[i]+".md"),
					checkTaskSrc(tt.tasks[i], tt.tasks[i+1], ""))
			}
			s := mustLoad(t, dir)
			refreshAll(t, s)
			s = reload(t, s)

			g := s.Group("phase-one")
			if blockers := s.CloseBlockers(g); !equalStrings(blockers, []string{tt.blocker}) {
				t.Errorf("CloseBlockers = %v, want [%s]", blockers, tt.blocker)
			}
			assertFindings(t, s.Check(), g.Path+": "+tt.blocker)
		})
	}
}
