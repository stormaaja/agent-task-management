package cli

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/stormaaja/agent-task-management/internal/store"
)

// filter is the task filter list, search and next share. The zero value matches every task.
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

// tagFlag adds --tag.
func (f *filter) tagFlag(defs map[string]flagDef) map[string]flagDef {
	defs["--tag"] = flagDef{value: true, set: func(v string) error {
		tag := strings.ToLower(strings.TrimSpace(v))
		if tag == "" {
			return failf(ExitUsage, "empty --tag")
		}
		f.tags = append(f.tags, tag)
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

// matches reports whether t passes the filter. groupDir is the directory the --group flag
// resolved to, and byGroup its presence.
func (f *filter) matches(t *store.Task, groupDir string, byGroup bool) bool {
	if byGroup && t.Group != groupDir {
		return false
	}
	if len(f.statuses) > 0 && !hasStatus(f.statuses, t.Status) {
		return false
	}
	for _, tag := range f.tags {
		if !hasTag(t, tag) {
			return false
		}
	}
	if f.priority != 0 && t.Priority != f.priority {
		return false
	}
	return true
}

func hasStatus(statuses []store.Status, s store.Status) bool {
	for _, want := range statuses {
		if want == s {
			return true
		}
	}
	return false
}

func hasTag(t *store.Task, tag string) bool {
	for _, have := range t.Tags {
		if have == tag {
			return true
		}
	}
	return false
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
		return c.writeJSON(newTaskJSON(task, true))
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

	ranks := groupRanks(s)
	var tasks []*store.Task
	for _, task := range s.Tasks {
		if f.matches(task, groupDir, byGroup) {
			tasks = append(tasks, task)
		}
	}
	sort.SliceStable(tasks, func(i, j int) bool {
		ri, rj := rank(ranks, tasks[i]), rank(ranks, tasks[j])
		if ri != rj {
			return ri < rj
		}
		return tasks[i].ID < tasks[j].ID
	})
	return c.printTasks(tasks, full)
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

	type scored struct {
		task  *store.Task
		score int
	}
	var hits []scored
	for _, task := range s.Tasks {
		if !f.matches(task, groupDir, byGroup) {
			continue
		}
		if score, ok := scoreTask(task, positional); ok {
			hits = append(hits, scored{task: task, score: score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if a.score != b.score {
			return a.score > b.score
		}
		if !a.task.Updated.Equal(b.task.Updated) {
			return a.task.Updated.After(b.task.Updated)
		}
		return a.task.ID < b.task.ID
	})

	tasks := make([]*store.Task, len(hits))
	for i, hit := range hits {
		tasks[i] = hit.task
	}
	return c.printTasks(tasks, full)
}

// scoreTask reports whether every keyword is in the task and how strongly it matches.
func scoreTask(t *store.Task, keywords []string) (int, bool) {
	title := strings.ToLower(t.Title)
	body := strings.ToLower(t.Body)
	tags := make([]string, len(t.Tags))
	for i, tag := range t.Tags {
		tags[i] = strings.ToLower(tag)
	}

	score := 0
	for _, keyword := range keywords {
		k := strings.ToLower(keyword)
		hit := false
		if strings.Contains(title, k) {
			score += 5
			hit = true
		}
		for _, tag := range tags {
			if strings.Contains(tag, k) {
				score += 4
				hit = true
				break
			}
		}
		if strings.Contains(body, k) {
			score += 1
			hit = true
		}
		if !hit {
			return 0, false
		}
	}
	return score, true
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

	ranks := groupRanks(s)
	var ready []*store.Task
	for _, task := range s.Tasks {
		if !f.matches(task, groupDir, byGroup) || !c.ready(s, task) {
			continue
		}
		ready = append(ready, task)
	}
	sort.SliceStable(ready, func(i, j int) bool {
		a, b := ready[i], ready[j]
		if a.Priority != b.Priority {
			return a.Priority < b.Priority
		}
		ri, rj := rank(ranks, a), rank(ranks, b)
		if ri != rj {
			return ri < rj
		}
		return a.ID < b.ID
	})
	if limit > 0 && len(ready) > limit {
		ready = ready[:limit]
	}
	if err := c.printTasks(ready, full); err != nil {
		return err
	}

	if c.global.json {
		return nil
	}
	return c.printHints(s, groupDir, byGroup, len(ready) > 0)
}

// ready reports whether the task is todo and every dependency exists and is done.
func (c *command) ready(s *store.Store, task *store.Task) bool {
	if task.Status != store.StatusTodo {
		return false
	}
	for _, dep := range task.Deps {
		d := s.Task(dep)
		if d == nil || d.Status != store.StatusDone {
			return false
		}
	}
	return true
}

// printHints names the groups that have no open tasks but are not closed yet, so that the next
// step (a exit review) is not forgotten. A --group filter narrows the hints to that group.
func (c *command) printHints(s *store.Store, groupDir string, byGroup, afterTasks bool) error {
	var hints []string
	for _, g := range s.Groups {
		if byGroup && g.Dir != groupDir {
			continue
		}
		if g.Status == store.GroupDone || g.Status == store.GroupDropped {
			continue
		}
		tasks := s.TasksIn(g.Dir)
		if len(tasks) == 0 {
			continue
		}
		open := false
		for _, task := range tasks {
			switch task.Status {
			case store.StatusTodo, store.StatusDoing, store.StatusBlocked:
				open = true
			}
		}
		if !open {
			hints = append(hints, fmt.Sprintf("%s: no open tasks — run atm group review %s", g.Dir, g.Dir))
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

// groupRanks numbers the groups in the order the store sorts them; root tasks come first.
func groupRanks(s *store.Store) map[string]int {
	ranks := make(map[string]int, len(s.Groups)+1)
	ranks[""] = 0
	for i, g := range s.Groups {
		ranks[g.Dir] = i + 1
	}
	return ranks
}

// rank is the position of a task's group; a task in a directory that is not a group comes last.
func rank(ranks map[string]int, t *store.Task) int {
	if r, ok := ranks[t.Group]; ok {
		return r
	}
	return len(ranks)
}
