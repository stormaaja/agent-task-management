// Package cli implements the atm command line: global flags, dispatch, filters, output and exit
// codes. It holds no process state of its own — the environment arrives in Env and output goes
// to the writers Run is given — so tests drive every command against a temporary store.
package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"time"

	"github.com/stormaaja/agent-task-management/internal/store"
	"github.com/stormaaja/agent-task-management/internal/version"
)

// Exit codes, as documented in the usage reference (§5).
const (
	ExitOK           = 0
	ExitError        = 1
	ExitUsage        = 2
	ExitNotFound     = 3
	ExitInvalidStore = 4
)

// Env is everything a command takes from the process.
type Env struct {
	// WorkDir is the working directory; a relative --dir and ATM_DIR resolve against it.
	WorkDir string
	// EnvDir is ATM_DIR. It is used only when --dir is empty.
	EnvDir string
	// Now is the clock. The read commands ignore it; commands that write take their
	// timestamps from it.
	Now func() time.Time
	// Stdin is the input a command reads when it is told to (`--body -`).
	Stdin io.Reader
}

// Run executes one command and returns its exit code. Output goes to stdout; a failure prints
// "error: ..." to stderr. Run never calls os.Exit.
func Run(args []string, env Env, stdout, stderr io.Writer) int {
	err := run(args, env, stdout, stderr)
	if err == nil {
		return ExitOK
	}
	var se *silentExit
	if errors.As(err, &se) {
		return se.code
	}
	code := ExitError
	var ce *cmdError
	if errors.As(err, &ce) {
		code = ce.code
	}
	fmt.Fprintf(stderr, "error: %v\n", err)
	return code
}

// silentExit is an exit code the command has already reported in its output: Run returns the
// code without printing an error line. `check` uses it for a store with findings.
type silentExit struct{ code int }

func (e *silentExit) Error() string { return fmt.Sprintf("exit %d", e.code) }

// cmdError carries the exit code a failure maps to.
type cmdError struct {
	code int
	err  error
}

func (e *cmdError) Error() string { return e.err.Error() }
func (e *cmdError) Unwrap() error { return e.err }

// failf builds a command error with an exit code.
func failf(code int, format string, a ...any) error {
	return &cmdError{code: code, err: fmt.Errorf(format, a...)}
}

// command is one invocation: the injected environment, the writers and the global flags.
type command struct {
	env    Env
	out    io.Writer
	err    io.Writer
	global globals
}

// globals are the flags that may appear before or after the command name.
type globals struct {
	dir  string
	json bool
}

func run(args []string, env Env, stdout, stderr io.Writer) error {
	g, rest, err := splitGlobals(args)
	if err != nil {
		return err
	}
	if len(rest) == 0 {
		return failf(ExitUsage, "no command; run atm help")
	}
	c := &command{env: env, out: stdout, err: stderr, global: g}
	return c.dispatch(rest[0], rest[1:])
}

func (c *command) dispatch(name string, args []string) error {
	switch name {
	case "init":
		return c.init(args)
	case "show":
		return c.show(args)
	case "list":
		return c.list(args)
	case "search":
		return c.search(args)
	case "next":
		return c.next(args)
	case "new":
		return c.new(args)
	case "update":
		return c.update(args)
	case "move":
		return c.move(args)
	case "rm":
		return c.rm(args)
	case "group":
		return c.group(args)
	case "index":
		return c.index(args)
	case "check":
		return c.check(args)
	case "mcp":
		return c.mcp(args)
	case "version":
		if len(args) > 0 {
			return failf(ExitUsage, "version takes no arguments")
		}
		info := version.Resolve()
		fmt.Fprintln(c.out, info.Version)
		if info.Commit != "" {
			fmt.Fprintf(c.out, "commit: %s\n", info.Commit)
		}
		if info.Date != "" {
			fmt.Fprintf(c.out, "built: %s\n", info.Date)
		}
		return nil
	case "help":
		return c.help(args)
	}
	return failf(ExitUsage, "unknown command %q; run atm help", name)
}

// splitGlobals pulls --dir and --json out of args, wherever they appear, and returns the
// remaining words. Everything after a bare "--" is a word, never a flag.
func splitGlobals(args []string) (globals, []string, error) {
	var g globals
	rest := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			return g, append(rest, args[i+1:]...), nil
		case arg == "--json":
			g.json = true
		case arg == "--dir":
			if i+1 >= len(args) {
				return g, nil, failf(ExitUsage, "--dir needs a path")
			}
			i++
			g.dir = args[i]
		case strings.HasPrefix(arg, "--dir="):
			g.dir = strings.TrimPrefix(arg, "--dir=")
			if g.dir == "" {
				return g, nil, failf(ExitUsage, "--dir needs a path")
			}
		default:
			rest = append(rest, arg)
		}
	}
	return g, rest, nil
}

// flagDef is one flag a command accepts: whether it takes a value and where the value goes.
type flagDef struct {
	value bool
	set   func(string) error
}

// parseFlags consumes the flags in defs and returns the positional arguments. Every other
// flag-shaped word is a usage error, so a typo never silently changes what a command does.
func parseFlags(args []string, defs map[string]flagDef) ([]string, error) {
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			return append(positional, args[i+1:]...), nil
		}
		name, value, hasValue := strings.Cut(arg, "=")
		def, ok := defs[name]
		if !ok {
			if strings.HasPrefix(arg, "-") && arg != "-" {
				return nil, failf(ExitUsage, "unknown flag %q", name)
			}
			positional = append(positional, arg)
			continue
		}
		if def.value {
			if !hasValue {
				if i+1 >= len(args) {
					return nil, failf(ExitUsage, "%s needs a value", name)
				}
				i++
				value = args[i]
			}
		} else if hasValue {
			return nil, failf(ExitUsage, "%s takes no value", name)
		}
		if err := def.set(value); err != nil {
			return nil, err
		}
	}
	return positional, nil
}

// storeDir resolves the .tasks directory. A store that cannot be resolved is an exit-4
// failure, like every other store problem.
func (c *command) storeDir() (string, error) {
	dir, err := store.Resolve(store.Env{Dir: c.global.dir, EnvDir: c.env.EnvDir, WorkDir: c.env.WorkDir})
	if err != nil {
		return "", &cmdError{code: ExitInvalidStore, err: err}
	}
	return dir, nil
}

// load resolves and reads the store. A store that is missing or holds an unparsable file is an
// exit-4 failure, never a silently shorter list.
func (c *command) load() (*store.Store, error) {
	dir, err := c.storeDir()
	if err != nil {
		return nil, err
	}
	s, err := store.Load(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, failf(ExitInvalidStore, "no store at %s; run atm init", dir)
		}
		return nil, &cmdError{code: ExitInvalidStore, err: err}
	}
	if len(s.Findings) > 0 {
		return nil, findingsError(s)
	}
	return s, nil
}

// findingsError reports every file that failed to load, one per line under the summary.
func findingsError(s *store.Store) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %d file(s) do not load; run atm check", s.Dir, len(s.Findings))
	for _, f := range s.Findings {
		fmt.Fprintf(&b, "\n  %s", f.Error())
	}
	return &cmdError{code: ExitInvalidStore, err: errors.New(b.String())}
}

// help prints the command overview, or the line of the one command it is given.
func (c *command) help(args []string) error {
	if len(args) > 1 {
		return failf(ExitUsage, "usage: atm help [COMMAND]")
	}
	if len(args) == 0 {
		fmt.Fprint(c.out, helpText)
		return nil
	}
	name := args[0]
	for _, line := range strings.Split(strings.TrimSpace(helpCommands), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), name+" ") {
			fmt.Fprintln(c.out, line)
			return nil
		}
	}
	return failf(ExitUsage, "unknown command %q; run atm help", name)
}

const helpText = `usage: atm [--dir PATH] [--json] <command> [flags] [args]

` + helpCommands + `

Filters for list and search (next takes --group and --tag):
` + filterUsage +
	`
--full adds the body to the JSON output of list, search and next.` + "\n"

// helpCommands lists the implemented commands, one per line: the same text `atm help COMMAND`
// prints.
const helpCommands = `init [TITLE] [--title T]
                                Create .tasks/index.md; error if it exists
new TITLE [--group G] [--id ID] [--priority N] [--tag t]... [--dep ID]... [--body -]
                                Create a task
show ID                         Print a task
list [filters] [--priority N] [--full]
                                List tasks, by group order then id
search KEYWORDS... [filters] [--full]
                                Find tasks, best match first
update ID [--title T] [--status S] [--priority N] [--tags a,b]
         [--add-tag t]... [--remove-tag t]... [--add-dep ID]...
         [--remove-dep ID]... [--body -]
                                Change only the fields you name
move ID --group G               Move a task to another group
rm ID [--force]                 Delete a task
next [--group G] [--tag t]... [--limit N] [--full]
                                Ready tasks: todo, every dep done
group new NAME --kind K [--title T] [--parent G] [--order N]
                                Create a group
group list                      List groups with task counts
group show NAME                 Print a group's index
group review NAME               Review the group against its exit criteria
group close NAME                Close the group, if its review and criteria allow
index [GROUP]                   Regenerate the managed blocks; one group and its parents, or all
check                           Validate the store; exit 4 on findings
mcp                             Serve MCP on stdin/stdout
version                         Print the build identity
help [COMMAND]                  Print this text`

// filterUsage documents the shared filter flags.
const filterUsage = `  --group G        only tasks in group G (directory or name)
  --status S       only tasks with status S; repeatable (list and search)
  --tag t          only tasks carrying tag t; repeatable`
