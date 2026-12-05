---
id: refusal-wording-names-a-flag-the-tools-do-not-have
title: Refusal wording names a flag the tools do not have
status: done
priority: 2
tags: [cli, mcp, store]
deps: []
created: 2026-12-05T17:03:35Z
updated: 2026-12-05T18:23:00Z
---

## Context

The dependency guard in `RemoveTask` refuses with `store.go`'s `"%s is a dependency of %s; use
--force"`. Through the CLI that is exactly right; through `tasks_rm` it names a flag the tool
does not have — the argument is `force`. Found while reviewing `mcp-rm`.

## Acceptance

- [x] The store's remedy wording is caller-neutral, so both `atm rm` and `tasks_rm` read
      truthfully; the dependent task is still named.
- [x] The CLI assertion in `internal/cli/write_test.go` and the example in `docs/usage.md` match.
- [x] The MCP test asserting the refusal names the dependent task still passes — it now pins
      the sentence verbatim instead of one word of it.
- [x] A regression test pins the wording both callers print:
      `TestRemoveTaskRefusalNamesTheRemedy` in `internal/store/write_test.go` drives `RemoveTask`
      directly, so the sentence is pinned once and both callers' tests pin their own output.

## Notes

The new refusal is `ID is a dependency of DEPENDENT; use force to remove it anyway`. The remedy
names `force`, which is the CLI flag's meaning (`--force`) and the MCP tool's argument name
(`force: true`), so neither caller is lied to.

Rule this leaves behind: **a message the store emits must be worded in the store's vocabulary,
never in one caller's syntax.** The store does not know that `atm` spells the option `--force`
or that MCP spells it `force`, and it cannot grow a branch per caller. The same applies to
`usage:` lines — those belong in `internal/cli`, where the flag actually exists.

The MCP handler passes the store's `Conflict` through unwrapped (`internal/mcpserver/tools.go`),
so the tool's error text *is* the store's sentence. That is what makes pinning the store's
wording enough to pin both callers' output; a wrapper that prefixed extra context would break
the equality assertions in `internal/mcpserver/server_test.go`.
