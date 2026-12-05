package cli

import (
	"fmt"
	"os"
	"strconv"

	"github.com/stormaaja/agent-task-management/internal/store"
)

// group dispatches the group subcommands: new, list, show, review, close.
func (c *command) group(args []string) error {
	if len(args) == 0 {
		return failf(ExitUsage, "usage: atm group new|list|show|review|close ...; run atm help")
	}
	switch args[0] {
	case "new":
		return c.groupNew(args[1:])
	case "list":
		return c.groupList(args[1:])
	case "show":
		return c.groupShow(args[1:])
	case "review":
		return c.groupReview(args[1:])
	case "close":
		return c.groupClose(args[1:])
	}
	return failf(ExitUsage, "unknown group command %q; run atm help", args[0])
}

// groupNew creates a group: the index skeleton, then the parent's table.
func (c *command) groupNew(args []string) error {
	var (
		kind   string
		title  string
		parent string
		order  int
	)
	defs := map[string]flagDef{
		"--kind":   flagDef{value: true, set: func(v string) error { kind = v; return nil }},
		"--title":  flagDef{value: true, set: func(v string) error { title = v; return nil }},
		"--parent": flagDef{value: true, set: func(v string) error { parent = v; return nil }},
		"--order": flagDef{value: true, set: func(v string) error {
			n, err := strconv.Atoi(v)
			if err != nil {
				return failf(ExitUsage, "--order must be a number, got %q", v)
			}
			order = n
			return nil
		}},
	}
	positional, err := parseFlags(args, defs)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return failf(ExitUsage, "usage: atm group new NAME --kind K [--title T] [--parent G] [--order N]")
	}
	name := positional[0]
	if kind == "" {
		return failf(ExitUsage, "usage: atm group new NAME --kind K [--title T] [--parent G] [--order N]")
	}
	if err := checkSlug("group name", name); err != nil {
		return err
	}
	if err := checkSlug("kind", kind); err != nil {
		return err
	}

	s, err := c.load()
	if err != nil {
		return err
	}
	g, err := s.CreateGroup(name, kind, title, parent, order, c.now())
	if err != nil {
		return storeError(err)
	}

	if c.global.json {
		return c.writeJSON(store.NewGroupJSON(s, g, true))
	}
	_, err = fmt.Fprintf(c.out, "created %s (%s)\n", g.Name, c.displayPath(g.Path))
	return err
}

// checkSlug refuses a value that is not a slug before it reaches a path, and names the rule.
func checkSlug(what, value string) error {
	if value == "" || store.Slug(value) != value {
		return failf(ExitUsage, "%s %q is not a slug: lowercase letters, digits and single dashes", what, value)
	}
	return nil
}

// groupList prints every group, in the order the loader sorts them: order, then name.
func (c *command) groupList(args []string) error {
	if len(args) > 0 {
		return failf(ExitUsage, "usage: atm group list")
	}
	s, err := c.load()
	if err != nil {
		return err
	}
	if c.global.json {
		out := make([]store.GroupJSON, len(s.Groups))
		for i, g := range s.Groups {
			out[i] = store.NewGroupJSON(s, g, false)
		}
		return c.writeJSON(out)
	}
	for _, g := range s.Groups {
		counts := s.TaskCounts(g.Dir)
		if _, err := fmt.Fprintf(c.out, "%s  %s  %s  %d  %d\n", g.Dir, g.Kind, g.Status, counts.Tasks, counts.Done); err != nil {
			return err
		}
	}
	return nil
}

// groupReview creates the group's next exit-review task, the review that has to pass before the
// group can close.
func (c *command) groupReview(args []string) error {
	positional, err := parseFlags(args, map[string]flagDef{})
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return failf(ExitUsage, "usage: atm group review NAME")
	}
	s, err := c.load()
	if err != nil {
		return err
	}
	task, err := s.ReviewGroup(positional[0], c.now())
	if err != nil {
		return storeError(err)
	}
	if c.global.json {
		return c.writeJSON(store.NewTaskJSON(task, true))
	}
	_, err = fmt.Fprintf(c.out, "created %s (%s)\n", task.ID, c.displayPath(task.Path))
	return err
}

// groupClose marks the group done, or refuses and names every reason. The store owns the rules;
// this only reports which group closed.
func (c *command) groupClose(args []string) error {
	positional, err := parseFlags(args, map[string]flagDef{})
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return failf(ExitUsage, "usage: atm group close NAME")
	}
	s, err := c.load()
	if err != nil {
		return err
	}
	g, err := s.CloseGroup(positional[0], c.now())
	if err != nil {
		return storeError(err)
	}
	if c.global.json {
		return c.writeJSON(store.NewGroupJSON(s, g, true))
	}
	_, err = fmt.Fprintf(c.out, "closed %s (%s)\n", g.Dir, c.displayPath(g.Path))
	return err
}

// groupShow prints the group's index file: the spec is the file, byte for byte.
func (c *command) groupShow(args []string) error {
	positional, err := parseFlags(args, map[string]flagDef{})
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return failf(ExitUsage, "usage: atm group show NAME")
	}
	s, err := c.load()
	if err != nil {
		return err
	}
	g := s.Group(positional[0])
	if g == nil {
		return failf(ExitNotFound, "no group %q", positional[0])
	}
	if c.global.json {
		return c.writeJSON(store.NewGroupJSON(s, g, true))
	}
	src, err := os.ReadFile(g.Path)
	if err != nil {
		return &cmdError{code: ExitError, err: err}
	}
	_, err = c.out.Write(src)
	return err
}
