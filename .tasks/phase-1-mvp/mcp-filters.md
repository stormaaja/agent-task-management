---
id: mcp-filters
title: MCP filters — parity with the CLI filters
status: done
priority: 3
tags: [mcp]
deps: [mcp-server]
created: 2026-12-05T08:29:56Z
updated: 2026-12-06T08:15:48Z
---

## Context

The CLI filters lists by priority, tag and status and can include bodies; the tools cover only
part of that, so an agent cannot ask the questions the CLI answers.

Missing: `priority` on `tasks_list`, `tags` and `full` on `tasks_search`, `tags` and `full` on
`tasks_next`, and the repeatable `status` that `list` and `search` take (`--status` may be
repeated on the CLI, every tool today takes one).

## Acceptance

- [x] `tasks_list` and `tasks_search` accept `priority`.
- [x] `tasks_search` accepts `tags`, meaning every tag must be present, and `full`.
- [x] `tasks_next` accepts `tags` and `full`.
- [x] `priority` on `tasks_search` is an intentional extension: the CLI's `search` has no
      `--priority`, and the tool description says so.
- [x] `status` is repeatable on `tasks_list` and `tasks_search`, matching the CLI.
- [x] The new arguments follow the CLI semantics, including the list form of repeatable tags;
      an argument a tool does not take stays ignored, as today, and only a malformed request is a
      JSON-RPC error.
- [x] Tests cover each new argument, alone and combined.
- [x] `docs/usage.md` §8 lists the new arguments.
- [x] Both `SKILL.md` files name the tool and `TestSkillsNameEveryTool`'s count matches.

## Notes

- Commit `07c249c`.
- `list` and `search` embed one shared `filters` struct, so those two cannot drift again; `next`
  embeds nothing, because it takes only tags of the three and reuses `parseTags` directly.
- `status` takes a string or a list through `stringList.UnmarshalJSON`. JSON `null` is treated as
  absent: without that guard, `null` unmarshals into the empty string and the call fails with
  `unknown status ""`.
- Tags are lowercased and trimmed the way `--tag` is, and an empty tag is refused like the CLI
  refuses `--tag ""`. That is a small behaviour change for `tasks_list`, in the direction of
  parity; the argument was already taken, only its normalisation is new.
- `priority` is validated with `store.CheckPriority`, so `9` is an error instead of a filter that
  matches nothing, matching `list --priority 9`. `0` means "no filter" (the absent argument, and
  what a JSON `null` decodes to), where `--priority 0` is a usage error on the CLI; the docs say
  so, because an argument a tool does not take is ignored and an agent could otherwise expect a
  refusal.
- The review raised one durable follow-up: the tag-filter rule now exists in `internal/cli` and
  `internal/mcpserver`, because the server may not import the CLI. Captured as
  `one-rule-for-tags` rather than fixed here.
