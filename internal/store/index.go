package store

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// GroupStatus is a group's lifecycle state.
type GroupStatus string

const (
	GroupPlanned GroupStatus = "planned"
	GroupActive  GroupStatus = "active"
	GroupDone    GroupStatus = "done"
	GroupDropped GroupStatus = "dropped"
)

// groupStatuses is the allowed set, in the order a group normally walks through it.
var groupStatuses = []GroupStatus{GroupPlanned, GroupActive, GroupDone, GroupDropped}

func (s GroupStatus) Valid() bool {
	for _, v := range groupStatuses {
		if s == v {
			return true
		}
	}
	return false
}

// Group is one index.md: a directory's spec plus its managed blocks. The project root is a
// group with an empty Name.
type Group struct {
	// Name is the directory name; empty for the project root.
	Name string
	// Dir is the directory relative to .tasks, slash separated; empty for the project root.
	// The loader sets it; parsing a file alone leaves it empty.
	Dir string
	// Path is the index.md the group was read from.
	Path string
	// Title is the first H1 in the body, or Name when the body has none.
	Title   string
	Kind    string
	Status  GroupStatus
	Order   int
	Created time.Time
	Updated time.Time
	// Body is everything after the closing frontmatter line, byte for byte, including the
	// hand-written prose and the managed blocks.
	Body string
	// extra holds frontmatter keys this package does not know, raw and in their original
	// order, so that a rewrite keeps them.
	extra []rawField
	// crlf records that the file used CRLF line endings, so that Render keeps them. A group that
	// was never read renders with LF.
	crlf bool
}

// ParseGroupIndex parses one group index. path names the file; the fallback title is its
// directory name. Errors name the file.
func ParseGroupIndex(path string, src []byte) (*Group, error) {
	g, err := parseGroupIndex(path, src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return g, nil
}

func parseGroupIndex(path string, src []byte) (*Group, error) {
	fm, body, err := splitFrontmatter(src)
	if err != nil {
		return nil, err
	}
	fields, err := parseFields(fm)
	if err != nil {
		return nil, err
	}

	g := &Group{
		Name:   dirName(filepath.Dir(path)),
		Path:   path,
		Status: GroupPlanned,
		Body:   body,
		crlf:   lineEnding(src) == "\r\n",
	}
	seen := make(map[string]bool, len(fields))
	var haveCreated, haveUpdated bool
	for _, f := range fields {
		if seen[f.key] {
			return nil, fmt.Errorf("duplicate key %q", f.key)
		}
		seen[f.key] = true

		switch f.key {
		case "kind":
			if g.Kind, err = f.scalar(); err != nil {
				return nil, err
			}
		case "status":
			var v string
			if v, err = f.scalar(); err != nil {
				return nil, err
			}
			g.Status = GroupStatus(v)
		case "order":
			var v string
			if v, err = f.scalar(); err != nil {
				return nil, err
			}
			if g.Order, err = strconv.Atoi(v); err != nil {
				return nil, fmt.Errorf("order: invalid value %q", v)
			}
		case "created", "updated":
			var v string
			if v, err = f.scalar(); err != nil {
				return nil, err
			}
			ts, parseErr := time.Parse(time.RFC3339, v)
			if parseErr != nil {
				return nil, fmt.Errorf("%s: invalid timestamp %q", f.key, v)
			}
			if f.key == "created" {
				g.Created, haveCreated = ts.UTC(), true
			} else {
				g.Updated, haveUpdated = ts.UTC(), true
			}
		default:
			g.extra = append(g.extra, f)
		}
	}

	if g.Kind == "" {
		return nil, fmt.Errorf("kind: missing")
	}
	if !isSlug(g.Kind) {
		return nil, fmt.Errorf("kind: invalid value %q", g.Kind)
	}
	if !g.Status.Valid() {
		return nil, fmt.Errorf("status: invalid value %q", string(g.Status))
	}
	if !haveCreated {
		return nil, fmt.Errorf("created: missing")
	}
	if !haveUpdated {
		return nil, fmt.Errorf("updated: missing")
	}

	g.Title = indexTitle(body, g.Name)
	return g, nil
}

// Render writes the index back in canonical form: the known fields in their documented order,
// the preserved unknown fields, then the body. The document keeps the line ending of the file it
// was read from, and a body with mixed endings is normalised to it. A group that was never read
// is written with LF.
func (g *Group) Render() []byte {
	status := g.Status
	if status == "" {
		status = GroupPlanned
	}

	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "kind: %s\n", yamlScalar(g.Kind))
	fmt.Fprintf(&b, "status: %s\n", status)
	if g.Order != 0 {
		fmt.Fprintf(&b, "order: %d\n", g.Order)
	}
	fmt.Fprintf(&b, "created: %s\n", g.Created.UTC().Format(time.RFC3339Nano))
	fmt.Fprintf(&b, "updated: %s\n", g.Updated.UTC().Format(time.RFC3339Nano))
	for _, f := range g.extra {
		b.WriteString(f.key)
		b.WriteString(":")
		b.WriteString(f.value)
		b.WriteString("\n")
		for _, line := range f.extra {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	b.WriteString("---\n")
	b.WriteString(lfBody(g.Body))
	eol := "\n"
	if g.crlf {
		eol = "\r\n"
	}
	return []byte(withLineEnding(b.String(), eol))
}

// indexTitle returns the first H1 in body that is not inside a fenced code block, or fallback
// when there is none.
func indexTitle(body, fallback string) string {
	var fence string
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") {
			fence = "```"
			continue
		}
		if strings.HasPrefix(trimmed, "~~~") {
			fence = "~~~"
			continue
		}
		if rest, ok := strings.CutPrefix(line, "# "); ok {
			if title := strings.TrimSpace(rest); title != "" {
				return title
			}
		}
	}
	return fallback
}

// indexRetitle replaces the first H1 in body with "# title", keeping everything else, or
// prepends one when the body has none. Fenced code is skipped, as indexTitle skips it.
func indexRetitle(body, title string) string {
	pos := 0
	fence := ""
	for _, raw := range strings.SplitAfter(body, "\n") {
		trimmed := strings.TrimSpace(raw)
		switch {
		case fence != "":
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
		case strings.HasPrefix(trimmed, "```"):
			fence = "```"
		case strings.HasPrefix(trimmed, "~~~"):
			fence = "~~~"
		case strings.HasPrefix(raw, "# "):
			line := "# " + title
			if strings.HasSuffix(raw, "\n") {
				line += "\n"
			}
			return body[:pos] + line + body[pos+len(raw):]
		}
		pos += len(raw)
	}
	return NormalizeBody("# " + title + "\n" + body)
}

// dirName is the last element of dir, or "" when dir names no directory ("" or ".").
func dirName(dir string) string {
	if dir == "" || dir == "." || dir == string(filepath.Separator) {
		return ""
	}
	return filepath.Base(dir)
}

// isSlug reports whether s is already a slug: lowercase ASCII letters, digits and single
// dashes, at most 60 characters, no leading or trailing dash.
func isSlug(s string) bool {
	return s != "" && Slug(s) == s
}
