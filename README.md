# atm — agent task management

`atm` keeps a project's backlog as Markdown files in `.tasks/`, grouped in folders that each
carry their own spec. A small Go binary and an MCP server read and write those files; git is the
database. That is the point: a task is a diffable file that a human can read and an agent can
edit through the same tools, with no daemon, no account and no lock-in.

## Quick start

```sh
git clone https://github.com/stormaaja/agent-task-management
cd agent-task-management
make install          # go install ./cmd/atm; `make build` leaves ./atm instead
                      # needs Go 1.27+ and ~/go/bin on PATH

cd ~/my-project
atm init
atm group new phase-1 --kind phase --title "Phase 1 — Foundation"
atm new "First task" --group phase-1 --tag store
atm next
```

Agents read and write the same backlog through the MCP server, `atm mcp` on stdin/stdout.

## Docs

- [Usage](docs/usage.md) — folder layout, file formats, CLI reference, MCP tools.
- [Development](docs/development.md) — setup, the task cycle, the commands, the definition of
  done.
- [Design](docs/design.md) — why the formats and folders look like this.

## Status

Phases 1 (MVP) and 2 are done: the store, the CLI (`init`, `new`, `show`, `list`, `search`,
`update`, `move`, `rm`, `next`, `group`, `index`, `check`), the MCP server and both backlogs under
[`.tasks/`](.tasks/index.md) work today, and `review` is a task status of its own. Phase 3 collects
the polish the phase-2 audit left, and a `backlog` group keeps the v0 non-goals visible until
they are decided. No release yet — no tags, no packages, no CI; clone and `make install`. The
gate is local: `make check` plus a reviewer reading the diff.
