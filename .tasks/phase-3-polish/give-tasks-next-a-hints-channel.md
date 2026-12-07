---
id: give-tasks-next-a-hints-channel
title: Give tasks_next a hints channel
status: todo
priority: 2
tags: [cli, design, mcp]
deps: []
created: 2026-12-07T13:17:42Z
updated: 2026-12-07T13:17:42Z
---

## Context

`atm next` prints hints after the tasks: a group with no open tasks ("run atm group review X")
and a task waiting for a verdict (`X: in review — run atm show X`). `tasks_next` returns a bare
array of tasks ([usage §7](../docs/usage.md#7-json-output)), so an agent that reads only the tool
learns neither. Phase 2 sharpened the gap: a task in `review` is deliberately absent from `next`,
so the tool output is silent that the review is waiting.

## Acceptance

- [ ] The MCP side can say both things: a group ready for its exit review, and a task in review.
- [ ] The shape decision is deliberate and written down. The returned array cannot change under
      an existing client, so the choice is a new field, a new tool, or a documented `_meta`; say
      which in `docs/usage.md` and `docs/design.md`.
- [ ] A test through the MCP client shows both hints, and `docs/usage.md` §8 documents the tool.
- [ ] Hints stay advisory: they never enter the ready list, so a review task cannot be mistaken
      for work.

## Notes

The CLI's wording is the model: `<group>: no open tasks — run atm group review <group>` and
`<id>: in review — run atm show <id>`.
