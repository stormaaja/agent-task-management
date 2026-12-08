package cli_test

import (
	"runtime/debug"
	"testing"

	"github.com/stormaaja/agent-task-management/internal/version"
)

// stubIdentity replaces the build identity for one test and restores it afterwards.
func stubIdentity(t *testing.T, v, commit, date, moduleVersion string) {
	t.Helper()
	oldVersion, oldCommit, oldDate, oldRead := version.Version, version.Commit, version.Date, version.ReadBuildInfo
	version.Version, version.Commit, version.Date = v, commit, date
	version.ReadBuildInfo = func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Main: debug.Module{Version: moduleVersion}}, true
	}
	t.Cleanup(func() {
		version.Version, version.Commit, version.Date, version.ReadBuildInfo = oldVersion, oldCommit, oldDate, oldRead
	})
}

// TestVersionShapes pins what `atm version` prints for the three ways a binary is built: a dev
// build knows nothing, a released build knows all three facts, and a `go install ...@v0.1.0`
// build knows the module version but no commit or date.
func TestVersionShapes(t *testing.T) {
	cases := []struct {
		name          string
		version       string
		commit        string
		date          string
		moduleVersion string
		want          string
	}{
		{
			name:          "dev build",
			version:       version.Default,
			moduleVersion: "(devel)",
			want:          "0.1.0-dev\n",
		},
		{
			name:          "release",
			version:       "0.1.0",
			commit:        "abc1234",
			date:          "2026-12-08T10:00:00Z",
			moduleVersion: "(devel)",
			want:          "0.1.0\ncommit: abc1234\nbuilt: 2026-12-08T10:00:00Z\n",
		},
		{
			name:          "go install at a tag",
			version:       version.Default,
			moduleVersion: "v0.1.0",
			want:          "0.1.0\n",
		},
		{
			name:          "commit without a date",
			version:       "0.1.0",
			commit:        "abc1234",
			moduleVersion: "(devel)",
			want:          "0.1.0\ncommit: abc1234\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stubIdentity(t, tc.version, tc.commit, tc.date, tc.moduleVersion)
			h := newHarness(t, nil)
			stdout, stderr, code := h.run("version")
			if code != 0 {
				t.Fatalf("code = %d, want 0", code)
			}
			if stderr != "" {
				t.Errorf("stderr = %q, want empty", stderr)
			}
			if stdout != tc.want {
				t.Errorf("stdout = %q, want %q", stdout, tc.want)
			}
		})
	}
}
