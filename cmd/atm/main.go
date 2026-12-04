// Command atm is a file-based task manager for agents and humans. It only wires the operating
// system into the CLI: the working directory, ATM_DIR, the clock, the standard streams and the
// exit code.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/stormaaja/agent-task-management/internal/cli"
)

func main() {
	work, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(cli.ExitError)
	}
	env := cli.Env{WorkDir: work, EnvDir: os.Getenv("ATM_DIR"), Now: time.Now, Stdin: os.Stdin}
	os.Exit(cli.Run(os.Args[1:], env, os.Stdout, os.Stderr))
}
