---
id: task-format
title: Task model, frontmatter and slugs
status: doing
priority: 1
tags: [store, format]
deps: [repo-bootstrap]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T14:31:27Z
---

## Context

The foundation: turn a task file into a struct and back without losing anything a human wrote.
Every later milestone reads or writes through this code.

[Formats](../../docs/usage.md#4-file-formats) are the contract.

## Acceptance

- [ ] Parsing a task file yields id, title, status, priority, tags, deps, created, updated and
      the body; the id comes from the file name and must equal the frontmatter id.
- [ ] Unknown frontmatter keys survive a parse-render round trip, in their original order.
- [ ] Rendering a task emits the canonical field order and the body verbatim.
- [ ] Missing `status` defaults to `todo`; missing `priority` defaults to `2`; missing
      timestamps are an error.
- [ ] Status and priority values are validated; the error names the file and the bad value.
- [ ] Tags are lowercased, trimmed, deduplicated and sorted on write.
- [ ] Slug rules: lowercase ASCII, digits, single dashes, max 60, no leading or trailing dash.
- [ ] Table-driven tests, including malformed YAML, a body that looks like frontmatter and an
      empty body.
