package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/stormaaja/agent-task-management/internal/store"
)

// new creates a task: the id from the title or --id, the defaults of the format, then the file
// and the indexes it touched.
func (c *command) new(args []string) error {
	var (
		group    string
		groupSet bool
		id       string
		priority = store.PriorityNormal
		tags     []string
		deps     []string
		body     bodyInput
	)
	defs := map[string]flagDef{
		"--group": flagDef{value: true, set: func(v string) error { group, groupSet = v, true; return nil }},
		"--id":    flagDef{value: true, set: func(v string) error { id = v; return nil }},
		"--priority": flagDef{value: true, set: func(v string) error {
			return parsePriority(&priority, v)
		}},
		"--tag": appendFlag(&tags),
		"--dep": appendFlag(&deps),
	}
	body.define(defs)
	positional, err := parseFlags(args, defs)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return failf(ExitUsage, "usage: atm new TITLE [--group G] [--id ID] [--priority N] [--tag t]... [--dep ID]... [--body -]")
	}
	title := positional[0]
	if strings.TrimSpace(title) == "" {
		return failf(ExitUsage, "title cannot be empty")
	}

	s, err := c.load()
	if err != nil {
		return err
	}
	if id == "" {
		id = store.Slug(title)
		if id == "" {
			return failf(ExitUsage, "cannot derive an id from %q; pass --id", title)
		}
	}
	if err := checkID(id); err != nil {
		return err
	}
	dir, err := c.targetGroup(s, group, groupSet)
	if err != nil {
		return err
	}
	content, err := body.read(c)
	if err != nil {
		return err
	}

	now := c.now()
	task := &store.Task{
		ID:       id,
		Title:    title,
		Status:   store.StatusTodo,
		Priority: priority,
		Tags:     tags,
		Deps:     deps,
		Created:  now,
		Updated:  now,
		Body:     store.NormalizeBody(content),
		Group:    dir,
	}
	if err := s.AddTask(task); err != nil {
		return storeError(err)
	}

	if c.global.json {
		return c.writeJSON(newTaskJSON(task, true))
	}
	_, err = fmt.Fprintf(c.out, "created %s (%s)\n", task.ID, c.displayPath(task.Path))
	return err
}

// update changes only the fields named on the command line. updated always moves.
func (c *command) update(args []string) error {
	var u updateFlags
	defs := u.define(make(map[string]flagDef))
	positional, err := parseFlags(args, defs)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return failf(ExitUsage, "usage: atm update ID [--title T] [--status S] [--priority N] "+
			"[--add-tag t|--remove-tag t|--tags a,b] [--add-dep ID|--remove-dep ID] [--body -]")
	}
	if !u.named() {
		return failf(ExitUsage, "update %s: nothing to change", positional[0])
	}

	s, err := c.load()
	if err != nil {
		return err
	}
	task := s.Task(positional[0])
	if task == nil {
		return failf(ExitNotFound, "no task with id %q", positional[0])
	}
	if err := u.apply(c, task); err != nil {
		return err
	}
	task.Updated = c.now()

	if err := s.SaveTask(task); err != nil {
		return storeError(err)
	}

	if c.global.json {
		return c.writeJSON(newTaskJSON(task, true))
	}
	_, err = fmt.Fprintf(c.out, "updated %s (%s)\n", task.ID, c.displayPath(task.Path))
	return err
}

// updateFlags is what `atm update` may change. Every flag records that it was named, so that a
// field the command line did not mention stays as it is.
type updateFlags struct {
	title                                     string
	status                                    store.Status
	priority                                  int
	tags, addTags, removeTags                 []string
	addDeps, removeDeps                       []string
	body                                      bodyInput
	titleSet, statusSet, prioritySet, tagsSet bool
}

// define registers the update flags.
func (u *updateFlags) define(defs map[string]flagDef) map[string]flagDef {
	u.priority = store.PriorityNormal
	defs["--title"] = flagDef{value: true, set: func(v string) error { u.titleSet, u.title = true, v; return nil }}
	defs["--status"] = flagDef{value: true, set: func(v string) error {
		u.statusSet = true
		return parseStatus(&u.status, v)
	}}
	defs["--priority"] = flagDef{value: true, set: func(v string) error {
		u.prioritySet = true
		return parsePriority(&u.priority, v)
	}}
	defs["--tags"] = flagDef{value: true, set: func(v string) error {
		u.tagsSet, u.tags = true, splitList(v)
		return nil
	}}
	defs["--add-tag"] = appendFlag(&u.addTags)
	defs["--remove-tag"] = appendFlag(&u.removeTags)
	defs["--add-dep"] = appendFlag(&u.addDeps)
	defs["--remove-dep"] = appendFlag(&u.removeDeps)
	u.body.define(defs)
	return defs
}

// named reports whether the command line named any field.
func (u *updateFlags) named() bool {
	return u.titleSet || u.statusSet || u.prioritySet || u.tagsSet || u.body.set ||
		len(u.addTags) > 0 || len(u.removeTags) > 0 || len(u.addDeps) > 0 || len(u.removeDeps) > 0
}

// apply changes the named fields of task and nothing else.
func (u *updateFlags) apply(c *command, task *store.Task) error {
	if u.titleSet {
		if strings.TrimSpace(u.title) == "" {
			return failf(ExitUsage, "title cannot be empty")
		}
		task.Title = u.title
	}
	if u.statusSet {
		task.Status = u.status
	}
	if u.prioritySet {
		task.Priority = u.priority
	}
	if u.tagsSet {
		task.Tags = u.tags
	}
	task.Tags = addAndRemove(task.Tags, u.addTags, u.removeTags)
	task.Deps = addAndRemove(task.Deps, u.addDeps, u.removeDeps)
	if u.body.set {
		content, err := u.body.read(c)
		if err != nil {
			return err
		}
		task.Body = store.NormalizeBody(content)
	}
	return nil
}

// move renames a task's file into another group, keeping the id. An empty --group moves the
// task to the project root.
func (c *command) move(args []string) error {
	var (
		group    string
		groupSet bool
	)
	defs := map[string]flagDef{
		"--group": flagDef{value: true, set: func(v string) error { group, groupSet = v, true; return nil }},
	}
	positional, err := parseFlags(args, defs)
	if err != nil {
		return err
	}
	if len(positional) != 1 || !groupSet {
		return failf(ExitUsage, "usage: atm move ID --group G")
	}

	s, err := c.load()
	if err != nil {
		return err
	}
	task := s.Task(positional[0])
	if task == nil {
		return failf(ExitNotFound, "no task with id %q", positional[0])
	}
	dir, err := c.targetGroup(s, group, groupSet)
	if err != nil {
		return err
	}
	if err := s.MoveTask(task, dir); err != nil {
		return storeError(err)
	}

	if c.global.json {
		return c.writeJSON(newTaskJSON(task, false))
	}
	target := task.Group
	if target == "" {
		target = "the project root"
	}
	_, err = fmt.Fprintf(c.out, "moved %s to %s\n", task.ID, target)
	return err
}

// rm deletes a task file, unless another task depends on it.
func (c *command) rm(args []string) error {
	force := false
	defs := map[string]flagDef{
		"--force": flagDef{set: func(string) error { force = true; return nil }},
	}
	positional, err := parseFlags(args, defs)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return failf(ExitUsage, "usage: atm rm ID [--force]")
	}
	id := positional[0]

	s, err := c.load()
	if err != nil {
		return err
	}
	if s.Task(id) == nil {
		return failf(ExitNotFound, "no task with id %q", id)
	}
	if err := s.RemoveTask(id, force); err != nil {
		return storeError(err)
	}

	if c.global.json {
		return c.writeJSON(struct {
			ID      string `json:"id"`
			Deleted bool   `json:"deleted"`
		}{id, true})
	}
	_, err = fmt.Fprintln(c.out, "deleted "+id)
	return err
}

// targetGroup resolves the --group value of a write command. Without the flag, a task goes to
// the only group, or to the project root when there is more than one; an explicitly empty value
// always means the project root.
func (c *command) targetGroup(s *store.Store, name string, set bool) (string, error) {
	if name == "" {
		if !set && len(s.Groups) == 1 {
			return s.Groups[0].Dir, nil
		}
		if s.Root == nil {
			return "", failf(ExitInvalidStore, "%s: no index.md to hold a root task; pass --group", s.Dir)
		}
		return "", nil
	}
	g := s.Group(name)
	if g == nil {
		return "", failf(ExitNotFound, "no group %q", name)
	}
	return g.Dir, nil
}

// checkID refuses an id that is not a slug before it reaches a path, and names the rule.
func checkID(id string) error {
	if store.Slug(id) != id || id == "" {
		return failf(ExitUsage, "id %q is not a slug: lowercase letters, digits and single dashes", id)
	}
	return nil
}

// storeError maps a store failure to the exit code it deserves.
func storeError(err error) error {
	var conflict *store.Conflict
	var missing *store.NotFound
	switch {
	case errors.As(err, &conflict):
		return &cmdError{code: ExitInvalidStore, err: err}
	case errors.As(err, &missing):
		return &cmdError{code: ExitNotFound, err: err}
	}
	return &cmdError{code: ExitError, err: err}
}

// now is the injected clock, in UTC and to the second: the file format does not carry a
// fraction, so a nanosecond clock would churn a rewrite.
func (c *command) now() time.Time {
	return c.env.Now().UTC().Truncate(time.Second)
}

// displayPath renders a file for a human: relative to the working directory when it is inside
// it, absolute otherwise.
func (c *command) displayPath(path string) string {
	if c.env.WorkDir == "" {
		return path
	}
	rel, err := filepath.Rel(c.env.WorkDir, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return path
	}
	return filepath.ToSlash(rel)
}

// bodyInput is --body, --body - (stdin) and --body-file.
type bodyInput struct {
	set  bool
	text string
	file string
}

// define registers the three body flags.
func (b *bodyInput) define(defs map[string]flagDef) {
	defs["--body"] = flagDef{value: true, set: func(v string) error {
		b.set, b.text, b.file = true, v, ""
		return nil
	}}
	defs["--body-file"] = flagDef{value: true, set: func(v string) error {
		b.set, b.text, b.file = true, "", v
		return nil
	}}
}

// read returns the body the flags ask for.
func (b *bodyInput) read(c *command) (string, error) {
	if !b.set {
		return "", nil
	}
	if b.file != "" {
		data, err := os.ReadFile(b.file)
		if err != nil {
			return "", &cmdError{code: ExitError, err: err}
		}
		return string(data), nil
	}
	if b.text != "-" {
		return b.text, nil
	}
	if c.env.Stdin == nil {
		return "", failf(ExitError, "--body - needs stdin")
	}
	data, err := io.ReadAll(c.env.Stdin)
	if err != nil {
		return "", &cmdError{code: ExitError, err: err}
	}
	return string(data), nil
}

// appendFlag registers a repeatable flag that collects its values.
func appendFlag(into *[]string) flagDef {
	return flagDef{value: true, set: func(v string) error {
		value := strings.TrimSpace(v)
		if value == "" {
			return failf(ExitUsage, "empty value")
		}
		*into = append(*into, value)
		return nil
	}}
}

// parsePriority validates a --priority value.
func parsePriority(p *int, v string) error {
	n, err := strconv.Atoi(v)
	if err != nil || !store.CheckPriority(n) {
		return failf(ExitUsage, "priority must be 1, 2 or 3, got %q", v)
	}
	*p = n
	return nil
}

// parseStatus validates a --status value.
func parseStatus(s *store.Status, v string) error {
	status := store.Status(v)
	if !status.Valid() {
		return failf(ExitUsage, "unknown status %q", v)
	}
	*s = status
	return nil
}

// splitList turns a comma-separated flag value into items; an empty value is an empty list.
func splitList(v string) []string {
	var out []string
	for _, item := range strings.Split(v, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

// addAndRemove applies the --add-* and --remove-* flags to a list, keeping its order.
func addAndRemove(list, add, remove []string) []string {
	out := make([]string, 0, len(list)+len(add))
	for _, item := range list {
		if !containsFold(remove, item) {
			out = append(out, item)
		}
	}
	for _, item := range add {
		if !containsFold(out, item) {
			out = append(out, item)
		}
	}
	return out
}

// containsFold reports whether list holds item, case-insensitively, so a tag is not added twice
// under two spellings.
func containsFold(list []string, item string) bool {
	for _, have := range list {
		if strings.EqualFold(have, item) {
			return true
		}
	}
	return false
}
