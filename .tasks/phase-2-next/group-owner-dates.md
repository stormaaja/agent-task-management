---
id: group-owner-dates
title: Decide group owner and dates
status: todo
priority: 2
tags: [design]
deps: []
created: 2026-12-07T08:10:32Z
updated: 2026-12-07T08:10:32Z
---

## Context

`docs/design.md` §12 defers free-form group `owner` and `starts`/`ends` fields. Groups carry
`kind`, `status`, `order` and timestamps; nothing says who owns a phase or when it runs.

## Acceptance

- [ ] `docs/design.md` §12 records the decision.
- [ ] If the fields are added: the group frontmatter parser, the writer, the index table and the
      MCP group tools carry them, with tests; unknown keys already survive, so the honest option
      may be "keep them as unknown keys" — say so in the design.
- [ ] `docs/usage.md` documents whatever a group may carry when this closes.
