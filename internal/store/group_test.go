package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// groupStore is a store with a project root and one group, without managed blocks: CreateGroup
// refreshes the parent, so the fixture does not need them until then.
func groupStore(t *testing.T) *Store {
	t.Helper()
	dir := filepath.Join(t.TempDir(), ".tasks")
	writeFile(t, filepath.Join(dir, "index.md"), checkProjectIndex)
	writeFile(t, filepath.Join(dir, "phase-one", "index.md"), checkGroupIndex)
	return mustLoad(t, dir)
}

var groupNow = time.Date(2026, 12, 4, 20, 0, 0, 0, time.UTC)

func TestCreateGroupAtTheRoot(t *testing.T) {
	s := groupStore(t)
	g, err := s.CreateGroup("phase-two", "phase", "", "", 2, groupNow)
	if err != nil {
		t.Fatalf("CreateGroup: %v", err)
	}

	want := filepath.Join(s.Dir, "phase-two", "index.md")
	if g.Path != want || g.Dir != "phase-two" || g.Name != "phase-two" {
		t.Errorf("group = %+v, want name/dir/path phase-two", g)
	}
	if g.Kind != "phase" || g.Status != GroupPlanned || g.Order != 2 {
		t.Errorf("kind/status/order = %q/%q/%d, want phase/planned/2", g.Kind, g.Status, g.Order)
	}
	if !g.Created.Equal(groupNow) || !g.Updated.Equal(groupNow) {
		t.Errorf("timestamps = %v/%v, want the injected clock", g.Created, g.Updated)
	}

	src, err := os.ReadFile(want)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(src)
	if !strings.Contains(doc, "kind: phase\n") || !strings.Contains(doc, "status: planned\n") ||
		!strings.Contains(doc, "order: 2\n") {
		t.Errorf("frontmatter is not the group one:\n%s", doc)
	}
	if !strings.Contains(doc, "\n# phase-two\n") {
		t.Errorf("no H1 from the name:\n%s", doc)
	}
	for _, block := range []string{"<!-- atm:tasks -->", "<!-- /atm:tasks -->", "<!-- atm:groups -->", "<!-- /atm:groups -->"} {
		if !strings.Contains(doc, block) {
			t.Errorf("missing %s:\n%s", block, doc)
		}
	}

	if got := s.Group("phase-two"); got != g {
		t.Error("the new group is not in the model")
	}
	rerendered, err := os.ReadFile(filepath.Join(s.Dir, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rerendered), "| phase-two | phase | planned | 0 | 0 |") {
		t.Errorf("parent index does not list the new group:\n%s", rerendered)
	}
	if findings := mustLoad(t, s.Dir).Check(); len(findings) != 0 {
		t.Errorf("store after create has findings: %v", findings)
	}
}

func TestCreateGroupTitleAndNesting(t *testing.T) {
	s := groupStore(t)
	g, err := s.CreateGroup("sprint-1", "sprint", "Sprint one", "phase-one", 0, groupNow)
	if err != nil {
		t.Fatalf("CreateGroup: %v", err)
	}
	if g.Dir != "phase-one/sprint-1" {
		t.Errorf("dir = %q, want the nested directory", g.Dir)
	}
	src, err := os.ReadFile(g.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "\n# Sprint one\n") {
		t.Errorf("H1 is not the title:\n%s", src)
	}
	parent, err := os.ReadFile(filepath.Join(s.Dir, "phase-one", "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(parent), "| sprint-1 | sprint | planned | 0 | 0 |") {
		t.Errorf("parent index does not list the child:\n%s", parent)
	}
	root, err := os.ReadFile(filepath.Join(s.Dir, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(root), "sprint-1") {
		t.Errorf("the root index lists a group that is not its child:\n%s", root)
	}
}

func TestCreateGroupRefusesATakenName(t *testing.T) {
	s := groupStore(t)
	_, err := s.CreateGroup("phase-one", "phase", "", "", 0, groupNow)
	var conflict *Conflict
	if !errors.As(err, &conflict) {
		t.Fatalf("err = %v, want a Conflict", err)
	}
}

func TestCreateGroupRefusesAnUnknownParent(t *testing.T) {
	s := groupStore(t)
	_, err := s.CreateGroup("sprint-1", "sprint", "", "nope", 0, groupNow)
	var missing *NotFound
	if !errors.As(err, &missing) {
		t.Fatalf("err = %v, want a NotFound", err)
	}
}

func TestCreateGroupRefusesANonSlug(t *testing.T) {
	s := groupStore(t)
	for _, tc := range []struct{ name, kind string }{
		{"Phase Two", "phase"},
		{"", "phase"},
		{"phase-two", "Phase Two"},
	} {
		if _, err := s.CreateGroup(tc.name, tc.kind, "", "", 0, groupNow); err == nil {
			t.Errorf("CreateGroup(%q, %q) succeeded, want an error", tc.name, tc.kind)
		}
	}
}

func pstr(s string) *string { return &s }
func pint(i int) *int       { return &i }

// groupDoc reads the file a group lives in.
func groupDoc(t *testing.T, g *Group) string {
	t.Helper()
	src, err := os.ReadFile(g.Path)
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}

func TestUpdateGroupTitle(t *testing.T) {
	s := groupStore(t)
	g := s.Group("phase-one")

	updated, err := s.UpdateGroup("phase-one", GroupUpdate{Title: pstr("Phase one, renamed")}, groupNow)
	if err != nil {
		t.Fatalf("UpdateGroup: %v", err)
	}
	if updated.Title != "Phase one, renamed" {
		t.Errorf("title = %q, want the new H1", updated.Title)
	}
	doc := groupDoc(t, g)
	if !strings.Contains(doc, "\n# Phase one, renamed\n") {
		t.Errorf("no new H1:\n%s", doc)
	}
	if strings.Contains(doc, "# Phase one\n") {
		t.Errorf("the old H1 survived:\n%s", doc)
	}
	for _, want := range []string{"kind: phase\n", "status: active\n", "updated: 2026-12-04T20:00:00Z\n"} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %q:\n%s", want, doc)
		}
	}
	updated, err = s.UpdateGroup("phase-one", GroupUpdate{Title: pstr("  Padded  ")}, groupNow)
	if err != nil {
		t.Fatalf("UpdateGroup: %v", err)
	}
	if updated.Title != "Padded" {
		t.Errorf("title = %q, want the padded title trimmed", updated.Title)
	}
	if doc := groupDoc(t, g); !strings.Contains(doc, "\n# Padded\n") {
		t.Errorf("the file and the answer disagree about the title:\n%s", doc)
	}

	if findings := mustLoad(t, s.Dir).Check(); len(findings) != 0 {
		t.Errorf("store after update has findings: %v", findings)
	}
}

func TestUpdateGroupOrder(t *testing.T) {
	s := groupStore(t)
	if _, err := s.CreateGroup("phase-two", "phase", "", "", 2, groupNow); err != nil {
		t.Fatalf("CreateGroup: %v", err)
	}
	s = mustLoad(t, s.Dir)
	g := s.Group("phase-one")
	root := filepath.Join(s.Dir, "index.md")

	updated, err := s.UpdateGroup("phase-one", GroupUpdate{Order: pint(7)}, groupNow)
	if err != nil {
		t.Fatalf("UpdateGroup: %v", err)
	}
	if updated.Order != 7 {
		t.Errorf("order = %d, want 7", updated.Order)
	}
	doc := groupDoc(t, g)
	if !strings.Contains(doc, "order: 7\n") {
		t.Errorf("frontmatter has no new order:\n%s", doc)
	}
	if !strings.Contains(doc, "# Phase one\n") {
		t.Errorf("the title changed with the order:\n%s", doc)
	}
	parent, err := os.ReadFile(root)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Index(string(parent), "| phase-two |") > strings.Index(string(parent), "| phase-one |") {
		t.Errorf("the parent table did not re-sort by the new order:\n%s", parent)
	}
}

func TestUpdateGroupBody(t *testing.T) {
	s := groupStore(t)
	if _, err := s.CreateGroup("phase-two", "phase", "", "", 2, groupNow); err != nil {
		t.Fatalf("CreateGroup: %v", err)
	}
	g := s.Group("phase-two")
	body := "\n# Body title\n\n## Scope\n\nA paragraph with a pipe | in it.\n\nSome prose above where the blocks were.\n"

	updated, err := s.UpdateGroup("phase-two", GroupUpdate{Body: pstr(body)}, groupNow)
	if err != nil {
		t.Fatalf("UpdateGroup: %v", err)
	}
	if updated.Title != "Body title" {
		t.Errorf("title = %q, want it read back from the body's H1", updated.Title)
	}
	doc := groupDoc(t, g)
	for _, want := range []string{"A paragraph with a pipe | in it.\n", "Some prose above where the blocks were.\n", "<!-- atm:tasks -->", "<!-- /atm:tasks -->", "<!-- atm:groups -->", "<!-- /atm:groups -->"} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %q:\n%s", want, doc)
		}
	}
}

func TestUpdateGroupRefusesABrokenBlock(t *testing.T) {
	s := groupStore(t)
	if _, err := s.CreateGroup("phase-two", "phase", "", "", 2, groupNow); err != nil {
		t.Fatalf("CreateGroup: %v", err)
	}
	g := s.Group("phase-two")
	before := groupDoc(t, g)

	_, err := s.UpdateGroup("phase-two", GroupUpdate{Body: pstr("\n# Title\n\n<!-- atm:tasks -->\n")}, groupNow)
	if err == nil {
		t.Fatal("a body with an unclosed block was accepted")
	}
	if after := groupDoc(t, g); after != before {
		t.Error("a refused update wrote the file")
	}
}

func TestUpdateGroupTitleAndBodyAndOrder(t *testing.T) {
	s := groupStore(t)
	g := s.Group("phase-one")
	body := "\n# Ignored title\n\n## Scope\n\nKept.\n"

	updated, err := s.UpdateGroup("phase-one", GroupUpdate{
		Title: pstr("Winning title"),
		Order: pint(3),
		Body:  pstr(body),
	}, groupNow)
	if err != nil {
		t.Fatalf("UpdateGroup: %v", err)
	}
	if updated.Title != "Winning title" || updated.Order != 3 {
		t.Errorf("title/order = %q/%d, want Winning title/3", updated.Title, updated.Order)
	}
	doc := groupDoc(t, g)
	if !strings.Contains(doc, "\n# Winning title\n") || strings.Contains(doc, "# Ignored title\n") {
		t.Errorf("the title did not win over the body's H1:\n%s", doc)
	}
	if !strings.Contains(doc, "Kept.\n") {
		t.Errorf("the body did not survive the title rename:\n%s", doc)
	}
}

func TestUpdateGroupEmptyBody(t *testing.T) {
	s := groupStore(t)
	if _, err := s.CreateGroup("phase-two", "phase", "", "", 2, groupNow); err != nil {
		t.Fatalf("CreateGroup: %v", err)
	}
	updated, err := s.UpdateGroup("phase-two", GroupUpdate{Body: pstr("")}, groupNow)
	if err != nil {
		t.Fatalf("UpdateGroup: %v", err)
	}
	// The empty body is written as given, then the refresh re-appends the two generated blocks.
	if updated.Title != "phase-two" {
		t.Errorf("title = %q, want the name fallback", updated.Title)
	}
	doc := groupDoc(t, updated)
	for _, want := range []string{"<!-- atm:tasks -->", "<!-- /atm:tasks -->", "<!-- atm:groups -->", "<!-- /atm:groups -->"} {
		if !strings.Contains(doc, want) {
			t.Errorf("the empty body dropped %s:\n%s", want, doc)
		}
	}
	if strings.Contains(doc, "\n# ") {
		t.Errorf("an empty body grew an H1:\n%s", doc)
	}
}

func TestUpdateGroupRefuses(t *testing.T) {
	s := groupStore(t)
	g := s.Group("phase-one")
	before := groupDoc(t, g)

	_, err := s.UpdateGroup("nope", GroupUpdate{Title: pstr("x")}, groupNow)
	var missing *NotFound
	if !errors.As(err, &missing) {
		t.Errorf("unknown group: err = %v, want a NotFound", err)
	}
	for _, u := range []GroupUpdate{{}, {Title: pstr("  ")}} {
		if _, err := s.UpdateGroup("phase-one", u, groupNow); err == nil {
			t.Errorf("UpdateGroup(%+v) succeeded, want an error", u)
		}
	}
	if after := groupDoc(t, g); after != before {
		t.Error("a refused update wrote the file")
	}
}

// TestSetGroupStatusRefuses names what a status change will not do: an unknown group, the project
// root, done, and a status that is not one.
func TestSetGroupStatusRefuses(t *testing.T) {
	s := groupStore(t)
	if _, err := s.SetGroupStatus("nope", GroupActive, groupNow); !errors.As(err, new(*NotFound)) {
		t.Errorf("unknown group: err = %v, want a NotFound", err)
	}
	if _, err := s.SetGroupStatus("", GroupActive, groupNow); err == nil {
		t.Error("the project root changed status")
	}
	if _, err := s.SetGroupStatus("phase-one", GroupDone, groupNow); err == nil ||
		!strings.Contains(err.Error(), "tasks_group_close") {
		t.Errorf("done: err = %v, want a refusal naming tasks_group_close", err)
	}
	if _, err := s.SetGroupStatus("phase-one", GroupStatus("finished"), groupNow); err == nil {
		t.Error("an unknown status was accepted")
	}
}

// TestSetGroupStatusWalksTheTransitions walks a planned group through every status a group can
// set, checking the file each time and that nothing but the status moved.
func TestSetGroupStatusWalksTheTransitions(t *testing.T) {
	s := groupStore(t)
	if _, err := s.CreateGroup("phase-two", "phase", "", "", 2, groupNow); err != nil {
		t.Fatalf("CreateGroup: %v", err)
	}
	start := *s.Group("phase-two")
	root := filepath.Join(s.Dir, "index.md")

	for i, want := range []GroupStatus{GroupActive, GroupDropped, GroupPlanned, GroupActive} {
		now := groupNow.Add(time.Duration(i+1) * time.Hour)
		g, err := s.SetGroupStatus("phase-two", want, now)
		if err != nil {
			t.Fatalf("SetGroupStatus(%s): %v", want, err)
		}
		if g.Status != want {
			t.Errorf("status = %q, want %q", g.Status, want)
		}
		if !g.Updated.Equal(now) {
			t.Errorf("updated = %v, want the injected clock", g.Updated)
		}
		if g.Title != start.Title || g.Kind != start.Kind || g.Order != start.Order ||
			!g.Created.Equal(start.Created) || g.Body != start.Body {
			t.Errorf("a status change moved another field: %+v", g)
		}

		onDisk := reload(t, s)
		if got := onDisk.Group("phase-two"); got.Status != want {
			t.Errorf("file status = %q, want %q", got.Status, want)
		}
		if findings := onDisk.Check(); len(findings) != 0 {
			t.Errorf("store after %s has findings: %v", want, findings)
		}
		parent, err := os.ReadFile(root)
		if err != nil {
			t.Fatal(err)
		}
		if row := "| phase-two | phase | " + string(want) + " |"; !strings.Contains(string(parent), row) {
			t.Errorf("parent index does not show %q:\n%s", row, parent)
		}
	}
}

// closeableGroupStore is exitStore with the exit review already done: a group every CloseGroup
// rule accepts, so a status test can close it and reopen it.
func closeableGroupStore(t *testing.T) *Store {
	t.Helper()
	s := exitStore(t)
	writeFile(t, filepath.Join(s.Dir, "phase-one", "phase-one-exit-review.md"),
		checkTaskSrc("phase-one-exit-review", "done", ""))
	s = reload(t, s)
	refreshAll(t, s)
	return reload(t, s)
}

// TestSetGroupStatusReopensADoneGroup closes a group through its exit review, reopens it as
// active, and checks what the store says about the result: the finding for a group whose tasks
// are all closed stays, and a new open task clears it.
func TestSetGroupStatusReopensADoneGroup(t *testing.T) {
	s := closeableGroupStore(t)

	if _, err := s.CloseGroup("phase-one", exitNow); err != nil {
		t.Fatalf("CloseGroup: %v", err)
	}
	if got := reload(t, s).Group("phase-one"); got.Status != GroupDone {
		t.Fatalf("status = %q, want done", got.Status)
	}

	// A planned status after done is refused, and the refusal writes nothing.
	reopened := groupNow.Add(2 * time.Hour)
	done := reload(t, s)
	before := groupDoc(t, done.Group("phase-one"))
	_, err := done.SetGroupStatus("phase-one", GroupPlanned, reopened)
	if err == nil {
		t.Fatal("a done group was replanned")
	}
	if !strings.Contains(err.Error(), "way back is active") {
		t.Errorf("error = %v, want it to name the way back", err)
	}
	if after := groupDoc(t, done.Group("phase-one")); after != before {
		t.Error("a refused status change wrote the file")
	}

	// Reopening a done group whose tasks are all closed leaves the ready-for-review finding.
	g, err := done.SetGroupStatus("phase-one", GroupActive, reopened)
	if err != nil {
		t.Fatalf("SetGroupStatus(active): %v", err)
	}
	if g.Status != GroupActive || !g.Updated.Equal(reopened) {
		t.Errorf("reopened = %+v", g)
	}
	onDisk := reload(t, done)
	if got := onDisk.Group("phase-one"); got.Status != GroupActive {
		t.Errorf("file status = %q, want active", got.Status)
	}
	assertFindings(t, onDisk.Check(),
		filepath.Join(s.Dir, "phase-one", "index.md")+": no open tasks; ready for review or close")

	// A transition with an open task is clean: add one, drop the group, bring it back.
	writeFile(t, filepath.Join(s.Dir, "phase-one", "b-task.md"), checkTaskSrc("b-task", "todo", ""))
	onDisk = reload(t, s)
	refreshAll(t, onDisk)
	onDisk = reload(t, s)
	for _, want := range []GroupStatus{GroupDropped, GroupActive} {
		if _, err := onDisk.SetGroupStatus("phase-one", want, reopened); err != nil {
			t.Fatalf("SetGroupStatus(%s) with an open task: %v", want, err)
		}
		onDisk = reload(t, onDisk)
		if got := onDisk.Group("phase-one"); got.Status != want {
			t.Errorf("file status = %q, want %q", got.Status, want)
		}
		if findings := onDisk.Check(); len(findings) != 0 {
			t.Errorf("group %s with an open task has findings: %v", want, findings)
		}
	}
}
