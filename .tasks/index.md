---
kind: project
status: active
created: 2026-12-04T11:50:01Z
updated: 2026-12-07T13:27:01Z
---

# agent-task-management

A lightweight, file-based task manager for agents and humans. Tasks are Markdown files in
`.tasks/`, grouped in folders that each carry their own spec. Git is the database; a small Go
binary (`atm`) and an MCP server are the only tooling.

- Design: [../docs/design.md](../docs/design.md)
- Status: phases 1 (MVP) and 2 are done — the store, CLI and MCP server work and are tested
  with the tool itself, and `review` is a task status. Phase 3 collects the polish the phase-2
  audit left; [backlog](backlog/index.md) holds the v0 non-goals that are named but not yet
  decided. See [phase-1-mvp](phase-1-mvp/index.md) and [phase-2-next](phase-2-next/index.md).

## Groups

<!-- atm:groups -->
| group | kind | status | tasks | done |
| --- | --- | --- | --- | --- |
| phase-1-mvp | phase | done | 31 | 31 |
| phase-2-next | phase | done | 4 | 4 |
| phase-3-polish | phase | planned | 4 | 3 |
| backlog | area | planned | 4 | 0 |
<!-- /atm:groups -->
