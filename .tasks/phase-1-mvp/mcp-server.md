---
id: mcp-server
title: MCP server over the store
status: todo
priority: 1
tags: [mcp]
deps: [cli-writes, group-commands]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---

## Context

Agents drive the store through MCP tools instead of shell commands. The tools are thin wrappers
over the same operations as the CLI, sharing the JSON shapes, so there is one implementation of
every rule.

[Tool set](../../docs/usage.md#8-mcp-server).

## Acceptance

- [ ] `atm mcp` serves stdio MCP, resolves the store once at startup and logs to stderr.
- [ ] The eleven tools in the usage reference exist with the documented arguments.
- [ ] Results use the same JSON shape as `--json`; tool errors carry a message an agent can act
      on (unknown id, taken id, empty update, cycle).
- [ ] Server instructions tell the agent to read the group index first, claim with `doing`,
      append findings to the task body, and run `tasks_check` after structural changes.
- [ ] Tests exercise each tool through the MCP client in-process, with `t.TempDir()` stores.
- [ ] A read-only tool never writes; `tasks_check` reports the same findings as `atm check`.
