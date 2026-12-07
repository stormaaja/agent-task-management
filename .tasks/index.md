---
kind: project
status: active
created: 2026-12-04T11:50:01Z
updated: 2026-12-06T17:59:50Z
---

# agent-task-management

A lightweight, file-based task manager for agents and humans. Tasks are Markdown files in
`.tasks/`, grouped in folders that each carry their own spec. Git is the database; a small Go
binary (`atm`) and an MCP server are the only tooling.

- Design: [../docs/design.md](../docs/design.md)
- Status: phase 1 (MVP) implemented — store, CLI and MCP server work and are tested; the phase
  is being closed with the tool itself. See the todos in [phase-1-mvp](phase-1-mvp/index.md).

## Groups

<!-- atm:groups -->
| group | kind | status | tasks | done |
| --- | --- | --- | --- | --- |
| phase-1-mvp | phase | active | 31 | 30 |
| phase-2-next | phase | planned | 3 | 0 |
<!-- /atm:groups -->
