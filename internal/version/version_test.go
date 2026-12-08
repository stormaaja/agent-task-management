package version_test

import (
	"runtime/debug"
	"testing"

	"github.com/stormaaja/agent-task-management/internal/version"
)

// stubBuildInfo replaces the linker-set identity and the build-info reader for one test and
// restores them afterwards. info nil means "the runtime has no build info".
func stubBuildInfo(t *testing.T, v, commit, date string, info *debug.BuildInfo, ok bool) *int {
	t.Helper()
	oldVersion, oldCommit, oldDate, oldRead := version.Version, version.Commit, version.Date, version.ReadBuildInfo
	version.Version, version.Commit, version.Date = v, commit, date
	calls := 0
	version.ReadBuildInfo = func() (*debug.BuildInfo, bool) {
		calls++
		return info, ok
	}
	t.Cleanup(func() {
		version.Version, version.Commit, version.Date, version.ReadBuildInfo = oldVersion, oldCommit, oldDate, oldRead
	})
	return &calls
}

func moduleInfo(moduleVersion string) *debug.BuildInfo {
	return &debug.BuildInfo{Main: debug.Module{Version: moduleVersion}}
}

// TestCompiledDefault pins what a plain `go build` gets: the dev version, and no commit or
// date the linker did not set.
func TestCompiledDefault(t *testing.T) {
	if version.Default != "0.1.0-dev" {
		t.Errorf("Default = %q, want 0.1.0-dev", version.Default)
	}
	if version.Version != version.Default {
		t.Errorf("Version = %q, want the compiled default %q", version.Version, version.Default)
	}
	if version.Commit != "" || version.Date != "" {
		t.Errorf("Commit = %q, Date = %q, want both empty", version.Commit, version.Date)
	}
}

// TestResolveVersion pins the resolution order: the linker, then a real module version, then
// the compiled default.
func TestResolveVersion(t *testing.T) {
	cases := []struct {
		name     string
		version  string
		info     *debug.BuildInfo
		ok       bool
		want     string
		wantRead bool
	}{
		{
			name:     "linker wins over build info",
			version:  "1.2.3",
			info:     moduleInfo("v9.9.9"),
			ok:       true,
			want:     "1.2.3",
			wantRead: false,
		},
		{
			name:     "linker strips a leading v",
			version:  "v1.2.3",
			info:     moduleInfo("(devel)"),
			ok:       true,
			want:     "1.2.3",
			wantRead: false,
		},
		{
			name:     "module version when the linker did not set one",
			version:  version.Default,
			info:     moduleInfo("v0.1.0"),
			ok:       true,
			want:     "0.1.0",
			wantRead: true,
		},
		{
			name:     "a pre-release tag is a release",
			version:  version.Default,
			info:     moduleInfo("v0.2.0-rc1"),
			ok:       true,
			want:     "0.2.0-rc1",
			wantRead: true,
		},
		{
			name:     "an untagged local pseudo-version is not a release",
			version:  version.Default,
			info:     moduleInfo("v0.0.0-20261208075225-fb77c7983b07"),
			ok:       true,
			want:     version.Default,
			wantRead: true,
		},
		{
			name:     "a local pseudo-version is not a release",
			version:  version.Default,
			info:     moduleInfo("v0.1.1-0.20261208075225-fb77c7983b07+dirty"),
			ok:       true,
			want:     version.Default,
			wantRead: true,
		},
		{
			name:     "a dirty tag is not a release",
			version:  version.Default,
			info:     moduleInfo("v0.1.0+dirty"),
			ok:       true,
			want:     version.Default,
			wantRead: true,
		},
		{
			name:     "devel module falls back to the compiled default",
			version:  version.Default,
			info:     moduleInfo("(devel)"),
			ok:       true,
			want:     version.Default,
			wantRead: true,
		},
		{
			name:     "no build info falls back to the compiled default",
			version:  version.Default,
			info:     nil,
			ok:       false,
			want:     version.Default,
			wantRead: true,
		},
		{
			name:     "an empty module version falls back to the compiled default",
			version:  version.Default,
			info:     moduleInfo(""),
			ok:       true,
			want:     version.Default,
			wantRead: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := stubBuildInfo(t, tc.version, "", "", tc.info, tc.ok)
			if got := version.Resolve().Version; got != tc.want {
				t.Errorf("Resolve().Version = %q, want %q", got, tc.want)
			}
			if read := *calls > 0; read != tc.wantRead {
				t.Errorf("build info read = %v, want %v", read, tc.wantRead)
			}
		})
	}
}

// TestResolveCommitAndDate pass the linker's commit and date through unchanged.
func TestResolveCommitAndDate(t *testing.T) {
	stubBuildInfo(t, "0.1.0", "abc1234", "2026-12-08T10:00:00Z", moduleInfo("(devel)"), true)
	info := version.Resolve()
	if info.Version != "0.1.0" || info.Commit != "abc1234" || info.Date != "2026-12-08T10:00:00Z" {
		t.Errorf("Resolve() = %+v, want the linker's identity", info)
	}
}
