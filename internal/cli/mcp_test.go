package cli_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stormaaja/agent-task-management/internal/cli"
	"github.com/stormaaja/agent-task-management/internal/version"
)

// mcpRequest is one JSON-RPC line for the stdin the `mcp` command reads.
func mcpRequest(t *testing.T, id int, method string, params any) string {
	t.Helper()
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	return string(body) + "\n"
}

// mcpResponses runs `atm mcp` on the given requests and returns the decoded responses, one per
// line of stdout.
func mcpResponses(t *testing.T, h *harness, requests ...string) []map[string]json.RawMessage {
	t.Helper()
	h.stdin = strings.Join(requests, "")
	stdout, stderr, code := h.run("mcp")
	if code != cli.ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	if len(lines) != len(requests) {
		t.Fatalf("stdout = %q, want %d responses", stdout, len(requests))
	}
	out := make([]map[string]json.RawMessage, len(lines))
	for i, line := range lines {
		if err := json.Unmarshal([]byte(line), &out[i]); err != nil {
			t.Fatalf("response %d = %q, want JSON only on stdout: %v", i, line, err)
		}
	}
	return out
}

// TestMCPCommandServesTheResolvedStore is the exit review's fix: the CLI's mcp command was the
// only command without a test through cli.Run. A wrong store directory comes back as a tool
// error, or as a list without the harness tasks; log noise on stdout breaks the decode.
func TestMCPCommandServesTheResolvedStore(t *testing.T) {
	h := readStore(t)
	responses := mcpResponses(t, h,
		mcpRequest(t, 1, "initialize", map[string]any{}),
		mcpRequest(t, 2, "tools/call", map[string]any{"name": "tasks_list", "arguments": map[string]any{}}),
	)

	var init struct {
		ServerInfo struct {
			Name string `json:"name"`
		} `json:"serverInfo"`
	}
	if err := json.Unmarshal(responses[0]["result"], &init); err != nil {
		t.Fatalf("initialize result = %s: %v", responses[0]["result"], err)
	}
	if init.ServerInfo.Name != "atm" {
		t.Errorf("server name = %q, want atm", init.ServerInfo.Name)
	}

	var list struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(responses[1]["result"], &list); err != nil {
		t.Fatalf("tools/call result = %s: %v", responses[1]["result"], err)
	}
	if len(list.Content) != 1 {
		t.Fatalf("content = %s, want one item", responses[1]["result"])
	}
	if !strings.Contains(list.Content[0].Text, "b-todo") {
		t.Errorf("tasks_list = %s, want the harness store's tasks", list.Content[0].Text)
	}
}

// TestMCPCommandInjectsTheClock pins the other half of the wiring: the store the command hands
// to the server takes its clock from cli.Env, so a dropped clock shows up as a timestamp that
// is not fixedNow.
func TestMCPCommandInjectsTheClock(t *testing.T) {
	h := readStore(t)
	responses := mcpResponses(t, h, mcpRequest(t, 1, "tools/call", map[string]any{
		"name":      "tasks_add",
		"arguments": map[string]any{"title": "Clock task", "group": "phase-one"},
	}))

	var added struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(responses[0]["result"], &added); err != nil {
		t.Fatalf("tools/call result = %s: %v", responses[0]["result"], err)
	}
	if len(added.Content) != 1 {
		t.Fatalf("content = %s, want one item", responses[0]["result"])
	}
	var task struct {
		Created string `json:"created"`
	}
	if err := json.Unmarshal([]byte(added.Content[0].Text), &task); err != nil {
		t.Fatalf("tasks_add = %q: %v", added.Content[0].Text, err)
	}
	if want := fixedNow.Format(time.RFC3339); task.Created != want {
		t.Errorf("created = %q, want the injected clock %q", task.Created, want)
	}
}

// TestMCPCommandReportsTheResolvedVersion pins the handshake against the resolver, not the raw
// package variable: a `go install ...@v0.1.0` build passes no flags, and the module version is
// what the client must see.
func TestMCPCommandReportsTheResolvedVersion(t *testing.T) {
	stubIdentity(t, version.Default, "", "", "v0.3.0")
	h := readStore(t)
	responses := mcpResponses(t, h, mcpRequest(t, 1, "initialize", map[string]any{}))

	var init struct {
		ServerInfo struct {
			Version string `json:"version"`
		} `json:"serverInfo"`
	}
	if err := json.Unmarshal(responses[0]["result"], &init); err != nil {
		t.Fatalf("initialize result = %s: %v", responses[0]["result"], err)
	}
	if init.ServerInfo.Version != "0.3.0" {
		t.Errorf("server version = %q, want the resolved 0.3.0", init.ServerInfo.Version)
	}
}
