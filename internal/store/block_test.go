package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRenderTasksBlock(t *testing.T) {
	tasks := []*Task{
		{ID: "zeta", Title: "Zeta", Status: StatusDoing, Path: "/repo/.tasks/phase/zeta.md"},
		{ID: "alpha", Title: "Alpha | pipe", Status: StatusDone, Path: "/repo/.tasks/phase/alpha.md"},
		{ID: "middle", Title: "Middle", Status: StatusTodo},
	}
	want := `<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| alpha | Alpha \| pipe | done |
| middle | Middle | todo |
| zeta | Zeta | doing |
<!-- /atm:tasks -->
`
	if got := RenderTasksBlock(tasks); got != want {
		t.Errorf("RenderTasksBlock =\n%s\nwant\n%s", got, want)
	}
}

func TestRenderTasksBlockSortsByFileName(t *testing.T) {
	tasks := []*Task{
		{ID: "zzz", Title: "Zeta", Status: StatusTodo, Path: "/repo/.tasks/g/aaa.md"},
		{ID: "aaa", Title: "Alpha", Status: StatusTodo, Path: "/repo/.tasks/g/zzz.md"},
	}
	want := `<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| aaa | Zeta | todo |
| zzz | Alpha | todo |
<!-- /atm:tasks -->
`
	if got := RenderTasksBlock(tasks); got != want {
		t.Errorf("RenderTasksBlock =\n%s\nwant\n%s", got, want)
	}
}

func TestRenderGroupsBlock(t *testing.T) {
	groups := []*Group{
		{Name: "b", Dir: "phase-1/b", Kind: "sprint", Status: GroupActive, Order: 2},
		{Name: "a", Dir: "phase-1/a", Kind: "sprint", Status: GroupDone, Order: 1},
		{Name: "c", Dir: "phase-1/c", Kind: "sprint", Status: GroupPlanned, Order: 2},
		{Name: "d", Dir: "phase-1/d", Kind: "area", Order: 2},
	}
	counts := map[string]Counts{
		"phase-1/a": {Tasks: 3, Done: 3},
		"phase-1/b": {Tasks: 2, Done: 1},
	}
	want := `<!-- atm:groups -->
| group | kind | status | tasks | done |
| --- | --- | --- | --- | --- |
| a | sprint | done | 3 | 3 |
| b | sprint | active | 2 | 1 |
| c | sprint | planned | 0 | 0 |
| d | area | planned | 0 | 0 |
<!-- /atm:groups -->
`
	if got := RenderGroupsBlock(groups, counts); got != want {
		t.Errorf("RenderGroupsBlock =\n%s\nwant\n%s", got, want)
	}
}

// taskWithStatus is a minimal task file with an explicit status.
func taskWithStatus(id, title, status string) string {
	return fmt.Sprintf(`---
id: %s
title: %s
status: %s
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T11:50:01Z
---

Body.
`, id, title, status)
}

// indexSource is a group index whose body is body.
func indexSource(kind, status, body string) string {
	return fmt.Sprintf("---\nkind: %s\nstatus: %s\ncreated: 2026-12-04T11:50:01Z\nupdated: 2026-12-04T11:50:01Z\n---\n%s",
		kind, status, body)
}

// loadNoFindings loads the store and fails when a file did not parse.
func loadNoFindings(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(s.Findings) != 0 {
		t.Fatalf("findings: %v", s.Findings)
	}
	return s
}

// groupIndexFile writes .tasks/phase-1/index.md with src and returns the store dir and the
// index path.
func groupIndexFile(t *testing.T, src string) (dir, path string) {
	t.Helper()
	dir = t.TempDir()
	path = filepath.Join(dir, "phase-1", "index.md")
	writeFile(t, path, src)
	return dir, path
}

// groupTask writes a task into .tasks/phase-1.
func groupTask(t *testing.T, dir, id, title, status string) {
	t.Helper()
	writeFile(t, filepath.Join(dir, "phase-1", id+".md"), taskWithStatus(id, title, status))
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestRefreshIndexReplacesBlockInPlace(t *testing.T) {
	dir, path := groupIndexFile(t, indexSource("phase", "active", `
# Phase 1

Intro prose.

## Tasks

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| alpha | Stale title | todo |
<!-- /atm:tasks -->

Trailing prose after the block.

## Notes

More prose.
`))
	groupTask(t, dir, "alpha", "Alpha", "done")
	groupTask(t, dir, "beta", "Beta", "todo")

	s := loadNoFindings(t, dir)
	if wrote, err := s.RefreshIndex(s.Groups[0]); err != nil || !wrote {
		t.Fatalf("RefreshIndex = %v, %v; want a write", wrote, err)
	}

	want := indexSource("phase", "active", `
# Phase 1

Intro prose.

## Tasks

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| alpha | Alpha | done |
| beta | Beta | todo |
<!-- /atm:tasks -->

Trailing prose after the block.

## Notes

More prose.
`)
	if got := readFileString(t, path); got != want {
		t.Errorf("refreshed index =\n%s\nwant\n%s", got, want)
	}
}

func TestRefreshIndexAppendsMissingBlock(t *testing.T) {
	dir, path := groupIndexFile(t, indexSource("phase", "active", "\n# Phase 1\n\nProse only.\n"))
	groupTask(t, dir, "alpha", "Alpha", "todo")

	s := loadNoFindings(t, dir)
	if wrote, err := s.RefreshIndex(s.Groups[0]); err != nil || !wrote {
		t.Fatalf("RefreshIndex = %v, %v; want a write", wrote, err)
	}

	want := indexSource("phase", "active", `
# Phase 1

Prose only.

## Tasks

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| alpha | Alpha | todo |
<!-- /atm:tasks -->
`)
	if got := readFileString(t, path); got != want {
		t.Errorf("refreshed index =\n%s\nwant\n%s", got, want)
	}
}

func TestRefreshIndexKeepsAnExistingHeading(t *testing.T) {
	dir, path := groupIndexFile(t, indexSource("phase", "active", "\n# Phase 1\n\n## Tasks\n\nProse under the heading.\n"))
	groupTask(t, dir, "alpha", "Alpha", "todo")

	s := loadNoFindings(t, dir)
	if wrote, err := s.RefreshIndex(s.Groups[0]); err != nil || !wrote {
		t.Fatalf("RefreshIndex = %v, %v; want a write", wrote, err)
	}

	want := indexSource("phase", "active", `
# Phase 1

## Tasks

Prose under the heading.

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| alpha | Alpha | todo |
<!-- /atm:tasks -->
`)
	if got := readFileString(t, path); got != want {
		t.Errorf("refreshed index =\n%s\nwant\n%s", got, want)
	}
}

func TestRefreshIndexRendersGroups(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.md")
	writeFile(t, path, indexSource("project", "active", `
# Demo

<!-- atm:groups -->
| group | kind | status | tasks | done |
| --- | --- | --- | --- | --- |
| stale | area | planned | 9 | 9 |
<!-- /atm:groups -->
`))
	writeFile(t, filepath.Join(dir, "phase-1", "index.md"), indexSource("phase", "active", "\n# Phase 1\n"))
	writeFile(t, filepath.Join(dir, "phase-1", "alpha.md"), taskWithStatus("alpha", "Alpha", "done"))
	writeFile(t, filepath.Join(dir, "phase-1", "beta.md"), taskWithStatus("beta", "Beta", "todo"))
	writeFile(t, filepath.Join(dir, "phase-2", "index.md"), indexSource("phase", "planned", "\n# Phase 2\n"))

	s := loadNoFindings(t, dir)
	if wrote, err := s.RefreshIndex(s.Root); err != nil || !wrote {
		t.Fatalf("RefreshIndex = %v, %v; want a write", wrote, err)
	}

	want := indexSource("project", "active", `
# Demo

<!-- atm:groups -->
| group | kind | status | tasks | done |
| --- | --- | --- | --- | --- |
| phase-1 | phase | active | 2 | 1 |
| phase-2 | phase | planned | 0 | 0 |
<!-- /atm:groups -->
`)
	if got := readFileString(t, path); got != want {
		t.Errorf("refreshed index =\n%s\nwant\n%s", got, want)
	}
}

func TestRefreshIndexIsIdempotent(t *testing.T) {
	dir, path := groupIndexFile(t, indexSource("phase", "active", "\n# Phase 1\n\nProse.\n"))
	groupTask(t, dir, "alpha", "Alpha", "todo")

	s := loadNoFindings(t, dir)
	first, err := s.RefreshIndex(s.Groups[0])
	if err != nil || !first {
		t.Fatalf("first RefreshIndex = %v, %v; want a write", first, err)
	}
	once := readFileString(t, path)

	if wrote, err := s.RefreshIndex(s.Groups[0]); err != nil || wrote {
		t.Fatalf("second RefreshIndex = %v, %v; want no write", wrote, err)
	}
	if twice := readFileString(t, path); twice != once {
		t.Errorf("second refresh changed the file:\n%s\nwant\n%s", twice, once)
	}
}

func TestRefreshIndexDoesNotRewriteAnUnchangedFile(t *testing.T) {
	dir, path := groupIndexFile(t, indexSource("phase", "active", `
# Phase 1

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| alpha | Alpha | todo |
<!-- /atm:tasks -->
`))
	groupTask(t, dir, "alpha", "Alpha", "todo")

	// A stamp far in the past: a rewrite would move it to now.
	stamp := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatalf("chtimes: %v", err)
	}

	s := loadNoFindings(t, dir)
	wrote, err := s.RefreshIndex(s.Groups[0])
	if err != nil || wrote {
		t.Fatalf("RefreshIndex = %v, %v; want no write", wrote, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if !info.ModTime().Equal(stamp) {
		t.Errorf("mod time = %v, want %v: the file was rewritten", info.ModTime(), stamp)
	}
}

func TestRefreshIndexKeepsTheFileMode(t *testing.T) {
	dir, path := groupIndexFile(t, indexSource("phase", "active", "\n# Phase 1\n"))
	groupTask(t, dir, "alpha", "Alpha", "todo")
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatalf("chmod: %v", err)
	}

	s := loadNoFindings(t, dir)
	if wrote, err := s.RefreshIndex(s.Groups[0]); err != nil || !wrote {
		t.Fatalf("RefreshIndex = %v, %v; want a write", wrote, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("mode = %v, want 0600", got)
	}
}

func TestRefreshIndexKeepsCRLF(t *testing.T) {
	crlfBody := `
# Phase 1

Intro prose.

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| alpha | Stale title | todo |
<!-- /atm:tasks -->

Trailing prose.
`
	dir, path := groupIndexFile(t, strings.ReplaceAll(indexSource("phase", "active", crlfBody), "\n", "\r\n"))
	groupTask(t, dir, "alpha", "Alpha", "done")

	s := loadNoFindings(t, dir)
	if wrote, err := s.RefreshIndex(s.Groups[0]); err != nil || !wrote {
		t.Fatalf("RefreshIndex = %v, %v; want a write", wrote, err)
	}

	want := strings.ReplaceAll(indexSource("phase", "active", `
# Phase 1

Intro prose.

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| alpha | Alpha | done |
<!-- /atm:tasks -->

Trailing prose.
`), "\n", "\r\n")
	got := readFileString(t, path)
	if got != want {
		t.Errorf("refreshed index =\n%s\nwant\n%s", got, want)
	}
	for i, line := range strings.Split(strings.TrimSuffix(got, "\n"), "\n") {
		if !strings.HasSuffix(line, "\r") {
			t.Errorf("line %d lost its CRLF: %q", i+1, line)
		}
	}
	if wrote, err := s.RefreshIndex(s.Groups[0]); err != nil || wrote {
		t.Errorf("second RefreshIndex = %v, %v; want no write", wrote, err)
	}
}

func TestRefreshAndRenderAgreeOnLineEndings(t *testing.T) {
	// The frontmatter is CRLF and the body is LF: refresh decides by the frontmatter, so the
	// block is CRLF, and a rewrite normalises the rest to CRLF instead of flipping the file.
	src := "---\r\nkind: phase\r\nstatus: active\r\ncreated: 2026-12-04T10:00:00Z\r\nupdated: 2026-12-04T10:00:00Z\r\n---\r\n\n# Phase 1\n"
	dir, path := groupIndexFile(t, src)
	groupTask(t, dir, "alpha", "Alpha", "todo")

	s := loadNoFindings(t, dir)
	if wrote, err := s.RefreshIndex(s.Groups[0]); err != nil || !wrote {
		t.Fatalf("RefreshIndex = %v, %v; want a write", wrote, err)
	}
	for _, line := range strings.Split(readFileString(t, path), "\n") {
		if strings.HasPrefix(line, "|") || strings.HasPrefix(line, "<!-- atm") || strings.HasPrefix(line, "<!-- /atm") {
			if !strings.HasSuffix(line, "\r") {
				t.Errorf("refreshed block line is not CRLF: %q", line)
			}
		}
	}

	group, err := ParseGroupIndex(path, []byte(readFileString(t, path)))
	if err != nil {
		t.Fatalf("ParseGroupIndex(refreshed): %v", err)
	}
	rendered := string(group.Render())
	if strings.Contains(strings.ReplaceAll(rendered, "\r\n", ""), "\n") {
		t.Errorf("Render left an LF line in a CRLF document:\n%q", rendered)
	}
	reparsed, err := ParseGroupIndex(path, []byte(rendered))
	if err != nil {
		t.Fatalf("ParseGroupIndex(rendered): %v", err)
	}
	if again := string(reparsed.Render()); again != rendered {
		t.Errorf("parse-render is not stable:\n%q\nwant\n%q", again, rendered)
	}
}

func TestRefreshIndexRejectsBrokenMarkers(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "opening marker without a closing one",
			body: "\n# Phase 1\n\n<!-- atm:tasks -->\n| id | title | status |\n",
			want: "without its closing marker",
		},
		{
			name: "closing marker without an opening one",
			body: "\n# Phase 1\n\n<!-- /atm:tasks -->\n",
			want: "without an opening marker",
		},
		{
			name: "two opening markers",
			body: "\n# Phase 1\n\n<!-- atm:tasks -->\n<!-- atm:tasks -->\n<!-- /atm:tasks -->\n",
			want: "duplicate",
		},
		{
			name: "two closing markers",
			body: "\n# Phase 1\n\n<!-- atm:tasks -->\n<!-- /atm:tasks -->\n<!-- /atm:tasks -->\n",
			want: "duplicate",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := indexSource("phase", "active", tt.body)
			dir, path := groupIndexFile(t, src)
			groupTask(t, dir, "alpha", "Alpha", "todo")

			s := loadNoFindings(t, dir)
			wrote, err := s.RefreshIndex(s.Groups[0])
			if err == nil {
				t.Fatalf("RefreshIndex = %v, want an error", wrote)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not mention %q", err, tt.want)
			}
			if got := readFileString(t, path); got != src {
				t.Errorf("a failed refresh changed the file:\n%s\nwant\n%s", got, src)
			}
		})
	}
}

func TestRefreshIndexRejectsABrokenMarkerWithoutTasks(t *testing.T) {
	// Nothing to render must not hide a broken marker.
	src := indexSource("phase", "active", "\n# Phase 1\n\n<!-- atm:tasks -->\n")
	dir, path := groupIndexFile(t, src)

	s := loadNoFindings(t, dir)
	if _, err := s.RefreshIndex(s.Groups[0]); err == nil {
		t.Fatal("RefreshIndex = nil error, want one")
	}
	if got := readFileString(t, path); got != src {
		t.Errorf("a failed refresh changed the file:\n%s\nwant\n%s", got, src)
	}
}

func TestRefreshIndexMatchesAMarkerWithTrailingSpace(t *testing.T) {
	dir, path := groupIndexFile(t, indexSource("phase", "active", "\n# Phase 1\n\n<!-- atm:tasks --> \n| stale |\n<!-- /atm:tasks -->\n"))
	groupTask(t, dir, "alpha", "Alpha", "todo")

	s := loadNoFindings(t, dir)
	if wrote, err := s.RefreshIndex(s.Groups[0]); err != nil || !wrote {
		t.Fatalf("RefreshIndex = %v, %v; want a write", wrote, err)
	}

	got := readFileString(t, path)
	if n := strings.Count(got, "<!-- atm:tasks -->"); n != 1 {
		t.Errorf("the file has %d tasks blocks, want 1:\n%s", n, got)
	}
	if want := indexSource("phase", "active", "\n# Phase 1\n\n"+`<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| alpha | Alpha | todo |
<!-- /atm:tasks -->
`); got != want {
		t.Errorf("refreshed index =\n%s\nwant\n%s", got, want)
	}
}

func TestRefreshIndexWithoutAGroup(t *testing.T) {
	s := &Store{}
	if _, err := s.RefreshIndex(nil); err == nil {
		t.Error("RefreshIndex(nil) = nil error, want one")
	}
}

// TestRefreshAllStopsAtTheFirstFailure pins the contract the callers rely on: what was written
// before a failure is reported, and nothing after it is attempted. Two groups, of which the first
// carries a broken marker, so the failure comes from the second index the walk reaches.
func TestRefreshAllStopsAtTheFirstFailure(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.md"), indexSource("project", "active", "\n# Project\n"))
	writeFile(t, filepath.Join(dir, "phase-a", "index.md"),
		indexSource("phase", "active", "\n# A\n\n<!-- atm:tasks -->\n"))
	second := filepath.Join(dir, "phase-b", "index.md")
	writeFile(t, second, indexSource("phase", "active", "\n# B\n"))
	writeFile(t, filepath.Join(dir, "phase-b", "alpha.md"), taskWithStatus("alpha", "Alpha", "todo"))

	s := loadNoFindings(t, dir)
	refreshed, err := s.RefreshAll()
	if err == nil {
		t.Fatal("RefreshAll = nil error, want the broken marker")
	}
	if len(refreshed) != 1 || refreshed[0].Group.Dir != "" || !refreshed[0].Written {
		t.Errorf("refreshed = %+v, want the project root alone", refreshed)
	}
	if got := readFileString(t, second); strings.Contains(got, "<!-- atm:tasks -->") {
		t.Errorf("the walk went past the failure:\n%s", got)
	}
}
