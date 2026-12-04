---
id: check-command
title: check validates the store
status: todo
priority: 2
tags: [store, cli]
deps: [index-refresh]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---

## Context

`check` is the single definition of a valid store, and the one command a hook, an agent or a
human can trust without reading the code. See [design §8](../../docs/design.md#8-validation).

## Acceptance

- [ ] Reports, one line each with a path: missing or non-project root index, a directory without
      `index.md`, an unparsable task, an id that differs from its file name, a duplicate id, an
      unknown status or priority, a dependency on a missing task, a self-dependency, a dependency
      cycle (with the cycle), and a missing or stale managed block.
- [ ] Reports a `done` group whose tasks are not all `done`/`dropped`, whose newest exit-review
      task is not `done`, or whose exit criteria are unchecked — one finding per violated
      condition.
- [ ] Reports a group that has tasks but none open and is not `done`, as ready for review or
      close; a group with no tasks is silent.
- [ ] The group-state rules call the same predicate as `group close`, so the two can never
      disagree; tests exercise both directions on the same fixture.
- [ ] A stale block is reported as stale even when the only difference is ordering.
- [ ] Exit `0` when there are no findings and `4` when there is at least one.
- [ ] `--json` prints `{"findings": [...], "tasks": n, "groups": n}`.
- [ ] Checks run on the whole store regardless of the current directory inside it.
- [ ] Tests cover a clean store, each finding kind, and several findings at once.
