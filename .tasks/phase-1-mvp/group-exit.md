---
id: group-exit
title: Group exit review and close
status: done
priority: 2
tags: [cli, store]
deps: [group-commands, cli-writes]
created: 2026-12-04T13:40:00Z
updated: 2026-12-05T07:53:12Z
---

## Context

A group must not be marked `done` because someone says so. The spec's exit criteria plus a
review task plus a mechanical close give the group a real end, and give the next agent
something to pick up instead of prose to remember.

[Design §7](../../docs/design.md#7-group-exit), [usage §5.3](../../docs/usage.md#53-group-exit).

## Acceptance

- [x] `group review NAME` creates `NAME-exit-review` with `deps` on every other task in the
      group; later calls create `-2`, `-3`, and refuse while an exit-review task is open.
- [x] The created task has a body template: the criteria, a findings table, the verdict rule,
      and the instruction to create follow-ups and queue the next review instead of fixing code.
- [x] `group close NAME` refuses unless every task is `done` or `dropped`, the newest
      exit-review task is `done`, and every checkbox under `## Exit criteria` is checked.
- [x] The refusal names what failed (open tasks by id, unchecked criteria count, missing review)
      and exits `4`; nothing is written on refusal.
- [x] On success the group frontmatter becomes `status: done`, `updated` moves, and the parent
      index is refreshed.
- [x] `next` appends a hint for a group with no open tasks that is not yet `done`.
- [x] `check` reports the same conflicting states as a finding: a `done` group that fails any
      close condition, and a group with tasks but none open that is not `done`.
- [x] `close` and `check` share one predicate implementation; tests exercise both directions on
      the same fixture.
- [x] The exit criteria heading is matched case-insensitively and covers list items under it
      only; `- [x]` and `- [X]` both count as checked.
- [x] Tests cover: a clean close, each refusal reason, `-2` numbering, a second review after a
      failed one, and a group without exit criteria (refuses: nothing to verify).

## Notes

- The review id prefix is the group *directory* slug (`phase-one/sprint-1` →
  `phase-one-sprint-1-exit-review`); `exitReviewNumber` and `exitReviewPrefix` share it. Flattening
  the directory can still collide with a task someone named out, so `ReviewGroup` refuses an id
  that is already taken instead of writing a second file for it.
- `check` gained the same "no exit criteria; nothing to verify" blocker as `close`: a `done`
  group without the section fails the gate, because a review has to verify something.
- `CloseBlockers` order is open tasks, exit review, criteria; it returns a list and `CloseGroup`
  joins it with `"; "`, which is the one line the CLI prints. The usage example was reordered to
  match.
- `check` and `next` now both read `GroupsReadyForReview`, so rule 10 and the hint come from one
  place; `uncheckedCriteria` went away with its last caller and the table test drives
  `criteriaSection` directly.
- `group review` refuses on a `done` or `dropped` group: reopen it by editing the status first,
  so a review never creates a task a closed group cannot account for.

Landed in 520783a.
