---
id: mcp-group-close
title: MCP group close — close a group through its exit review
status: done
priority: 1
tags: [mcp]
deps: [group-exit]
created: 2026-12-05T08:29:56Z
updated: 2026-12-05T10:17:17Z
---

## Context

R11 says a group closes only through its exit review, and AGENTS.md now routes every write
through the `tasks_*` tools. The tool set has no group-close tool, so an agent cannot close a
group without leaving the MCP path.

[Design §7](../../docs/design.md#7-group-exit).

## Acceptance

- [x] `tasks_group_close` takes `group` and closes exactly when `CloseGroup` would; it reuses
      that predicate instead of a second one.
- [x] A refusal is a tool error naming the same reasons the CLI reports: open tasks by id, the
      newest exit review, the unchecked criteria; nothing is written.
- [x] On success the group frontmatter becomes `status: done`, `updated` moves, the parent index
      is refreshed and the result names the group.
- [x] Tests cover a clean close, each refusal reason, and both the name and the directory form.
- [x] `docs/usage.md` §8 lists the tool with its arguments.
- [x] Both `SKILL.md` files name the tool and `TestSkillsNameEveryTool`'s count matches.

## Notes

- The tool is a thin wrapper over `store.CloseGroup`; the refusal reasons are the store's own
  strings, so the CLI and the tool cannot drift. Do not re-derive the predicate in a tool.
- `""` is refused rather than resolved to the root: the root has no exit review and can never
  close, so the honest answer is a named group, not a fallback.
- A dropped task does not block a close (`todo`, `doing` and `blocked` do), which the tool
  description now states; the `tasks_group_add`-only premise in `mcp-group-review` is fixed.
- Commit: fd28c12.
