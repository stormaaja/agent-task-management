// Package mcpserver serves the store over the Model Context Protocol: JSON-RPC 2.0 messages,
// one per line, on stdin and stdout. It holds no cache — every call loads the store from disk —
// so the CLI, another agent and a running session never disagree about what the files say.
package mcpserver

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/stormaaja/agent-task-management/internal/store"
)

// ProtocolVersion is the MCP revision this server answers with. It is one the current clients
// support; the stdio transport is line-delimited JSON in both directions.
const ProtocolVersion = "2025-06-18"

// Server is one stdio session over a store directory.
type Server struct {
	// Dir is the resolved .tasks directory. It is resolved once, at startup.
	Dir string
	// Version is reported as the server version.
	Version string
	In      io.Reader
	Out     io.Writer
	// Log receives the one startup line and the per-call failures. Never stdout: that carries
	// the protocol.
	Log io.Writer
	// Now is the clock for writes. A nil Now means time.Now.
	Now func() time.Time
}

// request is one JSON-RPC message.
type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// response is one JSON-RPC answer. A notification carries no ID and gets none back.
type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// rpcError is a protocol-level failure: a bad method or unparsable message. A tool that fails
// returns a result with isError instead, which the agent can read.
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Tool errors that are the caller's mistake rather than the store's.
const (
	codeParseError     = -32700
	codeInvalidParams  = -32602
	codeMethodNotFound = -32601
)

// Serve reads requests until the input ends and answers every one that carries an id. A
// notification is executed and dropped, as the protocol says.
func (s *Server) Serve() error {
	if s.Log != nil {
		fmt.Fprintf(s.Log, "atm mcp: serving %s\n", s.Dir)
	}
	scanner := bufio.NewScanner(s.In)
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req request
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			s.write(response{JSONRPC: "2.0", Error: &rpcError{Code: codeParseError, Message: "parse error: " + err.Error()}})
			continue
		}
		if resp, ok := s.handle(req); ok {
			s.write(resp)
		}
	}
	return scanner.Err()
}

// write sends one response, logging a write failure: the session is unusable after it.
func (s *Server) write(resp response) {
	data, err := json.Marshal(resp)
	if err != nil {
		s.logf("marshal response: %v", err)
		return
	}
	if _, err := s.Out.Write(append(data, '\n')); err != nil {
		s.logf("write response: %v", err)
	}
}

// logf writes a line to Log when there is one.
func (s *Server) logf(format string, a ...any) {
	if s.Log != nil {
		fmt.Fprintf(s.Log, "atm mcp: "+format+"\n", a...)
	}
}

// now is the injected clock, in UTC and to the second, like the CLI's.
func (s *Server) now() time.Time {
	if s.Now == nil {
		return time.Now().UTC().Truncate(time.Second)
	}
	return s.Now().UTC().Truncate(time.Second)
}

// handle answers one request. ok is false for a notification, which gets no response.
func (s *Server) handle(req request) (response, bool) {
	resp := response{JSONRPC: "2.0", ID: req.ID}
	notification := len(req.ID) == 0

	switch req.Method {
	case "initialize":
		resp.Result = map[string]any{
			"protocolVersion": ProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo": map[string]any{
				"name":    "atm",
				"version": s.Version,
			},
			"instructions": instructions,
		}
	case "ping":
		resp.Result = map[string]any{}
	case "tools/list":
		resp.Result = map[string]any{"tools": defs()}
	case "tools/call":
		params, rpcErr := decodeCall(req.Params)
		if rpcErr != nil {
			resp.Error = rpcErr
			break
		}
		result, err := s.call(params)
		if err != nil {
			s.logf("tool %s: %v", params.Name, err)
			resp.Result = toolError(err)
			break
		}
		resp.Result = map[string]any{
			"content": []map[string]any{{"type": "text", "text": result}},
		}
	default:
		if strings.HasPrefix(req.Method, "notifications/") {
			return resp, false
		}
		if notification {
			return resp, false
		}
		resp.Error = &rpcError{Code: codeMethodNotFound, Message: "unknown method " + req.Method}
	}
	return resp, !notification
}

// callParams is the tools/call payload.
type callParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

// decodeCall validates the shape of a tools/call request.
func decodeCall(raw json.RawMessage) (callParams, *rpcError) {
	var params callParams
	if len(raw) == 0 {
		return params, &rpcError{Code: codeInvalidParams, Message: "tools/call needs params"}
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return params, &rpcError{Code: codeInvalidParams, Message: "params: " + err.Error()}
	}
	if params.Name == "" {
		return params, &rpcError{Code: codeInvalidParams, Message: "tools/call needs a name"}
	}
	return params, nil
}

// toolError is the result of a tool that failed: the message is the answer, and isError tells
// the agent to read it rather than treat it as data.
func toolError(err error) map[string]any {
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": err.Error()}},
		"isError": true,
	}
}

// instructions is what the client shows the model: the rules of the tool, not the CLI flags.
const instructions = `The .tasks directory is a file-based task manager: one Markdown file per task, one
folder per group, each group's index.md holding the group's spec and its generated tables.

Work the same way the repository does:
1. Read the group index first with tasks_group_get — the spec, the exit criteria and the task
   table are there, and the tasks are work items under it.
2. Claim one task by setting it to doing with tasks_update before you start, never two at once.
   A finished task that waits for a verdict is set to review: tasks_next does not offer it, so
   call tasks_hints, which names the review and the groups ready for their exit review.
3. Read a task's body before changing it; append what you learned under its "## Notes" heading
   with tasks_update and keep the body's structure.
4. Mark a task done only when its acceptance criteria are met.
5. Run tasks_check after a batch of structural changes (new tasks, moves, status edits): it
   reports duplicate ids, unknown statuses, missing dependencies, cycles, stale index tables,
   done tasks with unchecked acceptance boxes and group states that contradict their tasks. A
   group is closed through the exit review, not by
   flipping its status: open one with tasks_group_review once every task is closed, then close the
   group with tasks_group_close, which refuses and names what is left.
6. Do not edit inside the generated <!-- atm:... --> tables; tasks_index regenerates them.`

// load reads the store for a tool call. A file that does not load is an error the agent can
// act on, and the message names tasks_check, which reports all of them.
func (s *Server) load() (*store.Store, error) {
	st, err := store.Load(s.Dir)
	if err != nil {
		return nil, err
	}
	if len(st.Findings) > 0 {
		var b strings.Builder
		fmt.Fprintf(&b, "%d file(s) do not load; run tasks_check for the details:", len(st.Findings))
		for _, f := range st.Findings {
			b.WriteString("\n  " + f.Error())
		}
		return nil, fmt.Errorf("%s", b.String())
	}
	return st, nil
}
