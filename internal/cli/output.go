package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/stormaaja/agent-task-management/internal/store"
)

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
		out := make([]store.TaskJSON, len(tasks))
		for i, t := range tasks {
			out[i] = store.NewTaskJSON(t, full)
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
