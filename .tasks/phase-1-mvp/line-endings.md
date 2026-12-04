---
id: line-endings
title: Line endings survive a rewrite
status: todo
priority: 2
tags: [store]
deps: [store-layout]
created: 2026-12-04T17:05:00Z
updated: 2026-12-04T17:05:00Z
---

## Context

`index-refresh` taught the parser and the managed block refresh about CRLF: an index with CRLF
frontmatter loads and its block is rewritten with the body's own ending. `Task.Render` and
`Group.Render` were not touched. They emit `\n` frontmatter and write the body verbatim, so a
CRLF file that goes through `Render` comes out with LF frontmatter and a CRLF body — mixed
endings in one file.

`RefreshIndex` avoids that by splicing the body into the original bytes, so `atm index` is
safe. The next write path is not: `cli-writes` rewrites whole files, and the first `atm update`
on a CRLF task or index would leave the mixture behind.

## Acceptance

- [ ] `Task.Render` and `Group.Render` keep the line ending the file already uses: LF stays LF,
      CRLF stays CRLF, frontmatter and body agree.
- [ ] A file with mixed endings normalises to one ending, deterministically.
- [ ] A file with no body keeps the line ending of its frontmatter.
- [ ] Tests cover parse → render for a CRLF task, a CRLF index and a mixed file; `gofmt`-style
      table tests through the public API.
- [ ] `docs/usage.md` §4 states the rule, in the frontmatter subsection that already describes
      the YAML subset and the preserved unknown keys.
- [ ] `index-refresh`'s forward risk is resolved: refresh and render agree on line endings.

## Notes

Blocks `cli-writes`: it depends on this task so that `new`, `update` and `move` never write a
file with mixed line endings.
