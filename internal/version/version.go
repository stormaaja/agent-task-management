// Package version resolves the build identity of the binary: the version, the commit it was
// cut from and the date it was built. A release sets all three with -ldflags -X; the compiled
// defaults say out loud that a build is a dev build.
package version

import (
	"regexp"
	"runtime/debug"
	"strings"
)

// Default is the version a build that does not know its own version reports.
const Default = "0.1.0-dev"

// The identity, set by the linker:
//
//	go build -ldflags "-X .../internal/version.Version=0.1.0 ..."
//
// Version keeps the compiled default so a plain `go build` says it is a dev build; Commit and
// Date are empty until the linker fills them in.
var (
	Version = Default
	Commit  string
	Date    string
)

// Info is a resolved build identity. Commit and Date are empty when the build does not know
// them; absent is honest, a guessed commit is not.
type Info struct {
	Version string
	Commit  string
	Date    string
}

// ReadBuildInfo is runtime/debug.ReadBuildInfo. It is a variable so a test can stand in for a
// build without spawning one.
var ReadBuildInfo = debug.ReadBuildInfo

// Resolve returns the build identity. The version comes from the linker when it set one, else
// from the module build info when that names a release (a `go install ...@v0.1.0` build passes no
// flags), else from the compiled default. A leading `v` is stripped because the tag carries one
// and the string a binary reports does not.
func Resolve() Info {
	v := strings.TrimPrefix(Version, "v")
	if v == "" || Version == Default {
		if info, ok := ReadBuildInfo(); ok && info != nil {
			moduleVersion := info.Main.Version
			if isReleaseVersion(moduleVersion) {
				v = strings.TrimPrefix(moduleVersion, "v")
			}
		}
	}
	if v == "" {
		v = Default
	}
	return Info{Version: v, Commit: Commit, Date: Date}
}

// pseudoVersion matches the version a local build stamps from git, for example
// v0.1.1-0.20261208075225-fb77c7983b07+dirty. It names a commit, not a release, so the dev
// default is the honest answer.
var pseudoVersion = regexp.MustCompile(`-(0\.)?\d{14}-[0-9a-f]{12}`)

// isReleaseVersion reports whether the module version names a tag rather than a pseudo-version
// or a tag with local modifications: neither of the latter is a release a bug report can trust.
func isReleaseVersion(moduleVersion string) bool {
	if moduleVersion == "" || moduleVersion == "(devel)" || strings.HasSuffix(moduleVersion, "+dirty") {
		return false
	}
	return !pseudoVersion.MatchString(moduleVersion)
}
