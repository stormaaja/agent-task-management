package cli

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/stormaaja/agent-task-management/internal/store"
)

// checkFindingJSON is one finding in the JSON form of check: the path it was found at and the
// reason, the same two parts the text form prints as "path: reason".
type checkFindingJSON struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// checkJSON is the JSON form of check (usage §7).
type checkJSON struct {
	Findings []checkFindingJSON `json:"findings"`
	Tasks    int                `json:"tasks"`
	Groups   int                `json:"groups"`
}

// check validates the whole store and prints every finding, one per line. A store with findings
// exits 4 even when the command itself succeeded, so a hook can rely on the exit code alone.
func (c *command) check(args []string) error {
	if len(args) > 0 {
		return failf(ExitUsage, "usage: atm check")
	}
	dir, err := c.storeDir()
	if err != nil {
		return err
	}
	s, err := store.Load(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return failf(ExitInvalidStore, "no store at %s; run atm init", dir)
		}
		return &cmdError{code: ExitInvalidStore, err: err}
	}

	findings := s.Check()
	if c.global.json {
		out := checkJSON{Findings: make([]checkFindingJSON, len(findings)), Tasks: len(s.Tasks), Groups: len(s.Groups)}
		for i, f := range findings {
			out.Findings[i] = checkFindingJSON{Path: f.Path, Message: f.Msg}
		}
		if err := c.writeJSON(out); err != nil {
			return err
		}
	} else {
		for _, f := range findings {
			if _, err := fmt.Fprintln(c.out, f.Error()); err != nil {
				return err
			}
		}
	}
	if len(findings) > 0 {
		return &silentExit{code: ExitInvalidStore}
	}
	return nil
}
