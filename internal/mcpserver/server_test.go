package mcpserver_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stormaaja/agent-task-management/internal/cli"
	"github.com/stormaaja/agent-task-management/internal/mcpserver"
	"github.com/stormaaja/agent-task-management/internal/store"
)

// fixedNow is the clock every test injects.
var fixedNow = time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)

// client is an in-process MCP client: pipes on both sides, the server on a goroutine, one
// request line in and one response line out per call.
type client struct {
	t    *testing.T
	in   *io.PipeWriter
	out  *bufio.Reader
	done chan error
}

func newClient(t *testing.T, dir string) *client {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	srv := &mcpserver.Server{Dir: dir, Version: "test", In: inR, Out: outW, Log: io.Discard, Now: func() time.Time { return fixedNow }}
	done := make(chan error, 1)
	go func() {
		err := srv.Serve()
		outW.Close()
		done <- err
	}()
	t.Cleanup(func() {
		inW.Close()
		outR.Close()
		if err := <-done; err != nil && !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("Serve: %v", err)
		}
	})
	return &client{t: t, in: inW, out: bufio.NewReader(outR), done: done}
}

// send writes one JSON-RPC message.
func (c *client) send(v any) {
	c.t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		c.t.Fatal(err)
	}
	if _, err := c.in.Write(append(data, '\n')); err != nil {
		c.t.Fatal(err)
	}
}

// read returns the next response, decoded.
func (c *client) read() map[string]json.RawMessage {
	c.t.Helper()
	line, err := c.out.ReadString('\n')
	if err != nil {
		c.t.Fatalf("read response: %v", err)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal([]byte(line), &out); err != nil {
		c.t.Fatalf("response %q: %v", line, err)
	}
	return out
}

// call sends a request with an id and returns the response.
func (c *client) call(method string, params any) map[string]json.RawMessage {
	c.t.Helper()
	c.send(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	return c.read()
}

// tool calls a tool and returns its text and isError flag.
func (c *client) tool(name string, args any) (string, bool) {
	c.t.Helper()
	resp := c.call("tools/call", map[string]any{"name": name, "arguments": args})
	if raw, ok := resp["error"]; ok {
		c.t.Fatalf("%s: protocol error %s", name, raw)
	}
	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(resp["result"], &result); err != nil {
		c.t.Fatalf("%s: result %s: %v", name, resp["result"], err)
	}
	if len(result.Content) != 1 || result.Content[0].Type != "text" {
		c.t.Fatalf("%s: content = %s, want one text item", name, resp["result"])
	}
	return result.Content[0].Text, result.IsError
}

// toolJSON calls a tool, requires success and decodes its text into v.
func (c *client) toolJSON(name string, args, v any) {
	c.t.Helper()
	text, isErr := c.tool(name, args)
	if isErr {
		c.t.Fatalf("%s failed: %s", name, text)
	}
	if err := json.Unmarshal([]byte(text), v); err != nil {
		c.t.Fatalf("%s printed %q: %v", name, text, err)
	}
}

// toolFails calls a tool, requires an error and returns its message.
func (c *client) toolFails(name string, args any) string {
	c.t.Helper()
	text, isErr := c.tool(name, args)
	if !isErr {
		c.t.Fatalf("%s succeeded, want an error: %s", name, text)
	}
	return text
}

// fixtureStore builds a store through the public API: a project, one group, a done task and a
// todo task that does not depend on anything.
func fixtureStore(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), ".tasks")
	if err := store.Init(dir, "Project", fixedNow); err != nil {
		t.Fatal(err)
	}
	s := load(t, dir)
	if _, err := s.CreateGroup("phase-one", "phase", "", "", 1, fixedNow); err != nil {
		t.Fatal(err)
	}
	s = load(t, dir)
	for _, task := range []*store.Task{
		{ID: "a-done", Title: "Done task", Status: store.StatusDone, Priority: 2, Tags: []string{"store"}, Group: "phase-one"},
		{ID: "b-todo", Title: "Todo task", Status: store.StatusTodo, Priority: 2, Tags: []string{"cli"}, Group: "phase-one", Body: "## Context\n\nSits here.\n"},
	} {
		task.Created, task.Updated = fixedNow, fixedNow
		if err := s.AddTask(task); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// closeableStore is a project whose groups pass every CloseGroup rule: a done task, one checked
// exit criterion and a done exit review. The nested group is there so a test can close one by
// name and one by directory path.
func closeableStore(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), ".tasks")
	if err := store.Init(dir, "Project", fixedNow); err != nil {
		t.Fatal(err)
	}
	closeableGroup(t, dir, "phase-one", "")
	closeableGroup(t, dir, "sprint-1", "phase-one")
	return dir
}

// closeableGroup adds one group and gives it everything CloseGroup asks for.
func closeableGroup(t *testing.T, dir, name, parent string) {
	t.Helper()
	s := load(t, dir)
	g, err := s.CreateGroup(name, "phase", "", parent, 0, fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(g.Path)
	if err != nil {
		t.Fatal(err)
	}
	write(t, g.Path, strings.Replace(string(src), "## Tasks",
		"## Exit criteria\n\n- [x] one criterion\n\n## Tasks", 1))

	s = load(t, dir)
	task := &store.Task{
		ID:       strings.ReplaceAll(g.Dir, "/", "-") + "-task",
		Title:    "A task",
		Status:   store.StatusDone,
		Priority: 2,
		Group:    g.Dir,
	}
	task.Created, task.Updated = fixedNow, fixedNow
	if err := s.AddTask(task); err != nil {
		t.Fatal(err)
	}
	review, err := s.ReviewGroup(g.Dir, fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	review.Status = store.StatusDone
	if err := s.SaveTask(review); err != nil {
		t.Fatal(err)
	}
	refreshAll(t, dir)
}

// load reads the store or fails the test.
func load(t *testing.T, dir string) *store.Store {
	t.Helper()
	s, err := store.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestInitialize(t *testing.T) {
	c := newClient(t, fixtureStore(t))
	resp := c.call("initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test"}})
	var result struct {
		ProtocolVersion string `json:"protocolVersion"`
		Capabilities    struct {
			Tools map[string]any `json:"tools"`
		} `json:"capabilities"`
		ServerInfo struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
		Instructions string `json:"instructions"`
	}
	if err := json.Unmarshal(resp["result"], &result); err != nil {
		t.Fatalf("result %s: %v", resp["result"], err)
	}
	if result.ProtocolVersion != mcpserver.ProtocolVersion {
		t.Errorf("protocolVersion = %q", result.ProtocolVersion)
	}
	if result.ServerInfo.Name != "atm" || result.ServerInfo.Version != "test" {
		t.Errorf("serverInfo = %+v", result.ServerInfo)
	}
	if result.Capabilities.Tools == nil {
		t.Error("capabilities.tools is missing")
	}
	for _, want := range []string{"group index", "doing", "Notes", "tasks_check"} {
		if !strings.Contains(result.Instructions, want) {
			t.Errorf("instructions do not mention %q:\n%s", want, result.Instructions)
		}
	}
}

func TestNotificationGetsNoResponse(t *testing.T) {
	c := newClient(t, fixtureStore(t))
	c.send(map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
	resp := c.call("ping", nil)
	if _, ok := resp["result"]; !ok {
		t.Errorf("ping after a notification = %v, want the ping result", resp)
	}
}

func TestToolsList(t *testing.T) {
	c := newClient(t, fixtureStore(t))
	resp := c.call("tools/list", nil)
	var result struct {
		Tools []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			InputSchema struct {
				Type       string         `json:"type"`
				Properties map[string]any `json:"properties"`
			} `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(resp["result"], &result); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"tasks_list", "tasks_search", "tasks_get", "tasks_add", "tasks_update", "tasks_move",
		"tasks_rm", "tasks_next", "tasks_hints", "tasks_groups", "tasks_group_add", "tasks_group_get", "tasks_group_update",
		"tasks_group_status", "tasks_group_review", "tasks_group_close", "tasks_index",
		"tasks_check",
	}
	got := make([]string, len(result.Tools))
	for i, tool := range result.Tools {
		got[i] = tool.Name
		if tool.Description == "" {
			t.Errorf("%s has no description", tool.Name)
		}
		if tool.InputSchema.Type != "object" {
			t.Errorf("%s schema type = %q", tool.Name, tool.InputSchema.Type)
		}
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("tools = %v, want %v", got, want)
	}
}

func TestTasksList(t *testing.T) {
	c := newClient(t, fixtureStore(t))
	var tasks []store.TaskJSON
	c.toolJSON("tasks_list", map[string]any{}, &tasks)
	if len(tasks) != 2 || tasks[0].ID != "a-done" || tasks[1].ID != "b-todo" {
		t.Fatalf("tasks = %+v, want both tasks", tasks)
	}
	if tasks[0].Body != nil {
		t.Error("list carries the body without full")
	}

	c.toolJSON("tasks_list", map[string]any{"status": "todo"}, &tasks)
	if len(tasks) != 1 || tasks[0].ID != "b-todo" {
		t.Errorf("status filter = %+v", tasks)
	}
	c.toolJSON("tasks_list", map[string]any{"tags": []string{"store"}}, &tasks)
	if len(tasks) != 1 || tasks[0].ID != "a-done" {
		t.Errorf("tag filter = %+v", tasks)
	}
	c.toolJSON("tasks_list", map[string]any{"group": "phase-one", "full": true}, &tasks)
	if len(tasks) != 2 || tasks[1].Body == nil || *tasks[1].Body == "" {
		t.Errorf("group+full = %+v", tasks)
	}
	c.toolJSON("tasks_list", map[string]any{"limit": 1}, &tasks)
	if len(tasks) != 1 {
		t.Errorf("limit = %+v", tasks)
	}
}

func TestTasksSearch(t *testing.T) {
	c := newClient(t, fixtureStore(t))
	var tasks []store.TaskJSON
	c.toolJSON("tasks_search", map[string]any{"query": "todo"}, &tasks)
	if len(tasks) != 1 || tasks[0].ID != "b-todo" {
		t.Errorf("search = %+v", tasks)
	}
	if msg := c.toolFails("tasks_search", map[string]any{"query": ""}); !strings.Contains(msg, "query is empty") {
		t.Errorf("empty query error = %q", msg)
	}
}

func TestTasksGet(t *testing.T) {
	c := newClient(t, fixtureStore(t))
	var task store.TaskJSON
	c.toolJSON("tasks_get", map[string]any{"id": "b-todo"}, &task)
	if task.ID != "b-todo" || task.Body == nil || !strings.Contains(*task.Body, "Sits here") {
		t.Errorf("get = %+v", task)
	}
	if msg := c.toolFails("tasks_get", map[string]any{"id": "nope"}); !strings.Contains(msg, `no task with id "nope"`) {
		t.Errorf("unknown id error = %q", msg)
	}
}

func TestTasksAdd(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)
	var task store.TaskJSON
	c.toolJSON("tasks_add", map[string]any{
		"title": "A new task", "body": "## Context\n\nNew.", "tags": []string{"MCP"}, "priority": 1,
	}, &task)
	if task.ID != "a-new-task" || task.Title != "A new task" || task.Group != "phase-one" ||
		task.Priority != 1 || task.Status != "todo" || task.Path == "" {
		t.Errorf("added task = %+v", task)
	}
	if _, err := os.Stat(task.Path); err != nil {
		t.Errorf("file was not written: %v", err)
	}
	c.toolJSON("tasks_get", map[string]any{"id": "a-new-task"}, &task)
	if task.Tags[0] != "mcp" {
		t.Errorf("tags = %v, want them normalized", task.Tags)
	}

	// The only group is the default; an explicit empty group means the project root.
	c.toolJSON("tasks_add", map[string]any{"title": "Root task", "group": ""}, &task)
	if task.Group != "" {
		t.Errorf("group = %q, want the root", task.Group)
	}

	msg := c.toolFails("tasks_add", map[string]any{"title": "Todo task", "id": "b-todo"})
	if !strings.Contains(msg, "is taken") {
		t.Errorf("taken id error = %q", msg)
	}
	if msg := c.toolFails("tasks_add", map[string]any{"title": ""}); !strings.Contains(msg, "title is empty") {
		t.Errorf("empty title error = %q", msg)
	}
}

func TestTasksUpdate(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)

	var task store.TaskJSON
	c.toolJSON("tasks_update", map[string]any{"id": "b-todo", "status": "doing"}, &task)
	if task.Status != "doing" {
		t.Errorf("status = %q, want doing", task.Status)
	}
	// The write reached the file, not only the answer.
	if got := load(t, dir).Task("b-todo"); got == nil || got.Status != store.StatusDoing {
		t.Errorf("stored task = %+v", got)
	}

	c.toolJSON("tasks_update", map[string]any{"id": "b-todo", "add_tags": []string{"MCP"}, "priority": 3}, &task)
	if len(task.Tags) != 2 || task.Priority != 3 {
		t.Errorf("tags/priority = %v/%d", task.Tags, task.Priority)
	}
	c.toolJSON("tasks_update", map[string]any{"id": "b-todo", "remove_tags": []string{"cli"}}, &task)
	if len(task.Tags) != 1 || task.Tags[0] != "mcp" {
		t.Errorf("tags = %v, want [mcp]", task.Tags)
	}
	c.toolJSON("tasks_update", map[string]any{"id": "b-todo", "body": "## Notes\n\nLearned.\n"}, &task)
	if task.Body == nil || !strings.Contains(*task.Body, "Learned") {
		t.Errorf("body = %v", task.Body)
	}

	c.toolJSON("tasks_update", map[string]any{"id": "b-todo", "status": "review"}, &task)
	if task.Status != "review" {
		t.Errorf("status = %q, want review", task.Status)
	}
	var next []store.TaskJSON
	c.toolJSON("tasks_next", map[string]any{}, &next)
	if len(next) != 0 {
		t.Errorf("tasks_next = %+v, want none: the task waits for a verdict", next)
	}
	c.toolJSON("tasks_list", map[string]any{"status": "review"}, &next)
	if len(next) != 1 || next[0].ID != "b-todo" {
		t.Errorf("tasks_list status review = %+v, want b-todo", next)
	}

	for name, args := range map[string]map[string]any{
		"nothing to change": {"id": "b-todo"},
		"bad status":        {"id": "b-todo", "status": "nope"},
		"bad priority":      {"id": "b-todo", "priority": 9},
		"empty title":       {"id": "b-todo", "title": "  "},
		"unknown id":        {"id": "nope", "status": "done"},
	} {
		if msg := c.toolFails("tasks_update", args); msg == "" {
			t.Errorf("%s: empty error", name)
		}
	}
}

func TestTasksUpdateDependencies(t *testing.T) {
	c := newClient(t, fixtureStore(t))
	var task store.TaskJSON
	c.toolJSON("tasks_update", map[string]any{"id": "b-todo", "add_deps": []string{"a-done"}}, &task)
	if len(task.Deps) != 1 || task.Deps[0] != "a-done" {
		t.Errorf("deps = %v", task.Deps)
	}
	c.toolJSON("tasks_update", map[string]any{"id": "b-todo", "remove_deps": []string{"a-done"}}, &task)
	if len(task.Deps) != 0 {
		t.Errorf("deps = %v, want none", task.Deps)
	}
	if msg := c.toolFails("tasks_update", map[string]any{"id": "b-todo", "add_deps": []string{"ghost"}}); !strings.Contains(msg, "ghost") {
		t.Errorf("missing dependency error = %q", msg)
	}
}

func TestTasksMove(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)
	s := load(t, dir)
	if _, err := s.CreateGroup("phase-two", "phase", "", "", 2, fixedNow); err != nil {
		t.Fatal(err)
	}

	var task store.TaskJSON
	c.toolJSON("tasks_move", map[string]any{"id": "b-todo", "group": "phase-two"}, &task)
	if task.Group != "phase-two" {
		t.Errorf("group = %q", task.Group)
	}
	if _, err := os.Stat(filepath.Join(dir, "phase-two", "b-todo.md")); err != nil {
		t.Errorf("file was not moved: %v", err)
	}
	c.toolJSON("tasks_move", map[string]any{"id": "b-todo", "group": ""}, &task)
	if task.Group != "" {
		t.Errorf("group = %q, want the root", task.Group)
	}
	if msg := c.toolFails("tasks_move", map[string]any{"id": "b-todo"}); !strings.Contains(msg, "group is required") {
		t.Errorf("missing group error = %q", msg)
	}
}

func TestTasksRm(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)

	// The reply is the object `atm rm --json` prints, and the file is gone.
	var result struct {
		ID      string `json:"id"`
		Deleted bool   `json:"deleted"`
	}
	c.toolJSON("tasks_rm", map[string]any{"id": "b-todo"}, &result)
	if result.ID != "b-todo" || !result.Deleted {
		t.Errorf("result = %+v, want the deleted id", result)
	}
	if _, err := os.Stat(filepath.Join(dir, "phase-one", "b-todo.md")); !os.IsNotExist(err) {
		t.Errorf("file still on disk: %v", err)
	}

	// The group index was refreshed by the delete: its table no longer lists the task.
	data, err := os.ReadFile(filepath.Join(dir, "phase-one", "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "| b-todo |") {
		t.Errorf("index still lists the deleted task:\n%s", data)
	}
}

func TestTasksRmRefuses(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)

	// A task another one depends on is refused while force is false.
	s := load(t, dir)
	waiting := &store.Task{
		ID:       "c-waiting",
		Title:    "Waiting task",
		Status:   store.StatusTodo,
		Priority: 2,
		Group:    "phase-one",
		Deps:     []string{"a-done"},
	}
	waiting.Created, waiting.Updated = fixedNow, fixedNow
	if err := s.AddTask(waiting); err != nil {
		t.Fatal(err)
	}
	refreshAll(t, dir)

	before := snapshot(t, dir)
	// The refusal is the store's, word for word: it names the dependent task and says "force",
	// which this tool's argument is called too.
	want := "a-done is a dependency of c-waiting; use force to remove it anyway"
	if msg := c.toolFails("tasks_rm", map[string]any{"id": "a-done"}); msg != want {
		t.Errorf("dependency refusal = %q, want %q", msg, want)
	}
	if msg := c.toolFails("tasks_rm", map[string]any{"id": "ghost"}); msg != `no task with id "ghost"` {
		t.Errorf("unknown id error = %q", msg)
	}
	if msg := c.toolFails("tasks_rm", map[string]any{}); msg != "id is empty" {
		t.Errorf("empty id error = %q", msg)
	}
	if after := snapshot(t, dir); after != before {
		t.Errorf("a refused rm changed the store:\nbefore %s\nafter  %s", before, after)
	}

	// force deletes the dependency anyway.
	var result struct {
		Deleted bool `json:"deleted"`
	}
	c.toolJSON("tasks_rm", map[string]any{"id": "a-done", "force": true}, &result)
	if !result.Deleted {
		t.Errorf("result = %+v, want a delete", result)
	}
	if _, err := os.Stat(filepath.Join(dir, "phase-one", "a-done.md")); !os.IsNotExist(err) {
		t.Errorf("file still on disk after force: %v", err)
	}
}

func TestTasksNext(t *testing.T) {
	c := newClient(t, fixtureStore(t))
	var tasks []store.TaskJSON
	c.toolJSON("tasks_next", map[string]any{}, &tasks)
	if len(tasks) != 1 || tasks[0].ID != "b-todo" {
		t.Errorf("next = %+v, want only the ready task", tasks)
	}
}

func TestTasksGroups(t *testing.T) {
	c := newClient(t, fixtureStore(t))
	var groups []store.GroupJSON
	c.toolJSON("tasks_groups", map[string]any{}, &groups)
	if len(groups) != 1 || groups[0].Name != "phase-one" || groups[0].Tasks != 2 || groups[0].Done != 1 {
		t.Errorf("groups = %+v", groups)
	}
	c.toolJSON("tasks_groups", map[string]any{"parent": "phase-one"}, &groups)
	if len(groups) != 0 {
		t.Errorf("children = %+v, want none", groups)
	}
	if msg := c.toolFails("tasks_groups", map[string]any{"parent": "nope"}); !strings.Contains(msg, "no group") {
		t.Errorf("unknown parent error = %q", msg)
	}
}

func TestTasksGroupGet(t *testing.T) {
	dir := closeableStore(t)
	c := newClient(t, dir)

	// The tool prints what `atm group show --json` prints, byte for byte apart from the
	// trailing newline the encoder adds.
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"group", "show", "phase-one", "--json"},
		cli.Env{WorkDir: filepath.Dir(dir), EnvDir: dir, Now: func() time.Time { return fixedNow }},
		&stdout, &stderr)
	if code != cli.ExitOK {
		t.Fatalf("group show --json: code = %d, stderr = %q", code, stderr.String())
	}
	text, isErr := c.tool("tasks_group_get", map[string]any{"group": "phase-one"})
	if isErr {
		t.Fatalf("tasks_group_get failed: %s", text)
	}
	if text+"\n" != stdout.String() {
		t.Errorf("tasks_group_get printed\n%s\nwant what the CLI prints\n%s", text, stdout.String())
	}

	// A top-level group: the spec fields, the counts and the table inside the body.
	var group store.GroupJSON
	c.toolJSON("tasks_group_get", map[string]any{"group": "phase-one"}, &group)
	if group.Dir != "phase-one" || group.Kind != "phase" || group.Status != "planned" {
		t.Errorf("group = %+v", group)
	}
	if group.Tasks != 2 || group.Done != 2 {
		t.Errorf("counts = %d/%d, want 2/2", group.Done, group.Tasks)
	}
	if group.Body == nil || !strings.Contains(*group.Body, "\n# phase-one\n") ||
		!strings.Contains(*group.Body, "| phase-one-exit-review |") {
		t.Errorf("body = %v, want the title and the task table", group.Body)
	}

	// A nested group by its directory path; a fresh value, so an absent body cannot hide behind
	// the one decoded above.
	var nested store.GroupJSON
	c.toolJSON("tasks_group_get", map[string]any{"group": "phase-one/sprint-1"}, &nested)
	if nested.Dir != "phase-one/sprint-1" || nested.Tasks != 2 || nested.Body == nil {
		t.Errorf("nested group = %+v", nested)
	}
}

func TestTasksGroupGetRefuses(t *testing.T) {
	dir := closeableStore(t)
	c := newClient(t, dir)

	// An unknown name is the error the CLI prints.
	if msg := c.toolFails("tasks_group_get", map[string]any{"group": "nope"}); msg != `no group "nope"` {
		t.Errorf("unknown group error = %q", msg)
	}

	// A directory holding a task but no index.md is not a group; it must not come back as an
	// empty one.
	write(t, filepath.Join(dir, "half-built", "stray.md"), `---
id: stray
title: Stray task
status: todo
priority: 2
tags: []
deps: []
created: 2026-12-05T09:00:00Z
updated: 2026-12-05T09:00:00Z
---
`)
	if msg := c.toolFails("tasks_group_get", map[string]any{"group": "half-built"}); msg != `no group "half-built"` {
		t.Errorf("indexless group error = %q", msg)
	}
}

func TestTasksGroupAdd(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)
	var group store.GroupJSON
	c.toolJSON("tasks_group_add", map[string]any{"name": "sprint-1", "kind": "sprint", "parent": "phase-one", "title": "Sprint one"}, &group)
	if group.Dir != "phase-one/sprint-1" || group.Title != "Sprint one" || group.Status != "planned" {
		t.Errorf("group = %+v", group)
	}
	if _, err := os.Stat(filepath.Join(dir, "phase-one", "sprint-1", "index.md")); err != nil {
		t.Errorf("index was not written: %v", err)
	}
	if msg := c.toolFails("tasks_group_add", map[string]any{"name": "phase-one", "kind": "phase"}); !strings.Contains(msg, "already there") {
		t.Errorf("taken name error = %q", msg)
	}
	if msg := c.toolFails("tasks_group_add", map[string]any{"name": "x", "kind": "phase", "parent": "nope"}); !strings.Contains(msg, "no group") {
		t.Errorf("unknown parent error = %q", msg)
	}
}

// reviewStore is a project with one group that has checked exit criteria and one done task, so
// the only thing between it and a close is the exit review itself.
func reviewStore(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), ".tasks")
	if err := store.Init(dir, "Project", fixedNow); err != nil {
		t.Fatal(err)
	}
	s := load(t, dir)
	g, err := s.CreateGroup("phase-one", "phase", "", "", 0, fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(g.Path)
	if err != nil {
		t.Fatal(err)
	}
	write(t, g.Path, strings.Replace(string(src), "## Tasks",
		"## Exit criteria\n\n- [x] one criterion\n- [x] another\n\n## Tasks", 1))

	s = load(t, dir)
	task := &store.Task{ID: "a-task", Title: "A task", Status: store.StatusDone, Priority: 2, Group: "phase-one"}
	task.Created, task.Updated = fixedNow, fixedNow
	if err := s.AddTask(task); err != nil {
		t.Fatal(err)
	}
	refreshAll(t, dir)
	return dir
}

func TestTasksGroupUpdate(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)

	var group store.GroupJSON
	c.toolJSON("tasks_group_update", map[string]any{"group": "phase-one", "title": "Renamed"}, &group)
	if group.Title != "Renamed" || group.Kind != "phase" || group.Status != "planned" {
		t.Errorf("group after a title update = %+v", group)
	}
	src, err := os.ReadFile(filepath.Join(dir, "phase-one", "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "\n# Renamed\n") || !strings.Contains(string(src), "kind: phase\n") {
		t.Errorf("the title is not in the file:\n%s", src)
	}

	c.toolJSON("tasks_group_update", map[string]any{"group": "phase-one", "order": 3}, &group)
	if group.Order != 3 || group.Title != "Renamed" {
		t.Errorf("group after an order update = %+v", group)
	}

	c.toolJSON("tasks_group_update", map[string]any{
		"group": "phase-one",
		"body":  "\n# Body title\n\n## Scope\n\nWritten verbatim.\n",
	}, &group)
	if group.Title != "Body title" {
		t.Errorf("title = %q, want it read back from the new body's H1", group.Title)
	}
	if group.Body == nil {
		t.Fatal("no body in the result")
	}
	for _, want := range []string{"Written verbatim.\n", "<!-- atm:tasks -->", "<!-- /atm:tasks -->"} {
		if !strings.Contains(*group.Body, want) {
			t.Errorf("body does not contain %q:\n%s", want, *group.Body)
		}
	}

	// A combination: the body is written first, then its H1 renamed and the order set.
	c.toolJSON("tasks_group_update", map[string]any{
		"group": "phase-one",
		"body":  "\n# Ignored\n\n## Scope\n\nStill here.\n",
		"title": "Winning",
		"order": 4,
	}, &group)
	if group.Title != "Winning" || group.Order != 4 {
		t.Errorf("group after a combined update = %+v", group)
	}
	if group.Body == nil || !strings.Contains(*group.Body, "Still here.\n") {
		t.Errorf("the body did not survive the rename: %v", group.Body)
	}

	// A nested group is found by its name and by its directory; the parent refreshed is the
	// group above it, not the root.
	c.toolJSON("tasks_group_add", map[string]any{"name": "sprint-1", "kind": "sprint", "parent": "phase-one"}, &group)
	c.toolJSON("tasks_group_update", map[string]any{"group": "sprint-1", "title": "By name"}, &group)
	if group.Dir != "phase-one/sprint-1" || group.Title != "By name" {
		t.Errorf("group by name = %+v", group)
	}
	c.toolJSON("tasks_group_update", map[string]any{"group": "phase-one/sprint-1", "title": "By directory"}, &group)
	if group.Title != "By directory" {
		t.Errorf("group by directory = %+v", group)
	}

	if findings := load(t, dir).Check(); len(findings) != 0 {
		t.Errorf("store after updates has findings: %v", findings)
	}
}

func TestTasksGroupUpdateRootGroup(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)

	// The project root is a group with an empty directory, and the tool addresses it that way.
	var group store.GroupJSON
	c.toolJSON("tasks_group_update", map[string]any{"group": "", "title": "Root renamed"}, &group)
	if group.Dir != "" || group.Title != "Root renamed" {
		t.Errorf("root group = %+v", group)
	}
	src, err := os.ReadFile(filepath.Join(dir, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "\n# Root renamed\n") {
		t.Errorf("the root index does not carry the new H1:\n%s", src)
	}
	if findings := load(t, dir).Check(); len(findings) != 0 {
		t.Errorf("store after a root update has findings: %v", findings)
	}
}

func TestTasksGroupUpdateRefuses(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)

	before := snapshot(t, dir)
	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{"unknown group", map[string]any{"group": "nope", "title": "x"}, "no group"},
		{"empty update", map[string]any{"group": "phase-one"}, "nothing to change"},
		{"empty title", map[string]any{"group": "phase-one", "title": "  "}, "title cannot be empty"},
		{"done status", map[string]any{"group": "phase-one", "status": "done"}, "tasks_group_close"},
		{"other status", map[string]any{"group": "phase-one", "status": "active"}, "tasks_group_status"},
		{"kind", map[string]any{"group": "phase-one", "kind": "sprint"}, "tasks_group_add"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if msg := c.toolFails("tasks_group_update", tc.args); !strings.Contains(msg, tc.want) {
				t.Errorf("error = %q, want it to contain %q", msg, tc.want)
			}
		})
	}
	if after := snapshot(t, dir); after != before {
		t.Error("a refused update wrote the store")
	}
}

func TestTasksGroupReview(t *testing.T) {
	dir := reviewStore(t)
	c := newClient(t, dir)

	var task store.TaskJSON
	c.toolJSON("tasks_group_review", map[string]any{"group": "phase-one"}, &task)
	if task.ID != "phase-one-exit-review" || task.Group != "phase-one" ||
		task.Status != "review" || task.Priority != 1 || task.Path == "" {
		t.Errorf("review = %+v", task)
	}
	if len(task.Tags) != 0 {
		t.Errorf("tags = %v, want none: the status says review", task.Tags)
	}
	if len(task.Deps) != 1 || task.Deps[0] != "a-task" {
		t.Errorf("deps = %v, want [a-task]", task.Deps)
	}
	if task.Body == nil {
		t.Fatal("review carries no body")
	}
	for _, want := range []string{
		"## Criteria",
		"- one criterion",
		"- another",
		"| criterion | evidence | verdict |",
		"## Verdict",
		"GREEN",
		"BLOCKED",
		"Do not fix code in this task",
		"tasks_group_review",
		"tasks_group_close",
		"atm group close phase-one",
	} {
		if !strings.Contains(*task.Body, want) {
			t.Errorf("review body does not contain %q:\n%s", want, *task.Body)
		}
	}
	if _, err := os.Stat(task.Path); err != nil {
		t.Errorf("review file was not written: %v", err)
	}
	if findings := load(t, dir).Check(); len(findings) != 0 {
		t.Errorf("store after the review has findings: %v", findings)
	}

	// A failed review leaves a fix task behind; the second review depends on both.
	c.toolJSON("tasks_update", map[string]any{"id": "phase-one-exit-review", "status": "done"}, &task)
	c.toolJSON("tasks_add", map[string]any{"title": "Fix", "id": "b-fix", "group": "phase-one"}, &task)
	c.toolJSON("tasks_update", map[string]any{"id": "b-fix", "status": "done"}, &task)
	c.toolJSON("tasks_group_review", map[string]any{"group": "phase-one"}, &task)
	if task.ID != "phase-one-exit-review-2" {
		t.Errorf("second review id = %q, want phase-one-exit-review-2", task.ID)
	}
	if want := "a-task,b-fix,phase-one-exit-review"; strings.Join(task.Deps, ",") != want {
		t.Errorf("second review deps = %v, want %s", task.Deps, want)
	}
}

func TestTasksGroupReviewRefuses(t *testing.T) {
	dir := reviewStore(t)
	c := newClient(t, dir)
	var task store.TaskJSON
	c.toolJSON("tasks_group_review", map[string]any{"group": "phase-one"}, &task)

	before := snapshot(t, dir)
	if msg := c.toolFails("tasks_group_review", map[string]any{"group": "phase-one"}); !strings.Contains(msg, "phase-one-exit-review is open") {
		t.Errorf("open-review error = %q, want it to name the open review", msg)
	}
	if after := snapshot(t, dir); after != before {
		t.Error("a refused review wrote the store")
	}

	if msg := c.toolFails("tasks_group_review", map[string]any{"group": ""}); !strings.Contains(msg, "group is empty") {
		t.Errorf("empty group error = %q", msg)
	}
	if msg := c.toolFails("tasks_group_review", map[string]any{"group": "nope"}); !strings.Contains(msg, "no group") {
		t.Errorf("unknown group error = %q", msg)
	}
}

func TestTasksGroupReviewRefusesAClosedGroup(t *testing.T) {
	dir := closeableStore(t)
	c := newClient(t, dir)
	var group store.GroupJSON
	c.toolJSON("tasks_group_close", map[string]any{"group": "phase-one"}, &group)

	before := snapshot(t, dir)
	if msg := c.toolFails("tasks_group_review", map[string]any{"group": "phase-one"}); !strings.Contains(msg, "is done") {
		t.Errorf("done-group error = %q", msg)
	}
	if after := snapshot(t, dir); after != before {
		t.Error("a refused review wrote the store")
	}

	// A dropped group refuses for the same reason, and the status is the only difference.
	index := filepath.Join(dir, "phase-one", "index.md")
	src, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	write(t, index, strings.Replace(string(src), "status: done", "status: dropped", 1))
	if msg := c.toolFails("tasks_group_review", map[string]any{"group": "phase-one"}); !strings.Contains(msg, "is dropped") {
		t.Errorf("dropped-group error = %q", msg)
	}
}

func TestTasksGroupReviewRefusesATakenID(t *testing.T) {
	dir := reviewStore(t)
	c := newClient(t, dir)
	var task store.TaskJSON
	c.toolJSON("tasks_add", map[string]any{"title": "Squatter", "id": "phase-one-exit-review", "group": ""}, &task)

	before := snapshot(t, dir)
	if msg := c.toolFails("tasks_group_review", map[string]any{"group": "phase-one"}); !strings.Contains(msg, "phase-one-exit-review") {
		t.Errorf("taken-id error = %q, want it to name the id", msg)
	}
	if after := snapshot(t, dir); after != before {
		t.Error("a refused review wrote the store")
	}
}

func TestTasksGroupClose(t *testing.T) {
	dir := closeableStore(t)
	c := newClient(t, dir)

	// A top-level group closes by name.
	var group store.GroupJSON
	c.toolJSON("tasks_group_close", map[string]any{"group": "phase-one"}, &group)
	if group.Dir != "phase-one" || group.Status != "done" {
		t.Errorf("group = %+v, want phase-one done", group)
	}
	if group.Body == nil || !strings.Contains(*group.Body, "# phase-one") {
		t.Errorf("close did not return the index body: %v", group.Body)
	}

	// A nested group closes by its directory path.
	c.toolJSON("tasks_group_close", map[string]any{"group": "phase-one/sprint-1"}, &group)
	if group.Dir != "phase-one/sprint-1" || group.Status != "done" {
		t.Errorf("group = %+v, want phase-one/sprint-1 done", group)
	}

	s := load(t, dir)
	for _, want := range []string{"phase-one", "phase-one/sprint-1"} {
		if got := s.Group(want).Status; got != store.GroupDone {
			t.Errorf("%s status = %q, want done", want, got)
		}
	}
	root, err := os.ReadFile(filepath.Join(dir, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(root), "| phase-one | phase | done | 2 | 2 |") {
		t.Errorf("parent table does not show the group done:\n%s", root)
	}
	if findings := s.Check(); len(findings) != 0 {
		t.Errorf("closed store has findings: %v", findings)
	}
}

func TestTasksGroupCloseRefuses(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)
	before := snapshot(t, dir)

	msg := c.toolFails("tasks_group_close", map[string]any{"group": "phase-one"})
	for _, want := range []string{
		"1 task open (b-todo)",
		"no exit review; run atm group review phase-one",
		"no exit criteria; nothing to verify",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("error = %q, want it to name %q", msg, want)
		}
	}
	if after := snapshot(t, dir); after != before {
		t.Error("a refused close wrote the store")
	}

	if msg := c.toolFails("tasks_group_close", map[string]any{"group": "nope"}); !strings.Contains(msg, "no group") {
		t.Errorf("unknown group error = %q", msg)
	}
	if msg := c.toolFails("tasks_group_close", map[string]any{"group": ""}); !strings.Contains(msg, "group is empty") {
		t.Errorf("empty group error = %q", msg)
	}
}

func TestTasksGroupCloseNamesTheOpenReviewAndCriteria(t *testing.T) {
	dir := closeableStore(t)
	index := filepath.Join(dir, "phase-one", "index.md")
	src, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	write(t, index, strings.Replace(string(src), "- [x] one criterion", "- [ ] one criterion", 1))
	s := load(t, dir)
	review := s.Task("phase-one-exit-review")
	review.Status = store.StatusTodo
	if err := s.SaveTask(review); err != nil {
		t.Fatal(err)
	}

	c := newClient(t, dir)
	before := snapshot(t, dir)
	msg := c.toolFails("tasks_group_close", map[string]any{"group": "phase-one"})
	for _, want := range []string{
		"newest exit review phase-one-exit-review is todo",
		"1 exit criterion unchecked",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("error = %q, want it to name %q", msg, want)
		}
	}
	if after := snapshot(t, dir); after != before {
		t.Error("a refused close wrote the store")
	}
}

func TestTasksIndex(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)

	var result []struct {
		Group   string `json:"group"`
		Written bool   `json:"written"`
	}
	c.toolJSON("tasks_index", map[string]any{}, &result)
	if len(result) != 2 { // the root and phase-one
		t.Fatalf("indexes = %+v, want the root and the group", result)
	}
	for _, r := range result {
		if r.Written {
			t.Errorf("%s was rewritten although it was current", r.Group)
		}
	}

	// A hand edit inside the block is what atm index exists for.
	path := filepath.Join(dir, "phase-one", "index.md")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	write(t, path, strings.Replace(string(src), "| b-todo | Todo task | todo |", "| b-todo | Todo task | done |", 1))
	c.toolJSON("tasks_index", map[string]any{"group": "phase-one"}, &result)
	// The group's index comes first, then the indexes above it, which count its tasks.
	if len(result) != 2 || result[0].Group != "phase-one" || !result[0].Written {
		t.Errorf("index = %+v, want a rewrite of the group and a current root", result)
	}
	if result[1].Group != "" || result[1].Written {
		t.Errorf("index = %+v, want the root unchanged", result)
	}
	var findings store.CheckJSON
	c.toolJSON("tasks_check", map[string]any{}, &findings)
	for _, f := range findings.Findings {
		if strings.Contains(f.Message, "stale") {
			t.Errorf("still stale after tasks_index: %v", f)
		}
	}
}

func TestTasksCheck(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)

	var result store.CheckJSON
	c.toolJSON("tasks_check", map[string]any{}, &result)
	if len(result.Findings) != 0 || result.Tasks != 2 || result.Groups != 1 {
		t.Errorf("check = %+v, want a clean store with 2 tasks and 1 group", result)
	}

	// A task file whose dependency does not exist is a finding, with its path.
	write(t, filepath.Join(dir, "phase-one", "c-bad.md"), `---
id: c-bad
title: Bad task
status: todo
priority: 2
tags: []
deps: [ghost]
created: 2026-12-05T09:00:00Z
updated: 2026-12-05T09:00:00Z
---
`)
	refreshAll(t, dir) // the new row would have come from a mutating command
	c.toolJSON("tasks_check", map[string]any{}, &result)
	if len(result.Findings) != 1 || !strings.Contains(result.Findings[0].Message, `dependency "ghost" does not exist`) {
		t.Errorf("findings = %+v", result.Findings)
	}
}

func TestReadToolsDoNotWrite(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)
	before := snapshot(t, dir)

	for _, call := range []struct {
		name string
		args map[string]any
	}{
		{"tasks_list", map[string]any{}},
		{"tasks_search", map[string]any{"query": "task"}},
		{"tasks_get", map[string]any{"id": "b-todo"}},
		{"tasks_next", map[string]any{}},
		{"tasks_hints", map[string]any{}},
		{"tasks_groups", map[string]any{}},
		{"tasks_group_get", map[string]any{"group": "phase-one"}},
		{"tasks_check", map[string]any{}},
	} {
		c.tool(call.name, call.args)
	}
	if after := snapshot(t, dir); after != before {
		t.Errorf("a read-only tool wrote:\nbefore %s\nafter  %s", before, after)
	}
}

func TestUnknownTool(t *testing.T) {
	c := newClient(t, fixtureStore(t))
	if msg := c.toolFails("nope", map[string]any{}); !strings.Contains(msg, `unknown tool "nope"`) {
		t.Errorf("error = %q", msg)
	}
}

func TestUnknownMethod(t *testing.T) {
	c := newClient(t, fixtureStore(t))
	resp := c.call("nope/method", nil)
	var rpcErr struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(resp["error"], &rpcErr); err != nil {
		t.Fatalf("response = %v, want a protocol error", resp)
	}
	if rpcErr.Code != -32601 {
		t.Errorf("code = %d, want -32601", rpcErr.Code)
	}
}

// refreshAll rewrites every index, as a mutating command would after adding a task file by hand.
func refreshAll(t *testing.T, dir string) {
	t.Helper()
	s := load(t, dir)
	for _, g := range append([]*store.Group{s.Root}, s.Groups...) {
		if _, err := s.RefreshIndex(g); err != nil {
			t.Fatal(err)
		}
	}
}

// write writes a file, creating its directory.
func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// snapshot renders every file under dir with its content and modification time, so a test can
// prove that a call wrote nothing.
func snapshot(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data := []byte(nil)
		if !d.IsDir() {
			if data, err = os.ReadFile(path); err != nil {
				return err
			}
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		b.WriteString(rel + "|" + info.ModTime().String() + "|" + string(data) + "\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// TestTasksGroupStatus walks the statuses a tool can set, checks the file and the parent table,
// then reopens a group that went through its exit review.
func TestTasksGroupStatus(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)

	for _, want := range []string{"active", "planned", "dropped"} {
		var group store.GroupJSON
		c.toolJSON("tasks_group_status", map[string]any{"group": "phase-one", "status": want}, &group)
		if group.Status != want || group.Kind != "phase" {
			t.Errorf("group after %s = %+v", want, group)
		}
		parent, err := os.ReadFile(filepath.Join(dir, "index.md"))
		if err != nil {
			t.Fatal(err)
		}
		if row := "| phase-one | phase | " + want + " |"; !strings.Contains(string(parent), row) {
			t.Errorf("parent index does not show %q:\n%s", row, parent)
		}
	}
	if findings := load(t, dir).Check(); len(findings) != 0 {
		t.Errorf("store after the transitions has findings: %v", findings)
	}
}

// TestTasksGroupStatusReopens closes a group, reopens it with the tool and checks that the tool
// and the store agree on what a reopen leaves behind.
func TestTasksGroupStatusReopens(t *testing.T) {
	dir := closeableStore(t)
	c := newClient(t, dir)

	var group store.GroupJSON
	c.toolJSON("tasks_group_close", map[string]any{"group": "sprint-1"}, &group)
	c.toolJSON("tasks_group_close", map[string]any{"group": "phase-one"}, &group)
	if group.Status != "done" {
		t.Fatalf("status = %q, want done", group.Status)
	}
	c.toolJSON("tasks_group_status", map[string]any{"group": "phase-one", "status": "active"}, &group)
	if group.Status != "active" {
		t.Errorf("reopened = %+v", group)
	}
	if findings := load(t, dir).Check(); len(findings) != 1 ||
		!strings.Contains(findings[0].Msg, "no open tasks; ready for review or close") {
		t.Errorf("findings after a reopen = %v, want the ready-for-review one", findings)
	}
}

func TestTasksGroupStatusRefuses(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)

	before := snapshot(t, dir)
	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{"unknown group", map[string]any{"group": "nope", "status": "active"}, "no group"},
		{"empty group", map[string]any{"group": "", "status": "active"}, "project root"},
		{"done", map[string]any{"group": "phase-one", "status": "done"}, "tasks_group_close"},
		{"unknown status", map[string]any{"group": "phase-one", "status": "finished"}, "not a group status"},
		{"missing status", map[string]any{"group": "phase-one"}, "not a group status"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if msg := c.toolFails("tasks_group_status", tc.args); !strings.Contains(msg, tc.want) {
				t.Errorf("error = %q, want it to contain %q", msg, tc.want)
			}
		})
	}
	if after := snapshot(t, dir); after != before {
		t.Error("a refused status change wrote the store")
	}
}

// filterStore adds a task at each status and priority the filters can ask for, so one fixture
// answers what is missing, what combines and what normalises.
func filterStore(t *testing.T) string {
	t.Helper()
	dir := fixtureStore(t) // a-done P2 [store], b-todo P2 [cli]
	s := load(t, dir)
	for _, task := range []*store.Task{
		{ID: "c-doing", Title: "Doing a store job", Status: store.StatusDoing, Priority: store.PriorityHigh,
			Tags: []string{"store"}, Group: "phase-one", Body: "## Context\n\nHalf done.\n"},
		{ID: "d-blocked", Title: "Blocked on cli", Status: store.StatusBlocked, Priority: store.PriorityLow,
			Group: "phase-one"},
		{ID: "e-todo", Title: "Todo from cli", Status: store.StatusTodo, Priority: store.PriorityNormal,
			Tags: []string{"cli", "store"}, Group: "phase-one", Body: "## Context\n\nReady for the store.\n"},
	} {
		task.Created, task.Updated = fixedNow, fixedNow
		if err := s.AddTask(task); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// taskIDs renders a list's ids, so an assertion reads as the set the filter should return.
func taskIDs(tasks []store.TaskJSON) string {
	ids := make([]string, len(tasks))
	for i, task := range tasks {
		ids[i] = task.ID
	}
	return strings.Join(ids, ",")
}

func TestTasksListFilters(t *testing.T) {
	c := newClient(t, filterStore(t))

	tests := []struct {
		name string
		args map[string]any
		want string
	}{
		{"priority", map[string]any{"priority": 1}, "c-doing"},
		{"one status as a string", map[string]any{"status": "doing"}, "c-doing"},
		{"one status as a list", map[string]any{"status": []string{"blocked"}}, "d-blocked"},
		{"repeatable status", map[string]any{"status": []string{"todo", "blocked"}}, "b-todo,d-blocked,e-todo"},
		{"every tag must match", map[string]any{"tags": []string{"store", "cli"}}, "e-todo"},
		{"tags normalise", map[string]any{"tags": []string{" CLI "}}, "b-todo,e-todo"},
		{"combined", map[string]any{
			"status": []string{"todo", "doing"}, "priority": 2, "tags": []string{"store"},
		}, "e-todo"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var tasks []store.TaskJSON
			c.toolJSON("tasks_list", tc.args, &tasks)
			if got := taskIDs(tasks); got != tc.want {
				t.Errorf("ids = %q, want %q", got, tc.want)
			}
			for _, task := range tasks {
				if task.Body != nil {
					t.Errorf("%s carries a body without full", task.ID)
				}
			}
		})
	}

	// A null argument is an absent one, the way it reads in JSON.
	var tasks []store.TaskJSON
	c.toolJSON("tasks_list", map[string]any{"status": nil, "tags": nil}, &tasks)
	if len(tasks) != 5 {
		t.Errorf("a null status filtered to %d tasks, want all five", len(tasks))
	}

	c.toolJSON("tasks_list", map[string]any{"priority": 1, "full": true}, &tasks)
	if len(tasks) != 1 || tasks[0].Body == nil || *tasks[0].Body != "## Context\n\nHalf done.\n" {
		t.Errorf("priority with full = %+v, want c-doing's body", tasks)
	}

	for _, tc := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"priority": 9}, "priority must be 1, 2 or 3"},
		{map[string]any{"status": "finished"}, `unknown status "finished"`},
		{map[string]any{"status": []string{"todo", "finished"}}, `unknown status "finished"`},
		{map[string]any{"tags": []string{"  "}}, "empty tag"},
	} {
		if msg := c.toolFails("tasks_list", tc.args); !strings.Contains(msg, tc.want) {
			t.Errorf("error = %q, want it to contain %q", msg, tc.want)
		}
	}
}

func TestTasksSearchFilters(t *testing.T) {
	c := newClient(t, filterStore(t))

	tests := []struct {
		name string
		args map[string]any
		want string
	}{
		{"query only", map[string]any{"query": "store"}, "c-doing,e-todo,a-done"},
		{"tags", map[string]any{"query": "store", "tags": []string{"cli"}}, "e-todo"},
		{"priority", map[string]any{"query": "store", "priority": 1}, "c-doing"},
		{"repeatable status", map[string]any{"query": "cli", "status": []string{"todo", "blocked"}}, "e-todo,d-blocked,b-todo"},
		{"combined", map[string]any{
			"query": "cli", "status": []string{"todo"}, "priority": 2, "tags": []string{"store"}, "limit": 1,
		}, "e-todo"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var tasks []store.TaskJSON
			c.toolJSON("tasks_search", tc.args, &tasks)
			if got := taskIDs(tasks); got != tc.want {
				t.Errorf("ids = %q, want %q", got, tc.want)
			}
			for _, task := range tasks {
				if task.Body != nil {
					t.Errorf("%s carries a body without full", task.ID)
				}
			}
		})
	}

	var tasks []store.TaskJSON
	c.toolJSON("tasks_search", map[string]any{"query": "store", "tags": []string{"cli"}, "full": true}, &tasks)
	if len(tasks) != 1 || tasks[0].Body == nil || *tasks[0].Body != "## Context\n\nReady for the store.\n" {
		t.Errorf("search with full = %+v, want e-todo's body", tasks)
	}

	for _, tc := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"query": "store", "priority": 9}, "priority must be 1, 2 or 3"},
		{map[string]any{"query": "store", "status": "finished"}, `unknown status "finished"`},
		{map[string]any{"query": "store", "tags": []string{""}}, "empty tag"},
	} {
		if msg := c.toolFails("tasks_search", tc.args); !strings.Contains(msg, tc.want) {
			t.Errorf("error = %q, want it to contain %q", msg, tc.want)
		}
	}
}

func TestTasksNextFilters(t *testing.T) {
	c := newClient(t, filterStore(t))

	var tasks []store.TaskJSON
	c.toolJSON("tasks_next", map[string]any{}, &tasks)
	if got := taskIDs(tasks); got != "b-todo,e-todo" {
		t.Fatalf("next = %q, want the two ready tasks", got)
	}

	c.toolJSON("tasks_next", map[string]any{"tags": []string{"store"}}, &tasks)
	if got := taskIDs(tasks); got != "e-todo" {
		t.Errorf("next with tags = %q, want e-todo", got)
	}

	c.toolJSON("tasks_next", map[string]any{"tags": []string{"CLI"}, "limit": 1, "full": true}, &tasks)
	if len(tasks) != 1 || tasks[0].ID != "b-todo" || tasks[0].Body == nil {
		t.Errorf("next with tags, limit and full = %+v", tasks)
	}

	if msg := c.toolFails("tasks_next", map[string]any{"tags": []string{" "}}); !strings.Contains(msg, "empty tag") {
		t.Errorf("error = %q, want it to refuse an empty tag", msg)
	}
}

// hint is one tasks_hints object as the tests read it.
type hint struct {
	Kind    string `json:"kind"`
	Group   string `json:"group"`
	ID      string `json:"id"`
	Message string `json:"message"`
}

// TestTasksHints keeps both things `tasks_next` cannot say in view: a group whose next step is
// its exit review, and a task waiting for a verdict. Hints are advisory, so the ready list stays
// the only work.
func TestTasksHints(t *testing.T) {
	dir := fixtureStore(t)
	c := newClient(t, dir)

	var hints []hint

	c.toolJSON("tasks_hints", map[string]any{}, &hints)
	if len(hints) != 0 {
		t.Errorf("tasks_hints = %+v, want none: the group still has open work", hints)
	}

	var task store.TaskJSON
	c.toolJSON("tasks_update", map[string]any{"id": "b-todo", "status": "review"}, &task)
	c.toolJSON("tasks_hints", map[string]any{}, &hints)
	if len(hints) != 1 || hints[0].Kind != "task-review" || hints[0].ID != "b-todo" {
		t.Fatalf("tasks_hints = %+v, want one task-review hint for b-todo", hints)
	}
	if !strings.Contains(hints[0].Message, "tasks_get b-todo") {
		t.Errorf("message = %q, want it to name tasks_get", hints[0].Message)
	}
	// The hint is advisory: the ready list stays empty while the verdict is pending.
	var next []store.TaskJSON
	c.toolJSON("tasks_next", map[string]any{}, &next)
	if len(next) != 0 {
		t.Errorf("tasks_next = %+v, want none: a hint is not work", next)
	}

	c.toolJSON("tasks_update", map[string]any{"id": "b-todo", "status": "done"}, &task)
	c.toolJSON("tasks_hints", map[string]any{}, &hints)
	if len(hints) != 1 || hints[0].Kind != "group-review" || hints[0].Group != "phase-one" {
		t.Fatalf("tasks_hints = %+v, want one group-review hint for phase-one", hints)
	}
	if !strings.Contains(hints[0].Message, "tasks_group_review phase-one") {
		t.Errorf("message = %q, want it to name tasks_group_review", hints[0].Message)
	}

	// The group filter narrows the hints too.
	c.toolJSON("tasks_hints", map[string]any{"group": "phase-one"}, &hints)
	if len(hints) != 1 {
		t.Errorf("tasks_hints(group phase-one) = %+v, want one", hints)
	}
	if msg := c.toolFails("tasks_hints", map[string]any{"group": "nope"}); !strings.Contains(msg, `no group "nope"`) {
		t.Errorf("unknown group error = %q", msg)
	}
}

// TestTasksHintsTags keeps the tag filter on the task hints alone: a group carries no tags, so
// narrowing by tag leaves the group hint in place.
func TestTasksHintsTags(t *testing.T) {
	c := newClient(t, fixtureStore(t))

	var hints []hint
	var task store.TaskJSON
	c.toolJSON("tasks_update", map[string]any{"id": "b-todo", "status": "review"}, &task)

	c.toolJSON("tasks_hints", map[string]any{"tags": []string{"CLI"}}, &hints)
	if len(hints) != 1 || hints[0].Kind != store.HintTaskReview || hints[0].ID != "b-todo" {
		t.Errorf("tasks_hints(tags cli) = %+v, want the b-todo hint", hints)
	}

	c.toolJSON("tasks_hints", map[string]any{"tags": []string{"store"}}, &hints)
	if len(hints) != 0 {
		t.Errorf("tasks_hints(tags store) = %+v, want none: b-todo does not carry it", hints)
	}

	// A group hint is about the group, so a tag cannot narrow it away.
	c.toolJSON("tasks_update", map[string]any{"id": "b-todo", "status": "done"}, &task)
	c.toolJSON("tasks_hints", map[string]any{"tags": []string{"store"}}, &hints)
	if len(hints) != 1 || hints[0].Kind != store.HintGroupReview {
		t.Errorf("tasks_hints(tags store) = %+v, want the group hint", hints)
	}

	if msg := c.toolFails("tasks_hints", map[string]any{"tags": []string{" "}}); !strings.Contains(msg, "empty tag") {
		t.Errorf("error = %q, want it to refuse an empty tag", msg)
	}
}
