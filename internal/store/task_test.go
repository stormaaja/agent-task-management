package store

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

const taskPath = "/repo/.tasks/phase-1-mvp/store-layout.md"

const fullTaskSrc = `---
id: store-layout
title: Store layout and resolution
status: doing
priority: 1
tags: [format, store]
deps: [task-format]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:10:00Z
---
## Context

Body here.
`

func fullTask() *Task {
	return &Task{
		ID:       "store-layout",
		Title:    "Store layout and resolution",
		Status:   StatusDoing,
		Priority: 1,
		Tags:     []string{"format", "store"},
		Deps:     []string{"task-format"},
		Created:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
		Updated:  time.Date(2026, 12, 4, 13, 10, 0, 0, time.UTC),
		Body:     "## Context\n\nBody here.\n",
		Path:     taskPath,
	}
}

func TestParseTask(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		want    *Task
		wantErr []string
	}{
		{
			name: "full",
			src:  fullTaskSrc,
			want: fullTask(),
		},
		{
			name: "defaults for status and priority",
			src: `---
id: store-layout
title: T
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---
`,
			want: &Task{
				ID:       "store-layout",
				Title:    "T",
				Status:   StatusTodo,
				Priority: 2,
				Created:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
				Updated:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
			},
		},
		{
			name: "tags are normalized",
			src: `---
id: store-layout
title: T
tags: [ Store , store,  Format ]
deps: []
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---
`,
			want: &Task{
				ID:       "store-layout",
				Title:    "T",
				Status:   StatusTodo,
				Priority: 2,
				Tags:     []string{"format", "store"},
				Created:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
				Updated:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
			},
		},
		{
			name: "block list deps",
			src: `---
id: store-layout
title: T
deps:
  - task-format
  - repo-bootstrap
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---
`,
			want: &Task{
				ID:       "store-layout",
				Title:    "T",
				Status:   StatusTodo,
				Priority: 2,
				Deps:     []string{"task-format", "repo-bootstrap"},
				Created:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
				Updated:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
			},
		},
		{
			name: "quoted title",
			src: `---
id: store-layout
title: "Store: layout"
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---
`,
			want: &Task{
				ID:       "store-layout",
				Title:    "Store: layout",
				Status:   StatusTodo,
				Priority: 2,
				Created:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
				Updated:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
			},
		},
		{
			name: "body that looks like frontmatter",
			src: `---
id: store-layout
title: T
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---
---
id: not-the-id
---
text
`,
			want: &Task{
				ID:       "store-layout",
				Title:    "T",
				Status:   StatusTodo,
				Priority: 2,
				Created:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
				Updated:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
				Body:     "---\nid: not-the-id\n---\ntext\n",
			},
		},
		{
			name: "empty body",
			src: `---
id: store-layout
title: T
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---
`,
			want: &Task{
				ID:       "store-layout",
				Title:    "T",
				Status:   StatusTodo,
				Priority: 2,
				Created:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
				Updated:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
				Body:     "",
			},
		},
		{
			name: "single quoted title",
			src: `---
id: store-layout
title: 'Store: layout'
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---
`,
			want: &Task{
				ID:       "store-layout",
				Title:    "Store: layout",
				Status:   StatusTodo,
				Priority: 2,
				Created:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
				Updated:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
			},
		},
		{
			name: "quoted list item with a comma",
			src: `---
id: store-layout
title: T
tags: ["a,b", plain]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---
`,
			want: &Task{
				ID:       "store-layout",
				Title:    "T",
				Status:   StatusTodo,
				Priority: 2,
				Tags:     []string{"a,b", "plain"},
				Created:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
				Updated:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
			},
		},
		{
			name:    "missing created",
			src:     "---\nid: store-layout\ntitle: T\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"created"},
		},
		{
			name:    "missing updated",
			src:     "---\nid: store-layout\ntitle: T\ncreated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"updated"},
		},
		{
			name:    "bad timestamp",
			src:     "---\nid: store-layout\ntitle: T\ncreated: yesterday\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"created", "yesterday"},
		},
		{
			name:    "unknown status",
			src:     "---\nid: store-layout\ntitle: T\nstatus: finished\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"status", "finished"},
		},
		{
			name:    "priority out of range",
			src:     "---\nid: store-layout\ntitle: T\npriority: 7\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"priority", "7"},
		},
		{
			name:    "priority not a number",
			src:     "---\nid: store-layout\ntitle: T\npriority: high\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"priority", "high"},
		},
		{
			name:    "missing id",
			src:     "---\ntitle: T\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"id"},
		},
		{
			name:    "id differs from file name",
			src:     "---\nid: something-else\ntitle: T\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"id", "store-layout", "something-else"},
		},
		{
			name:    "missing title",
			src:     "---\nid: store-layout\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"title"},
		},
		{
			name:    "no frontmatter",
			src:     "# just markdown\n",
			wantErr: []string{"frontmatter"},
		},
		{
			name:    "unterminated frontmatter",
			src:     "---\nid: store-layout\ntitle: T\n",
			wantErr: []string{"frontmatter"},
		},
		{
			name:    "line without colon",
			src:     "---\nid: store-layout\nnonsense\ntitle: T\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"nonsense"},
		},
		{
			name:    "unclosed list",
			src:     "---\nid: store-layout\ntitle: T\ntags: [store, format\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"tags"},
		},
		{
			name:    "duplicate key",
			src:     "---\nid: store-layout\nid: store-layout\ntitle: T\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"id", "duplicate"},
		},
		{
			name:    "unbalanced quotes",
			src:     "---\nid: store-layout\ntitle: \"T\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"title", "quotes"},
		},
		{
			name:    "invalid quoted value",
			src:     "---\nid: store-layout\ntitle: \"\\q\"\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"title", "quoted"},
		},
		{
			name:    "invalid key",
			src:     "---\nid: store-layout\ntitle: T\nbad key: v\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"bad key"},
		},
		{
			name:    "empty key",
			src:     "---\nid: store-layout\ntitle: T\n: v\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"empty key"},
		},
		{
			name:    "indented value without a key",
			src:     "---\n  - a\nid: store-layout\ntitle: T\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"without a key"},
		},
		{
			name:    "empty list item",
			src:     "---\nid: store-layout\ntitle: T\ntags: [a, , b]\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"tags", "empty list item"},
		},
		{
			name:    "inline list and block items",
			src:     "---\nid: store-layout\ntitle: T\ntags: [a]\n  - b\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"tags", "both"},
		},
		{
			name:    "scalar with a block",
			src:     "---\nid: store-layout\ntitle:\n  - T\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"title", "block"},
		},
		{
			// A bare apostrophe cannot be told apart from a quote, so it is refused loudly
			// instead of silently splitting the list at the wrong comma.
			name:    "apostrophe in a list item",
			src:     "---\nid: store-layout\ntitle: T\ntags: [don't, x]\ncreated: 2026-12-04T13:05:00Z\nupdated: 2026-12-04T13:05:00Z\n---\n",
			wantErr: []string{"tags", "unbalanced quotes"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseTask(taskPath, []byte(tt.src))
			if len(tt.wantErr) > 0 {
				if err == nil {
					t.Fatalf("ParseTask() = %+v, want error containing %v", got, tt.wantErr)
				}
				if !strings.Contains(err.Error(), taskPath) {
					t.Errorf("error %q does not name the file %q", err, taskPath)
				}
				for _, want := range tt.wantErr {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("error %q does not contain %q", err, want)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseTask() error: %v", err)
			}
			tt.want.Path = taskPath
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseTask() =\n%+v\nwant\n%+v", got, tt.want)
			}
		})
	}
}

func TestTaskRender(t *testing.T) {
	tests := []struct {
		name string
		task *Task
		want string
	}{
		{
			name: "canonical field order and verbatim body",
			task: fullTask(),
			want: fullTaskSrc,
		},
		{
			name: "empty lists, defaults and empty body",
			task: &Task{
				ID:       "store-layout",
				Title:    "T",
				Status:   StatusTodo,
				Priority: 2,
				Created:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
				Updated:  time.Date(2026, 12, 4, 13, 5, 0, 0, time.UTC),
			},
			want: `---
id: store-layout
title: T
status: todo
priority: 2
tags: []
deps: []
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---
`,
		},
		{
			name: "title needing quotes",
			task: func() *Task {
				task := fullTask()
				task.Title = "Store: layout #1"
				return task
			}(),
			want: `---
id: store-layout
title: "Store: layout #1"
status: doing
priority: 1
tags: [format, store]
deps: [task-format]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:10:00Z
---
## Context

Body here.
`,
		},
		{
			name: "timestamps are rendered in UTC",
			task: func() *Task {
				task := fullTask()
				task.Created = time.Date(2026, 12, 4, 15, 5, 0, 0, time.FixedZone("EET", 2*60*60))
				return task
			}(),
			want: `---
id: store-layout
title: Store layout and resolution
status: doing
priority: 1
tags: [format, store]
deps: [task-format]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:10:00Z
---
## Context

Body here.
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(tt.task.Render()); got != tt.want {
				t.Errorf("Render() =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

func TestTaskRenderWithCommaTag(t *testing.T) {
	task := fullTask()
	task.Tags = []string{"a,b", "plain", "a}b"}
	task.Deps = []string{"x,y"}

	rendered := task.Render()
	if want := "tags: [\"a,b\", \"a}b\", plain]\n"; !strings.Contains(string(rendered), want) {
		t.Fatalf("Render() =\n%s\nwant it to contain\n%s", rendered, want)
	}

	parsed, err := ParseTask(taskPath, rendered)
	if err != nil {
		t.Fatalf("ParseTask(Render()) error: %v", err)
	}
	if want := []string{"a,b", "a}b", "plain"}; !reflect.DeepEqual(parsed.Tags, want) {
		t.Errorf("tags = %q, want %q", parsed.Tags, want)
	}
	if want := []string{"x,y"}; !reflect.DeepEqual(parsed.Deps, want) {
		t.Errorf("deps = %q, want %q", parsed.Deps, want)
	}
}

// A scalar is bare whenever a bare value reads back as the same string; an inline list item is
// quoted more eagerly, because a comma or a quote inside one would split it.
func TestTaskRenderScalarQuoting(t *testing.T) {
	tests := []struct {
		name      string
		set       func(*Task)
		want      string
		roundTrip bool
	}{
		{
			name:      "a comma does not force quotes on a title",
			set:       func(t *Task) { t.Title = "CLI writes — new, update, move, rm" },
			want:      "title: CLI writes — new, update, move, rm\n",
			roundTrip: true,
		},
		{
			name:      "a comma does not force quotes on an id",
			set:       func(t *Task) { t.ID = "cli,writes" },
			want:      "id: cli,writes\n",
			roundTrip: false,
		},
		{
			name:      "an apostrophe inside a scalar does not force quotes",
			set:       func(t *Task) { t.Title = "MCP group update — write a group's index" },
			want:      "title: MCP group update — write a group's index\n",
			roundTrip: true,
		},
		{
			name:      "a colon and a space still do",
			set:       func(t *Task) { t.Title = "Store: layout" },
			want:      "title: \"Store: layout\"\n",
			roundTrip: true,
		},
		{
			name:      "a leading quote still does",
			set:       func(t *Task) { t.Title = `"quoted"` },
			want:      "title: \"\\\"quoted\\\"\"\n",
			roundTrip: true,
		},
		{
			name:      "a leading single quote still does",
			set:       func(t *Task) { t.Title = "'quoted" },
			want:      "title: \"'quoted\"\n",
			roundTrip: true,
		},
		{
			name:      "an embedded bracket still does",
			set:       func(t *Task) { t.Title = "a[b" },
			want:      "title: \"a[b\"\n",
			roundTrip: true,
		},
		{
			name:      "a tag with a comma is still quoted",
			set:       func(t *Task) { t.Tags = []string{"a,b"} },
			want:      "tags: [\"a,b\"]\n",
			roundTrip: true,
		},
		{
			name:      "a quoted tag keeps its quotes",
			set:       func(t *Task) { t.Tags = []string{`"quoted"`} },
			want:      "tags: [\"\\\"quoted\\\"\"]\n",
			roundTrip: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := fullTask()
			tt.set(task)
			rendered := task.Render()
			if !strings.Contains(string(rendered), tt.want) {
				t.Fatalf("Render() =\n%s\nwant it to contain %q", rendered, tt.want)
			}
			if !tt.roundTrip {
				return
			}
			parsed, err := ParseTask(taskPath, rendered)
			if err != nil {
				t.Fatalf("ParseTask(Render()) error: %v", err)
			}
			if parsed.Title != task.Title {
				t.Errorf("title = %q after the round trip, want %q", parsed.Title, task.Title)
			}
			if !reflect.DeepEqual(parsed.Tags, task.Tags) {
				t.Errorf("tags = %q after the round trip, want %q", parsed.Tags, task.Tags)
			}
		})
	}
}

func TestTaskRenderZeroValueDefaults(t *testing.T) {
	task := fullTask()
	task.Status = ""
	task.Priority = 0

	rendered := string(task.Render())
	for _, want := range []string{"status: todo\n", "priority: 2\n"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("Render() =\n%s\nwant it to contain %q", rendered, want)
		}
	}
}

func TestTaskRenderKeepsSubSecondPrecision(t *testing.T) {
	src := `---
id: store-layout
title: T
created: 2026-12-04T13:05:00.5Z
updated: 2026-12-04T13:05:00Z
---
`
	task, err := ParseTask(taskPath, []byte(src))
	if err != nil {
		t.Fatalf("ParseTask() error: %v", err)
	}
	if got, want := string(task.Render()), "created: 2026-12-04T13:05:00.5Z\n"; !strings.Contains(got, want) {
		t.Errorf("Render() =\n%s\nwant it to contain %q", got, want)
	}
}

func TestTaskRenderRoundTrip(t *testing.T) {
	src := `---
id: store-layout
title: T
status: todo
priority: 2
tags: []
deps: []
owner: alice
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
estimate: 3
review:
  - security
  - perf
---
body
`
	first, err := ParseTask(taskPath, []byte(src))
	if err != nil {
		t.Fatalf("ParseTask() error: %v", err)
	}

	// Unknown keys keep their relative order and their raw value.
	rendered := string(first.Render())
	wantTail := "updated: 2026-12-04T13:05:00Z\nowner: alice\nestimate: 3\nreview:\n  - security\n  - perf\n---\nbody\n"
	if !strings.HasSuffix(rendered, wantTail) {
		t.Fatalf("Render() =\n%s\nwant suffix\n%s", rendered, wantTail)
	}

	second, err := ParseTask(taskPath, []byte(rendered))
	if err != nil {
		t.Fatalf("ParseTask(rendered) error: %v", err)
	}
	if got := string(second.Render()); got != rendered {
		t.Errorf("parse-render is not idempotent:\n%s\nwant\n%s", got, rendered)
	}
}

func TestTaskRenderNormalizesTags(t *testing.T) {
	task := fullTask()
	task.Tags = []string{" Store", "store", "Format"}

	want := "tags: [format, store]\n"
	if got := string(task.Render()); !strings.Contains(got, want) {
		t.Errorf("Render() =\n%s\nwant it to contain\n%s", got, want)
	}
}

// crlf turns every LF in s into CRLF, the way a Windows checkout would look.
func crlf(s string) string {
	return strings.ReplaceAll(s, "\n", "\r\n")
}

func TestTaskRenderKeepsCRLF(t *testing.T) {
	task, err := ParseTask(taskPath, []byte(crlf(fullTaskSrc)))
	if err != nil {
		t.Fatalf("ParseTask() error: %v", err)
	}

	got := string(task.Render())
	if want := crlf(fullTaskSrc); got != want {
		t.Errorf("Render() =\n%q\nwant\n%q", got, want)
	}
	for i, line := range strings.Split(got, "\n") {
		if line == "" {
			continue
		}
		if !strings.HasSuffix(line, "\r") {
			t.Errorf("line %d lost its CRLF: %q", i+1, line)
		}
	}
}

func TestTaskRenderNormalizesMixedLineEndings(t *testing.T) {
	// The frontmatter decides: a CRLF document stays CRLF even when the body used LF, and an LF
	// document stays LF even when the body carried a CRLF line.
	frontmatter := `id: store-layout
title: T
status: todo
priority: 2
tags: []
deps: []
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
`
	tests := []struct {
		name   string
		src    string
		ending string
	}{
		{
			name:   "CRLF frontmatter, LF body",
			src:    "---\r\n" + crlf(frontmatter) + "---\r\n## Context\n\nBody here.\n",
			ending: "\r\n",
		},
		{
			name:   "LF frontmatter, one CRLF body line",
			src:    "---\n" + frontmatter + "---\n## Context\r\n\r\nBody here.\n",
			ending: "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := ParseTask(taskPath, []byte(tt.src))
			if err != nil {
				t.Fatalf("ParseTask() error: %v", err)
			}
			got := string(task.Render())
			if tt.ending == "\n" && strings.Contains(got, "\r") {
				t.Errorf("Render() kept a CR:\n%q", got)
			}
			if tt.ending == "\r\n" && strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
				t.Errorf("Render() left an LF line:\n%q", got)
			}
			if !strings.HasSuffix(got, "Body here."+tt.ending) {
				t.Errorf("Render() body does not end with %q: %q", tt.ending, got)
			}
		})
	}
}

func TestTaskRenderWithNoBodyKeepsTheFrontmatterEnding(t *testing.T) {
	src := crlf(`---
id: store-layout
title: T
status: todo
priority: 2
tags: []
deps: []
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---
`)
	task, err := ParseTask(taskPath, []byte(src))
	if err != nil {
		t.Fatalf("ParseTask() error: %v", err)
	}
	if got := string(task.Render()); got != src {
		t.Errorf("Render() =\n%q\nwant\n%q", got, src)
	}
}

func TestReviewStatusIsKnown(t *testing.T) {
	// review is the state between a finished task and a verdict; it joins the set without
	// changing which transitions are enforced (none are).
	if !StatusReview.Valid() {
		t.Fatal("StatusReview.Valid() = false")
	}
	for _, s := range []Status{StatusTodo, StatusDoing, StatusBlocked, StatusDone, StatusDropped} {
		if !s.Valid() {
			t.Errorf("%q.Valid() = false", s)
		}
	}
	if Status("reviewing").Valid() {
		t.Error(`Status("reviewing").Valid() = true`)
	}
}

func TestSlug(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"Store layout and resolution", "store-layout-and-resolution"},
		{"Phase 1 — MVP", "phase-1-mvp"},
		{"ATM: tasks!", "atm-tasks"},
		{"  leading and trailing  ", "leading-and-trailing"},
		{"multiple---dashes", "multiple-dashes"},
		{"Already-A-Slug", "already-a-slug"},
		{"", ""},
		{"!!!", ""},
		{"Crème brûlée", "cr-me-br-l-e"},
		{
			in:   strings.Repeat("a", 80),
			want: strings.Repeat("a", 60),
		},
		{
			// 89 characters before the cut; the 60th is a dash, so it is trimmed too.
			in:   strings.Repeat("ab ", 30),
			want: strings.Repeat("ab-", 19) + "ab",
		},
	}

	for _, tt := range tests {
		if got := Slug(tt.in); got != tt.want {
			t.Errorf("Slug(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
