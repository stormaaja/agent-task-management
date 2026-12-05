---
id: mcp-group-close
title: MCP group close — close a group through its exit review
status: doing
priority: 1
tags: [mcp]
deps: [group-exit]
created: 2026-12-05T08:29:56Z
updated: 2026-12-05T10:10:27Z
---

## Context

R11 says a group closes only through its exit review, and AGENTS.md now routes every write
through the `tasks_*` tools. The tool set has no group-close tool, so an agent cannot close a
group without leaving the MCP path.

[Design §7](../../docs/design.md#7-group-exit).

## Acceptance

- [ ] `tasks_group_close` takes `group` and closes exactly when `CloseGroup` would; it reuses
      that predicate instead of a second one.
- [ ] A refusal is a tool error naming the same reasons the CLI reports: open tasks by id, the
      newest exit review, the unchecked criteria; nothing is written.
- [ ] On success the group frontmatter becomes `status: done`, `updated` moves, the parent index
      is refreshed and the result names the group.
- [ ] Tests cover a clean close, each refusal reason, and both the name and the directory form.
- [ ] `docs/usage.md` §8 lists the tool with its arguments.
- [ ] Both `SKILL.md` files name the tool and `TestSkillsNameEveryTool`'s count matches.
