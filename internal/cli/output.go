package cli

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/stormaaja/agent-task-management/internal/store"
)

// taskJSON is the JSON shape of a task (usage §7). Body is present for show and for the list
// commands only with --full; the field order is the documented one.
type taskJSON struct {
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

func newTaskJSON(t *store.Task, full bool) taskJSON {
	out := taskJSON{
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

// emptyIfNil turns a nil slice into an empty one, so the JSON carries [] and not null.
func emptyIfNil(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}

// taskLine renders the human one-line form: id, title, status, and the tags when there are any.
func taskLine(t *store.Task) string {
	fields := []string{t.ID, t.Title, string(t.Status)}
	if len(t.Tags) > 0 {
		fields = append(fields, "["+strings.Join(t.Tags, ", ")+"]")
	}
	return strings.Join(fields, "  ")
}

// printTasks writes tasks as JSON or as one line each.
func (c *command) printTasks(tasks []*store.Task, full bool) error {
	if c.global.json {
		out := make([]taskJSON, len(tasks))
		for i, t := range tasks {
			out[i] = newTaskJSON(t, full)
		}
		return c.writeJSON(out)
	}
	for _, t := range tasks {
		if _, err := fmt.Fprintln(c.out, taskLine(t)); err != nil {
			return err
		}
	}
	return nil
}

// writeJSON prints v indented, as the usage reference documents it.
func (c *command) writeJSON(v any) error {
	enc := json.NewEncoder(c.out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
