---
id: mcp-group-status
title: "MCP group status — active, dropped and reopening"
status: todo
priority: 2
tags: [mcp]
deps: [group-exit, mcp-group-update]
created: 2026-12-05T08:41:16Z
updated: 2026-12-05T08:55:33Z
---

## Context

A group's `status` has four values, but nothing sets `active` or `dropped` and nothing returns a
`done` group to `active`: creation writes `planned`, `Init` writes `active` for the root group,
`CloseGroup` writes `done`, and reopening is a hand edit the usage reference still prescribes —
which R9 forbids. A group closed too early, or one whose scope came back, has no path left.

## Acceptance

- [ ] `tasks_group_status` takes `group` and `status` and sets `planned`, `active` or `dropped`;
      a `done` group can return to `active`; only the status and `updated` change.
- [ ] `done` is not settable here: the refusal names `tasks_group_close`, which owns it.
- [ ] The parent index is refreshed, and `tasks_index` stays clean after every transition.
- [ ] A reopen of a group whose tasks are all closed leaves the existing `tasks_check` finding
      (`no open tasks; ready for review or close`) in place; the test asserts it rather than
      hiding it, and the transition paired with an open task is clean.
- [ ] `docs/usage.md` §5.3 stops prescribing a hand edit for a reopen or a dropped group.
- [ ] Tests cover each transition, the reopen, the `done` refusal and an unknown group.
- [ ] `docs/usage.md` §8 lists the tool with its arguments.
- [ ] Both `SKILL.md` files name the tool and `TestSkillsNameEveryTool`'s count matches.
