package cli

import (
	"github.com/stormaaja/agent-task-management/internal/mcpserver"
	"github.com/stormaaja/agent-task-management/internal/version"
)

// mcp serves the store over the Model Context Protocol on stdin/stdout. The store is resolved
// once, here, the same way as for every other command, so the session cannot follow the working
// directory afterwards. stdout carries the protocol; logs go to stderr.
func (c *command) mcp(args []string) error {
	if len(args) > 0 {
		return failf(ExitUsage, "usage: atm mcp")
	}
	dir, err := c.storeDir()
	if err != nil {
		return err
	}
	server := &mcpserver.Server{
		Dir:     dir,
		Version: version.Resolve().Version,
		In:      c.env.Stdin,
		Out:     c.out,
		Log:     c.err,
		Now:     c.env.Now,
	}
	if err := server.Serve(); err != nil {
		return &cmdError{code: ExitError, err: err}
	}
	return nil
}
