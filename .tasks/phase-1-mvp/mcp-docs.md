---
id: mcp-docs
title: MCP configuration and pi skill
status: done
priority: 3
tags: [docs, mcp]
deps: [mcp-server]
created: 2026-12-04T13:05:00Z
updated: 2026-12-05T06:47:11Z
---

## Context

The server is only useful if an agent can find and start it. The pi skill teaches the tool
vocabulary; the config snippets make it one command to connect.

## Acceptance

- [x] `docs/usage.md` §8 covers pi and a generic client, with the exact JSON for both.
- [x] `.pi/mcp.json` in this repository starts `atm mcp` (documented as project-scoped).
- [x] An `integrations/pi/atm/SKILL.md` (and a Claude Code copy) describes when to use the tools,
      the status vocabulary and the dogfood workflow, in the style of the sibling project.
- [x] A test asserts the skill files exist and name every tool, so docs cannot drift silently.
- [x] A manual check is recorded in the task body: pi connects, `tasks_list` and `tasks_get`
      return this repository's tasks.

## Notes

`docs/usage.md` §8.1 documents pi with the exact JSON — user scope `~/.pi/agent/mcp.json` or the
project's `.pi/mcp.json` — and names the skill locations pi reads: `~/.pi/agent/skills/` for every
project, `.pi/skills/` or `.agents/skills/` in this one. §8.2 is the generic client:
the same `mcpServers` shape Claude Code and Claude Desktop read, an absolute `--dir` so the
server does not depend on the client's working directory, and `claude mcp add atm -- atm mcp`.

This repository commits `.pi/mcp.json` with `atm mcp`. pi ignores a project config until the
project is trusted, which is why the file says nothing about a path and why `make install` has
to put `atm` on `PATH`.

The skill exists twice, `integrations/pi/atm/SKILL.md` and
`integrations/claude-code/atm/SKILL.md`, with the same bytes (a test fails if they diverge): the
frontmatter rules, the tool table, the status vocabulary and the dogfood workflow, in the style
of the sibling agent-notes project. `integrations/skills_test.go` reads every tool name from `mcpserver.ToolNames()`, so a
new tool fails the test until the skill names it; it also pins the frontmatter, the size limit
and the `.pi/mcp.json` entry.

Manual check, 2026-12-05, this repository:

- `pi mcp add atm --exposure direct -- atm mcp` wrote the user-scope config, because `pi mcp`
  and headless sessions ignore `.pi/mcp.json` until the project is trusted. `pi` chose the
  default `codemode` exposure; `direct` surfaces the tools under their own names.
- `pi mcp list` printed `atm: connected, 11 tools (direct, global)` and the eleven tool names.
- Running the exact configured command, `atm mcp`, in this repository answered
  `tools/call tasks_list {"group":"phase-1-mvp","limit":3}` with check-command, cli-reads,
  cli-writes and `tools/call tasks_get {"id":"mcp-docs"}` with status doing, group phase-1-mvp.
  `make install` had put `atm` in `~/go/bin`.
- Limit: `pi -p` (headless) does not load MCP servers at all — its tool section carries no
  server tools even with `direct` exposure — so an in-session tool call could not be scripted
  from here. The connection, the tool list and the calls were verified through `pi mcp list`
  and the same stdio command pi starts.

The pi skill is not committed into a live skills directory on purpose: the repository carries
the canonical copy and the docs say where to copy it, so a checkout cannot silently shadow the
user's own skills.

Landed in 372963b.
