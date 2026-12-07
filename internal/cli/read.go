package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/stormaaja/agent-task-management/internal/store"
)

// filter holds the flags list, search and next share and turns them into the store's query.
type filter struct {
	statuses []store.Status
	tags     []string
	group    string
	byGroup  bool
	priority int
}

// filterFlags returns the flag definitions that fill f. Commands only register the flags they
// document, so an undocumented flag stays a usage error.
func (f *filter) filterFlags(defs map[string]flagDef) map[string]flagDef {
	f.groupFlag(defs)
	f.statusFlag(defs)
	f.tagFlag(defs)
	return defs
}

// newFlags makes a fresh flag set, so a command can add its own flags.
func (f *filter) newFlags() map[string]flagDef {
	return make(map[string]flagDef, 4)
}

// groupFlag adds --group: the tasks in one group, by directory or name.
func (f *filter) groupFlag(defs map[string]flagDef) map[string]flagDef {
	defs["--group"] = flagDef{value: true, set: func(v string) error {
		f.group, f.byGroup = v, true
		return nil
	}}
	return defs
}

// statusFlag adds --status, which next does not document: every ready task is todo already.
func (f *filter) statusFlag(defs map[string]flagDef) map[string]flagDef {
	defs["--status"] = flagDef{value: true, set: func(v string) error {
		s := store.Status(v)
		if !s.Valid() {
			return failf(ExitUsage, "unknown status %q", v)
		}
		f.statuses = append(f.statuses, s)
		return nil
	}}
	return defs
}

// tagFlag adds --tag. The rule lives in the store, so the CLI and the MCP tools cannot drift.
func (f *filter) tagFlag(defs map[string]flagDef) map[string]flagDef {
	defs["--tag"] = flagDef{value: true, set: func(v string) error {
		tags, err := store.FilterTags([]string{v})
		if err != nil {
			return failf(ExitUsage, "empty --tag")
		}
		f.tags = append(f.tags, tags...)
		return nil
	}}
	return defs
}

// priorityFlag adds --priority, which only list documents.
func (f *filter) priorityFlag(defs map[string]flagDef) map[string]flagDef {
	defs["--priority"] = flagDef{value: true, set: func(v string) error {
		p, err := strconv.Atoi(v)
		if err != nil || !store.CheckPriority(p) {
			return failf(ExitUsage, "priority must be 1, 2 or 3, got %q", v)
		}
		f.priority = p
		return nil
	}}
	return defs
}

// query turns the flags into the filter the store runs. groupDir is the directory the --group
// flag resolved to, and byGroup its presence.
func (f *filter) query(groupDir string, byGroup bool) store.Query {
	return store.Query{
		Group:    groupDir,
		ByGroup:  byGroup,
		Statuses: f.statuses,
		Tags:     f.tags,
		Priority: f.priority,
	}
}

// show prints one task: the file itself, or the JSON object with the body.
func (c *command) show(args []string) error {
	positional, err := parseFlags(args, nil)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return failf(ExitUsage, "usage: atm show ID")
	}
	s, err := c.load()
	if err != nil {
		return err
	}
	task := s.Task(positional[0])
	if task == nil {
		return failf(ExitNotFound, "no task with id %q", positional[0])
	}
	if c.global.json {
		return c.writeJSON(store.NewTaskJSON(task, true))
	}
	src, err := os.ReadFile(task.Path)
	if err != nil {
		return &cmdError{code: ExitError, err: err}
	}
	_, err = c.out.Write(src)
	return err
}

// list prints the tasks that pass the filter, by group order then id.
func (c *command) list(args []string) error {
	var f filter
	full := false
	defs := f.priorityFlag(f.filterFlags(f.newFlags()))
	defs["--full"] = flagDef{set: func(string) error { full = true; return nil }}
	positional, err := parseFlags(args, defs)
	if err != nil {
		return err
	}
	if len(positional) > 0 {
		return failf(ExitUsage, "usage: atm list [--group G] [--status S]... [--tag t]... [--priority N] [--full]")
	}
	s, err := c.load()
	if err != nil {
		return err
	}
	groupDir, byGroup, err := resolveGroup(s, &f)
	if err != nil {
		return err
	}

	return c.printTasks(s.Query(f.query(groupDir, byGroup)), full)
}

// search prints the tasks that carry every keyword, best match first. Each keyword adds 5 for a
// title hit, 4 for a tag hit and 1 for a body hit; ties go to the most recently updated task,
// then the id.
func (c *command) search(args []string) error {
	var f filter
	full := false
	defs := f.filterFlags(f.newFlags())
	defs["--full"] = flagDef{set: func(string) error { full = true; return nil }}
	positional, err := parseFlags(args, defs)
	if err != nil {
		return err
	}
	if len(positional) == 0 {
		return failf(ExitUsage, "usage: atm search KEYWORDS...")
	}
	s, err := c.load()
	if err != nil {
		return err
	}
	groupDir, byGroup, err := resolveGroup(s, &f)
	if err != nil {
		return err
	}

	return c.printTasks(s.Search(f.query(groupDir, byGroup), positional), full)
}

// next prints the ready tasks — todo, every dependency done — by priority, group order and id,
// limited to --limit when it is given. Groups with nothing left to do get a hint to review them.
func (c *command) next(args []string) error {
	var f filter
	limit := 0
	full := false
	defs := f.tagFlag(f.groupFlag(f.newFlags()))
	defs["--full"] = flagDef{set: func(string) error { full = true; return nil }}
	defs["--limit"] = flagDef{value: true, set: func(v string) error {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return failf(ExitUsage, "--limit must be a number >= 0, got %q", v)
		}
		limit = n
		return nil
	}}
	positional, err := parseFlags(args, defs)
	if err != nil {
		return err
	}
	if len(positional) > 0 {
		return failf(ExitUsage, "usage: atm next [--group G] [--tag t]... [--limit N] [--full]")
	}
	s, err := c.load()
	if err != nil {
		return err
	}
	groupDir, byGroup, err := resolveGroup(s, &f)
	if err != nil {
		return err
	}

	ready := s.Next(f.query(groupDir, byGroup), limit)
	if err := c.printTasks(ready, full); err != nil {
		return err
	}

	if c.global.json {
		return nil
	}
	return c.printHints(s, f.query(groupDir, byGroup), len(ready) > 0)
}

// printHints names what `next` cannot offer: the groups that have no open tasks but are not
// closed yet, and the tasks waiting for a verdict. The store decides which; this only words
// them for the CLI. The query narrows them the way it narrows the ready list: --group to that
// group, --tag to the tasks carrying it, which leaves the group hints alone.
func (c *command) printHints(s *store.Store, q store.Query, afterTasks bool) error {
	var hints []string
	for _, h := range s.Hints(q) {
		switch h.Kind {
		case store.HintGroupReview:
			hints = append(hints, fmt.Sprintf("%s: no open tasks — run atm group review %s", h.Group, h.Group))
		case store.HintTaskReview:
			hints = append(hints, fmt.Sprintf("%s: in review — run atm show %s", h.ID, h.ID))
		default:
			return failf(ExitError, "hint %q: no wording for this kind", h.Kind)
		}
	}
	if len(hints) == 0 {
		return nil
	}
	prefix := ""
	if afterTasks {
		prefix = "\n"
	}
	_, err := fmt.Fprint(c.out, prefix+strings.Join(hints, "\n")+"\n")
	return err
}

// resolveGroup turns --group into the directory the tasks are compared with.
func resolveGroup(s *store.Store, f *filter) (string, bool, error) {
	if !f.byGroup {
		return "", false, nil
	}
	g := s.Group(f.group)
	if g == nil {
		return "", false, failf(ExitNotFound, "no group %q", f.group)
	}
	return g.Dir, true, nil
}
