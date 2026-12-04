package store

import (
	"fmt"
	"os"
	"path/filepath"
)

// Env carries the three inputs the store resolution needs, so that the process environment and
// the current directory stay outside the store.
type Env struct {
	// Dir is the --dir flag. Relative paths resolve against WorkDir.
	Dir string
	// EnvDir is ATM_DIR. It is used only when Dir is empty.
	EnvDir string
	// WorkDir is the directory the command runs in; the CLI passes the process working
	// directory.
	WorkDir string
}

// Resolve returns the .tasks directory a command should use. The order is the one documented
// in usage §2: the flag, ATM_DIR, the nearest existing .tasks up to the git root, .tasks at the
// git root, and finally .tasks in the working directory. The returned path is absolute and
// cleaned; it need not exist.
func Resolve(env Env) (string, error) {
	if env.WorkDir == "" {
		return "", fmt.Errorf("resolve: no working directory")
	}
	work, err := filepath.Abs(env.WorkDir)
	if err != nil {
		return "", fmt.Errorf("resolve: %w", err)
	}

	for _, dir := range []string{env.Dir, env.EnvDir} {
		if dir == "" {
			continue
		}
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(work, dir)
		}
		return filepath.Clean(dir), nil
	}

	root := gitRoot(work)
	limit := root
	if limit == "" {
		limit = string(filepath.Separator)
	}
	for dir := work; ; dir = filepath.Dir(dir) {
		candidate := filepath.Join(dir, ".tasks")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, nil
		}
		if dir == limit || dir == filepath.Dir(dir) {
			break
		}
	}

	if root != "" {
		return filepath.Join(root, ".tasks"), nil
	}
	return filepath.Join(work, ".tasks"), nil
}

// gitRoot returns the nearest directory at or above dir that holds a .git entry, or "" when
// there is none.
func gitRoot(dir string) string {
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return d
		}
		if d == filepath.Dir(d) {
			return ""
		}
	}
}
