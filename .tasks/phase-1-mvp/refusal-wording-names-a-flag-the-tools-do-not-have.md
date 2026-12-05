---
id: refusal-wording-names-a-flag-the-tools-do-not-have
title: Refusal wording names a flag the tools do not have
status: doing
priority: 2
tags: [cli, mcp, store]
deps: []
created: 2026-12-05T17:03:35Z
updated: 2026-12-05T18:20:01Z
---

## Context

The dependency guard in `RemoveTask` refuses with `store.go`'s `"%s is a dependency of %s; use
--force"`. Through the CLI that is exactly right; through `tasks_rm` it names a flag the tool
does not have — the argument is `force`. Found while reviewing `mcp-rm`.

## Acceptance

- [ ] The store's remedy wording is caller-neutral, so both `atm rm` and `tasks_rm` read
      truthfully; the dependent task is still named.
- [ ] The CLI assertion in `internal/cli/write_test.go` and the example in `docs/usage.md` match.
- [ ] The MCP test asserting the refusal names the dependent task still passes.
- [ ] A regression test pins the wording both callers print.
