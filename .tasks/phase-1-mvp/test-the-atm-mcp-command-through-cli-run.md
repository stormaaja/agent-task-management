---
id: test-the-atm-mcp-command-through-cli-run
title: Test the atm mcp command through cli.Run
status: doing
priority: 2
tags: [cli, mcp, test]
deps: []
created: 2026-12-07T08:19:28Z
updated: 2026-12-07T08:20:47Z
---

## Context

The phase 1 exit review (task `phase-1-exit-review`) found the only failing exit criterion: every
CLI command must be tested through `cli.Run`, and `atm mcp` is not. `internal/cli/mcp.go:12`
resolves the store and wires stdin/stdout/stderr and the clock into `mcpserver.Server`;
`internal/mcpserver/server_test.go` tests the server directly, so a bug in that wiring — wrong
store dir, a nil `Now`, stdout mixed with logs — would pass every test.

## Acceptance

- [ ] A test calls `cli.Run` with `mcp`, a temporary store and injected stdin/stdout, feeds one
      JSON-RPC request (initialize, then `tools/call` for `tasks_list`), and asserts the
      response is the protocol's, with the real backlog visible.
- [ ] The test fails if the CLI passes the wrong directory or drops the injected clock (state
      the check that catches each).
- [ ] Nothing in `internal/mcpserver` needs to change; if it does, that is a second task.
- [ ] `docs/usage.md` stays true as written for `atm mcp`; update it only if the test shows a
      difference between the doc and the wiring.
