---
id: cli-reads
title: CLI reads — show, list, search, next
status: doing
priority: 1
tags: [cli]
deps: [store-layout]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T18:36:35Z
---

## Context

The read side of the CLI, including the shared plumbing: argument parsing with `--dir` and
`--json` in either position, output formatting, exit codes and JSON shapes.

[Commands](../../docs/usage.md#5-commands), [search rules](../../docs/usage.md#51-search).

## Acceptance

- [ ] `show`, `list`, `search` and `next` work with the filters in the usage reference.
- [ ] Ordering: `list` by group order then id; `search` by score then most recently updated then
      id; `next` by priority, group order, id.
- [ ] `next` returns only `todo` tasks whose dependencies are all `done`.
- [ ] Human output is one line per task: id, title, status, tags; `show` prints the file.
- [ ] `--json` matches the shapes in the usage reference; `list`/`search`/`next` omit `body`
      unless `--full`.
- [ ] Exit codes `0`, `2` (usage), `3` (not found), `4` (invalid store); errors to stderr as
      `error: ...`.
- [ ] Tests call `cli.Run` with `t.TempDir()` and an injected environment (clock, `ATM_DIR`,
      working directory); golden JSON for one case per command.
