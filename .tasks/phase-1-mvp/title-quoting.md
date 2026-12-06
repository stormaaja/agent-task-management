---
id: title-quoting
title: Scalars keep their bare form
status: doing
priority: 3
tags: [store]
deps: []
created: 2026-12-04T19:33:32.041751875Z
updated: 2026-12-06T08:21:58Z
---

## Context

`Task.Render` quotes any title that holds a comma: `needsQuotes` is one rule shared by scalars
and inline list items, so `title: CLI writes — new, update, move, rm` is rewritten as
`title: "CLI writes — new, update, move, rm"`. The value is still correct YAML and reads back
unchanged, but every task whose title carries a comma shows that diff line after its first
`atm update`, and the change is noise in review.

Seen while dogfooding `cli-writes`: the first `atm update cli-writes --status doing` rewrote the
title.

## Acceptance

- [ ] A scalar is quoted only when a bare value would not read back as the same string; a comma
      no longer forces quotes on a title or an id.
- [ ] An inline list item containing a comma is still quoted (`tags: ["a,b"]`).
- [ ] Tests cover a title with a comma, a title with a colon and a quoted tag, through
      parse → render.
