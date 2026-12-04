---
id: mcp-docs
title: MCP configuration and pi skill
status: todo
priority: 3
tags: [mcp, docs]
deps: [mcp-server]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---

## Context

The server is only useful if an agent can find and start it. The pi skill teaches the tool
vocabulary; the config snippets make it one command to connect.

## Acceptance

- [ ] `docs/usage.md` §8 covers pi and a generic client, with the exact JSON for both.
- [ ] `.pi/mcp.json` in this repository starts `atm mcp` (documented as project-scoped).
- [ ] An `integrations/pi/atm/SKILL.md` (and a Claude Code copy) describes when to use the tools,
      the status vocabulary and the dogfood workflow, in the style of the sibling project.
- [ ] A test asserts the skill files exist and name every tool, so docs cannot drift silently.
- [ ] A manual check is recorded in the task body: pi connects, `tasks_list` and `tasks_get`
      return this repository's tasks.
