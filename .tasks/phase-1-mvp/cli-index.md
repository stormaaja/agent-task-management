---
id: cli-index
title: CLI index — refresh the managed blocks
status: todo
priority: 2
tags: [cli]
deps: []
created: 2026-12-05T07:53:28Z
updated: 2026-12-05T07:53:28Z
---

## Context

`docs/usage.md` §5 and §6 list `index [GROUP]`, and `atm check` tells the user to "run atm index"
when a block is stale, but the CLI has no such command: `store.RefreshIndex` and the
`refreshIndexes` walk are only reached from mutating commands. A stale block found by `check`
therefore cannot be repaired with the tool that reported it.

Found while dogfooding `group-exit`, after closing a task: `atm index` answered "unknown
command".

## Acceptance

- [ ] `atm index [GROUP]` refreshes that group's index and, as the store already does, every
      index above it; without an argument it refreshes the project root, every group and the
      tasks' own tables.
- [ ] The output names the indexes written and the ones already current, so a run that changed
      nothing says so.
- [ ] `--json` reports the refreshed paths and whether each was written.
- [ ] An unknown group exits 3; a store that cannot load exits 4; nothing is written on either.
- [ ] Tests drive `cli.Run` with `t.TempDir()`: a stale block repaired, an already current index
      not rewritten (modification time unchanged), a missing block appended and a bad group name.
- [ ] `atm help`, `docs/usage.md` and the MCP `tasks_index` description agree with the command.
