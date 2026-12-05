---
id: mcp-group-get
title: MCP group show — read a group index
status: doing
priority: 2
tags: [mcp]
deps: [group-commands]
created: 2026-12-05T08:29:56Z
updated: 2026-12-05T16:24:30Z
---

## Context

An agent must read the group's spec before the task body, and the criteria before closing. The
MCP tools can list groups but not read one, so the spec is only reachable by reading a file
directly.

## Acceptance

- [ ] `tasks_group_get` takes `group` and returns the same object the CLI's `group show --json`
      prints: kind, status, order, timestamps, the H1 title, the counts and the body. The task
      table is not a field of its own; it arrives inside `body`.
- [ ] A group id may be a directory or a name; an unknown group is a tool error carrying the
      same message the CLI prints for it.
- [ ] A group without an `index.md` is reported as an error, not as an empty group.
- [ ] Tests cover a top-level group, a nested group and an unknown name.
- [ ] `docs/usage.md` §8 lists the tool with its arguments.
- [ ] Both `SKILL.md` files name the tool and `TestSkillsNameEveryTool`'s count matches.
