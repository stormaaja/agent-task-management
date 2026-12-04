package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mkdirAll creates dir and every missing parent.
func mkdirAll(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
}

// writeFile writes data to path, creating the parents.
func writeFile(t *testing.T, path, data string) {
	t.Helper()
	mkdirAll(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestResolve(t *testing.T) {
	tests := []struct {
		name       string
		layout     []string // relative paths to create; a trailing "/" means a directory
		explicit   string   // the --dir flag
		envDir     string   // ATM_DIR
		workDir    string   // relative to the test root
		wantSuffix string   // expected result, relative to the test root
	}{
		{
			name:       "explicit flag wins over the environment",
			layout:     []string{".tasks/", "other/.tasks/"},
			explicit:   "other",
			envDir:     ".tasks",
			workDir:    ".",
			wantSuffix: "other",
		},
		{
			name:       "environment variable when no flag",
			layout:     []string{".tasks/", "env-store/"},
			envDir:     "env-store",
			workDir:    ".",
			wantSuffix: "env-store",
		},
		{
			name:       "absolute flag path",
			layout:     []string{".tasks/"},
			explicit:   "{root}/.tasks",
			workDir:    ".",
			wantSuffix: ".tasks",
		},
		{
			name:       "nearest .tasks wins over the repository root",
			layout:     []string{".git/", ".tasks/", "sub/.tasks/", "sub/deep/"},
			workDir:    "sub/deep",
			wantSuffix: "sub/.tasks",
		},
		{
			name:       "repository root when no nearer store exists",
			layout:     []string{".git/", ".tasks/", "sub/deep/"},
			workDir:    "sub/deep",
			wantSuffix: ".tasks",
		},
		{
			name:       "repository root when the store does not exist yet",
			layout:     []string{".git/", "sub/deep/"},
			workDir:    "sub/deep",
			wantSuffix: ".tasks",
		},
		{
			name:       "a .tasks above the git root is not used",
			layout:     []string{".tasks/", "repo/.git/", "repo/sub/"},
			workDir:    "repo/sub",
			wantSuffix: "repo/.tasks",
		},
		{
			name:       "git worktree file",
			layout:     []string{"repo/.git", "repo/sub/"},
			workDir:    "repo/sub",
			wantSuffix: "repo/.tasks",
		},
		{
			name:       "outside a repository falls back to the current directory",
			layout:     []string{"work/a/b/"},
			workDir:    "work/a/b",
			wantSuffix: "work/a/b/.tasks",
		},
		{
			name:       "outside a repository the search still goes upwards",
			layout:     []string{"work/.tasks/", "work/a/b/"},
			workDir:    "work/a/b",
			wantSuffix: "work/.tasks",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			for _, p := range tt.layout {
				full := filepath.Join(root, p)
				if strings.HasSuffix(p, "/") {
					mkdirAll(t, full)
					continue
				}
				writeFile(t, full, "")
			}
			workDir := filepath.Join(root, tt.workDir)
			mkdirAll(t, workDir)
			// Outside a repository the search runs up to the filesystem root, so a temp tree
			// below a checkout would find that checkout's .tasks instead.
			if tt.explicit == "" && tt.envDir == "" && !hasGit(tt.layout) && gitRoot(root) != "" {
				t.Skip("the temp directory is inside a git repository")
			}

			got, err := Resolve(Env{
				Dir:     expandRoot(root, tt.explicit),
				EnvDir:  expandRoot(root, tt.envDir),
				WorkDir: workDir,
			})
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			want := filepath.Join(root, tt.wantSuffix)
			if got != want {
				t.Errorf("Resolve = %q, want %q", got, want)
			}
		})
	}
}

func hasGit(layout []string) bool {
	for _, p := range layout {
		if filepath.Base(p) == ".git" {
			return true
		}
	}
	return false
}

func expandRoot(root, p string) string {
	if len(p) > 6 && p[:6] == "{root}" {
		return filepath.Join(root, p[6:])
	}
	return p
}

func TestResolveMissingWorkDir(t *testing.T) {
	if _, err := Resolve(Env{}); err == nil {
		t.Fatal("Resolve with no work dir: want an error")
	}
}
