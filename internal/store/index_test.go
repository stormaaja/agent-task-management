package store

import (
	"strings"
	"testing"
	"time"
)

const groupIndexPath = "/repo/.tasks/phase-1-mvp/index.md"

const groupIndexSrc = `---
kind: phase
status: active
order: 1
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T13:40:00Z
---

# Phase 1 — MVP

## Goal

A working binary.

## Tasks

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| store-layout | Store layout | doing |
<!-- /atm:tasks -->
`

// groupIndexBody is the fixture's body, byte for byte: everything after the closing --- line.
const groupIndexBody = `
# Phase 1 — MVP

## Goal

A working binary.

## Tasks

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| store-layout | Store layout | doing |
<!-- /atm:tasks -->
`

func TestParseGroupIndex(t *testing.T) {
	ts := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatalf("bad timestamp %q: %v", s, err)
		}
		return v
	}

	tests := []struct {
		name    string
		path    string
		src     string
		want    *Group
		wantErr []string
	}{
		{
			name: "full",
			path: groupIndexPath,
			src:  groupIndexSrc,
			want: &Group{
				Name:    "phase-1-mvp",
				Path:    groupIndexPath,
				Title:   "Phase 1 — MVP",
				Kind:    "phase",
				Status:  GroupActive,
				Order:   1,
				Created: ts("2026-12-04T11:50:01Z"),
				Updated: ts("2026-12-04T13:40:00Z"),
				Body:    groupIndexBody,
			},
		},
		{
			name: "defaults: order 0, status planned, title from the directory",
			path: groupIndexPath,
			src: `---
kind: area
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T11:50:01Z
---

Prose without a heading.
`,
			want: &Group{
				Name:    "phase-1-mvp",
				Path:    groupIndexPath,
				Title:   "phase-1-mvp",
				Kind:    "area",
				Status:  GroupPlanned,
				Created: ts("2026-12-04T11:50:01Z"),
				Updated: ts("2026-12-04T11:50:01Z"),
				Body:    "\nProse without a heading.\n",
			},
		},
		{
			name: "an H1 inside a fenced block is not the title",
			path: groupIndexPath,
			src: `---
kind: phase
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T11:50:01Z
---

` + "```sh" + `
# not the title
` + "```" + `

# The title
`,
			want: &Group{
				Name:    "phase-1-mvp",
				Path:    groupIndexPath,
				Title:   "The title",
				Kind:    "phase",
				Status:  GroupPlanned,
				Created: ts("2026-12-04T11:50:01Z"),
				Updated: ts("2026-12-04T11:50:01Z"),
				Body:    "\n```sh\n# not the title\n```\n\n# The title\n",
			},
		},
		{
			name:    "missing created",
			path:    groupIndexPath,
			src:     "---\nkind: phase\nupdated: 2026-12-04T11:50:01Z\n---\n\n# T\n",
			wantErr: []string{groupIndexPath, "created"},
		},
		{
			name:    "missing updated",
			path:    groupIndexPath,
			src:     "---\nkind: phase\ncreated: 2026-12-04T11:50:01Z\n---\n\n# T\n",
			wantErr: []string{groupIndexPath, "updated"},
		},
		{
			name:    "missing kind",
			path:    groupIndexPath,
			src:     "---\ncreated: 2026-12-04T11:50:01Z\nupdated: 2026-12-04T11:50:01Z\n---\n\n# T\n",
			wantErr: []string{groupIndexPath, "kind"},
		},
		{
			name:    "kind is not a slug",
			path:    groupIndexPath,
			src:     "---\nkind: Phase One\ncreated: 2026-12-04T11:50:01Z\nupdated: 2026-12-04T11:50:01Z\n---\n\n# T\n",
			wantErr: []string{groupIndexPath, `"Phase One"`},
		},
		{
			name:    "unknown status",
			path:    groupIndexPath,
			src:     "---\nkind: phase\nstatus: wip\ncreated: 2026-12-04T11:50:01Z\nupdated: 2026-12-04T11:50:01Z\n---\n\n# T\n",
			wantErr: []string{groupIndexPath, `"wip"`},
		},
		{
			name:    "order is not a number",
			path:    groupIndexPath,
			src:     "---\nkind: phase\norder: first\ncreated: 2026-12-04T11:50:01Z\nupdated: 2026-12-04T11:50:01Z\n---\n\n# T\n",
			wantErr: []string{groupIndexPath, `"first"`},
		},
		{
			name:    "missing frontmatter",
			path:    groupIndexPath,
			src:     "# Only prose\n",
			wantErr: []string{groupIndexPath, "frontmatter"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseGroupIndex(tt.path, []byte(tt.src))
			if len(tt.wantErr) > 0 {
				if err == nil {
					t.Fatalf("ParseGroupIndex = %+v, want an error", got)
				}
				for _, want := range tt.wantErr {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("error %q does not mention %q", err, want)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseGroupIndex: %v", err)
			}
			if got.Title != tt.want.Title || got.Kind != tt.want.Kind || got.Status != tt.want.Status ||
				got.Order != tt.want.Order || got.Name != tt.want.Name || got.Path != tt.want.Path ||
				got.Body != tt.want.Body || !got.Created.Equal(tt.want.Created) || !got.Updated.Equal(tt.want.Updated) {
				t.Errorf("ParseGroupIndex =\n%+v\nwant\n%+v", got, tt.want)
			}
		})
	}
}

func TestGroupRenderRoundTrip(t *testing.T) {
	got, err := ParseGroupIndex(groupIndexPath, []byte(groupIndexSrc))
	if err != nil {
		t.Fatalf("ParseGroupIndex: %v", err)
	}
	if rendered := string(got.Render()); rendered != groupIndexSrc {
		t.Errorf("Render =\n%s\nwant\n%s", rendered, groupIndexSrc)
	}
}

func TestGroupRenderKeepsUnknownFields(t *testing.T) {
	src := `---
kind: phase
owner: human
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T11:50:01Z
---

# T
`
	got, err := ParseGroupIndex(groupIndexPath, []byte(src))
	if err != nil {
		t.Fatalf("ParseGroupIndex: %v", err)
	}
	want := `---
kind: phase
status: planned
created: 2026-12-04T11:50:01Z
updated: 2026-12-04T11:50:01Z
owner: human
---

# T
`
	if rendered := string(got.Render()); rendered != want {
		t.Errorf("Render =\n%s\nwant\n%s", rendered, want)
	}
}

func TestGroupRenderOmitsZeroOrder(t *testing.T) {
	got := &Group{
		Name:    "phase-1-mvp",
		Kind:    "phase",
		Status:  GroupPlanned,
		Created: time.Date(2026, 12, 4, 11, 50, 1, 0, time.UTC),
		Updated: time.Date(2026, 12, 4, 11, 50, 1, 0, time.UTC),
		Body:    "\n# T\n",
	}
	rendered := string(got.Render())
	if strings.Contains(rendered, "order:") {
		t.Errorf("Render emits a zero order:\n%s", rendered)
	}
}
