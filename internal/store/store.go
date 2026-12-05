package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Finding is one problem the store found while loading. Loading never stops on a bad file: the
// rest of the store still loads and every problem is reported with its path.
type Finding struct {
	Path string
	Msg  string
}

// Error renders the finding as "path: reason".
func (f Finding) Error() string {
	return f.Path + ": " + f.Msg
}

// Store is the whole .tasks tree: the project index, every group and every task.
type Store struct {
	// Dir is the .tasks directory the store was loaded from.
	Dir string
	// Root is the project index, or nil when .tasks/index.md is missing or malformed.
	Root *Group
	// Groups are every group except the project root, sorted by Order then Dir.
	Groups []*Group
	// Tasks are every task, sorted by ID.
	Tasks []*Task
	// Findings are the files that could not be parsed.
	Findings []Finding
}

// Load reads the .tasks tree at dir. Every directory is a group when it has an index.md,
// hidden or not; every other regular *.md file is a task. A directory that cannot be walked is
// an error; a file that cannot be parsed is a Finding and the rest of the store still loads.
func Load(dir string) (*Store, error) {
	dir = filepath.Clean(dir)
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("store: %s: not a directory", dir)
	}

	s := &Store{Dir: dir}
	walkErr := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			s.Findings = append(s.Findings, Finding{Path: path, Msg: err.Error()})
			return nil
		}
		if d.IsDir() {
			return nil
		}
		// Only regular files are read: a FIFO or a device named *.md would block or fail.
		// A symlinked task is ignored rather than followed.
		if !d.Type().IsRegular() {
			return nil
		}
		if d.Name() == "index.md" {
			s.loadIndex(path)
		} else if strings.HasSuffix(d.Name(), ".md") {
			s.loadTask(path)
		}
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("store: %w", walkErr)
	}

	sortGroups(s.Groups)
	sort.SliceStable(s.Tasks, func(i, j int) bool { return s.Tasks[i].ID < s.Tasks[j].ID })
	return s, nil
}

// sortGroups keeps groups in the order Load produces: order, then name, then directory.
func sortGroups(groups []*Group) {
	sort.SliceStable(groups, func(i, j int) bool {
		a, b := groups[i], groups[j]
		if a.Order != b.Order {
			return a.Order < b.Order
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.Dir < b.Dir
	})
}

// loadIndex parses one index.md and files it as the root or as a group.
func (s *Store) loadIndex(path string) {
	src, err := os.ReadFile(path)
	if err != nil {
		s.Findings = append(s.Findings, Finding{Path: path, Msg: err.Error()})
		return
	}
	g, err := ParseGroupIndex(path, src)
	if err != nil {
		s.Findings = append(s.Findings, finding(path, err))
		return
	}
	g.Dir = s.relDir(path)
	if g.Dir == "" {
		g.Name = ""
		s.Root = g
		return
	}
	s.Groups = append(s.Groups, g)
}

// loadTask parses one task file and records the group it sits in.
func (s *Store) loadTask(path string) {
	src, err := os.ReadFile(path)
	if err != nil {
		s.Findings = append(s.Findings, Finding{Path: path, Msg: err.Error()})
		return
	}
	task, err := ParseTask(path, src)
	if err != nil {
		s.Findings = append(s.Findings, finding(path, err))
		return
	}
	task.Group = s.relDir(path)
	s.Tasks = append(s.Tasks, task)
}

// relDir is the slash-separated directory of path relative to the store root; "" for the root
// itself.
func (s *Store) relDir(path string) string {
	dir, err := filepath.Rel(s.Dir, filepath.Dir(path))
	if err != nil || dir == "." {
		return ""
	}
	return filepath.ToSlash(dir)
}

// finding turns a parse error into a Finding. Parse errors start with the path, which the
// finding carries separately.
func finding(path string, err error) Finding {
	return Finding{Path: path, Msg: strings.TrimPrefix(err.Error(), path+": ")}
}

// Group returns the group whose directory or name is name; "" is the project root. It returns
// nil when there is no such group.
func (s *Store) Group(name string) *Group {
	for _, g := range s.Groups {
		if g.Dir == name {
			return g
		}
	}
	if name == "" {
		return s.Root
	}
	for _, g := range s.Groups {
		if g.Name == name {
			return g
		}
	}
	return nil
}

// Children returns the groups directly below parent, sorted by Order then Dir. "" lists the
// groups at the top level.
func (s *Store) Children(parent string) []*Group {
	var out []*Group
	for _, g := range s.Groups {
		if parentDir(g.Dir) == parent {
			out = append(out, g)
		}
	}
	return out
}

// parentDir is the slash-separated parent of a group directory; "" for a top-level group.
func parentDir(dir string) string {
	if i := strings.LastIndexByte(dir, '/'); i >= 0 {
		return dir[:i]
	}
	return ""
}

// Task returns the task with id, or nil.
func (s *Store) Task(id string) *Task {
	for _, task := range s.Tasks {
		if task.ID == id {
			return task
		}
	}
	return nil
}

// TasksIn returns the tasks that sit directly in group, sorted by ID.
func (s *Store) TasksIn(group string) []*Task {
	var out []*Task
	for _, task := range s.Tasks {
		if task.Group == group {
			out = append(out, task)
		}
	}
	return out
}

// Init creates a new store at dir: .tasks/index.md with kind: project, the active status and
// title as its H1. A title of "" falls back to the name of the directory that contains dir. An
// existing index is an error, never an overwrite.
func Init(dir, title string, now time.Time) error {
	dir = filepath.Clean(dir)
	path := filepath.Join(dir, "index.md")
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s: already initialized", path)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("init: %w", err)
	}

	if title == "" {
		title = dirName(filepath.Dir(dir))
	}
	if title == "" {
		title = "Project"
	}

	g := &Group{
		Kind:    "project",
		Status:  GroupActive,
		Created: now,
		Updated: now,
		Body:    "\n# " + title + "\n",
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("init: %w", err)
	}
	if err := writeFileAtomic(path, g.Render()); err != nil {
		return fmt.Errorf("init: %w", err)
	}
	return nil
}

// writeFileAtomic writes data to a temporary file next to path and renames it into place, so a
// reader never sees a half-written file. An existing file keeps its permissions.
func writeFileAtomic(path string, data []byte) error {
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(name, mode); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// NotFound is an error about something the store does not hold: a task, a group or a
// dependency. The CLI and the MCP server map it to their own "not found" answer; the store
// itself never carries an exit code.
type NotFound struct{ msg string }

func (e *NotFound) Error() string { return e.msg }

func notFoundf(format string, a ...any) error {
	return &NotFound{msg: fmt.Sprintf(format, a...)}
}

// Conflict is an error about a request the store refuses because of the state it is in: a taken
// id, a task another task depends on, a file that is already there.
type Conflict struct{ msg string }

func (e *Conflict) Error() string { return e.msg }

func conflictf(format string, a ...any) error {
	return &Conflict{msg: fmt.Sprintf(format, a...)}
}

// AddTask writes t as a new task file in its group and refreshes the indexes it touched. It
// refuses a task that is not valid on its own, an id that is already taken, a group that does
// not exist and a dependency that does not exist — before anything is written.
func (s *Store) AddTask(t *Task) error {
	if t == nil {
		return errors.New("add: no task")
	}
	g, err := s.group(t.Group)
	if err != nil {
		return err
	}
	if err := s.checkTask(t); err != nil {
		return err
	}
	if take := s.Task(t.ID); take != nil {
		return conflictf("%s", takenIDMessage(t.ID, g.Dir))
	}

	path := filepath.Join(s.groupPath(g), t.ID+".md")
	if _, statErr := os.Stat(path); statErr == nil {
		return conflictf("%s is already there", path)
	} else if !errors.Is(statErr, fs.ErrNotExist) {
		return fmt.Errorf("add: %w", statErr)
	}

	t.Path = path
	t.Group = g.Dir
	if err := writeFileAtomic(path, t.Render()); err != nil {
		return fmt.Errorf("add: %w", err)
	}
	s.Tasks = append(s.Tasks, t)
	s.sortTasks()
	return s.refreshIndexes(g.Dir)
}

// SaveTask writes t back over the file it was read from and refreshes the indexes it touched.
// The task keeps its id and its path; only the fields it carries change.
func (s *Store) SaveTask(t *Task) error {
	if t == nil {
		return errors.New("save: no task")
	}
	if t.Path == "" {
		return fmt.Errorf("save: task %q has no file", t.ID)
	}
	if g, err := s.group(t.Group); err != nil {
		return err
	} else if g.Dir != t.Group {
		return fmt.Errorf("save: group of %q is %q", t.ID, t.Group)
	}
	if err := s.checkTask(t); err != nil {
		return err
	}
	if err := writeFileAtomic(t.Path, t.Render()); err != nil {
		return fmt.Errorf("save: %w", err)
	}
	return s.refreshIndexes(t.Group)
}

// MoveTask renames the file of t into the group dir, keeping the id and the bytes, and refreshes
// both groups. The task's Group and Path follow the file.
func (s *Store) MoveTask(t *Task, dir string) error {
	if t == nil {
		return errors.New("move: no task")
	}
	if t.Path == "" {
		return fmt.Errorf("move: task %q has no file", t.ID)
	}
	dest, err := s.group(dir)
	if err != nil {
		return err
	}
	if dest.Dir == t.Group {
		return nil
	}

	path := filepath.Join(s.groupPath(dest), t.ID+".md")
	if _, statErr := os.Stat(path); statErr == nil {
		return conflictf("%s is already there", path)
	} else if !errors.Is(statErr, fs.ErrNotExist) {
		return fmt.Errorf("move: %w", statErr)
	}

	from := t.Group
	if err := os.Rename(t.Path, path); err != nil {
		return fmt.Errorf("move: %w", err)
	}
	t.Path = path
	t.Group = dest.Dir
	s.sortTasks()
	if err := s.refreshIndexes(from); err != nil {
		return err
	}
	return s.refreshIndexes(dest.Dir)
}

// RemoveTask deletes the file of the task id and refreshes the indexes it touched. It refuses
// while another task depends on it, unless force is set.
func (s *Store) RemoveTask(id string, force bool) error {
	t := s.Task(id)
	if t == nil {
		return notFoundf("no task with id %q", id)
	}
	if !force {
		if dependent := s.Dependent(id); dependent != "" {
			return conflictf("%s is a dependency of %s; use --force", id, dependent)
		}
	}
	if t.Path == "" {
		return fmt.Errorf("remove: task %q has no file", id)
	}
	if err := os.Remove(t.Path); err != nil {
		return fmt.Errorf("remove: %w", err)
	}
	s.removeTask(t)
	return s.refreshIndexes(t.Group)
}

// Dependent returns the id of a task that depends on id, the smallest when several do, or "".
func (s *Store) Dependent(id string) string {
	for _, task := range s.Tasks {
		if task.ID == id {
			continue
		}
		for _, dep := range task.Deps {
			if dep == id {
				return task.ID
			}
		}
	}
	return ""
}

// NormalizeBody puts a body into the form the tool writes: exactly one blank line after the
// frontmatter and a final newline. An empty body stays empty.
func NormalizeBody(body string) string {
	body = strings.TrimRight(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	body = strings.TrimLeft(body, "\n")
	if body == "" {
		return ""
	}
	return "\n" + body + "\n"
}

// group resolves a group by directory or name; the project root is "". A store without an
// index.md has no groups at all.
func (s *Store) group(dir string) (*Group, error) {
	g := s.Group(dir)
	if g == nil {
		return nil, notFoundf("no group %q", dir)
	}
	return g, nil
}

// groupPath is the directory of g on disk.
func (s *Store) groupPath(g *Group) string {
	if g.Dir == "" {
		return s.Dir
	}
	return filepath.Join(s.Dir, filepath.FromSlash(g.Dir))
}

// checkTask validates the fields a task must satisfy on its own and against the store.
func (s *Store) checkTask(t *Task) error {
	if !isSlug(t.ID) {
		return fmt.Errorf("id %q is not a slug", t.ID)
	}
	if strings.TrimSpace(t.Title) == "" {
		return fmt.Errorf("title is empty")
	}
	for _, dep := range t.Deps {
		if dep == t.ID {
			return conflictf("%s cannot depend on itself", t.ID)
		}
		if s.Task(dep) == nil {
			return notFoundf("no task with id %q", dep)
		}
	}
	return nil
}

// sortTasks keeps the model in the order Load produces.
func (s *Store) sortTasks() {
	sort.SliceStable(s.Tasks, func(i, j int) bool { return s.Tasks[i].ID < s.Tasks[j].ID })
}

// removeTask drops t from the model.
func (s *Store) removeTask(t *Task) {
	kept := s.Tasks[:0]
	for _, task := range s.Tasks {
		if task != t {
			kept = append(kept, task)
		}
	}
	s.Tasks = kept
}

// refreshIndexes regenerates the managed blocks of the group's index and of every group above
// it, because a task changes its own group's table and the task and done counts its parent
// lists. The project root is refreshed last; a missing index is skipped, since the loader
// already reported it.
func (s *Store) refreshIndexes(dir string) error {
	for {
		if g := s.Group(dir); g != nil {
			if _, err := s.RefreshIndex(g); err != nil {
				return err
			}
		}
		if dir == "" {
			return nil
		}
		dir = parentDir(dir)
	}
}

// takenIDMessage explains a taken id and suggests the group-prefixed id the docs promise.
func takenIDMessage(id, dir string) string {
	suggestion := Slug(Slug(strings.ReplaceAll(dir, "/", "-")) + "-" + id)
	if dir == "" || suggestion == id || suggestion == "" {
		return fmt.Sprintf("id %q is taken", id)
	}
	return fmt.Sprintf("id %q is taken; try %q", id, suggestion)
}
