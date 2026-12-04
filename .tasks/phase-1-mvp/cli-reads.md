---
id: cli-reads
title: CLI reads — show, list, search, next
status: done
priority: 1
tags: [cli]
deps: [store-layout]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T18:51:27Z
---

## Context

The read side of the CLI, including the shared plumbing: argument parsing with `--dir` and
`--json` in either position, output formatting, exit codes and JSON shapes.

[Commands](../../docs/usage.md#5-commands), [search rules](../../docs/usage.md#51-search).

## Acceptance

- [x] `show`, `list`, `search` and `next` work with the filters in the usage reference.
- [x] Ordering: `list` by group order then id; `search` by score then most recently updated then
      id; `next` by priority, group order, id.
- [x] `next` returns only `todo` tasks whose dependencies are all `done`.
- [x] Human output is one line per task: id, title, status, tags; `show` prints the file.
- [x] `--json` matches the shapes in the usage reference; `list`/`search`/`next` omit `body`
      unless `--full`.
- [x] Exit codes `0`, `2` (usage), `3` (not found), `4` (invalid store); errors to stderr as
      `error: ...`.
- [x] Tests call `cli.Run` with `t.TempDir()` and an injected environment (clock, `ATM_DIR`,
      working directory); golden JSON for one case per command.

## Notes

Commit: `ea34403` (implementation), reviewed green before the commit.

- `cli.Run(args, Env, stdout, stderr) int` is the only entry point: `Env` carries the working
  directory, `ATM_DIR` and the clock, so no command reads the process state itself and
  `cmd/atm` is pure wiring. Exit codes live in `cli` (`ExitOK`…`ExitInvalidStore`), not in
  `main`.
- Global flags are removed in one pre-pass over the whole argument list, which is what makes
  `--dir` and `--json` work on either side of the command. Everything after a bare `--` is a
  positional word.
- A store with findings is a hard failure (exit 4) for the read commands: showing a partial list
  would hide the broken files. The message names every file and points at `atm check`.
- `--full` was missed for `next` in the first pass even though the docs promised it; the review
  caught it and the fix added the flag, its usage text and a `next --json --full` test.
- The human line is `id  title  status  [tags]`, with no group: the group is in the JSON and in
  the usage examples, but the one-line form stays short and greppable. `docs/usage.md` was
  corrected to match, together with `version` being named as the exception that prints no JSON.
- The flag surface follows the docs exactly, so `--priority` is `list` only and `next` takes
  `--group`, `--tag`, `--limit`, `--full`; `next --status` is a usage error rather than a silent
  no-op, because a ready task is always `todo`.
- Note for the next session: pi-lens reported `c.show undefined` for the new files while
  `go build`, `go vet`, `gopls check` and `go test` were green — a stale gopls instance. Killing
  it and re-scanning cleared the reports.
