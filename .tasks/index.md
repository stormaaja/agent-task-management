---
kind: project
status: active
created: 2026-12-04T11:50:01Z
updated: 2026-12-11T08:14:26Z
---

# agent-task-management

A lightweight, file-based task manager for agents and humans. Tasks are Markdown files in
`.tasks/`, grouped in folders that each carry their own spec. Git is the database; a small Go
binary (`atm`) and an MCP server are the only tooling.

- Design: [../docs/design.md](../docs/design.md)
- Status: phases 1 (MVP), 2 and 3 are done — the store, the CLI and the MCP server work and are
  tested with the tool itself, `review` is a task status, and the next-step hints an agent needs
  live in a channel of their own. [Phase 4](phase-4-release/index.md) is done: `atm` installs
  from versioned binaries on GitHub Releases, the first release is `v0.1.0`, and the release
  cycle is decided in [design §13](../docs/design.md). [Backlog](backlog/index.md) keeps the v0
  non-goals that are named but not yet decided — a sync server and an HTTP MCP transport.

## Groups

<!-- atm:groups -->
| group | kind | status | tasks | done |
| --- | --- | --- | --- | --- |
| phase-1-mvp | phase | done | 31 | 31 |
| phase-2-next | phase | done | 4 | 4 |
| phase-3-polish | phase | done | 5 | 5 |
| phase-4-release | phase | done | 9 | 9 |
| backlog | area | planned | 2 | 0 |
<!-- /atm:groups -->
