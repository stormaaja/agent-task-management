# Design

Status: accepted. This page records **why** the tool is shaped this way and the rules that are
not obvious from the formats. The living reference for the file formats, the commands and the
MCP tools is [usage](usage.md); the working cycle is [development](development.md).

## 1. Why

Task lists in a single `TASKS.md` break down: every agent edits the same file, rows carry no
context, and merges conflict. The sibling tool `agent-notes` showed that one Markdown file per
item, in a folder inside the repository, works well for humans and agents.

`atm` applies that idea to tasks:

- one Markdown file per task, with frontmatter
- folders group tasks, and every folder carries its own spec in `index.md`
- a small Go binary (`atm`) reads and writes the files
- an MCP server exposes the same operations to agents
- git is the database: history, diffs and review come for free

No database, no daemon, no sync. The files are readable and editable by hand, which also means
the bootstrap is honest: before the tool exists, the backlog is written by hand in the same
format the tool will read.

## 2. Vocabulary

| Term | Meaning |
| --- | --- |
| **project** | the `.tasks/` folder at a repository root; its `index.md` is the project spec |
| **group** | a directory under `.tasks/` with an `index.md`; a phase, sprint, epic, area… |
| **kind** | the label that says what a group means: `phase`, `sprint`, `epic`, `area`, or a custom word |
| **task** | one Markdown file inside a group, with frontmatter and a body |
| **index** | a group's `index.md`: hand-written spec plus a tool-managed overview table |
| **managed block** | a region of an index between `<!-- atm:... -->` markers that the tool regenerates |

Groups are folders, so the vocabulary stays free: a phase containing sprints is two levels of
groups with `kind: phase` and `kind: sprint`, and nothing in the tool special-cases either.

## 3. Layout

```text
.tasks/
  index.md                  kind: project
  phase-1-mvp/
    index.md                kind: phase
    store-layout.md
    cli-init.md
    mcp-server.md
  phase-2-import/
    index.md                kind: phase
    ...
```

Rules:

- `.tasks/` lives at the repository root; commands resolve it like `agent-notes` does
  ([usage §2](usage.md#2-where-the-store-lives)).
- Every directory under `.tasks/` is a group and must contain `index.md`. A directory without
  one is a `check` finding.
- Task files sit directly in a group directory. Subdirectories are always groups, never task
  buckets.
- Nesting is allowed; depth 2 (phase/sprint) is the recommended maximum.
- Task ids are unique across the whole project, not only inside a group.
- File names are slugs.

## 4. One file, one title

A task's title lives in its frontmatter, and its body starts at `## Context`. A group's title is
the document's single H1, and it is not repeated in frontmatter.

This is not cosmetic: Markdown linters treat a frontmatter `title` as a top-level heading, so
keeping both produces a duplicate-title warning on every index. One file, one title keeps the
files renderable and lint-clean without a per-repo lint exception.

## 5. Ids do not churn

An id is the slug of the title when the task is created, and it then never changes. A rename
keeps the id, and the id is the file name, so `git diff` and cross-references stay meaningful.

A taken id is an error that suggests `<group>-<slug>`; the tool never appends numbers on its
own. Auto-numbering is convenient once and hostile forever: it makes every reference depend on
creation order.

## 6. The index is a spec, not a report

The reason to prefer files over a database is that a group has a *rationale*: goal, scope, out
of scope, acceptance criteria. Those belong next to the tasks, written by a human, and they
outlive every task in the group.

So the index is split in two halves:

- hand-written prose: the spec, never touched by the tool
- managed blocks: `atm:tasks` and `atm:groups` tables, always generated

The tables are derived, never edited. `atm check` compares them with the store, so a hand edit
that skipped `atm index` is reported instead of silently merged.

## 7. Group exit

A group ends twice, and the two moments are different:

- the **work** ends when its last task is closed;
- the **group** ends when someone has checked the spec against what shipped, and the tool agrees.

The spec lives in the index: a hand-written `## Exit criteria` checklist. That is the contract a
review is judged against, and nobody can quietly widen it after the fact.

The review is a task, not prose. `group review` creates `<group>-exit-review[-n]` in `review`
with `deps` on every other task in the group, so it waits for them and `next` names it in a hint
rather than offering it as ready work. The review task does not fix anything: it checks each
criterion against the implementation, records the evidence and the verdict, and, when something
fails, creates the fix tasks and queues the next review. A follow-up review depends on the fix
tasks, so it runs after them.

`group close` is the mechanical half. It refuses unless every task in the group is `done` or
`dropped`, the newest exit-review task is `done`, and every exit-criteria checkbox is checked.
A group is never marked `done` by hand or by assertion; the agent asks, and the store answers.
`check` runs the same predicate in reverse, so a group whose status was edited by hand is
reported just like a group that was never reviewed.

This keeps one review loop per group instead of a review culture that depends on someone
remembering to look. The loop terminates: each pass leaves concrete fix tasks behind, and the
newest review stays the gate until it records a green verdict.

## 8. Validation

`check` is the single place that knows what a valid store is. It reports:

1. `.tasks/index.md` exists and has `kind: project`.
2. Every directory under `.tasks/` has an `index.md` with valid frontmatter and a slug `kind`.
3. Every `*.md` file other than `index.md` parses as a task; its `id` equals its file name.
4. Ids are unique across the project.
5. `status` and `priority` are in the allowed sets.
6. A `done` task with an unchecked box under `## Acceptance` is a finding: a verdict cannot be
   recorded before the evidence is there, the same rule a closed group applies to its exit
   criteria.
7. `deps` reference existing tasks, no self-dependency, no cycles.
8. Managed blocks exist and match the store.
9. Group directory names are slugs.

10. A group with `status: done` must have every task `done` or `dropped`, a `done` exit-review
    task, an `## Exit criteria` section with at least one box and no unchecked box. Each violated
    condition is its own finding.
11. A group that is not `done` and has at least one task but none `todo`, `doing`, `review` or
    `blocked` is reported as ready for review or close.

Rules 10 and 11 are the same predicate that `group close` uses, so a hand-edited status cannot
hide a half-finished group. The project root is exempt, and a group with no tasks is silent, so
a new group does not fail the gate before its first task exists.

Findings are printed one per line with a path, and `check` exits `4` when there is any. A
pre-commit hook or a CI job can rely on the exit code alone.

## 9. Concurrency and atomicity

- Every task is its own file, so parallel edits by different agents rarely touch the same path.
- Writes go to a temporary file in the same directory and are renamed into place; permissions
  are preserved.
- Index blocks are the only shared file. They are regenerated, not merged: `atm index` after a
  conflict is the resolution.
- No lock files, no database, no state outside the folder. The MCP server keeps no cache and
  reads from disk on every call.

## 10. Non-goals for v0

- due dates, scheduling, estimates, assignees, time tracking
- comments, notifications, web UI, HTTP MCP transport
- sync server, database, archive/restore
- importing an existing `TASKS.md`
- workflow enforcement beyond the status set
- release tooling and packaging

## 11. Roadmap

The MVP is one phase, built in five milestones. The tasks live in
`.tasks/phase-1-mvp/` and are tracked with the tool from the moment it can write.

| Milestone | Contents |
| --- | --- |
| M1 store | task model and frontmatter, group index parsing, managed block rendering, resolution, `init`, `check` |
| M2 reads | `show`, `list`, `search`, `next`, JSON output |
| M3 writes | `new`, `update`, `move`, `rm`, `group new/list/show/review/close`, `index`, automatic block refresh |
| M4 MCP | `internal/mcpserver` over the store, tool set, instructions, config docs |
| M5 dogfood | create the remaining phase's tasks with `atm`, README, pi skill, end-to-end pass |

Every milestone is test-first: `make check` (gofmt, `go vet`, `go test -race`, `atm check`) must
be green before a commit.

## 12. Settled questions

The MVP deferred three questions. Phase 2 settled them, and each answer is a rule now. Phase 3
added a fourth.

**`review` is a sixth status.** `todo` promises that a task is ready to be picked up, and a task
waiting for a verdict is not. The dogfood tagged such tasks `todo` plus `review`, which kept the
tag convention working but left them in `next` and in every readiness filter. `review` sits
between `doing` and `done` against a verdict, not between `todo` and `doing`: the task stays
open, `next` never offers it, a dependency on it stays unmet, and `check` reports a `done` task
whose `## Acceptance` boxes are still unchecked, so a task's verdict cannot be recorded before
the evidence is; an exit review's gate is `group close`. Exit reviews are created in `review`, without the `review` tag the dogfood used as
a stand-in.

**Groups carry no `owner` or `starts`/`ends`.** Those are assignment and scheduling, which §10
keeps out of scope, and the frontmatter round-trip already keeps unknown keys verbatim. A team
that wants them writes `owner: someone` by hand: the line survives every rewrite, but nothing
reads it, so it appears in no index table, no JSON shape, no filter and no MCP tool. A field
with no behaviour would be format for its own sake; the honest answer is that groups carry
`kind`, `status`, `order` and the timestamps, and anything else is prose or an unknown key.

**There is no `tasks.json` export.** The files are the system, and a generated second copy
inside the repository is state that goes stale and needs a check of its own — the problem the
managed blocks already solve for indexes, paid twice. A tool without MCP reads the same data in
two calls: `atm list --json --full` for every task and `atm group list --json` for the groups;
anything else reads the task files directly. A whole-store export would add a document shape to
keep stable without adding a fact that is not already reachable.

**The hints are a tool, not a field.** `tasks_next` answers with an array of tasks, and a client
that already parses it — the skills and every test written against them — must keep getting
that array. A hint is not a task: a group waiting for its exit review has no task to carry, and
a task waiting for a verdict is precisely not ready work. Wrapping the array in an object would
break the contract, adding a field to a task would put a lie in the data, and a `_meta` entry is
the protocol's channel for data the client ignores, so the model would still learn nothing.
`tasks_hints` is therefore a second read beside `tasks_next`, narrow by `group` and `tags`, and the
`tasks_next` description points at it. The two read the same store method the CLI hints read, so
the surfaces can differ only in wording — the CLI names `atm group review`, the tool names
`tasks_group_review` — and never in which hints exist or in what order.
