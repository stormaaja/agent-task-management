package store

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// BlockKind names a managed block: the word between the markers atm:NAME and /atm:NAME.
type BlockKind string

const (
	// BlockTasks is a group's task table.
	BlockTasks BlockKind = "tasks"
	// BlockGroups is the table of the groups directly below a group.
	BlockGroups BlockKind = "groups"
)

// Counts is one group's tally in the atm:groups table.
type Counts struct {
	// Tasks is the number of tasks directly in the group.
	Tasks int
	// Done is how many of them are done.
	Done int
}

// TaskCounts counts the tasks directly in group and how many of them are done.
func (s *Store) TaskCounts(group string) Counts {
	var c Counts
	for _, task := range s.Tasks {
		if task.Group != group {
			continue
		}
		c.Tasks++
		if task.Status == StatusDone {
			c.Done++
		}
	}
	return c
}

// RenderTasksBlock renders the atm:tasks block for tasks, rows sorted by file name. Lines end
// with \n; the caller adapts them to the file's line ending.
func RenderTasksBlock(tasks []*Task) string {
	sorted := make([]*Task, len(tasks))
	copy(sorted, tasks)
	sort.SliceStable(sorted, func(i, j int) bool {
		a, b := taskFileName(sorted[i]), taskFileName(sorted[j])
		if a != b {
			return a < b
		}
		return sorted[i].ID < sorted[j].ID
	})

	var b strings.Builder
	b.WriteString("<!-- atm:tasks -->\n")
	b.WriteString("| id | title | status |\n")
	b.WriteString("| --- | --- | --- |\n")
	for _, task := range sorted {
		id := strings.TrimSuffix(taskFileName(task), ".md")
		fmt.Fprintf(&b, "| %s | %s | %s |\n", cell(id), cell(task.Title), cell(string(task.Status)))
	}
	b.WriteString("<!-- /atm:tasks -->\n")
	return b.String()
}

// RenderGroupsBlock renders the atm:groups block for groups, sorted by order, then name, then
// directory. counts is keyed by Group.Dir; a group without an entry counts zero.
func RenderGroupsBlock(groups []*Group, counts map[string]Counts) string {
	sorted := make([]*Group, len(groups))
	copy(sorted, groups)
	sort.SliceStable(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		if a.Order != b.Order {
			return a.Order < b.Order
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.Dir < b.Dir
	})

	var b strings.Builder
	b.WriteString("<!-- atm:groups -->\n")
	b.WriteString("| group | kind | status | tasks | done |\n")
	b.WriteString("| --- | --- | --- | --- | --- |\n")
	for _, g := range sorted {
		status := g.Status
		if status == "" {
			status = GroupPlanned
		}
		c := counts[g.Dir]
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %d |\n", cell(g.Name), cell(g.Kind), cell(string(status)), c.Tasks, c.Done)
	}
	b.WriteString("<!-- /atm:groups -->\n")
	return b.String()
}

// taskFileName is the base name of the file a task lives in; a task that was never written
// falls back to its id.
func taskFileName(task *Task) string {
	if task.Path == "" {
		return task.ID + ".md"
	}
	return filepath.Base(task.Path)
}

// cell escapes a value for a Markdown table cell.
func cell(s string) string {
	return strings.ReplaceAll(strings.TrimSpace(s), "|", `\|`)
}

// block is one rendered managed block.
type block struct {
	kind BlockKind
	text string
}

// blocks returns the managed blocks an index carries, in the order they are written. A block is
// included when the group has something to list or the file already has it, so refreshing an
// index does not grow empty tables. A broken marker is an error whether or not there is
// anything to render.
func (s *Store) blocks(dir, body string) ([]block, error) {
	for _, kind := range []BlockKind{BlockTasks, BlockGroups} {
		if _, _, _, err := blockSpan(body, kind); err != nil {
			return nil, err
		}
	}

	var out []block
	if tasks := s.TasksIn(dir); len(tasks) > 0 || hasBlock(body, BlockTasks) {
		out = append(out, block{BlockTasks, RenderTasksBlock(tasks)})
	}
	children := s.Children(dir)
	if len(children) > 0 || hasBlock(body, BlockGroups) {
		counts := make(map[string]Counts, len(children))
		for _, g := range children {
			counts[g.Dir] = s.TaskCounts(g.Dir)
		}
		out = append(out, block{BlockGroups, RenderGroupsBlock(children, counts)})
	}
	return out, nil
}

// IndexRefresh is one index a refresh considered: its group, and whether the file had to be
// written. A refresh that found the blocks already current reports Written false.
type IndexRefresh struct {
	Group   *Group
	Written bool
}

// RefreshGroup refreshes the index of the group in dir and of every group above it, the group
// first and the project root last, because a task changes its own group's table and the task and
// done counts the tables above it list. A group with no index.md in the store is skipped, since
// loading already reported it. It stops at the first failure and returns what it did before it.
func (s *Store) RefreshGroup(dir string) ([]IndexRefresh, error) {
	out := []IndexRefresh{}
	for {
		if g := s.Group(dir); g != nil {
			written, err := s.RefreshIndex(g)
			if err != nil {
				return out, err
			}
			out = append(out, IndexRefresh{Group: g, Written: written})
		}
		if dir == "" {
			return out, nil
		}
		dir = parentDir(dir)
	}
}

// RefreshAll refreshes every index in the store: the project root first, then each group in the
// order the store sorts them. It reports each one and stops at the first failure.
func (s *Store) RefreshAll() ([]IndexRefresh, error) {
	var groups []*Group
	if s.Root != nil {
		groups = append(groups, s.Root)
	}
	groups = append(groups, s.Groups...)

	out := make([]IndexRefresh, 0, len(groups))
	for _, g := range groups {
		written, err := s.RefreshIndex(g)
		if err != nil {
			return out, err
		}
		out = append(out, IndexRefresh{Group: g, Written: written})
	}
	return out, nil
}

// RefreshIndex rewrites the managed blocks of g's index file and reports whether it wrote.
// Everything outside the markers is kept byte for byte: frontmatter, prose and any other
// block. A missing block is appended at the end of the body, under its "## Tasks" or
// "## Groups" heading when the body has none. The file is rewritten atomically, keeps its mode,
// and is not written at all when the result equals what is already there.
func (s *Store) RefreshIndex(g *Group) (bool, error) {
	if g == nil || g.Path == "" {
		return false, fmt.Errorf("refresh: no index file")
	}
	src, err := os.ReadFile(g.Path)
	if err != nil {
		return false, fmt.Errorf("refresh: %w", err)
	}
	_, body, err := splitFrontmatter(src)
	if err != nil {
		return false, fmt.Errorf("%s: %w", g.Path, err)
	}

	next := body
	blocks, err := s.blocks(g.Dir, body)
	if err != nil {
		return false, fmt.Errorf("%s: %w", g.Path, err)
	}
	eol := lineEnding(src)
	for _, b := range blocks {
		if next, err = writeBlock(next, b.kind, b.text, eol); err != nil {
			return false, fmt.Errorf("%s: %w", g.Path, err)
		}
	}
	if next == body {
		return false, nil
	}

	if len(body) > len(src) || string(src[len(src)-len(body):]) != body {
		return false, fmt.Errorf("%s: body is not the end of the file", g.Path)
	}
	out := make([]byte, 0, len(src)-len(body)+len(next))
	out = append(out, src[:len(src)-len(body)]...)
	out = append(out, next...)
	if err := writeFileAtomic(g.Path, out); err != nil {
		return false, fmt.Errorf("refresh: %w", err)
	}
	g.Body = next
	return true, nil
}

// keepBlocks carries the managed blocks the old body had into a replacement body that does not
// name them, so a body rewrite cannot drop a generated table. Their contents are refreshed
// afterwards like any other block. A malformed marker in the new body is an error, so a bad body
// is refused before anything is written.
func keepBlocks(oldBody, newBody, eol string) (string, error) {
	for _, kind := range []BlockKind{BlockTasks, BlockGroups} {
		_, _, ok, err := blockSpan(newBody, kind)
		if err != nil {
			return "", err
		}
		if ok {
			continue
		}
		start, end, oldOK, err := blockSpan(oldBody, kind)
		if err != nil || !oldOK {
			continue
		}
		if newBody, err = writeBlock(newBody, kind, oldBody[start:end], eol); err != nil {
			return "", err
		}
	}
	return newBody, nil
}

// writeBlock replaces the block of kind in body with text, or appends it when the body has none.
func writeBlock(body string, kind BlockKind, text, eol string) (string, error) {
	text = withLineEnding(text, eol)
	start, end, ok, err := blockSpan(body, kind)
	if err != nil {
		return "", err
	}
	if ok {
		return body[:start] + text + body[end:], nil
	}
	return appendBlock(body, kind, text, eol), nil
}

// appendBlock puts text at the end of body, after a blank line separator and under the block's
// heading when the body has no such heading yet.
func appendBlock(body string, kind BlockKind, text, eol string) string {
	var b strings.Builder
	b.WriteString(body)
	// A body that does not end in a blank line gets one, whatever its last line's ending is.
	// An empty body gets nothing, so the appended block starts the file.
	trailing := 0
	if body != "" {
		for i := len(body) - 1; i >= 0 && body[i] == '\n'; i-- {
			trailing++
		}
	}
	for ; body != "" && trailing < 2; trailing++ {
		b.WriteString(eol)
	}
	if heading := blockHeading(kind); !hasHeading(body, heading) {
		b.WriteString("## " + heading + eol + eol)
	}
	b.WriteString(text)
	return b.String()
}

// blockHeading is the prose heading an appended block goes under.
func blockHeading(kind BlockKind) string {
	if kind == BlockGroups {
		return "Groups"
	}
	return "Tasks"
}

// hasHeading reports whether body has a level-2 heading with this text, case-insensitively.
func hasHeading(body, text string) bool {
	want := strings.ToLower("## " + text)
	for _, line := range strings.Split(body, "\n") {
		if strings.ToLower(strings.TrimSpace(line)) == want {
			return true
		}
	}
	return false
}

// openMarker and closeMarker are the comments a managed block sits between.
func openMarker(kind BlockKind) string  { return "<!-- atm:" + string(kind) + " -->" }
func closeMarker(kind BlockKind) string { return "<!-- /atm:" + string(kind) + " -->" }

// hasBlock reports whether body has a well-formed block of kind.
func hasBlock(body string, kind BlockKind) bool {
	_, _, ok, err := blockSpan(body, kind)
	return err == nil && ok
}

// blockSpan returns the byte range of the block of kind in body, both marker lines included, so
// that range end is the start of the line after the closing marker. ok is false when the body
// has no such block. A lone marker or a duplicate block is an error. A marker line may carry
// surrounding whitespace, like any other Markdown comment.
func blockSpan(body string, kind BlockKind) (start, end int, ok bool, err error) {
	open, closed := openMarker(kind), closeMarker(kind)
	pos := 0
	for _, raw := range strings.SplitAfter(body, "\n") {
		line := strings.TrimSpace(raw)
		switch line {
		case open:
			if ok {
				return 0, 0, false, fmt.Errorf("duplicate %q", open)
			}
			start, ok = pos, true
		case closed:
			if !ok {
				return 0, 0, false, fmt.Errorf("%q without an opening marker", closed)
			}
			if end > 0 {
				return 0, 0, false, fmt.Errorf("duplicate %q", closed)
			}
			end = pos + len(raw)
		}
		pos += len(raw)
	}
	if ok && end == 0 {
		return 0, 0, false, fmt.Errorf("%q without its closing marker", open)
	}
	return start, end, ok, nil
}

// lineEnding is the line ending a document uses, decided by its frontmatter: the opening "---"
// line ends with CRLF or with LF. A document with no body is therefore decided the same way as
// one with a CRLF body, and refresh and Render always agree. A body with a different ending is
// normalised to this one.
func lineEnding(src []byte) string {
	if bytes.HasPrefix(src, []byte("---\r\n")) {
		return "\r\n"
	}
	return "\n"
}

// lfBody rewrites the CRLF endings in a body as LF, so that Render can convert the whole
// document to one ending at the end.
func lfBody(body string) string {
	return strings.ReplaceAll(body, "\r\n", "\n")
}

// withLineEnding rewrites \n in text as eol; an empty eol means LF.
func withLineEnding(text, eol string) string {
	if eol == "" || eol == "\n" {
		return text
	}
	return strings.ReplaceAll(text, "\n", eol)
}
