---
id: cli-index
title: CLI index — refresh the managed blocks
status: done
priority: 2
tags: [cli]
deps: []
created: 2026-12-05T07:53:28Z
updated: 2026-12-05T14:26:15Z
---

## Context

`docs/usage.md` §5 and §6 list `index [GROUP]`, and `atm check` tells the user to "run atm index"
when a block is stale, but the CLI has no such command: `store.RefreshIndex` and the
`refreshIndexes` walk are only reached from mutating commands. A stale block found by `check`
therefore cannot be repaired with the tool that reported it.

Found while dogfooding `group-exit`, after closing a task: `atm index` answered "unknown
command".

## Acceptance

- [x] `atm index [GROUP]` refreshes that group's index and, as the store already does, every
      index above it; without an argument it refreshes the project root, every group and the
      tasks' own tables.
- [x] The output names the indexes written and the ones already current, so a run that changed
      nothing says so.
- [x] `--json` reports the refreshed paths and whether each was written.
- [x] An unknown group exits 3; a store that cannot load exits 4; nothing is written on either.
- [x] Tests drive `cli.Run` with `t.TempDir()`: a stale block repaired, an already current index
      not rewritten (modification time unchanged), a missing block appended and a bad group name.
- [x] `atm help`, `docs/usage.md` and the MCP `tasks_index` description agree with the command.

## Notes

Commit `4f22200`.

- The walk moved into the store as `RefreshGroup` and `RefreshAll`, and the CLI and the MCP
  `tasks_index` both call it, so the two commands cannot drift. The old `refreshIndexes` walk is
  now a thin wrapper: the mutating commands and `atm index` refresh through the same code.
- `RefreshGroup` needs the group's *directory*, not the name the user typed. A name is not a path
  segment, so `parentDir("sprint-1")` returned the project root and the walk skipped the parent —
  the first version of the test for a nested group caught it. Resolve the group first, then walk
  its `Dir`.
- The two entry points order their output differently on purpose: `atm index GROUP` reports the
  group first and its ancestors after it, `atm index` reports the root first. Documented, and
  pinned by tests — the reviewer caught an example that showed the group first for the whole-store
  run.
- "Already current is not rewritten" is tested by moving the file's modification time into the
  past with `os.Chtimes` between two runs: a rewrite goes through `rename` of a fresh temp file,
  so it cannot hide behind a coarse timestamp or a same-second write.
- The review asked for the store-level failure path (`RefreshAll` stops at the first failure and
  reports what it wrote before it); that is `TestRefreshAllStopsAtTheFirstFailure`.
- Unrelated and left uncommitted on purpose: the `exposure: direct` change in `.pi/mcp.json` and
  `integrations/skills_test.go`, which belongs to the MCP configuration and not to this task.
