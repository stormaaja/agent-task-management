---
id: mcp-rm
title: MCP rm — delete a task
status: done
priority: 2
tags: [mcp]
deps: [cli-writes]
created: 2026-12-05T08:29:56Z
updated: 2026-12-05T17:03:44Z
---

## Context

The CLI can delete a task; the MCP tool set cannot, so a task created by mistake stays in the
store and only a shell command can remove it.

## Acceptance

- [x] `tasks_rm` takes `id` and `force?` and deletes through `RemoveTask`, with the same guard:
      a task another task depends on is refused unless `force` is true.
- [x] An unknown id is a tool error; a refusal names the dependent task and writes nothing.
- [x] The group index is refreshed after a successful delete.
- [x] Tests cover a plain delete, the dependency refusal, the forced delete and an unknown id.
- [x] `docs/usage.md` §8 lists the tool with its arguments.
- [x] Both `SKILL.md` files name the tool and `TestSkillsNameEveryTool`'s count matches.

## Notes

Committed as 165cbf6.

- `rmTask` is a thin call into `store.RemoveTask`, which already removes the file, drops the task
  and refreshes the group index; a tool-side guard would have forked the CLI's rule. The reply
  mirrors `atm rm --json`: `{"id": ..., "deleted": true}`.
- The reviewer raised three non-blocking findings. The refusal message still says "use --force"
  through MCP, where the argument is `force` — captured as
  `refusal-wording-names-a-flag-the-tools-do-not-have`. The `{id, deleted}` shape is now written
  twice (CLI and tool), a candidate for a shared `store` shape if it grows a third caller.
  `TestToolsList` pins the tool order and descriptions but not the argument schemas, so a dropped
  `force` property would not fail a test; not tightened here.
- The reviewer has no shell, so `make check` was run by the supervisor before the commit; the
  reviewer inspected the working-tree delta only.
