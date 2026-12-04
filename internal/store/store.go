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

	sort.SliceStable(s.Groups, func(i, j int) bool {
		a, b := s.Groups[i], s.Groups[j]
		if a.Order != b.Order {
			return a.Order < b.Order
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.Dir < b.Dir
	})
	sort.SliceStable(s.Tasks, func(i, j int) bool { return s.Tasks[i].ID < s.Tasks[j].ID })
	return s, nil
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
