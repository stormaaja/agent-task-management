---
kind: project
status: active
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T13:40:00Z
---

# agent-task-management

A lightweight, file-based task manager for agents and humans. Tasks are Markdown files in
`.tasks/`, grouped in folders that each carry their own spec. Git is the database; a small Go
binary (`atm`) and an MCP server are the only tooling.

- Design: [../docs/design.md](../docs/design.md)
- Status: phase 1 specified; docs, dev cycle and Go skeleton in place, the CLI is next.

## Groups

<!-- atm:groups -->
| group | kind | status | tasks | done |
| --- | --- | --- | --- | --- |
| phase-1-mvp | phase | planned | 16 | 10 |
<!-- /atm:groups -->
