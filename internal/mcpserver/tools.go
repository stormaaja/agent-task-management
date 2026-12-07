package mcpserver

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/stormaaja/agent-task-management/internal/store"
)

// toolSpec is one MCP tool: its advertised schema and the function behind it.
type toolSpec struct {
	name        string
	description string
	schema      map[string]any
	run         func(s *Server, args json.RawMessage) (any, error)
}

// defs returns the tool list advertised by tools/list, in the order the usage reference
// documents them: the read tools, then the write tools, then the two store tools.
func defs() []map[string]any {
	out := make([]map[string]any, len(toolSpecs))
	for i, tool := range toolSpecs {
		out[i] = map[string]any{
			"name":        tool.name,
			"description": tool.description,
			"inputSchema": tool.schema,
		}
	}
	return out
}

// ToolNames returns the tool names tools/list advertises, in its order. The agent integrations
// are tested against it, so a new tool cannot ship without being named in the skills.
func ToolNames() []string {
	out := make([]string, len(toolSpecs))
	for i, tool := range toolSpecs {
		out[i] = tool.name
	}
	return out
}

// call runs one tool and renders its result as indented JSON, the same shape the CLI prints.
func (s *Server) call(p callParams) (string, error) {
	for _, tool := range toolSpecs {
		if tool.name != p.Name {
			continue
		}
		out, err := tool.run(s, p.Arguments)
		if err != nil {
			return "", err
		}
		data, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			return "", fmt.Errorf("render result: %w", err)
		}
		return string(data), nil
	}
	return "", fmt.Errorf("unknown tool %q", p.Name)
}

// toolSpecs is the whole tool set.
var toolSpecs = []toolSpec{
	{
		name:        "tasks_list",
		description: "List tasks, by group order then id. Filters are optional and combine.",
		schema: object(map[string]any{
			"group":    str("Only tasks in this group (directory or name)"),
			"status":   statuses("Only tasks with one of these statuses: a status or a list of them"),
			"tags":     list("Only tasks carrying every one of these tags"),
			"priority": integer("Only tasks with this priority: 1 high, 2 normal, 3 low"),
			"limit":    integer("Return at most this many tasks"),
			"full":     boolean("Include each task's body"),
		}),
		run: listTasks,
	},
	{
		name:        "tasks_search",
		description: "Find tasks by keyword, best match first. Every keyword must appear in the title, a tag or the body. priority is an extension: the CLI's search has no --priority.",
		schema: object(map[string]any{
			"query":    str("Keywords, space separated"),
			"group":    str("Only tasks in this group (directory or name)"),
			"status":   statuses("Only tasks with one of these statuses: a status or a list of them"),
			"tags":     list("Only tasks carrying every one of these tags"),
			"priority": integer("Only tasks with this priority: 1 high, 2 normal, 3 low (an extension; the CLI's search has no --priority)"),
			"limit":    integer("Return at most this many tasks"),
			"full":     boolean("Include each task's body"),
		}, "query"),
		run: searchTasks,
	},
	{
		name:        "tasks_get",
		description: "Print one task, including its body. Read it before you change it.",
		schema:      object(map[string]any{"id": str("Task id")}, "id"),
		run:         getTask,
	},
	{
		name:        "tasks_add",
		description: "Create a task. The id is the slug of the title unless you pass one.",
		schema: object(map[string]any{
			"title":    str("One-line title"),
			"id":       str("Id; defaults to the slug of the title"),
			"group":    str("Group directory or name; defaults to the only group, or the project root"),
			"body":     str("Markdown body, starting with a ## heading"),
			"priority": integer("1 high, 2 normal (default), 3 low"),
			"tags":     list("Tags, lowercased and sorted on write"),
			"deps":     list("Task ids that must be done before this one is ready"),
		}, "title"),
		run: addTask,
	},
	{
		name:        "tasks_update",
		description: "Change only the fields you name. Use add_tags/remove_tags and add_deps/remove_deps to keep the rest.",
		schema: object(map[string]any{
			"id":          str("Task id"),
			"title":       str("New title"),
			"status":      str("todo, doing, review, blocked, done or dropped"),
			"priority":    integer("1 high, 2 normal, 3 low"),
			"tags":        list("Replace the whole tag list"),
			"add_tags":    list("Tags to add"),
			"remove_tags": list("Tags to remove"),
			"add_deps":    list("Dependency ids to add"),
			"remove_deps": list("Dependency ids to remove"),
			"body":        str("Replacement body; append notes by sending the body you read plus them"),
		}, "id"),
		run: updateTask,
	},
	{
		name:        "tasks_move",
		description: "Move a task to another group, keeping its id and body. An empty group moves it to the project root.",
		schema: object(map[string]any{
			"id":    str("Task id"),
			"group": str("Destination group directory or name; empty for the project root"),
		}, "id", "group"),
		run: moveTask,
	},
	{
		name:        "tasks_rm",
		description: "Delete a task and refresh its group's index. Refused while another task depends on it, unless force is true.",
		schema: object(map[string]any{
			"id":    str("Task id"),
			"force": boolean("Delete even while another task depends on it"),
		}, "id"),
		run: rmTask,
	},
	{
		name:        "tasks_next",
		description: "Ready tasks: todo, every dependency done. By priority, then group order, then id. A review waiting or a group ready for its exit review is not here: ask tasks_hints.",
		schema: object(map[string]any{
			"group": str("Only tasks in this group (directory or name)"),
			"tags":  list("Only tasks carrying every one of these tags"),
			"limit": integer("Return at most this many tasks"),
			"full":  boolean("Include each task's body"),
		}),
		run: nextTasks,
	},
	{
		name:        "tasks_hints",
		description: "What tasks_next cannot offer: a group whose next step is its exit review, and a task waiting for a verdict. Advisory, never ready work.",
		schema: object(map[string]any{
			"group": str("Only hints for this group (directory or name)"),
			"tags":  list("Only task hints carrying every one of these tags"),
		}),
		run: nextHints,
	},
	{
		name:        "tasks_groups",
		description: "List the groups directly under parent (the project root when omitted), with their task counts.",
		schema:      object(map[string]any{"parent": str("Parent group directory or name; omitted lists the top level")}),
		run:         listGroups,
	},
	{
		name:        "tasks_group_add",
		description: "Create a group and its index skeleton, then refresh its parent's table.",
		schema: object(map[string]any{
			"name":   str("Directory name; a slug"),
			"kind":   str("Group kind: phase, sprint, epic, area or your own slug"),
			"title":  str("H1 title; defaults to the name"),
			"parent": str("Parent group directory or name; omitted creates it at the top level"),
			"order":  integer("Sort key, default 0"),
		}, "name", "kind"),
		run: addGroup,
	},
	{
		name:        "tasks_group_get",
		description: "Print one group's index: its spec, the exit criteria and the task table, all inside the body. Read it before the task body.",
		schema:      object(map[string]any{"group": str("Group directory or name; empty is the project root")}, "group"),
		run:         getGroup,
	},
	{
		name:        "tasks_group_update",
		description: "Change a group's title, order or body, and only the fields you name. The body is the H1 and the sections, written verbatim; the managed blocks are kept. Done is closed with tasks_group_close and the kind is fixed at creation.",
		schema: object(map[string]any{
			"group": str("Group directory or name; empty is the project root"),
			"title": str("New H1 title"),
			"order": integer("Sort key in the parent's table"),
			"body":  str("New body: the H1 and the sections, written verbatim"),
		}, "group"),
		run: updateGroup,
	},
	{
		name:        "tasks_group_status",
		description: "Set a group's status to planned, active or dropped; a done group reopens as active. done belongs to tasks_group_close, which checks the exit review and the criteria. Only the status and updated change.",
		schema: object(map[string]any{
			"group":  str("Group directory or name; empty is the project root, which is refused"),
			"status": str("planned, active or dropped; a done group accepts active"),
		}, "group", "status"),
		run: setGroupStatus,
	},
	{
		name:        "tasks_group_review",
		description: "Open a group's next exit review: the criteria as copied, a findings table and the verdict rule. Refused while a review is open, or on a done or dropped group.",
		schema:      object(map[string]any{"group": str("Group directory or name")}, "group"),
		run:         reviewGroup,
	},
	{
		name:        "tasks_group_close",
		description: "Close a group, if every task is done or dropped, the newest exit review is done and every exit criterion is checked. A refusal names every reason and writes nothing.",
		schema:      object(map[string]any{"group": str("Group directory or name")}, "group"),
		run:         closeGroup,
	},
	{
		name:        "tasks_index",
		description: "Regenerate the managed tables of one group's index and of every index above it, or of every index when group is omitted. Reports each path and whether it had to be written.",
		schema:      object(map[string]any{"group": str("Group directory or name; omitted refreshes every index")}),
		run:         refreshIndexes,
	},
	{
		name:        "tasks_check",
		description: "Validate the whole store and report every finding: layout, ids, dependencies, cycles, stale tables, done tasks with unchecked acceptance boxes, group states.",
		schema:      object(nil),
		run:         checkStore,
	},
}

// stringList reads a JSON string or a list of strings, so a repeatable argument takes the shape
// an agent sends for one value and for many.
type stringList []string

func (l *stringList) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*l = nil
		return nil
	}
	var one string
	if err := json.Unmarshal(data, &one); err == nil {
		*l = stringList{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(data, &many); err != nil {
		return fmt.Errorf("want a string or a list of strings")
	}
	*l = stringList(many)
	return nil
}

// filters is the argument set list, search and next share, with the CLI's semantics: a
// repeatable status, tags where every one must match, and a priority of 1, 2 or 3.
type filters struct {
	Status   stringList `json:"status"`
	Tags     []string   `json:"tags"`
	Priority int        `json:"priority"`
}

// apply narrows q by the filters that are present and refuses a value the CLI would refuse.
func (f filters) apply(q *store.Query) error {
	statuses := make([]store.Status, 0, len(f.Status))
	for _, v := range f.Status {
		status, err := parseStatus(v)
		if err != nil {
			return err
		}
		statuses = append(statuses, status)
	}
	tags, err := store.FilterTags(f.Tags)
	if err != nil {
		return err
	}
	priority, err := parsePriority(f.Priority)
	if err != nil {
		return err
	}
	q.Statuses, q.Tags, q.Priority = statuses, tags, priority
	return nil
}

// listArgs is the tasks_list payload.
type listArgs struct {
	Group *string `json:"group"`
	filters
	Limit int  `json:"limit"`
	Full  bool `json:"full"`
}

func listTasks(s *Server, raw json.RawMessage) (any, error) {
	var a listArgs
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	q, err := groupFilter(st, a.Group)
	if err != nil {
		return nil, err
	}
	if err := a.filters.apply(&q); err != nil {
		return nil, err
	}
	tasks := limit(st.Query(q), a.Limit)
	return taskListJSON(tasks, a.Full), nil
}

// searchArgs is the tasks_search payload.
type searchArgs struct {
	Query string  `json:"query"`
	Group *string `json:"group"`
	filters
	Limit int  `json:"limit"`
	Full  bool `json:"full"`
}

func searchTasks(s *Server, raw json.RawMessage) (any, error) {
	var a searchArgs
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	keywords := strings.Fields(a.Query)
	if len(keywords) == 0 {
		return nil, fmt.Errorf("query is empty")
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	q, err := groupFilter(st, a.Group)
	if err != nil {
		return nil, err
	}
	if err := a.filters.apply(&q); err != nil {
		return nil, err
	}
	tasks := limit(st.Search(q, keywords), a.Limit)
	return taskListJSON(tasks, a.Full), nil
}

func getTask(s *Server, raw json.RawMessage) (any, error) {
	var a struct {
		ID string `json:"id"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	if a.ID == "" {
		return nil, fmt.Errorf("id is empty")
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	task := st.Task(a.ID)
	if task == nil {
		return nil, fmt.Errorf("no task with id %q", a.ID)
	}
	return store.NewTaskJSON(task, true), nil
}

// addArgs is the tasks_add payload.
type addArgs struct {
	Title    string   `json:"title"`
	ID       string   `json:"id"`
	Group    *string  `json:"group"`
	Body     string   `json:"body"`
	Priority int      `json:"priority"`
	Tags     []string `json:"tags"`
	Deps     []string `json:"deps"`
}

func addTask(s *Server, raw json.RawMessage) (any, error) {
	var a addArgs
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	if strings.TrimSpace(a.Title) == "" {
		return nil, fmt.Errorf("title is empty")
	}
	id := a.ID
	if id == "" {
		id = store.Slug(a.Title)
		if id == "" {
			return nil, fmt.Errorf("cannot derive an id from %q; pass id", a.Title)
		}
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	dir, err := targetGroup(st, a.Group)
	if err != nil {
		return nil, err
	}
	priority := a.Priority
	if priority == 0 {
		priority = store.PriorityNormal
	}
	now := s.now()
	task := &store.Task{
		ID:       id,
		Title:    a.Title,
		Status:   store.StatusTodo,
		Priority: priority,
		Tags:     a.Tags,
		Deps:     a.Deps,
		Created:  now,
		Updated:  now,
		Body:     store.NormalizeBody(a.Body),
		Group:    dir,
	}
	if err := st.AddTask(task); err != nil {
		return nil, err
	}
	return store.NewTaskJSON(task, true), nil
}

// updateArgs is the tasks_update payload. Every field is a pointer so that "not sent" and "set
// to the zero value" stay different things.
type updateArgs struct {
	ID         string    `json:"id"`
	Title      *string   `json:"title"`
	Status     *string   `json:"status"`
	Priority   *int      `json:"priority"`
	Tags       *[]string `json:"tags"`
	AddTags    []string  `json:"add_tags"`
	RemoveTags []string  `json:"remove_tags"`
	AddDeps    []string  `json:"add_deps"`
	RemoveDeps []string  `json:"remove_deps"`
	Body       *string   `json:"body"`
}

func updateTask(s *Server, raw json.RawMessage) (any, error) {
	var a updateArgs
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	if a.ID == "" {
		return nil, fmt.Errorf("id is empty")
	}
	if a.Title == nil && a.Status == nil && a.Priority == nil && a.Tags == nil && a.Body == nil &&
		len(a.AddTags) == 0 && len(a.RemoveTags) == 0 && len(a.AddDeps) == 0 && len(a.RemoveDeps) == 0 {
		return nil, fmt.Errorf("nothing to change; name at least one field")
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	task := st.Task(a.ID)
	if task == nil {
		return nil, fmt.Errorf("no task with id %q", a.ID)
	}
	if a.Title != nil {
		if strings.TrimSpace(*a.Title) == "" {
			return nil, fmt.Errorf("title cannot be empty")
		}
		task.Title = *a.Title
	}
	if a.Status != nil {
		status, err := parseStatus(*a.Status)
		if err != nil {
			return nil, err
		}
		task.Status = status
	}
	if a.Priority != nil {
		if !store.CheckPriority(*a.Priority) {
			return nil, fmt.Errorf("priority must be 1, 2 or 3, got %d", *a.Priority)
		}
		task.Priority = *a.Priority
	}
	if a.Tags != nil {
		task.Tags = store.NormalizeTags(*a.Tags)
	}
	task.Tags = store.AddAndRemove(task.Tags, a.AddTags, a.RemoveTags)
	task.Deps = store.AddAndRemove(task.Deps, a.AddDeps, a.RemoveDeps)
	if a.Body != nil {
		task.Body = store.NormalizeBody(*a.Body)
	}
	task.Updated = s.now()
	if err := st.SaveTask(task); err != nil {
		return nil, err
	}
	return store.NewTaskJSON(task, true), nil
}

func moveTask(s *Server, raw json.RawMessage) (any, error) {
	var a struct {
		ID    string  `json:"id"`
		Group *string `json:"group"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	if a.ID == "" {
		return nil, fmt.Errorf("id is empty")
	}
	if a.Group == nil {
		return nil, fmt.Errorf("group is required; send \"\" for the project root")
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	task := st.Task(a.ID)
	if task == nil {
		return nil, fmt.Errorf("no task with id %q", a.ID)
	}
	dest, err := targetGroup(st, a.Group)
	if err != nil {
		return nil, err
	}
	if err := st.MoveTask(task, dest); err != nil {
		return nil, err
	}
	return store.NewTaskJSON(task, false), nil
}

// rmTask deletes through the store's own rule, so the tool and `atm rm` share the guard, the
// refusal message and the index refresh.
func rmTask(s *Server, raw json.RawMessage) (any, error) {
	var a struct {
		ID    string `json:"id"`
		Force bool   `json:"force"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	if a.ID == "" {
		return nil, fmt.Errorf("id is empty")
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	if err := st.RemoveTask(a.ID, a.Force); err != nil {
		return nil, err
	}
	return struct {
		ID      string `json:"id"`
		Deleted bool   `json:"deleted"`
	}{a.ID, true}, nil
}

func nextTasks(s *Server, raw json.RawMessage) (any, error) {
	var a struct {
		Limit int      `json:"limit"`
		Group *string  `json:"group"`
		Tags  []string `json:"tags"`
		Full  bool     `json:"full"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	q, err := groupFilter(st, a.Group)
	if err != nil {
		return nil, err
	}
	tags, err := store.FilterTags(a.Tags)
	if err != nil {
		return nil, err
	}
	q.Tags = tags
	tasks := st.Next(q, a.Limit)
	return taskListJSON(tasks, a.Full), nil
}

// hintJSON is one hint as the MCP surface words it: the facts of a store.Hint plus a sentence
// that names the tool to call, because an agent reading the tool has no CLI. The kind stays, so
// a client can group its own answer instead of parsing the message.
type hintJSON struct {
	Kind    string `json:"kind"`
	Group   string `json:"group"`
	ID      string `json:"id,omitempty"`
	Message string `json:"message"`
}

// nextHints returns what tasks_next cannot offer: a group whose next step is its exit review,
// and a task waiting for a verdict. It is a separate tool because tasks_next's result is an
// array of tasks that an existing client already parses, and a hint is not a task.
//
// The arguments narrow the way `next`'s do: group to that group, tags to the tasks carrying
// them, which leaves the group hints alone because a group carries no tags.
func nextHints(s *Server, raw json.RawMessage) (any, error) {
	var a struct {
		Group *string  `json:"group"`
		Tags  []string `json:"tags"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	q, err := groupFilter(st, a.Group)
	if err != nil {
		return nil, err
	}
	tags, err := store.FilterTags(a.Tags)
	if err != nil {
		return nil, err
	}
	q.Tags = tags
	hints := st.Hints(q)
	out := make([]hintJSON, len(hints))
	for i, h := range hints {
		hint := hintJSON{Kind: h.Kind, Group: h.Group, ID: h.ID}
		switch h.Kind {
		case store.HintGroupReview:
			hint.Message = fmt.Sprintf("%s: no open tasks — run tasks_group_review %s", h.Group, h.Group)
		case store.HintTaskReview:
			hint.Message = fmt.Sprintf("%s: in review — run tasks_get %s", h.ID, h.ID)
		default:
			return nil, fmt.Errorf("hint %q: no wording for this kind", h.Kind)
		}
		out[i] = hint
	}
	return out, nil
}

func listGroups(s *Server, raw json.RawMessage) (any, error) {
	var a struct {
		Parent *string `json:"parent"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	parent := ""
	if a.Parent != nil {
		g := st.Group(*a.Parent)
		if g == nil {
			return nil, fmt.Errorf("no group %q", *a.Parent)
		}
		parent = g.Dir
	}
	groups := st.Children(parent)
	out := make([]store.GroupJSON, len(groups))
	for i, g := range groups {
		out[i] = store.NewGroupJSON(st, g, false)
	}
	return out, nil
}

func addGroup(s *Server, raw json.RawMessage) (any, error) {
	var a struct {
		Name   string  `json:"name"`
		Kind   string  `json:"kind"`
		Title  string  `json:"title"`
		Parent *string `json:"parent"`
		Order  int     `json:"order"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	parent := ""
	if a.Parent != nil {
		parent = *a.Parent
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	g, err := st.CreateGroup(a.Name, a.Kind, a.Title, parent, a.Order, s.now())
	if err != nil {
		return nil, err
	}
	return store.NewGroupJSON(st, g, true), nil
}

func refreshIndexes(s *Server, raw json.RawMessage) (any, error) {
	var a struct {
		Group *string `json:"group"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}

	var refreshed []store.IndexRefresh
	if a.Group != nil {
		g := st.Group(*a.Group)
		if g == nil {
			return nil, fmt.Errorf("no group %q", *a.Group)
		}
		// The walk goes up the directory tree, so it needs the directory and not the name.
		refreshed, err = st.RefreshGroup(g.Dir)
	} else {
		refreshed, err = st.RefreshAll()
	}
	if err != nil {
		return nil, err
	}
	out := make([]store.IndexJSON, len(refreshed))
	for i, r := range refreshed {
		out[i] = store.NewIndexJSON(r)
	}
	return out, nil
}

// getGroup prints a group's index the way `atm group show` does: the spec, the criteria and the
// task table arrive in the body, so an agent reads one object and has everything.
func getGroup(s *Server, raw json.RawMessage) (any, error) {
	var a struct {
		Group string `json:"group"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	g := st.Group(a.Group)
	if g == nil {
		return nil, fmt.Errorf("no group %q", a.Group)
	}
	return store.NewGroupJSON(st, g, true), nil
}

// updateGroup writes the named fields of a group's index through the store's own rule, so the
// tool and any future CLI command share the refusals and the index refresh. kind and status are
// refused here, each naming the tool that owns it, so a group cannot be fixed by accident or
// skip its exit review.
func updateGroup(s *Server, raw json.RawMessage) (any, error) {
	var a struct {
		Group  string  `json:"group"`
		Title  *string `json:"title"`
		Order  *int    `json:"order"`
		Body   *string `json:"body"`
		Status *string `json:"status"`
		Kind   *string `json:"kind"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	if a.Kind != nil {
		return nil, fmt.Errorf("kind is fixed at creation; create a new group with tasks_group_add")
	}
	if a.Status != nil {
		if *a.Status == string(store.GroupDone) {
			return nil, fmt.Errorf("status is not changed here; a done group is closed with tasks_group_close")
		}
		return nil, fmt.Errorf("status is not changed here; use tasks_group_status, and close a group with tasks_group_close")
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	g, err := st.UpdateGroup(a.Group, store.GroupUpdate{Title: a.Title, Order: a.Order, Body: a.Body}, s.now())
	if err != nil {
		return nil, err
	}
	return store.NewGroupJSON(st, g, true), nil
}

// setGroupStatus changes a group's status through the store's own rule and refusals, so the tool
// cannot mark a group done around its exit review or write a status the format does not have.
func setGroupStatus(s *Server, raw json.RawMessage) (any, error) {
	var a struct {
		Group  string `json:"group"`
		Status string `json:"status"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	// An empty group is the project root, which the store refuses: it has no status to change.
	g, err := st.SetGroupStatus(a.Group, store.GroupStatus(a.Status), s.now())
	if err != nil {
		return nil, err
	}
	return store.NewGroupJSON(st, g, true), nil
}

// reviewGroup opens the exit review through the store's own rule, so that the tool and
// `atm group review` create the same task, with the same ids and the same refusals.
func reviewGroup(s *Server, raw json.RawMessage) (any, error) {
	var a struct {
		Group string `json:"group"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	if a.Group == "" {
		return nil, fmt.Errorf("group is empty")
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	task, err := st.ReviewGroup(a.Group, s.now())
	if err != nil {
		return nil, err
	}
	return store.NewTaskJSON(task, true), nil
}

// closeGroup closes the group through the store's own rule and its reasons, so that the tool and
// `atm group close` cannot drift apart.
func closeGroup(s *Server, raw json.RawMessage) (any, error) {
	var a struct {
		Group string `json:"group"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, err
	}
	if a.Group == "" {
		return nil, fmt.Errorf("group is empty")
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	g, err := st.CloseGroup(a.Group, s.now())
	if err != nil {
		return nil, err
	}
	return store.NewGroupJSON(st, g, true), nil
}

func checkStore(s *Server, raw json.RawMessage) (any, error) {
	st, err := store.Load(s.Dir)
	if err != nil {
		return nil, err
	}
	return store.NewCheckJSON(st, st.Check()), nil
}

// decodeArgs unmarshals a tool's arguments. An absent argument object leaves the zero value.
func decodeArgs(raw json.RawMessage, v any) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("arguments: %w", err)
	}
	return nil
}

// groupFilter turns an optional group name into a query filter.
func groupFilter(st *store.Store, name *string) (store.Query, error) {
	var q store.Query
	if name == nil {
		return q, nil
	}
	g := st.Group(*name)
	if g == nil {
		return q, fmt.Errorf("no group %q", *name)
	}
	q.Group, q.ByGroup = g.Dir, true
	return q, nil
}

// targetGroup resolves a destination group the way the CLI does: no group means the only group,
// or the project root when there is more than one.
func targetGroup(st *store.Store, name *string) (string, error) {
	if name == nil || *name == "" {
		if name == nil && len(st.Groups) == 1 {
			return st.Groups[0].Dir, nil
		}
		if st.Root == nil {
			return "", fmt.Errorf("%s: no index.md to hold a root task; pass group", st.Dir)
		}
		return "", nil
	}
	g := st.Group(*name)
	if g == nil {
		return "", fmt.Errorf("no group %q", *name)
	}
	return g.Dir, nil
}

// parseStatus validates a status argument.
func parseStatus(v string) (store.Status, error) {
	status := store.Status(v)
	if !status.Valid() {
		return "", fmt.Errorf("unknown status %q", v)
	}
	return status, nil
}

// parsePriority validates a priority filter. 0 is "no filter", which is the absent argument and
// not a value: the CLI's --priority 0 is a usage error.
func parsePriority(p int) (int, error) {
	if p == 0 {
		return 0, nil
	}
	if !store.CheckPriority(p) {
		return 0, fmt.Errorf("priority must be 1, 2 or 3, got %d", p)
	}
	return p, nil
}

// limit truncates tasks to n when n is positive.
func limit(tasks []*store.Task, n int) []*store.Task {
	if n > 0 && len(tasks) > n {
		return tasks[:n]
	}
	return tasks
}

// taskListJSON renders a list of tasks; empty lists are [] and not null.
func taskListJSON(tasks []*store.Task, full bool) []store.TaskJSON {
	out := make([]store.TaskJSON, len(tasks))
	for i, t := range tasks {
		out[i] = store.NewTaskJSON(t, full)
	}
	return out
}

// object builds a JSON schema object from its properties.
func object(properties map[string]any, required ...string) map[string]any {
	if properties == nil {
		properties = map[string]any{}
	}
	out := map[string]any{"type": "object", "properties": properties}
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}

// str, integer, boolean and list are the schema fragments the tools share.
func str(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func integer(description string) map[string]any {
	return map[string]any{"type": "integer", "description": description}
}

func boolean(description string) map[string]any {
	return map[string]any{"type": "boolean", "description": description}
}

func list(description string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": description}
}

// statuses is a repeatable string argument: one status or a list of them, both accepted.
func statuses(description string) map[string]any {
	return map[string]any{
		"oneOf": []any{
			map[string]any{"type": "string"},
			map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		},
		"description": description + ": todo, doing, review, blocked, done or dropped",
	}
}
