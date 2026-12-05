---
id: mcp-group-update
title: "MCP group update — write a group's index"
status: todo
priority: 2
tags: [mcp]
deps: [group-commands]
created: 2026-12-05T08:34:53Z
updated: 2026-12-05T08:53:07Z
---

## Context

Nothing in the tool set writes a group's `index.md`: `tasks_index` only refreshes the managed
blocks and keeps the prose and frontmatter byte for byte, and `tasks_group_add` only creates.
A spec that needs a sentence added, a title fixed or an order changed therefore takes a hand
edit, which R9 forbids, and a plan gap has no tool to land in.

## Acceptance

- [ ] `tasks_group_update` takes `group` and any of `title`, `order`, `body`, and rewrites only
      the fields it names. The body is the H1 and the sections, written verbatim like the
      skeleton `tasks_group_add` creates, and the title is read back from that H1.
- [ ] `status: done` is refused, naming `tasks_group_close` as the tool that owns it, so a group
      can never skip its exit review.
- [ ] `kind` is refused because it is fixed at creation, naming `tasks_group_add`.
- [ ] The parent index is refreshed, `updated` moves, and the managed blocks survive the write.
- [ ] An unknown group and an empty update are tool errors; nothing is written.
- [ ] A body is stored as given, empty included, and is normalised the same way `tasks_add`
      normalises one; the `##` sections stay the convention they are in `docs/usage.md` §4.1.
- [ ] Tests cover each field alone and in combination, both refusals and the group forms.
- [ ] `docs/usage.md` §8 lists the tool with its arguments.
- [ ] Both `SKILL.md` files name the tool and `TestSkillsNameEveryTool`'s count matches.
