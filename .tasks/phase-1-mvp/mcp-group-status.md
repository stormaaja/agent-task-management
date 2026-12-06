---
id: mcp-group-status
title: "MCP group status — active, dropped and reopening"
status: done
priority: 2
tags: [mcp]
deps: [group-exit, mcp-group-update]
created: 2026-12-05T08:41:16Z
updated: 2026-12-06T07:58:29Z
---

## Context

A group's `status` has four values, but nothing sets `active` or `dropped` and nothing returns a
`done` group to `active`: creation writes `planned`, `Init` writes `active` for the root group,
`CloseGroup` writes `done`, and reopening is a hand edit the usage reference still prescribes —
which R9 forbids. A group closed too early, or one whose scope came back, has no path left.

## Acceptance

- [x] `tasks_group_status` takes `group` and `status` and sets `planned`, `active` or `dropped`;
      a `done` group can return to `active`; only the status and `updated` change.
- [x] `done` is not settable here: the refusal names `tasks_group_close`, which owns it.
- [x] The parent index is refreshed, and `tasks_index` stays clean after every transition.
- [x] A reopen of a group whose tasks are all closed leaves the existing `tasks_check` finding
      (`no open tasks; ready for review or close`) in place; the test asserts it rather than
      hiding it, and the transition paired with an open task is clean.
- [x] `docs/usage.md` §5.3 stops prescribing a hand edit for a reopen or a dropped group.
- [x] Tests cover each transition, the reopen, the `done` refusal and an unknown group.
- [x] `docs/usage.md` §8 lists the tool with its arguments.
- [x] Both `SKILL.md` files name the tool and `TestSkillsNameEveryTool`'s count matches.

## Notes

- Commit `1230ef5`.
- The rule lives in the store (`SetGroupStatus`), not in the MCP handler, so a future CLI
  `group status` inherits the same refusals. The root is refused like `CloseGroup` refuses it:
  an empty `group` is the project root, so the tool lets the store say that rather than
  inventing a second wording.
- A `done` group accepts `active` only. `planned` after `done` is refused ("the way back is
  active") so a reopen is the one documented path and does not need to distinguish why.
- `done` is refused before the status is checked against a group's current state, so the
  refusal names `tasks_group_close` whatever the group's status is.
- A request that would not change the status returns the group without writing, matching the
  index rule that a current file is not rewritten.
- The review found three non-blocking nits, all fixed before the commit: a store-test comment
  claimed a transition the test no longer made, the tool's `group` help read as if the root
  were a valid target, and the allowed-status list was duplicated instead of using
  `GroupStatus.Valid()`. The duplicated list is the one worth remembering: a fifth status would
  have diverged between loader and writer silently.
