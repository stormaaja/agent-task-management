package store

import "time"

// TaskJSON is the JSON shape of a task (usage §7). The field order is the documented one; Body
// is present for a single task and, in a list, only with full.
type TaskJSON struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Status   string   `json:"status"`
	Priority int      `json:"priority"`
	Tags     []string `json:"tags"`
	Deps     []string `json:"deps"`
	Group    string   `json:"group"`
	Created  string   `json:"created"`
	Updated  string   `json:"updated"`
	Path     string   `json:"path"`
	Body     *string  `json:"body,omitempty"`
}

// NewTaskJSON renders a task. The CLI and the MCP server both print it, so the shape cannot
// drift between them.
func NewTaskJSON(t *Task, full bool) TaskJSON {
	out := TaskJSON{
		ID:       t.ID,
		Title:    t.Title,
		Status:   string(t.Status),
		Priority: t.Priority,
		Tags:     emptyIfNil(t.Tags),
		Deps:     emptyIfNil(t.Deps),
		Group:    t.Group,
		Created:  t.Created.UTC().Format(time.RFC3339Nano),
		Updated:  t.Updated.UTC().Format(time.RFC3339Nano),
		Path:     t.Path,
	}
	if full {
		body := t.Body
		out.Body = &body
	}
	return out
}

// GroupJSON is the JSON shape of a group (usage §7). Body is present for a single group.
type GroupJSON struct {
	Name    string  `json:"name"`
	Dir     string  `json:"dir"`
	Title   string  `json:"title"`
	Kind    string  `json:"kind"`
	Status  string  `json:"status"`
	Order   int     `json:"order"`
	Tasks   int     `json:"tasks"`
	Done    int     `json:"done"`
	Path    string  `json:"path"`
	Created string  `json:"created"`
	Updated string  `json:"updated"`
	Body    *string `json:"body,omitempty"`
}

// NewGroupJSON renders a group and its task counts.
func NewGroupJSON(s *Store, g *Group, withBody bool) GroupJSON {
	counts := s.TaskCounts(g.Dir)
	out := GroupJSON{
		Name:    g.Name,
		Dir:     g.Dir,
		Title:   g.Title,
		Kind:    g.Kind,
		Status:  string(g.Status),
		Order:   g.Order,
		Tasks:   counts.Tasks,
		Done:    counts.Done,
		Path:    g.Path,
		Created: g.Created.UTC().Format(time.RFC3339Nano),
		Updated: g.Updated.UTC().Format(time.RFC3339Nano),
	}
	if withBody {
		body := g.Body
		out.Body = &body
	}
	return out
}

// FindingJSON is the JSON shape of one check finding: the path and the reason, the two parts
// the text form prints as "path: reason".
type FindingJSON struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// IndexJSON is the JSON shape of one index a refresh considered (usage §7): the group, its file
// and whether the file had to be written.
type IndexJSON struct {
	Group   string `json:"group"`
	Path    string `json:"path"`
	Written bool   `json:"written"`
}

// NewIndexJSON renders one refreshed index. The CLI and the MCP server both print it, so the
// shape cannot drift between them.
func NewIndexJSON(r IndexRefresh) IndexJSON {
	return IndexJSON{Group: r.Group.Dir, Path: r.Group.Path, Written: r.Written}
}

// CheckJSON is the JSON shape of check (usage §7).
type CheckJSON struct {
	Findings []FindingJSON `json:"findings"`
	Tasks    int           `json:"tasks"`
	Groups   int           `json:"groups"`
}

// NewCheckJSON renders the findings of s alongside the store's size.
func NewCheckJSON(s *Store, findings []Finding) CheckJSON {
	out := CheckJSON{Findings: make([]FindingJSON, len(findings)), Tasks: len(s.Tasks), Groups: len(s.Groups)}
	for i, f := range findings {
		out.Findings[i] = FindingJSON{Path: f.Path, Message: f.Msg}
	}
	return out
}

// emptyIfNil turns a nil slice into an empty one, so the JSON carries [] and not null.
func emptyIfNil(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}
