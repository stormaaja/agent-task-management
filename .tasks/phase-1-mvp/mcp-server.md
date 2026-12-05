---
id: mcp-server
title: MCP server over the store
status: done
priority: 1
tags: [mcp]
deps: [cli-writes, group-commands]
created: 2026-12-04T13:05:00Z
updated: 2026-12-05T06:38:11Z
---

## Context

Agents drive the store through MCP tools instead of shell commands. The tools are thin wrappers
over the same operations as the CLI, sharing the JSON shapes, so there is one implementation of
every rule.

[Tool set](../../docs/usage.md#8-mcp-server).

## Acceptance

- [x] `atm mcp` serves stdio MCP, resolves the store once at startup and logs to stderr.
- [x] The eleven tools in the usage reference exist with the documented arguments.
- [x] Results use the same JSON shape as `--json`; tool errors carry a message an agent can act
      on (unknown id, taken id, empty update, cycle).
- [x] Server instructions tell the agent to read the group index first, claim with `doing`,
      append findings to the task body, and run `tasks_check` after structural changes.
- [x] Tests exercise each tool through the MCP client in-process, with `t.TempDir()` stores.
- [x] A read-only tool never writes; `tasks_check` reports the same findings as `atm check`.

## Notes

The transport is the protocol itself: JSON-RPC 2.0, one message per line on stdin and stdout,
stdlib only. `initialize`, `ping`, `tools/list` and `tools/call` are the whole surface; a
notification is executed and gets no answer, and only a malformed request or an unknown method
is a JSON-RPC error. A tool that cannot do what was asked returns `isError: true` with the reason
as text, because the agent's next move is to read it and correct the call.

The store directory is resolved once when `atm mcp` starts, so the session cannot drift when the
client's working directory changes; every call loads the store from disk, so a CLI edit in
another terminal is visible to the next call. stdout carries the protocol and nothing else:
startup and tool failures go to stderr.

The tool layer keeps no rule of its own. It calls `Store.Query/Search/Next/Ready`,
`AddTask/SaveTask/MoveTask`, `CreateGroup`, `RefreshIndex` and `Check`, and renders with the
store JSON shapes — the same code the CLI uses, so a rule cannot be right in one and wrong in the
other. The seam commit b91cdea moved those rules out of the CLI for this.

`tasks_update` takes pointers for every field: absent and "set to the empty value" are different
things, and an update that names no field is an error rather than a silent rewrite. `tasks_add`
accepts `id` even though the CLI derives it from the title, because an agent that hits a taken
id has no other way to resolve it.

The tests drive the server through an in-process client over pipes: one request line in, one
response line out, so the protocol and the tools are tested together. A read-only test snapshots
every file with its content and modification time before and after the read tools, which is what
"never writes" means.

Landed in bd9aeb9.
