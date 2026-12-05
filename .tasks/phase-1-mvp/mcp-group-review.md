---
id: mcp-group-review
title: MCP group review — open the exit review
status: todo
priority: 2
tags: [mcp]
deps: [group-exit]
created: 2026-12-05T08:29:56Z
updated: 2026-12-05T10:17:17Z
---

## Context

The exit review is the first half of R11; only `tasks_group_add` and `tasks_group_close` write
in the group tool set, and neither opens a review, so an agent has to fall back to a shell
command to open one.

## Acceptance

- [ ] `tasks_group_review` takes `group` and creates the review task through `ReviewGroup`: the
      group slug prefix, `-2`/`-3` numbering, `deps` on every other task in the group.
- [ ] It refuses while an exit-review task is open, and on a `done` or `dropped` group, as a tool
      error; nothing is written on refusal.
- [ ] The created task carries the body template: criteria, findings table, the verdict rule and
      the instruction to create follow-ups instead of fixing code inside the review.
- [ ] The template in the store names both entry points — `tasks_group_close` and the CLI — so a
      human on the CLI path is not sent to a tool and an agent is not sent to a shell.
- [ ] Tests cover the first review, the second after a failed one, both refusals, the id
      collision and the reworded template.
- [ ] `docs/usage.md` §8 lists the tool with its arguments.
- [ ] Both `SKILL.md` files name the tool and `TestSkillsNameEveryTool`'s count matches.
