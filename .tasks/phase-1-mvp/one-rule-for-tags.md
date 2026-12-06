---
id: one-rule-for-tags
title: One rule for tags
status: doing
priority: 3
tags: [refactor, store]
deps: []
created: 2026-12-06T08:15:18Z
updated: 2026-12-06T16:49:34Z
---

## Context

The rule for a tag filter — lowercase, trim, refuse an empty one — existed twice: in
`internal/cli/read.go` (`tagFlag`, reaches `store.Query`) and in `internal/mcpserver/tools.go`
(`parseTags`, added with the filter parity work). `store.NormalizeTags` is a third copy with a
different rule: it drops empty tags instead of refusing them, because it normalises what is
written, not what is filtered.

Three copies of one rule will drift, and the mcpserver copy existed only because the CLI's lives
in a package the server may not import (`cmd` → `cli`/`mcpserver` → `store`). The review of
`mcp-filters` raised this; that task points here (`mcp-filters.md`, "Captured as
`one-rule-for-tags`").

## Acceptance

- [ ] The filter rule lives once, in `store`, next to `Query` and `NormalizeTags`; the CLI and
      the MCP tools both call it.
- [ ] The filter rule still refuses an empty tag and the write rule still drops one; a test
      states both, so the difference is deliberate and visible.
- [ ] `internal/cli` and `internal/mcpserver` lose their own copy; no behaviour changes for
      `--tag` or the `tags` argument.
- [ ] The review of `mcp-filters` raised this; the task body names it as the source.
