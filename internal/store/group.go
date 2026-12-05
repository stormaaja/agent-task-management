package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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
