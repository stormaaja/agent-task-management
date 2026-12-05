package cli

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/stormaaja/agent-task-management/internal/store"
)

// init creates the store skeleton — .tasks/index.md — and refuses to touch one that exists.
func (c *command) init(args []string) error {
	const usage = "usage: atm init [TITLE] [--title T]"
	var title string
	defs := map[string]flagDef{
		"--title": {value: true, set: func(v string) error { title = v; return nil }},
	}
	positional, err := parseFlags(args, defs)
	if err != nil {
		return err
	}
	if len(positional) > 1 {
		return failf(ExitUsage, usage)
	}
	if len(positional) == 1 {
		if title != "" {
			return failf(ExitUsage, "%s: give the title once", usage)
		}
		title = positional[0]
	}
	title, err = oneLine("title", title)
	if err != nil {
		return err
	}

	dir, err := c.storeDir()
	if err != nil {
		return err
	}
	if title == "" {
		title = storeTitle(dir)
	}
	if err := store.Init(dir, title, c.now()); err != nil {
		return &cmdError{code: ExitInvalidStore, err: err}
	}

	if c.global.json {
		s, err := store.Load(dir)
		if err != nil {
			return &cmdError{code: ExitInvalidStore, err: err}
		}
		if s.Root == nil {
			return failf(ExitInvalidStore, "%s: no project index after init", dir)
		}
		return c.writeJSON(store.NewGroupJSON(s, s.Root, true))
	}
	_, err = fmt.Fprintf(c.out, "initialized %s\n", c.displayPath(filepath.Join(dir, "index.md")))
	return err
}

// oneLine trims a value and refuses one that carries a line break: the index body holds the
// title as its H1, so a second line would split it.
func oneLine(what, value string) (string, error) {
	value = strings.TrimSpace(value)
	if strings.ContainsAny(value, "\r\n") {
		return "", failf(ExitUsage, "%s must be one line", what)
	}
	return value, nil
}

// storeTitle names a new store nothing has titled yet: the store directory itself, or, when
// that directory is the conventional .tasks, the project directory holding it.
func storeTitle(dir string) string {
	if base := filepath.Base(dir); base != ".tasks" {
		return base
	}
	return filepath.Base(filepath.Dir(dir))
}
