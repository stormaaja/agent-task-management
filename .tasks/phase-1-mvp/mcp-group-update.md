---
id: mcp-group-update
title: "MCP group update — write a group's index"
status: done
priority: 2
tags: [mcp]
deps: [group-commands]
created: 2026-12-05T08:34:53Z
updated: 2026-12-05T18:09:38Z
---

## Context

Nothing in the tool set writes a group's `index.md`: `tasks_index` only refreshes the managed
blocks and keeps the prose and frontmatter byte for byte, and `tasks_group_add` only creates.
A spec that needs a sentence added, a title fixed or an order changed therefore takes a hand
edit, which R9 forbids, and a plan gap has no tool to land in.

## Acceptance

- [x] `tasks_group_update` takes `group` and any of `title`, `order`, `body`, and rewrites only
      the fields it names. The body is the H1 and the sections, written verbatim like the
      skeleton `tasks_group_add` creates, and the title is read back from that H1.
- [x] `status: done` is refused, naming `tasks_group_close` as the tool that owns it, so a group
      can never skip its exit review.
- [x] `kind` is refused because it is fixed at creation, naming `tasks_group_add`.
- [x] The parent index is refreshed, `updated` moves, and the managed blocks survive the write.
- [x] An unknown group and an empty update are tool errors; nothing is written.
- [x] A body is stored as given, empty included, and is normalised the same way `tasks_add`
      normalises one; the `##` sections stay the convention they are in `docs/usage.md` §4.1.
- [x] Tests cover each field alone and in combination, both refusals and the group forms.
- [x] `docs/usage.md` §8 lists the tool with its arguments.
- [x] Both `SKILL.md` files name the tool and `TestSkillsNameEveryTool`'s count matches.

## Notes

- Commit: 3c90fb8.
- The store method is `Store.UpdateGroup(name, GroupUpdate{Title, Order, Body}, now)`; the
  tool is a thin decoder over it, so a future CLI command inherits the same refusals.
- `title` wins over the body's own H1 when both are sent: the body is written first, then the
  H1 is renamed. The title is trimmed before it is written, so the file and the answer agree.
- A body rewrite would drop the managed blocks; `keepBlocks` re-appends the ones the old body
  had, then `refreshIndexes` renders them fresh. A malformed marker in the new body is refused
  before the file is written, so the store cannot be left with a duplicate block.
- An empty body is written empty and the refresh then re-appends the two generated blocks, so
  the file keeps the tables under their `##` headings and the title falls back to the name.
- `kind` and `status` are not in the schema but are decoded on purpose: a caller that sends one
  gets a refusal naming the owning tool instead of silent ignorance. `status` names
  `tasks_group_close` for `done` and says the other transitions have no tool yet — the not-yet
  built `tasks_group_status` will take them.
- The group forms are all covered: flat by name, nested by name and by directory, and the
  project root via `group: ""`.
- Two reviewer rounds, both GREEN. The first round's P2s (status wording for non-`done`,
  untrimmed title, untested root) and the second round's P2s (root test not reading the file,
  empty body on a group with blocks) were fixed before the commit.
