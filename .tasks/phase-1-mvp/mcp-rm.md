---
id: mcp-rm
title: MCP rm — delete a task
status: doing
priority: 2
tags: [mcp]
deps: [cli-writes]
created: 2026-12-05T08:29:56Z
updated: 2026-12-05T16:58:12Z
---

## Context

The CLI can delete a task; the MCP tool set cannot, so a task created by mistake stays in the
store and only a shell command can remove it.

## Acceptance

- [ ] `tasks_rm` takes `id` and `force?` and deletes through `RemoveTask`, with the same guard:
      a task another task depends on is refused unless `force` is true.
- [ ] An unknown id is a tool error; a refusal names the dependent task and writes nothing.
- [ ] The group index is refreshed after a successful delete.
- [ ] Tests cover a plain delete, the dependency refusal, the forced delete and an unknown id.
- [ ] `docs/usage.md` §8 lists the tool with its arguments.
- [ ] Both `SKILL.md` files name the tool and `TestSkillsNameEveryTool`'s count matches.
