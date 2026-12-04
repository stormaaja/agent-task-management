---
id: line-endings
title: Line endings survive a rewrite
status: done
priority: 2
tags: [store]
deps: [store-layout]
created: 2026-12-04T17:05:00Z
updated: 2026-12-04T19:57:47Z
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

- [x] `Task.Render` and `Group.Render` keep the line ending the file already uses: LF stays LF,
      CRLF stays CRLF, frontmatter and body agree.
- [x] A file with mixed endings normalises to one ending, deterministically.
- [x] A file with no body keeps the line ending of its frontmatter.
- [x] Tests cover parse → render for a CRLF task, a CRLF index and a mixed file; `gofmt`-style
      table tests through the public API.
- [x] `docs/usage.md` §4 states the rule, in the frontmatter subsection that already describes
      the YAML subset and the preserved unknown keys.
- [x] `index-refresh`'s forward risk is resolved: refresh and render agree on line endings.

## Notes

The opening `---` line decides: `lineEnding(src)` reads CRLF from it, and both `Render` and
`RefreshIndex` call it, so they cannot disagree and a body with no line ending of its own does
not lose the file's. A parsed task or group carries the decision in an unexported `crlf` bool,
which keeps the zero value meaning LF — a task the tool builds from scratch, without a file,
still renders LF.

`Render` normalises the body to LF while building the frontmatter and converts the whole
document once at the end; `RefreshIndex` keeps splicing the original bytes, so prose outside
the markers is still untouched, its own ending included.

Landed in 22cdfa7.

Blocks `cli-writes`: it depends on this task so that `new`, `update` and `move` never write a
file with mixed line endings.
