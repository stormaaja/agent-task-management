---
id: cli-writes
title: "CLI writes — new, update, move, rm"
status: done
priority: 1
tags: [cli, store]
deps: [cli-reads, index-refresh, line-endings]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T19:57:47Z
---

## Context

The mutating commands. They share one write path: mutate the model, write the file atomically,
refresh the indexes that were touched, print the new state.

## Acceptance

- [x] `new` derives the id from the title, accepts `--id`, and fails with a `<group>-<slug>`
      suggestion when the id is taken; `--body -` reads stdin.
- [x] A new task defaults to `status: todo`, `priority: 2`, empty tags and deps, and the injected
      clock for both timestamps.
- [x] `update` changes only the fields named on the command line; `updated` always moves.
- [x] `move` renames the file with the same id and refreshes both groups.
- [x] `rm` refuses while another task depends on it, unless `--force`.
- [x] Every mutating command refreshes the managed blocks of the indexes it touched.
- [x] Failures leave the store unchanged: a duplicate id, an unknown group, an unknown
      dependency and a refused `rm` write nothing.
- [x] The new state is printed (or emitted with `--json`), matching the read commands.
- [x] Tests cover each command, the refusal paths, and a write into a group with no index
      block yet.

## Notes

The write path lives in `internal/store/store.go` (`AddTask`, `SaveTask`, `MoveTask`,
`RemoveTask`): validate, write the file atomically, update the in-memory model, refresh. There
is no separate transaction: **the file wins and the refresh is the recovery step**. If an index
turn fails after the file was written or renamed, the command exits non-zero with the index
path and `atm index` repairs it; a half-written file is not possible because every write goes
through `writeFileAtomic`.

Which indexes are touched: the task's own group and every ancestor, because a task changes its
group's table and the `tasks`/`done` counts its parent lists. `atm index` was not in scope, so
the refresh is the same mechanism `index-refresh` built.

`--group ""` means the project root for `new` and `move`, and the same value is what `new`
picks when several groups exist; a `move` can therefore put a task back.

A bad `--id` or an empty `--title` is a usage error (exit 2) and is refused by the CLI before
the store sees it, so no path is ever joined from an unvalidated id. Cycle detection is left to
`check-command`: a write refuses a self-dependency and an unknown dependency, not a cycle.

Timestamps come from the injected clock truncated to the second, so a nanosecond clock cannot
inject a fraction the format never carries.

Follow-ups this task surfaced: `title-quoting` (a comma in a title forced a quoted rewrite on
the first `atm update`).

Landed in e5242ba; `line-endings` in 22cdfa7.
