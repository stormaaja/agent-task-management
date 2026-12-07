---
id: decide-an-http-mcp-transport
title: Decide an HTTP MCP transport
status: todo
priority: 3
tags: [design]
deps: []
created: 2026-12-07T13:26:52Z
updated: 2026-12-07T13:26:52Z
---

## Context

`atm mcp` speaks MCP on stdin/stdout only, and `docs/design.md` §10 defers an HTTP transport. A
shared HTTP server would let one process serve several clients, but it reintroduces the daemon
the design keeps refusing (§1), and it needs a store per client, authentication and a
concurrency story that stdio does not. The alternative — every client launches its own stdio
server over the same files — is what works today.

## Acceptance

- [ ] The decision lands in `docs/design.md`: build, defer behind a named trigger, or reject,
      with the reason.
- [ ] The daemon question is answered explicitly: if an HTTP transport is added, the design says
      how it is not the daemon §1 refuses, or amends that rule with the reason.
- [ ] If it is built: the transport, the auth model, where the store comes from and what happens
      when two clients write, plus a task list for the work.
- [ ] If it is rejected or deferred: the design says stdio with one server per client is the
      answer and what would have to change to revisit it.
