---
id: task-format
title: Task model, frontmatter and slugs
status: done
priority: 1
tags: [store, format]
deps: [repo-bootstrap]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T14:45:00Z
---

## Context

The foundation: turn a task file into a struct and back without losing anything a human wrote.
Every later milestone reads or writes through this code.

[Formats](../../docs/usage.md#4-file-formats) are the contract.

## Acceptance

- [x] Parsing a task file yields id, title, status, priority, tags, deps, created, updated and
      the body; the id comes from the file name and must equal the frontmatter id.
- [x] Unknown frontmatter keys survive a parse-render round trip, in their original order.
- [x] Rendering a task emits the canonical field order and the body verbatim.
- [x] Missing `status` defaults to `todo`; missing `priority` defaults to `2`; missing
      timestamps are an error.
- [x] Status and priority values are validated; the error names the file and the bad value.
- [x] Tags are lowercased, trimmed, deduplicated and sorted on write.
- [x] Slug rules: lowercase ASCII, digits, single dashes, max 60, no leading or trailing dash.
- [x] Table-driven tests, including malformed YAML, a body that looks like frontmatter and an
      empty body.

## Notes

Commit: `70e6ac6` (implementation), reviewed green before the commit.

- The frontmatter parser is a deliberate YAML subset (scalars, inline `[a, b]` lists, block
  `- item` lists, single and double quotes), because R7 prefers the standard library. Anything
  else is a finding, not a silent guess.
- Unknown keys are kept as raw lines (`rawField`), not re-serialized, so a human's formatting
  in a key we do not own survives a rewrite. Known fields are emitted first in canonical order,
  then the unknown ones in their original order.
- `Task.Body` is everything after the closing `---` line, byte for byte, including its leading
  newline: rendering `---` + fields + `---` + body reproduces a canonical file exactly. A file
  that is not canonical (unknown keys after the known ones, a blank line inside frontmatter)
  comes back canonical, not identical.
- Tags are normalized on parse as well as on render, so a `show` also reads canonical.
- Inline list items are quoted when they contain a comma, and the inline splitter ignores
  commas inside quotes — otherwise one tag would silently become two.
- `Slug` maps every non-ASCII or punctuation run to one dash; truncation happens before the
  trailing-dash trim, so a 60-character cut never ends in a dash.
- Timestamps render with `time.RFC3339Nano`, which keeps a sub-second fraction if the file had
  one and stays whole-second otherwise.
