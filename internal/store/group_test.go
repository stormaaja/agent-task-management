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
