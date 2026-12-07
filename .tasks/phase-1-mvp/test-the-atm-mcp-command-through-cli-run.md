---
id: test-the-atm-mcp-command-through-cli-run
title: Test the atm mcp command through cli.Run
status: done
priority: 2
tags: [cli, mcp, test]
deps: []
created: 2026-12-07T08:19:28Z
updated: 2026-12-07T08:25:45Z
---

## Context

The phase 1 exit review (task `phase-1-exit-review`) found the only failing exit criterion: every
CLI command must be tested through `cli.Run`, and `atm mcp` is not. `internal/cli/mcp.go:11`
resolves the store and wires stdin/stdout/stderr and the clock into `mcpserver.Server`;
`internal/mcpserver/server_test.go` tests the server directly, so a bug in that wiring — wrong
store dir, a nil `Now`, stdout mixed with logs — would pass every test.

## Acceptance

- [x] A test calls `cli.Run` with `mcp`, a temporary store and injected stdin/stdout, feeds one
      JSON-RPC request (initialize, then `tools/call` for `tasks_list`), and asserts the
      response is the protocol's, with the real backlog visible.
- [x] The test fails if the CLI passes the wrong directory or drops the injected clock (state
      the check that catches each).
- [x] Nothing in `internal/mcpserver` needs to change; if it does, that is a second task.
- [x] `docs/usage.md` stays true as written for `atm mcp`; update it only if the test shows a
      difference between the doc and the wiring.

## Notes

Two mutation checks, both run with `mcp.go` restored afterwards:

- `Dir: dir + "/missing"` → `tasks_list` returns the stat error as its text, so the `b-todo`
  assertion fails.
- `Now: nil` → the created timestamp is the real clock, so the `fixedNow` comparison fails.

The harness feeds stdin from a `strings.Reader`, so the server's scanner sees EOF and returns;
no goroutine, pipe or sleep is involved and the tests are not timing-dependent. `mcp extra`
also joined the `TestRunUsageErrors` table, which was the last unexercised branch of the
command. Done in 5bc99b9.
