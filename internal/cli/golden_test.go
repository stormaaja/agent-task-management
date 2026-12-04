package cli_test

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/stormaaja/agent-task-management/internal/cli"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// goldenStore is the fixture the golden files pin: one finished task, one ready task that
// depends on it.
func goldenStore(t *testing.T) *harness {
	t.Helper()
	return newHarness(t, map[string]string{
		"index.md":           projectIndex,
		"phase-one/index.md": groupIndex(1, "Phase one"),
		"phase-one/a-done.md": taskSpec{
			id: "a-done", title: "Store layout and resolution", status: "done",
			tags: []string{"store"},
		}.file(),
		"phase-one/b-todo.md": taskSpec{
			id: "b-todo", title: "Parse the frontmatter", tags: []string{"store", "format"},
			deps: []string{"a-done"}, body: "## Context\n\nThe file format.\n",
		}.file(),
	})
}

// TestGoldenJSON pins the JSON shape of every read command. Rewrite the files with
// `go test ./internal/cli -run TestGoldenJSON -update` after an intended change.
func TestGoldenJSON(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"show", []string{"show", "a-done", "--json"}},
		{"list", []string{"list", "--json"}},
		{"search", []string{"search", "store", "--json"}},
		{"next", []string{"next", "--json", "--limit", "1"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := goldenStore(t)
			stdout, stderr, code := h.run(tc.args...)
			if code != cli.ExitOK {
				t.Fatalf("code = %d, stderr = %q", code, stderr)
			}
			got := h.normalize(stdout)

			path := filepath.Join("testdata", tc.name+".json")
			if *update {
				if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%v (run with -update to create it)", err)
			}
			if got != string(want) {
				t.Errorf("%s mismatch\ngot:\n%s\nwant:\n%s", path, got, want)
			}
		})
	}
}
