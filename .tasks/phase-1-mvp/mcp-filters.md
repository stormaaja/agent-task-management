---
id: mcp-filters
title: MCP filters — parity with the CLI filters
status: todo
priority: 3
tags: [mcp]
deps: [mcp-server]
created: 2026-12-05T08:29:56Z
updated: 2026-12-05T08:53:07Z
---

## Context

The CLI filters lists by priority, tag and status and can include bodies; the tools cover only
part of that, so an agent cannot ask the questions the CLI answers.

Missing: `priority` on `tasks_list`, `tags` and `full` on `tasks_search`, `tags` and `full` on
`tasks_next`, and the repeatable `status` that `list` and `search` take (`--status` may be
repeated on the CLI, every tool today takes one).

## Acceptance

- [ ] `tasks_list` and `tasks_search` accept `priority`.
- [ ] `tasks_search` accepts `tags`, meaning every tag must be present, and `full`.
- [ ] `tasks_next` accepts `tags` and `full`.
- [ ] `priority` on `tasks_search` is an intentional extension: the CLI's `search` has no
      `--priority`, and the tool description says so.
- [ ] `status` is repeatable on `tasks_list` and `tasks_search`, matching the CLI.
- [ ] The new arguments follow the CLI semantics, including the list form of repeatable tags;
      an argument a tool does not take stays ignored, as today, and only a malformed request is a
      JSON-RPC error.
- [ ] Tests cover each new argument, alone and combined.
- [ ] `docs/usage.md` §8 lists the new arguments.
- [ ] Both `SKILL.md` files name the tool and `TestSkillsNameEveryTool`'s count matches.
