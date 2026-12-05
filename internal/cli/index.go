package cli

import (
	"fmt"

	"github.com/stormaaja/agent-task-management/internal/store"
)

// index refreshes the managed blocks: the named group's index and every index above it, or every
// index in the store. It is the repair `check` points at, so it reports which files it wrote and
// which were already current.
func (c *command) index(args []string) error {
	positional, err := parseFlags(args, map[string]flagDef{})
	if err != nil {
		return err
	}
	if len(positional) > 1 {
		return failf(ExitUsage, "usage: atm index [GROUP]")
	}

	s, err := c.load()
	if err != nil {
		return err
	}

	var refreshed []store.IndexRefresh
	if len(positional) == 1 {
		g := s.Group(positional[0])
		if g == nil {
			return failf(ExitNotFound, "no group %q", positional[0])
		}
		// The walk goes up the directory tree, so it needs the directory and not the name.
		refreshed, err = s.RefreshGroup(g.Dir)
	} else {
		refreshed, err = s.RefreshAll()
	}
	if err != nil {
		return storeError(err)
	}

	if c.global.json {
		out := make([]store.IndexJSON, len(refreshed))
		for i, r := range refreshed {
			out[i] = store.NewIndexJSON(r)
		}
		return c.writeJSON(out)
	}
	if len(refreshed) == 0 {
		_, err = fmt.Fprintln(c.out, "no indexes to refresh")
		return err
	}
	for _, r := range refreshed {
		state := "current"
		if r.Written {
			state = "wrote"
		}
		if _, err := fmt.Fprintf(c.out, "%s %s\n", state, c.displayPath(r.Group.Path)); err != nil {
			return err
		}
	}
	return nil
}
