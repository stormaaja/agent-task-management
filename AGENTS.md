# AGENTS.md — atm (agent task management)

**Read this page, then the guide for the work in front of you.**

`atm` is a file-based task manager for agents and humans. Tasks are Markdown files in
`.tasks/`, grouped in folders that each carry their own spec. A small Go binary and an MCP
server read and write those files; git is the database.

## Which guide to read

| You are about to… | Read |
| ----------------- | ---- |
| use `atm`, create or edit tasks and groups | `docs/usage.md` |
| write, test, review or ship code in this repo | `docs/development.md` |
| ask why the formats and folders look like this | `docs/design.md` |
| see what this phase delivers | `.tasks/phase-1-mvp/index.md` |

The guides do not restate each other. `docs/development.md` holds the setup, the task cycle,
the commands and the definition of done; `docs/usage.md` holds the file formats, the CLI
reference and the MCP tools.

## The rules

- **R1 The files are the system.** `.tasks/` is the source of truth. Managed blocks (`<!--
  atm:* -->`) are generated: regenerate them with `atm index`, never edit them by hand.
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
- **R9 Dogfood.** This repo's own backlog lives in `.tasks/` and is worked with `atm`; while a
  command is missing, edit the files by hand.
- **R10 Tests own time and the filesystem.** Inject the clock, use `t.TempDir()`, never touch
  the network or a real home directory.
- **R11 Groups close through an exit review.** The last task in a group verifies the index's
  exit criteria, and `atm group close` refuses while a task is open, the newest review is not
  `done` or a criterion is unchecked. Never mark a group `done` by hand.
- **R12 Capture work as a task.** When something does not work as it should, when a plan or task
  is missing something it needs, or when a task spawns follow-up work, create a task for it
  (`atm new`, or the group index for a plan gap) instead of fixing it silently inside the
  current change.

## Where things are

| Path | What |
| ---- | ---- |
| `cmd/atm/` | `main`, wires the OS into the CLI |
| `internal/version/` | version reporting |
| `.tasks/` | the project's backlog: `index.md` plus one folder per group |
| `docs/` | design, development guide, usage reference |
| `.githooks/pre-commit` | runs `make check` (installed with `make install-hooks`) |
