---
id: check-command
title: check validates the store
status: done
priority: 2
tags: [cli, store]
deps: [index-refresh]
created: 2026-12-04T13:05:00Z
updated: 2026-12-05T06:06:10Z
---

## Context

`check` is the single definition of a valid store, and the one command a hook, an agent or a
human can trust without reading the code. See [design §8](../../docs/design.md#8-validation).

## Acceptance

- [x] Reports, one line each with a path: missing or non-project root index, a directory without
      `index.md`, an unparsable task, an id that differs from its file name, a duplicate id, an
      unknown status or priority, a dependency on a missing task, a self-dependency, a dependency
      cycle (with the cycle), and a missing or stale managed block.
- [x] Reports a `done` group whose tasks are not all `done`/`dropped`, whose newest exit-review
      task is not `done`, or whose exit criteria are unchecked — one finding per violated
      condition.
- [x] Reports a group that has tasks but none open and is not `done`, as ready for review or
      close; a group with no tasks is silent.
- [x] The group-state rules call the same predicate as `group close`, so the two can never
      disagree; tests exercise both directions on the same fixture.
- [x] A stale block is reported as stale even when the only difference is ordering.
- [x] Exit `0` when there are no findings and `4` when there is at least one.
- [x] `--json` prints `{"findings": [...], "tasks": n, "groups": n}`.
- [x] Checks run on the whole store regardless of the current directory inside it.
- [x] Tests cover a clean store, each finding kind, and several findings at once.

## Notes

`CloseBlockers` is the one predicate: it returns the reasons a group cannot be closed — open
tasks, then the exit review, then unchecked criteria — and Check turns each reason into one
finding on the group's index. `group close` will consume the same slice, so the two directions
cannot drift. The predicate is tested closeable and blocked on the same fixture; the
`group close` call site lands with `group-exit`.

An id that differs from its file name and an unknown status or priority are refused by
`ParseTask`, so they arrive as load findings (`id: … does not match the file name …`,
`status: invalid value …`) instead of a second check that could never fire. A duplicate id is
only possible across groups, because the id must equal the file name.

Exit criteria are counted, not parsed into items: `uncheckedCriteria` reads the `- [ ]` boxes
under the case-insensitive `## Exit criteria` heading, ends the section at the next level-1 or
level-2 heading, and ignores fenced code. A group without the heading has no criteria.

A `dropped` group is silent, like a `done` one: `next` already skips both when it hints, and a
permanently abandoned group would otherwise never pass `check`. Findings are sorted by path
then message, so the output is stable for a hook and for a test.

`check` is the one command that must read a store with findings, so it does not use
`c.load()`: it resolves and loads directly and returns a silent exit 4 after printing, which
keeps `error: …` off stderr while the exit code still blocks.

Landed in 53cdd95.
