---
id: title-quoting
title: Scalars keep their bare form
status: done
priority: 3
tags: [store]
deps: []
created: 2026-12-04T19:33:32.041751875Z
updated: 2026-12-06T08:26:31Z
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

- [x] A scalar is quoted only when a bare value would not read back as the same string; a comma
      no longer forces quotes on a title or an id.
- [x] An inline list item containing a comma is still quoted (`tags: ["a,b"]`).
- [x] Tests cover a title with a comma, a title with a colon and a quoted tag, through
      parse → render.

## Notes

One quoting rule was doing two jobs. It is now two: `needsQuotes` for a scalar alone on its
line — a comma, an apostrophe, or a colon without a space is not a reason to quote — and
`needsItemQuotes`, a strict superset used for inline list items, where a comma or a quote would
end the item early. `yamlList` no longer reuses the scalar rule.

The reason a comma was ever in the set: the same function rendered both sides. Splitting the
functions is the fix; widening or narrowing the set alone would have broken one side.

The files already written with quoted titles (`cli-writes`, `group-commands`,
`mcp-group-update`, `mcp-group-status`) still hold the old form; the next rewrite of each
unquotes it. No bulk rewrite was needed, and none was done.
