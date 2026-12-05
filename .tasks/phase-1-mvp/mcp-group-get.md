---
id: mcp-group-get
title: MCP group show — read a group index
status: done
priority: 2
tags: [mcp]
deps: [group-commands]
created: 2026-12-05T08:29:56Z
updated: 2026-12-05T16:32:33Z
---

## Context

An agent must read the group's spec before the task body, and the criteria before closing. The
MCP tools can list groups but not read one, so the spec is only reachable by reading a file
directly.

## Acceptance

- [x] `tasks_group_get` takes `group` and returns the same object the CLI's `group show --json`
      prints: kind, status, order, timestamps, the H1 title, the counts and the body. The task
      table is not a field of its own; it arrives inside `body`.
- [x] A group id may be a directory or a name; an unknown group is a tool error carrying the
      same message the CLI prints for it.
- [x] A group without an `index.md` is reported as an error, not as an empty group.
- [x] Tests cover a top-level group, a nested group and an unknown name.
- [x] `docs/usage.md` §8 lists the tool with its arguments.
- [x] Both `SKILL.md` files name the tool and `TestSkillsNameEveryTool`'s count matches.

## Notes

Commit 0c9a27c.

The tool calls `store.NewGroupJSON(st, g, true)`, the same renderer the CLI uses, and the test
compares the two outputs byte for byte (`text+"\n" != stdout`), so a shape change on one side
fails on the other. A directory holding tasks but no `index.md` never becomes a `Group` in the
loader, so `no group %q` is the whole handling; there is no empty-group case to code. The
server instructions now name `tasks_group_get` as the way in, matching both skills.
