---
id: group-owner-dates
title: Decide group owner and dates
status: done
priority: 2
tags: [design]
deps: []
created: 2026-12-07T08:10:32Z
updated: 2026-12-07T09:27:17Z
---

## Context

`docs/design.md` §12 defers free-form group `owner` and `starts`/`ends` fields. Groups carry
`kind`, `status`, `order` and timestamps; nothing says who owns a phase or when it runs.

## Acceptance

- [x] `docs/design.md` §12 records the decision.
- [x] If the fields are added: the group frontmatter parser, the writer, the index table and the
      MCP group tools carry them, with tests; unknown keys already survive, so the honest option
      may be "keep them as unknown keys" — say so in the design. *(Not added: the design settles
      for unknown keys instead.)*
- [x] `docs/usage.md` documents whatever a group may carry when this closes.

## Notes

No. Assignment and scheduling are §10 non-goals, and the frontmatter round-trip already keeps
unknown keys verbatim, so `owner: someone` works today as a comment on the index without a
parser, an index column, a JSON field or an MCP argument. A field nothing reads would be format
for its own sake. Recorded in `docs/design.md` §12 and `docs/usage.md` §4.2.

Committed in c5a3a96.
