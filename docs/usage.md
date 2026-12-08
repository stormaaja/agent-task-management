# Usage

`atm` keeps a project's tasks as Markdown files in `.tasks/`, so humans, agents and git all see
the same source of truth. This page is the reference for using it: the folder layout, the file
formats, the CLI and the MCP tools.

Status: heading for v0.1.0, the first release: the install lines in §1 are what that tag
publishes, built by `.goreleaser.yaml` and published by `.github/workflows/release.yml` on the
tag. Everything else on this page exists on `main` and is tested, and the release cycle is
`docs/development.md` §10.

## 1. Getting started

Install `atm` one of two ways, whichever fits the machine.

**The release tarball** needs no Go toolchain. Take the asset for your OS and architecture from
the release page (`linux` or `darwin`, `amd64` or `arm64`), check it against `checksums.txt` and
put the binary on `PATH`:

```console
$ base=https://github.com/stormaaja/agent-task-management/releases/download/v0.1.0
$ curl -LO "$base/atm_0.1.0_linux_amd64.tar.gz" -LO "$base/checksums.txt"
$ sha256sum -c checksums.txt --ignore-missing
$ tar -xzf atm_0.1.0_linux_amd64.tar.gz atm
$ install -m 755 atm /usr/local/bin/atm
```

If `/usr/local/bin` is not writable, prefix the last line with `sudo`, or install into
`~/.local/bin` and keep that on `PATH`. On macOS use
`shasum -a 256 -c checksums.txt --ignore-missing`; swap `linux_amd64` for `darwin_arm64` and so
on.

The tarball build reports the version, the commit and the build date (§5.4), because a bug
report that cannot name its build names nothing.

**With Go 1.27 or newer** the module installs by tag, and the version is the tag:

```console
$ go install github.com/stormaaja/agent-task-management/cmd/atm@v0.1.0
```

`go install` passes no build flags, so this build reports `0.1.0` and no commit or date. That is
the whole difference between the two paths, and §5.4 says it out loud.

Working on `atm` itself, neither path applies: clone the repository, then `make install` (or
`make build` and run `./atm`) with Go 1.27+. `docs/development.md` §1 has the checkout.

Then, in a project, run `atm init`; it creates `.tasks/index.md`. For example:

```console
$ atm group new phase-1 --kind phase --title "Phase 1 — Foundation"
created phase-1 (.tasks/phase-1/index.md)

$ atm new "Store layout and resolution" --group phase-1 --tag store
created store-layout (.tasks/phase-1/store-layout.md)

$ atm list --group phase-1
store-layout  Store layout and resolution  todo  [store]

$ atm next
store-layout  Store layout and resolution  todo  [store]
```

`--dir PATH` (before or after the command) selects a different store; `--json` makes every
command print JSON.

## 2. Where the store lives

The `.tasks` directory is resolved as follows; the first match wins:

1. `--dir PATH`
2. the `ATM_DIR` environment variable
3. the nearest existing `.tasks/` directory, searching upwards from the current directory and
   stopping at the git root or the filesystem root
4. `.tasks/` at the git root
5. `.tasks/` in the current directory

Relative paths in `--dir` and `ATM_DIR` resolve against the current directory. Any command run
inside a repository therefore uses `<repo>/.tasks`. The directory is created by `atm init` or by
the first write.

## 3. Layout

```text
.tasks/
  index.md                  kind: project
  phase-1-mvp/
    index.md                kind: phase
    store-layout.md
    cli-init.md
  phase-2-import/
    index.md                kind: phase
    ...
```

- Every directory under `.tasks/` is a **group**: a phase, sprint, epic, area or any other
  bigger step. The `kind` field says which.
- Every group has an `index.md`: the hand-written spec plus a generated overview table.
- Tasks sit directly in a group directory. A subdirectory is always a group.
- Task ids are unique across the whole project, not only inside a group.
- Nothing else is required. Commit `.tasks/`; git history is the audit trail.

## 4. File formats

### 4.1 Task

```markdown
---
id: store-layout
title: Store layout and resolution
status: todo
priority: 2
tags: [store, format]
deps: [task-format]
created: 2026-12-04T14:00:00Z
updated: 2026-12-04T14:00:00Z
---

## Context

Why the task exists, constraints, links.

## Acceptance

- [ ] `atm check` validates the store layout
- [ ] tests cover resolution from a nested directory

## Notes

Findings, decisions, blockers. Append here instead of creating another task.
```

| Field | Meaning |
| ----- | ------- |
| `id` | the file name without `.md`; never changes, even when the title does |
| `title` | one line, plain text; task bodies do not repeat it as an H1 |
| `status` | `todo`, `doing`, `review`, `blocked`, `done` or `dropped` |
| `priority` | `1` high, `2` normal (default), `3` low |
| `tags` | lowercase, trimmed, deduplicated, sorted |
| `deps` | task ids that must be `done` before this task is ready |
| `created`, `updated` | RFC 3339 UTC; `updated` changes on every write |

The group is derived from the path and never stored. Unknown frontmatter keys are preserved
when the tool rewrites the file. The body is free Markdown; `## Context` and `## Notes` are
conventions, not requirements, while `## Acceptance` is read for a `done` task (§4.3). A body
written by the tool starts after one blank line and ends with a newline.

Frontmatter is a deliberately small YAML subset: `key: value` scalars, inline `[a, b]` lists and
`- item` block lists, with single or double quotes. No nesting and no multiline scalars. An
unknown key is kept verbatim, including its own formatting. Timestamps are RFC 3339 UTC; a
sub-second fraction is kept when a file has one.

A rewrite writes a known value bare whenever that reads back as the same string, and quotes it
otherwise. A comma does not force quotes on a title or an id; a colon and a space, a ` #`, a
trailing colon, a leading quote, dash or bracket, or surrounding space does. An inline list item
is quoted more eagerly, because a comma or a quote inside one would end the item early:
`tags: ["a,b", plain]`.

A rewrite keeps the line endings the file already uses: the opening `---` line decides, so an
LF file stays LF and a CRLF file stays CRLF, body included. A file with mixed endings is
normalised to that one ending, and the managed-block refresh writes its blocks the same way.

### 4.2 Group index

```markdown
---
kind: phase
status: planned
order: 1
created: 2026-12-04T14:00:00Z
updated: 2026-12-04T14:00:00Z
---

# Phase 1 — MVP

Goal, scope, out of scope, acceptance criteria — written by hand.

## Exit criteria

- [ ] a task can be created and listed
- [ ] the store round-trips without losing a hand edit

## Tasks

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| store-layout | Store layout and resolution | doing |
<!-- /atm:tasks -->
```

| Field | Meaning |
| ----- | ------- |
| *(H1)* | the group title; falls back to the directory name |
| `kind` | a slug: `phase`, `sprint`, `epic`, `area` or your own word |
| `status` | `planned`, `active`, `done` or `dropped` |
| `order` | integer sort key, default `0`; ties sort by directory name |
| `created`, `updated` | RFC 3339 UTC |

The project root index uses `kind: project` and its H1 is the project title. The spec prose is
yours; the tool only touches the managed blocks.

Those frontmatter fields are all a group has. An `owner` or `starts`/`ends` line is accepted as
any other unknown key and preserved verbatim, but nothing reads it: it does not reach the index
table, the JSON shape, a filter or an MCP tool. Write it by hand when a team wants it; treat it
as a comment on the index, not a field of the format.

`## Exit criteria` on a group and `## Acceptance` on a task are the two headings with a meaning.
`group close` requires the section to hold
at least one checkbox and every checkbox below it to be checked. The heading is matched
case-insensitively; prose at the margin is ignored. An indented line under a box continues it,
the way Markdown wraps a long item, and `group review` copies the criterion as one line.

### 4.3 Statuses

Tasks: `todo` → `doing` → `done`, with `review` between `doing` and `done` when the work is
finished and a verdict is what is missing. `blocked` and `dropped` are reachable from any state.
Transitions are not enforced: any status may follow any other. `check` validates that the value
is known and reports a `done` task whose `## Acceptance` boxes are still unchecked.

A task in `review` is open, not ready: `next` never offers it, a dependency on it is unmet, its
group is not ready for its exit review, and `check` reports a `done` task whose `## Acceptance`
boxes are still unchecked, so a task's verdict cannot be recorded before the evidence is (an exit
review is gated by `group close`, not by an `## Acceptance` section). `next` names
such a task in a hint instead, and `list --status review` finds them all. Exit reviews are created
in `review`; closing one is `update ID --status done`, which `group close` then requires.

Groups: `tasks_group_status` (and the store rule behind it) sets `planned`, `active` or
`dropped`, and reopens a `done` group as `active` when scope comes back. `done` is not settable
there: `tasks_group_close` owns it, because closing checks the tasks, the exit review and the
criteria. A reopen leaves the existing checks in place — a reopened group whose tasks are all
closed is reported as ready for review, which is what it is.

### 4.4 Ids and slugs

A slug is lowercase ASCII letters, digits and single dashes, at most 60 characters, no leading
or trailing dash. An id is the slug of the title unless `--id` is given. A taken id is an error
that suggests `<group>-<slug>`; the tool never auto-numbers, because stable ids matter more than
convenience.

## 5. Commands

```text
atm [--dir PATH] [--json] <command> [flags] [args]
```

| Command | What it does |
| ------- | ------------ |
| `init [TITLE] [--title T]` | Create `.tasks/index.md`, titled by `TITLE`, `--title` or the store directory's name (`.tasks` takes the name of the directory holding it); error if it exists |
| `new TITLE [--group G] [--id ID] [--priority N] [--tag t]... [--dep ID]... [--body -|--body-file PATH]` | Create a task in `G` (default: the only group, or the root) |
| `show ID` | Print a task |
| `list [--group G] [--status S]... [--tag t]... [--priority N] [--full]` | List tasks, sorted by group order then id |
| `search KEYWORDS... [--status S] [--tag t] [--group G] [--full]` | Find tasks, best match first |
| `update ID [--title T] [--status S] [--priority N] [--tags a,b] [--add-tag t]... [--remove-tag t]... [--add-dep ID]... [--remove-dep ID]... [--body -|--body-file PATH]` | Change only the given fields |
| `move ID --group G` | Move a task to another group; `--group ""` moves it to the project root |
| `rm ID [--force]` | Delete a task; refuses while another task depends on it |
| `next [--group G] [--tag t]... [--limit N] [--full]` | Ready tasks: `todo`, all deps `done`; priority, then group order, then id. A task in `review` is not ready |
| `group new NAME --kind K [--title T] [--parent G] [--order N]` | Create a group and its index |
| `group list` | List groups with task counts |
| `group show NAME` | Print a group's index |
| `group review NAME` | Create the next exit-review task for `NAME`, depending on every other task in the group |
| `group close NAME` | Mark `NAME` done, if its tasks are closed, its newest exit review is done and its exit criteria are checked |
| `index [GROUP]` | Refresh the managed blocks of `GROUP` and of every index above it, or of every index; reports each path and whether it was written |
| `check` | Validate the store: layout, ids, dependencies, cycles, managed blocks, `done` tasks with unchecked acceptance boxes, and group status against tasks, review and exit criteria |
| `mcp` | Serve MCP on stdin/stdout (section 8) |
| `version` | Print the build identity: the version, then `commit:` and `built:` when the build knows them |
| `help [COMMAND]` | Print usage |

- `--dir` and `--json` work before or after the command.
- Exit codes: `0` success, `1` error, `2` usage error, `3` not found, `4` invalid store or
  conflict (duplicate id, dependency cycle, stale index).
- Errors go to stderr as `error: ...`.

### 5.1 Search

- Every keyword must appear, case-insensitively, as a substring of the title, a tag or the body.
- Every tag filter must match; `--status` and `--group` narrow the set.
- Ranking: each keyword adds 5 for a title match, 4 for a tag and 1 for a body match. Ties go to
  the most recently updated task, then the id.

### 5.2 Examples

```console
$ atm new "CLI init and flags" --group phase-1-mvp --dep store-layout --body - <<'EOF'
Create the .tasks directory and the root index skeleton.
EOF
created cli-init (.tasks/phase-1-mvp/cli-init.md)

$ atm update cli-init --status doing
updated cli-init (.tasks/phase-1-mvp/cli-init.md)

$ atm list --status doing
cli-init  CLI init and flags  doing

$ atm next --limit 3
store-layout  Store layout and resolution  todo  [store]

$ atm move cli-init --group phase-2-import
moved cli-init to phase-2-import

$ atm rm cli-init
error: cli-init is a dependency of mcp-server; use force to remove it anyway
```

Body input on `new` and `update`: `--body TEXT`, `--body -` to read stdin, or `--body-file
PATH`. With `update`, `--tags ""` clears every tag and `--body -` replaces the body.

`next` prints a hint after the ready tasks when a group has no open tasks and is not yet `done`,
and when a task waits for a verdict: review tasks are open but not ready, so they are named, never
listed as work. The two filters narrow the hints the way they narrow the ready list: `--group`
narrows both kinds and `--tag` narrows the task hints only, because a group is not a tag and its
hint is about the group, not about a task in it. `--tag` and `--group` combine.

```console
$ atm next
phase-1-mvp: no open tasks — run atm group review phase-1-mvp

$ atm group review phase-1-mvp
created phase-1-mvp-exit-review (.tasks/phase-1-mvp/phase-1-mvp-exit-review.md)

$ atm next
phase-1-mvp-exit-review: in review — run atm show phase-1-mvp-exit-review
```

`group new` writes the index skeleton — frontmatter, an H1 from `--title` or the name, and empty
`atm:tasks` / `atm:groups` blocks — then refreshes its parent's table. `group list` prints one
line per group, sorted by `order` then name, as `dir  kind  status  tasks  done` (the directory,
so two nested groups with the same name stay apart); `group show NAME` prints the index file
byte for byte.

```console
$ atm group new phase-2-import --kind phase --order 2 --title "Phase 2 — Import"
created phase-2-import (.tasks/phase-2-import/index.md)

$ atm group list
phase-1-mvp  phase  planned  16  8
phase-2-import  phase  planned  0  0
```

### 5.3 Group exit

A group is closed in two steps, and the second step is a check, not a formality.

```console
$ atm group review phase-1-mvp
created phase-1-mvp-exit-review (.tasks/phase-1-mvp/phase-1-mvp-exit-review.md)

$ atm show phase-1-mvp-exit-review    # work through the criteria

$ atm group close phase-1-mvp
error: 1 task open (cli-writes); 2 exit criteria unchecked

$ atm group close phase-1-mvp
closed phase-1-mvp (.tasks/phase-1-mvp/index.md)
```

- `group review` creates `NAME-exit-review` with `status: review` and `deps` on every other task
  in the group; the next one is `NAME-exit-review-2`, and so on. It refuses while an exit-review
  task is open. The
  task's body carries the criteria as copied when it was created (the index stays authoritative),
  a findings table and the verdict rule. A wrapped criterion is copied as one line. A task counts
  as an exit review only when its id matches that prefix: a hand-written task that merely reads
  like one is an ordinary task, and it blocks `group close` like any other open task.
- The review task verifies each exit criterion against the implementation, records evidence and
  a `GREEN` or `BLOCKED` verdict in its body, and creates follow-up tasks for anything that
  failed. It does not fix code itself.
- When the review found gaps, it queues the next review after creating the fix tasks; that
  review depends on them, so it cannot run early.
- `group close` refuses unless every task is `done` or `dropped`, the newest exit-review task is
  `done`, the index has an `## Exit criteria` section and every checkbox under it is checked. A
  group with no criteria has nothing to verify and cannot close. On success it sets
  `status: done` and refreshes the parent index. Every reason a close refused is on the one
  `error:` line, separated by `; `, in the order open tasks, exit review, criteria.
- `check` applies the same rules in reverse: a group marked `done` that does not satisfy them is
  a finding, and a group with no open tasks that is not yet `done` is reported as ready for
  review or close. A hand-edited status therefore cannot slip through the gate.
- `tasks_group_status` reopens a `done` group as `active` when scope returns; add the tasks and
  work the group again. Dropping a group that will not happen is the same call with `dropped`.
  The tool does not hide history, and none of this touches the review or the criteria.

### 5.4 Build identity

`atm version` prints the version on the first line, then `commit: <sha>` and
`built: <RFC3339 UTC>` only when the build knows them:

- a released tarball prints all three, for example `0.1.0`, `commit: 3f9a2c1` and
  `built: 2026-12-08T10:00:00Z`
- `go install github.com/stormaaja/agent-task-management/cmd/atm@v0.1.0` passes no build flags,
  so it prints `0.1.0` and no commit or date line — absent is honest
- a plain `go build` of a tree that is not exactly a clean tag prints `0.1.0-dev`: a build that
  is not a release never claims one, and a tag carries a `v` that the reported version does not

The MCP server reports the same resolved version as `serverInfo.version`.

## 6. Managed blocks

`atm` generates the overview tables between markers:

```markdown
<!-- atm:tasks -->  ... <!-- /atm:tasks -->
<!-- atm:groups --> ... <!-- /atm:groups -->
```

- `atm:tasks` lists the group's tasks as `| id | title | status |`, sorted by file name.
- `atm:groups` lists subdirectories as `| group | kind | status | tasks | done |`, sorted by
  `order` then name.
- Any mutating command refreshes the blocks of every index it touched. A missing block is
  appended at the end of the file, under a `## Tasks` or `## Groups` heading when the file has
  none; a block is only added when the group has something to list, so an index does not grow
  empty tables.
- Refreshing keeps every byte outside the markers and the file's own line endings (LF or CRLF),
  and an index whose blocks are already current is not rewritten.
- `atm index` rewrites the blocks explicitly; `atm check` reports missing or stale blocks and
  exits `4`. A stale block is stale even when only the row order differs. Without a group it
  refreshes every index, the project root first; with a group it refreshes that group and every
  index above it, because a task changes its own table and the counts the tables above it list.
  The output names each file it wrote and the ones already current, so a run that changed nothing
  says so:

  ```console
  $ atm index
  wrote .tasks/index.md
  current .tasks/phase-1-mvp/index.md
  ```

  An unknown group exits `3` and a store that does not load exits `4`; nothing is written on
  either.
- `atm check` reads the whole store whatever the working directory, prints one finding per line
  as `path: reason` sorted by path, and exits `4` without an `error:` line when there is one.
  The group rules of §5.3 are part of it: a group that is `done` has to satisfy them, and a
  group with no open task that is neither `done` nor `dropped` is reported as ready for review.
- Content inside the markers is generated. Edits there are overwritten.

## 7. JSON output

With `--json`, every command except `mcp`, `help` and `version` prints JSON. `show`, `new` and
`update` print the full task including `body`; `list`, `search` and `next` print an array of
tasks without the body unless `--full` is given, and `move` prints the moved task without it.

```json
{
  "id": "store-layout",
  "title": "Store layout and resolution",
  "status": "todo",
  "priority": 2,
  "tags": ["store"],
  "deps": [],
  "group": "phase-1-mvp",
  "created": "2026-12-04T14:00:00Z",
  "updated": "2026-12-04T14:00:00Z",
  "path": "/repo/.tasks/phase-1-mvp/store-layout.md",
  "body": "## Context\n..."
}
```

`rm` prints `{"id": "...", "deleted": true}`; `check`
prints `{"findings": [...], "tasks": n, "groups": n}`. `index` prints an array in the order it
refreshed them, with `group` empty for the project root and `written` false for an index that was
already current:

```json
[
  {
    "group": "",
    "path": "/repo/.tasks/index.md",
    "written": true
  }
]
```

`init` prints the new project group in the shape below, with its body. A group prints as its
own object, with the task counts, and `group new` and `group show` include the body while
`group list` prints an array without it:

```json
{
  "name": "phase-1-mvp",
  "dir": "phase-1-mvp",
  "title": "Phase 1 — MVP",
  "kind": "phase",
  "status": "planned",
  "order": 1,
  "tasks": 16,
  "done": 7,
  "path": "/repo/.tasks/phase-1-mvp/index.md",
  "created": "2026-12-04T14:00:00Z",
  "updated": "2026-12-04T14:00:00Z",
  "body": "\n# Phase 1 — MVP\n..."
}
```

There is no whole-store export and no `tasks.json`. Every task with its body is two calls away —
`atm list --json --full` and `atm group list --json` — and the task files themselves are the
same data, so a tool without MCP reads one or the other rather than a generated copy that would
have to be kept fresh.

## 8. MCP server

`atm mcp` serves the store over the Model Context Protocol on stdin/stdout. The store is
resolved once at startup, the same way as for the CLI, so start the server inside the
repository or pass `--dir`. Logs go to stderr.

| Tool | Arguments |
| ---- | --------- |
| `tasks_list` | `group?`, `status?`, `tags?`, `priority?`, `limit?`, `full?` |
| `tasks_search` | `query`, `group?`, `status?`, `tags?`, `priority?`, `limit?`, `full?` |
| `tasks_get` | `id` |
| `tasks_add` | `title`, `id?`, `group?`, `body?`, `priority?`, `tags?`, `deps?` |
| `tasks_update` | `id`, `title?`, `status?`, `priority?`, `tags?`, `add_tags?`, `remove_tags?`, `add_deps?`, `remove_deps?`, `body?` |
| `tasks_move` | `id`, `group` |
| `tasks_rm` | `id`, `force?` |
| `tasks_next` | `group?`, `tags?`, `limit?`, `full?` |
| `tasks_hints` | `group?`, `tags?` |
| `tasks_groups` | `parent?` |
| `tasks_group_add` | `name`, `kind`, `title?`, `parent?`, `order?` |
| `tasks_group_get` | `group` |
| `tasks_group_update` | `group`, `title?`, `order?`, `body?` |
| `tasks_group_status` | `group`, `status` |
| `tasks_group_review` | `group` |
| `tasks_group_close` | `group` |
| `tasks_index` | `group?` |
| `tasks_check` | — |

`tasks_list` and `tasks_search` take the filters the CLI does: `status` is one status or a list
of them, `tags` must all match the task, and `priority` is 1, 2 or 3 (`0` means no filter, where
the CLI's `--priority 0` is a usage error). Tags are lowercased and trimmed the way `--tag` is,
and a status or priority the CLI would refuse is a tool error. `priority` on `tasks_search` is an
extension, because the CLI's `search` has no `--priority`; the tool description says so.
`tasks_next` takes `group`, `tags`, `limit` and `full` and nothing else: it has no `status`,
since every ready task is `todo` already, and no `priority`. An argument a tool does not take is
ignored rather than refused, as for every other tool.

`tasks_hints` is the MCP side of the lines `atm next` prints: a group that has no open task and
is neither `done` nor `dropped`, and a task waiting for a verdict. They are not in `tasks_next`
because neither is ready work. The tool takes `group?` and `tags?`, which narrow the hints the way
they narrow the ready list: `group` to that group, `tags` to the tasks carrying them, which leaves
the group hints alone because a group carries no tags. It returns one object per hint, groups
first:

```json
[
  { "kind": "group-review", "group": "phase-1-mvp",
    "message": "phase-1-mvp: no open tasks — run tasks_group_review phase-1-mvp" },
  { "kind": "task-review", "group": "phase-1-mvp", "id": "phase-1-mvp-exit-review",
    "message": "phase-1-mvp-exit-review: in review — run tasks_get phase-1-mvp-exit-review" }
]
```

`kind` is `group-review` or `task-review`, `id` is absent on a group hint, and `message` is the
sentence for a reader who has the tools, not the CLI. Hints stay advisory: they never enter the
ready list, so a task in review cannot be mistaken for work.

Results use the same JSON shape as `--json`. Problems such as an unknown id, a taken id or an
update without fields come back as a tool error the agent can read and correct (the result
carries `isError` and the reason as text); only a malformed request is a JSON-RPC error. A write
tool that names a `group` accepts a directory or a name, and `""` means the project root, while
an omitted `group` falls back to the only group, or the root. `tasks_group_get` reads a group
the way `group show` does: it accepts a directory or a name, `""` is the project root, and it
prints the object `atm group show --json` prints, the task table inside the body.
`tasks_group_update` rewrites only the fields it names and stores the body the way `tasks_add`
stores a task's body, empty included; the body is the H1 and the sections, written verbatim, and
the title is read back from the first H1, so the file and the answer cannot disagree. The managed
blocks survive a body rewrite and are rendered fresh, and the parent index is refreshed because
the table above sorts by `order`. `kind` and `status` are refused here: the kind is fixed at
creation (`tasks_group_add`), and the status belongs to `tasks_group_status` (or, for `done`,
`tasks_group_close`). An unknown group, an empty update and an empty title are tool errors that
write nothing.
`tasks_group_status` takes `group` and `status` and sets `planned`, `active` or `dropped`; a
`done` group accepts `active` and nothing else, which is how a group is reopened. `done` is not
settable here — the refusal names `tasks_group_close`, which checks the tasks, the newest exit
review and the criteria — and an unknown status or the project root is refused with nothing
written. Only the status and `updated` change, and then the parent index is refreshed, because
its table lists the status.
`tasks_group_review` opens the group's next exit review through the same rule as
`atm group review`: the id follows the group, every other task is a dependency, the criteria are
copied into the body with the findings table and the verdict rule, and an open review, a `done`
or `dropped` group and a taken id are refused without writing. `tasks_group_close` is the
exception: it names the group to close, an empty `group` is refused, and its refusal lists the
open tasks, the newest exit review and the unchecked criteria. `tasks_rm` deletes through the
same guard as `atm rm`: a task another one depends on is refused, naming the dependent task and
writing nothing, unless `force` is true; a delete refreshes the group's index. `tasks_index`
reports which indexes it refreshed and whether it had to write them; it refreshes the indexes
above the named group for the same reason the CLI does, and returns the array `atm index --json`
prints. `tasks_check`
returns the object `atm check --json` prints. The server instructions tell the agent to read the group index first, mark a
task `doing` while working, append findings to the task body, and run `tasks_check` after
structural changes.

### 8.1 pi

Add the server to `~/.pi/agent/mcp.json` (all projects) or `.pi/mcp.json` (this repository):

```json
{
  "mcpServers": {
    "atm": {
      "command": "atm",
      "args": ["mcp"],
      "exposure": "direct"
    }
  }
}
```

`exposure: direct` declares the tools to the model. A project entry replaces a user-level entry
of the same name, so if `~/.pi/agent/mcp.json` already defines `atm`, this file must repeat the
exposure or the server falls back to codemode, whose tools only scripts can reach.

Check it with `pi mcp list` or `/mcp` inside pi. If the client does not start the server in the
repository, use an absolute `--dir`.

This repository commits `.pi/mcp.json` with that entry, so pi finds the server here once project
trust is granted. `make install` puts the binary in `~/go/bin`; keep that directory on `PATH`, or
write the absolute path as the `command`. The pi skill is `integrations/pi/atm/SKILL.md`: copy it to
`~/.pi/agent/skills/atm/SKILL.md` for every project, or to `.pi/skills/atm/SKILL.md` or
`.agents/skills/atm/SKILL.md` in this repository (project skills are read after project trust).

### 8.2 A generic client

Every stdio client takes the same command and arguments; the `mcpServers` shape below is the one
Claude Code and Claude Desktop read. An absolute `--dir` makes the server independent of the
client's working directory:

```json
{
  "mcpServers": {
    "atm": {
      "command": "/home/you/go/bin/atm",
      "args": ["mcp", "--dir", "/home/you/repo/.tasks"]
    }
  }
}
```

Claude Code also takes it from the command line:

```sh
claude mcp add atm -- atm mcp
```

The Claude Code skill is `integrations/claude-code/atm/SKILL.md`, the same bytes as the pi one;
copy it to `~/.claude/skills/atm/SKILL.md` or `.claude/skills/atm/SKILL.md`. Both files are
checked against the tool list in the code by `integrations/skills_test.go`, so a new tool cannot
ship without being named in the skill, and a divergence between the two copies fails the test.

## 9. Working by hand

Agents work the store through the `tasks_*` tools in §8 and never write these files by hand.
This section is the human path, for the times no agent is running.

The files are the interface: creating a task means writing `.tasks/<group>/<id>.md`, moving one
means `git mv`, and reviewing work means reading the diff. Two rules keep hand edits safe:

1. Do not edit inside the managed blocks; run `atm index` afterwards.
2. Run `atm check` after a batch of edits — it reports duplicate ids, unknown statuses, missing
   dependencies, cycles, stale tables and group statuses that conflict with their tasks.
