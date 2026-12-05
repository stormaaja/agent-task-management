---
id: mcp-group-review
title: MCP group review — open the exit review
status: done
priority: 2
tags: [mcp]
deps: [group-exit]
created: 2026-12-05T08:29:56Z
updated: 2026-12-05T16:41:18Z
---

## Context

The exit review is the first half of R11; only `tasks_group_add` and `tasks_group_close` write
in the group tool set, and neither opens a review, so an agent has to fall back to a shell
command to open one.

## Acceptance

- [x] `tasks_group_review` takes `group` and creates the review task through `ReviewGroup`: the
      group slug prefix, `-2`/`-3` numbering, `deps` on every other task in the group.
- [x] It refuses while an exit-review task is open, and on a `done` or `dropped` group, as a tool
      error; nothing is written on refusal.
- [x] The created task carries the body template: criteria, findings table, the verdict rule and
      the instruction to create follow-ups instead of fixing code inside the review.
- [x] The template in the store names both entry points — `tasks_group_close` and the CLI — so a
      human on the CLI path is not sent to a tool and an agent is not sent to a shell.
- [x] Tests cover the first review, the second after a failed one, both refusals, the id
      collision and the reworded template.
- [x] `docs/usage.md` §8 lists the tool with its arguments.
- [x] Both `SKILL.md` files name the tool and `TestSkillsNameEveryTool`'s count matches.

## Notes

- Commit: 2bbbad0.
- The tool is a thin wrapper over `Store.ReviewGroup`, the way `tasks_group_close` wraps
  `Store.CloseGroup`: no rule is re-derived in `internal/mcpserver`, so ids, refusal text and the
  body template cannot drift between the CLI and MCP paths. Any future group write belongs in the
  store for the same reason.
- The same holds for the review body: the template names both entry points per action
  (`tasks_add`/`atm new`, `tasks_group_review`/`atm group review`, `tasks_group_close`/`atm group
  close`), because the same text is read by an agent and by a human on the CLI.
- `TestSkillsNameEveryTool` hard-codes the tool count, and `TestToolsList` hard-codes the order.
  Both must move in the same commit as a new tool; the order is the order `docs/usage.md` §8 lists.
- The fixture for a review that can be opened is also the fixture for a group that can be closed
  minus the review, so it lives in `internal/mcpserver/server_test.go` as `reviewStore`.
