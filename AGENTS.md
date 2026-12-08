# AGENTS.md — atm (agent task management)

**Read this page, then the guide for the work in front of you.**

`atm` is a file-based task manager for agents and humans. Tasks are Markdown files in
`.tasks/`, grouped in folders that each carry their own spec. A small Go binary and an MCP
server read and write those files; git is the database.

**Agents work the backlog through the `atm` MCP tools**, the `tasks_*` set served by the `atm`
MCP server, among them: read with `tasks_get`, `tasks_list`, `tasks_next` and `tasks_search`,
write with `tasks_add`, `tasks_update` and `tasks_move`, group with `tasks_groups`,
`tasks_group_add` and `tasks_group_close`, keep the indexes honest with `tasks_index` and
`tasks_check`. An agent never
writes those files by hand; the tools exist so that it does not have to.

## Which guide to read

| You are about to… | Read |
| ----------------- | ---- |
| work tasks and groups through the `tasks_*` tools | `docs/usage.md` |
| write, test, review or ship code in this repo | `docs/development.md` |
| ask why the formats and folders look like this | `docs/design.md` |
| see what the active phase delivers | `.tasks/phase-4-release/index.md` |

The guides do not restate each other. `docs/development.md` holds the setup, the task cycle,
the commands and the definition of done; `docs/usage.md` holds the file formats, the CLI
reference and the MCP tools.

## The rules

- **R1 The files are the system.** `.tasks/` is the source of truth. Managed blocks (`<!--
  atm:* -->`) are generated: `tasks_index` rewrites them, and nothing writes them by hand.
- **R2 TDD.** Failing test first, then the code. No production code without a test that
  needed it.
- **R3 `main` is always green.** Trunk-based: no feature branches, no merge commits; small
  commits, each one passing `make check`.
- **R4 `make check` gates every commit.** The pre-commit hook runs it. Bypass deliberately with
  `--no-verify`, never habitually.
- **R5 Review before commit.** A read-only reviewer sub-agent checks the diff against the
  checklist in `docs/development.md` §6 and ends with `VERDICT: GREEN` or `VERDICT: BLOCKED`.
  No green light, no commit.
- **R6 Docs describe behaviour that exists.** A command, flag or format change updates
  `docs/usage.md` in the same commit that makes it true.
- **R7 Standard library first.** A new dependency needs a justification in the commit message.
- **R8 Secrets and personal data never enter the repo.**
- **R9 Dogfood.** This repo's own backlog lives in `.tasks/` and is worked with the `atm` tools:
  read the task before you change it, claim it with `tasks_update`, record what you learn in its
  body. Never hand-edit a task, an index or a managed block — when a tool cannot do it, say so
  and raise the task (R12).
- **R10 Tests own time and the filesystem.** Inject the clock, use `t.TempDir()`, never touch
  the network or a real home directory.
- **R11 Groups close through an exit review.** The last task in a group verifies the index's
  exit criteria. A group closes only when the index has an exit criteria section, every task in
  it is closed, the newest review is `done` and every criterion is checked; anything short of
  that is refused, not worked around.
- **R12 Capture work as a task.** When something does not work as it should, when a plan or task
  is missing something it needs, or when a task spawns follow-up work, create a task for it with
  `tasks_add` instead of fixing it silently inside the current change.

## Where things are

| Path | What |
| ---- | ---- |
| `cmd/atm/` | `main`, wires the OS into the CLI |
| `internal/cli/` | commands, flags and output; calls the store |
| `internal/store/` | resolution, parsing, writing, index blocks, validation |
| `internal/mcpserver/` | the `tasks_*` MCP tools over the store |
| `internal/version/` | version reporting |
| `integrations/` | the pi and claude-code skills that point an agent at `atm mcp` |
| `.tasks/` | the project's backlog: `index.md` plus one folder per group |
| `docs/` | design, development guide, usage reference |
| `.githooks/pre-commit` | runs `make check` (installed with `make install-hooks`) |
| `.goreleaser.yaml` | the release build: four tarballs, `checksums.txt`, the changelog |
| `.github/workflows/release.yml` | the one workflow: `make check`, then publish on a `v*` tag |
| `dist/` | release artifacts from `make release-snapshot`; generated, not committed |
