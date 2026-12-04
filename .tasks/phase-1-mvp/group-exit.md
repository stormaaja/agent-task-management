---
id: group-exit
title: Group exit review and close
status: todo
priority: 2
tags: [cli, store]
deps: [group-commands, cli-writes]
created: 2026-12-04T13:40:00Z
updated: 2026-12-04T13:50:00Z
---

## Context

A group must not be marked `done` because someone says so. The spec's exit criteria plus a
review task plus a mechanical close give the group a real end, and give the next agent
something to pick up instead of prose to remember.

[Design §7](../../docs/design.md#7-group-exit), [usage §5.3](../../docs/usage.md#53-group-exit).

## Acceptance

- [ ] `group review NAME` creates `NAME-exit-review` with `deps` on every other task in the
      group; later calls create `-2`, `-3`, and refuse while an exit-review task is open.
- [ ] The created task has a body template: the criteria, a findings table, the verdict rule,
      and the instruction to create follow-ups and queue the next review instead of fixing code.
- [ ] `group close NAME` refuses unless every task is `done` or `dropped`, the newest
      exit-review task is `done`, and every checkbox under `## Exit criteria` is checked.
- [ ] The refusal names what failed (open tasks by id, unchecked criteria count, missing review)
      and exits `4`; nothing is written on refusal.
- [ ] On success the group frontmatter becomes `status: done`, `updated` moves, and the parent
      index is refreshed.
- [ ] `next` appends a hint for a group with no open tasks that is not yet `done`.
- [ ] `check` reports the same conflicting states as a finding: a `done` group that fails any
      close condition, and a group with tasks but none open that is not `done`.
- [ ] `close` and `check` share one predicate implementation; tests exercise both directions on
      the same fixture.
- [ ] The exit criteria heading is matched case-insensitively and covers list items under it
      only; `- [x]` and `- [X]` both count as checked.
- [ ] Tests cover: a clean close, each refusal reason, `-2` numbering, a second review after a
      failed one, and a group without exit criteria (refuses: nothing to verify).
