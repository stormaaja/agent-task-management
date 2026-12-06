// Package integrations holds the bundled agent integrations; its tests check that the skill
// and the MCP configuration name what the server actually offers.
package integrations

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stormaaja/agent-task-management/internal/mcpserver"
)

// skillName follows the Agent Skills naming rules: lowercase letters, digits and single
// hyphens, not at the start or end.
var skillName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// frontmatter returns the fields a SKILL.md starts with, or fails the test.
func frontmatter(t *testing.T, data []byte) map[string]string {
	t.Helper()
	rest, ok := strings.CutPrefix(string(data), "---\n")
	if !ok {
		t.Fatal("no frontmatter")
	}
	head, _, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		t.Fatal("unterminated frontmatter")
	}
	fields := make(map[string]string)
	for _, line := range strings.Split(head, "\n") {
		if key, value, ok := strings.Cut(line, ": "); ok {
			fields[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return fields
}

func TestSkillsNameEveryTool(t *testing.T) {
	tools := mcpserver.ToolNames()
	if len(tools) != 17 {
		t.Fatalf("ToolNames() = %v, want the seventeen documented tools", tools)
	}

	for _, tool := range []string{"claude-code", "pi"} {
		t.Run(tool, func(t *testing.T) {
			path := filepath.Join(tool, "atm", "SKILL.md")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("missing skill: %v", err)
			}
			fields := frontmatter(t, data)
			if name := fields["name"]; !skillName.MatchString(name) || name != "atm" {
				t.Errorf("name = %q, want %q in the Agent Skills form", name, "atm")
			}
			if description := fields["description"]; description == "" || len(description) > 1024 {
				t.Errorf("description: %d chars, want 1-1024", len(description))
			}
			if len(data) > 8*1024 {
				t.Errorf("skill is %d bytes; a skill is loaded into a context, keep it small", len(data))
			}
			for _, name := range tools {
				if !strings.Contains(string(data), name) {
					t.Errorf("%s does not mention the %s tool", path, name)
				}
			}
		})
	}
}

func TestSkillsAreIdentical(t *testing.T) {
	pi, err := os.ReadFile(filepath.Join("pi", "atm", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	claude, err := os.ReadFile(filepath.Join("claude-code", "atm", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(pi) != string(claude) {
		t.Error("the pi and Claude Code skills differ; keep one text and copy it")
	}
}

func TestPiMCPConfig(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", ".pi", "mcp.json"))
	if err != nil {
		t.Fatalf("missing project MCP config: %v", err)
	}
	var cfg struct {
		Servers map[string]struct {
			Command  string   `json:"command"`
			Args     []string `json:"args"`
			Exposure string   `json:"exposure"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf(".pi/mcp.json: %v", err)
	}
	atm, ok := cfg.Servers["atm"]
	if !ok {
		t.Fatal(".pi/mcp.json does not start an atm server")
	}
	if atm.Command != "atm" || strings.Join(atm.Args, " ") != "mcp" {
		t.Errorf("atm server = %q %v, want atm mcp", atm.Command, atm.Args)
	}
	// A project entry replaces the user-level entry of the same name, so the
	// server would fall back to codemode exposure without this field.
	if atm.Exposure != "direct" {
		t.Errorf("atm exposure = %q, want direct", atm.Exposure)
	}
}
