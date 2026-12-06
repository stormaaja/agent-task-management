package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// CreateGroup writes a new group below parent and refreshes every index it touches. parent is a
// group directory or name; "" is the project root. The index it writes carries the frontmatter,
// an H1 from title (or the name) and both managed blocks, so that a new group is a usable spec
// from its first commit. A taken name, an unknown parent and a name or kind that is not a slug
// are refused before anything is written.
func (s *Store) CreateGroup(name, kind, title, parent string, order int, now time.Time) (*Group, error) {
	if !isSlug(name) {
		return nil, fmt.Errorf("group name %q is not a slug: lowercase letters, digits and single dashes", name)
	}
	if !isSlug(kind) {
		return nil, fmt.Errorf("kind %q is not a slug: lowercase letters, digits and single dashes", kind)
	}
	p, err := s.group(parent)
	if err != nil {
		return nil, err
	}
	dir := name
	if p.Dir != "" {
		dir = p.Dir + "/" + name
	}
	if s.Group(dir) != nil {
		return nil, conflictf("group %q is already there", dir)
	}
	path := filepath.Join(s.groupPath(p), name, "index.md")
	if _, statErr := os.Stat(path); statErr == nil {
		return nil, conflictf("%s is already there", path)
	} else if !errors.Is(statErr, fs.ErrNotExist) {
		return nil, fmt.Errorf("group new: %w", statErr)
	}
	if title == "" {
		title = name
	}

	g := &Group{
		Name:    name,
		Dir:     dir,
		Path:    path,
		Title:   title,
		Kind:    kind,
		Status:  GroupPlanned,
		Order:   order,
		Created: now,
		Updated: now,
		Body:    groupSkeleton(title),
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("group new: %w", err)
	}
	if err := writeFileAtomic(path, g.Render()); err != nil {
		return nil, fmt.Errorf("group new: %w", err)
	}
	s.Groups = append(s.Groups, g)
	sortGroups(s.Groups)
	if err := s.refreshIndexes(dir); err != nil {
		return g, err
	}
	return g, nil
}

// groupSkeleton is the body a new group starts with: the title, then the two tables the tool
// keeps current, empty. Both are written so that the group has a shape to add tasks and
// subgroups to.
func groupSkeleton(title string) string {
	return "\n# " + title + "\n\n## Tasks\n\n" + RenderTasksBlock(nil) +
		"\n## Groups\n\n" + RenderGroupsBlock(nil, nil)
}

// GroupUpdate names the fields UpdateGroup may change. A nil field is left as it is, so an
// update rewrites only what the caller named. Title wins over the body's own H1 when both are
// given: the body is written first, then the H1 is renamed.
type GroupUpdate struct {
	Title *string
	Order *int
	Body  *string
}

// UpdateGroup writes the named fields of a group's index and refreshes the group and every index
// above it. The body is stored the way a task body is, empty included, and the title is read
// back from the first H1, so the file and the model cannot disagree. An unknown group, an empty
// update and an empty title are refused before anything is written.
func (s *Store) UpdateGroup(name string, u GroupUpdate, now time.Time) (*Group, error) {
	g, err := s.group(name)
	if err != nil {
		return nil, err
	}
	if u.Title == nil && u.Order == nil && u.Body == nil {
		return nil, fmt.Errorf("nothing to change; name at least one of title, order or body")
	}
	title := ""
	if u.Title != nil {
		title = strings.TrimSpace(*u.Title)
		if title == "" {
			return nil, fmt.Errorf("title cannot be empty")
		}
	}

	if u.Body != nil {
		body, err := keepBlocks(g.Body, NormalizeBody(*u.Body), "\n")
		if err != nil {
			return nil, err
		}
		g.Body = body
	}
	if u.Title != nil {
		g.Body = indexRetitle(g.Body, title)
	}
	g.Title = indexTitle(g.Body, g.Name)
	if u.Order != nil {
		g.Order = *u.Order
	}
	g.Updated = now
	if err := writeFileAtomic(g.Path, g.Render()); err != nil {
		return nil, fmt.Errorf("group update: %w", err)
	}
	if err := s.refreshIndexes(g.Dir); err != nil {
		return g, err
	}
	return g, nil
}

// ReviewGroup creates the group's next exit-review task: the id follows the group, every other
// task in the group is a dependency, and the body carries the criteria, a findings table and the
// verdict rule. It refuses while a review is open, because the newest review is the group's gate
// and a second one would race it. The project root has no exit review.
func (s *Store) ReviewGroup(name string, now time.Time) (*Task, error) {
	g, err := s.group(name)
	if err != nil {
		return nil, err
	}
	if g.Dir == "" {
		return nil, conflictf("the project root has no exit review")
	}
	switch g.Status {
	case GroupDone, GroupDropped:
		return nil, conflictf("group %q is %s; reopen it before the next review", g.Dir, g.Status)
	}

	next := 1
	for _, t := range s.TasksIn(g.Dir) {
		n, ok := exitReviewNumber(t.ID, g.Dir)
		if !ok {
			continue
		}
		if n >= next {
			next = n + 1
		}
		switch t.Status {
		case StatusTodo, StatusDoing, StatusBlocked:
			return nil, conflictf("%s is open; finish it before the next review", t.ID)
		}
	}

	id := exitReviewID(g.Dir, next)
	if take := s.Task(id); take != nil {
		// The prefix flattens the directory, so a nested group and a top-level group whose
		// names spell it out can collide. Refuse rather than write a second file for one id.
		return nil, conflictf("id %q is taken by %s; the exit review of %q cannot reuse it", id, take.Path, g.Dir)
	}
	var deps []string
	for _, t := range s.TasksIn(g.Dir) {
		if t.ID != id {
			deps = append(deps, t.ID)
		}
	}

	task := &Task{
		ID:       id,
		Title:    "Exit review — " + g.Dir,
		Status:   StatusTodo,
		Priority: PriorityHigh,
		Tags:     []string{"review"},
		Deps:     deps,
		Created:  now,
		Updated:  now,
		Body:     NormalizeBody(exitReviewBody(g)),
		Group:    g.Dir,
	}
	if err := s.AddTask(task); err != nil {
		return nil, err
	}
	return task, nil
}

// exitReviewID names the n-th review of a group: the first one carries no number, so the id does
// not change between the common case and its history.
func exitReviewID(dir string, n int) string {
	prefix := exitReviewPrefix(dir)
	if n <= 1 {
		return prefix
	}
	return prefix + "-" + strconv.Itoa(n)
}

// exitReviewPrefix is the id prefix every review of the group shares.
func exitReviewPrefix(dir string) string {
	return Slug(strings.ReplaceAll(dir, "/", "-")) + "-exit-review"
}

// exitReviewBody is the body a review starts with: what to judge, the criteria as copied, a
// findings table and the verdict rule. Closing reads the index, so the copy is a snapshot and the
// index stays authoritative.
func exitReviewBody(g *Group) string {
	var b strings.Builder
	b.WriteString("\n## Context\n\n")
	fmt.Fprintf(&b, "The exit review for %s, created by `tasks_group_review` (or `atm group review %s`). "+
		"Judge the group against the exit criteria in [index.md](./index.md), not against the task list: "+
		"the tasks are how we got here, the criteria are what the group promised.\n\n", g.Dir, g.Dir)
	fmt.Fprintf(&b, "Do not fix code in this task. Fixes are tasks: create one for each gap with "+
		"`tasks_add` (or `atm new`), then queue the next review with `tasks_group_review` (or "+
		"`atm group review %s`).\n\n", g.Dir)

	b.WriteString("## Criteria\n\n")
	criteria, _, found := criteriaSection(g.Body)
	if found {
		b.WriteString("As copied when this review was created; [index.md](./index.md) is authoritative.\n\n")
		if len(criteria) == 0 {
			b.WriteString("The section is empty: there is nothing to verify.\n")
		}
		for _, c := range criteria {
			b.WriteString("- " + c + "\n")
		}
	} else {
		b.WriteString("The group index has no `## Exit criteria` section, so there is nothing to " +
			"verify and `atm group close` refuses. Add the section to [index.md](./index.md) before " +
			"this review can pass.\n")
	}

	b.WriteString("\n## Findings\n\n")
	b.WriteString("| criterion | evidence | verdict |\n")
	b.WriteString("| --- | --- | --- |\n")
	b.WriteString("\n## Verdict\n\n")
	b.WriteString("Write `GREEN` or `BLOCKED` here and in the findings table.\n\n")
	fmt.Fprintf(&b, "Every criterion PASS: mark this task `done` and run `tasks_group_close` (or "+
		"`atm group close %s`).\n\n", g.Dir)
	b.WriteString("Any FAIL: create the fix tasks, queue the next review, record the gaps here, then " +
		"mark this task `done`. The fix tasks keep the group open, and the next review depends on " +
		"them, so nothing slips through.\n")
	return b.String()
}

// SetGroupStatus sets the status of a group to planned, active or dropped. done is refused: it
// belongs to CloseGroup, which checks the exit review and the criteria, so a group cannot be
// finished by a status call. A done group accepts active and nothing else: reopening is the way
// back from a close, and the refusal names it. Only the status and updated are written, then the
// parent index is refreshed, because its table lists the status.
func (s *Store) SetGroupStatus(name string, status GroupStatus, now time.Time) (*Group, error) {
	g, err := s.group(name)
	if err != nil {
		return nil, err
	}
	if g.Dir == "" {
		return nil, conflictf("the project root cannot change status")
	}
	if status == GroupDone {
		return nil, conflictf("status done is not set here; the exit review and tasks_group_close own it (atm group close %s)", g.Dir)
	}
	if !status.Valid() {
		return nil, fmt.Errorf("status %q is not a group status: planned, active, dropped", status)
	}
	if g.Status == GroupDone && status != GroupActive {
		return nil, conflictf("group %q is done; the way back is active", g.Dir)
	}
	if g.Status == status {
		return g, nil
	}
	g.Status = status
	g.Updated = now
	if err := writeFileAtomic(g.Path, g.Render()); err != nil {
		return nil, fmt.Errorf("group status: %w", err)
	}
	if err := s.refreshIndexes(parentDir(g.Dir)); err != nil {
		return g, err
	}
	return g, nil
}

// CloseGroup marks the group done, if every task is closed, the newest exit review is done and
// the exit criteria are checked. A refusal writes nothing and names every reason. On success the
// parent's table is refreshed, since it lists the group's status.
func (s *Store) CloseGroup(name string, now time.Time) (*Group, error) {
	g, err := s.group(name)
	if err != nil {
		return nil, err
	}
	if g.Dir == "" {
		return nil, conflictf("the project root cannot be closed")
	}
	switch g.Status {
	case GroupDone:
		return nil, conflictf("group %q is already done", g.Dir)
	case GroupDropped:
		return nil, conflictf("group %q is dropped; closing it has no meaning", g.Dir)
	}
	if blockers := s.CloseBlockers(g); len(blockers) > 0 {
		return nil, conflictf("%s", strings.Join(blockers, "; "))
	}

	g.Status = GroupDone
	g.Updated = now
	if err := writeFileAtomic(g.Path, g.Render()); err != nil {
		return nil, fmt.Errorf("group close: %w", err)
	}
	if err := s.refreshIndexes(parentDir(g.Dir)); err != nil {
		return g, err
	}
	return g, nil
}
