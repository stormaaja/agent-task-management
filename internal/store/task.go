// Package store reads and writes the .tasks tree: task files, group indexes and the managed
// blocks inside them.
package store

import (
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Status is a task's lifecycle state. The allowed values are fixed; transitions are not
// enforced.
type Status string

const (
	StatusTodo    Status = "todo"
	StatusDoing   Status = "doing"
	StatusReview  Status = "review"
	StatusBlocked Status = "blocked"
	StatusDone    Status = "done"
	StatusDropped Status = "dropped"
)

// statuses is the allowed set, in the order a task normally walks through it.
var statuses = []Status{StatusTodo, StatusDoing, StatusReview, StatusBlocked, StatusDone, StatusDropped}

func (s Status) Valid() bool {
	for _, v := range statuses {
		if s == v {
			return true
		}
	}
	return false
}

// Priority is 1 (high), 2 (normal, the default) or 3 (low).
const (
	PriorityHigh   = 1
	PriorityNormal = 2
	PriorityLow    = 3
)

// CheckPriority reports whether p is a priority the store accepts.
func CheckPriority(p int) bool {
	return p >= PriorityHigh && p <= PriorityLow
}

// Task is one task file. The group is not written to the file: it is the task's directory.
type Task struct {
	ID       string
	Title    string
	Status   Status
	Priority int
	Tags     []string
	Deps     []string
	Created  time.Time
	Updated  time.Time
	Body     string
	// Path is the file the task was read from; empty for a task that was never written.
	Path string
	// crlf records that the file used CRLF line endings, so that Render keeps them. A task that
	// was never read renders with LF.
	crlf bool
	// Group is the directory the task sits in, relative to .tasks and slash separated. The
	// store sets it while loading; the file never stores it.
	Group string
	// extra holds frontmatter keys this package does not know, raw and in their original
	// order, so that a rewrite keeps them.
	extra []rawField
}

// rawField is one frontmatter entry: the key, the value on the key's line (including the space
// after the colon) and any continuation lines, all verbatim.
type rawField struct {
	key   string
	value string
	extra []string
}

// ParseTask parses one task file. path names the file: its base name without ".md" is the task
// id and must equal the frontmatter id. Errors name the file.
func ParseTask(path string, src []byte) (*Task, error) {
	task, err := parseTask(path, src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return task, nil
}

func parseTask(path string, src []byte) (*Task, error) {
	fm, body, err := splitFrontmatter(src)
	if err != nil {
		return nil, err
	}
	fields, err := parseFields(fm)
	if err != nil {
		return nil, err
	}

	task := &Task{
		Status:   StatusTodo,
		Priority: PriorityNormal,
		Body:     body,
		Path:     path,
		crlf:     lineEnding(src) == "\r\n",
	}
	seen := make(map[string]bool, len(fields))
	var haveCreated, haveUpdated bool
	for _, f := range fields {
		if seen[f.key] {
			return nil, fmt.Errorf("duplicate key %q", f.key)
		}
		seen[f.key] = true

		switch f.key {
		case "id":
			if task.ID, err = f.scalar(); err != nil {
				return nil, err
			}
		case "title":
			if task.Title, err = f.scalar(); err != nil {
				return nil, err
			}
		case "status":
			var v string
			if v, err = f.scalar(); err != nil {
				return nil, err
			}
			task.Status = Status(v)
		case "priority":
			var v string
			if v, err = f.scalar(); err != nil {
				return nil, err
			}
			p, convErr := strconv.Atoi(v)
			if convErr != nil || !CheckPriority(p) {
				return nil, fmt.Errorf("priority: invalid value %q", v)
			}
			task.Priority = p
		case "tags":
			if task.Tags, err = f.list(); err != nil {
				return nil, err
			}
		case "deps":
			if task.Deps, err = f.list(); err != nil {
				return nil, err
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
				task.Created, haveCreated = ts.UTC(), true
			} else {
				task.Updated, haveUpdated = ts.UTC(), true
			}
		default:
			task.extra = append(task.extra, f)
		}
	}

	if task.ID == "" {
		return nil, fmt.Errorf("id: missing")
	}
	fileID := strings.TrimSuffix(filepath.Base(path), ".md")
	if task.ID != fileID {
		return nil, fmt.Errorf("id: %q does not match the file name %q", task.ID, fileID)
	}
	if task.Title == "" {
		return nil, fmt.Errorf("title: missing")
	}
	if !task.Status.Valid() {
		return nil, fmt.Errorf("status: invalid value %q", string(task.Status))
	}
	if !CheckPriority(task.Priority) {
		return nil, fmt.Errorf("priority: invalid value %d", task.Priority)
	}
	if !haveCreated {
		return nil, fmt.Errorf("created: missing")
	}
	if !haveUpdated {
		return nil, fmt.Errorf("updated: missing")
	}

	task.Tags = NormalizeTags(task.Tags)
	task.Deps = normalizeList(task.Deps)
	return task, nil
}

// Render writes the task back in canonical form: the known fields in their documented order,
// then the preserved unknown fields, then the body. The document keeps the line ending of the
// file it was read from — a CRLF file stays CRLF — and a body with mixed endings is normalised
// to it. A task that was never read is written with LF.
func (t *Task) Render() []byte {
	status, priority := t.Status, t.Priority
	if status == "" {
		status = StatusTodo
	}
	if priority == 0 {
		priority = PriorityNormal
	}

	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "id: %s\n", yamlScalar(t.ID))
	fmt.Fprintf(&b, "title: %s\n", yamlScalar(t.Title))
	fmt.Fprintf(&b, "status: %s\n", status)
	fmt.Fprintf(&b, "priority: %d\n", priority)
	fmt.Fprintf(&b, "tags: %s\n", yamlList(NormalizeTags(t.Tags)))
	fmt.Fprintf(&b, "deps: %s\n", yamlList(normalizeList(t.Deps)))
	fmt.Fprintf(&b, "created: %s\n", t.Created.UTC().Format(time.RFC3339Nano))
	fmt.Fprintf(&b, "updated: %s\n", t.Updated.UTC().Format(time.RFC3339Nano))
	for _, f := range t.extra {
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
	b.WriteString(lfBody(t.Body))
	eol := "\n"
	if t.crlf {
		eol = "\r\n"
	}
	return []byte(withLineEnding(b.String(), eol))
}

// splitFrontmatter cuts the leading --- block from the document. The body is everything after
// the closing delimiter line, byte for byte. Both LF and CRLF line endings are accepted; the
// body keeps the ones it has.
func splitFrontmatter(src []byte) (fm []byte, body string, err error) {
	s := string(src)
	open := "---\n"
	if strings.HasPrefix(s, "---\r\n") {
		open = "---\r\n"
	}
	if !strings.HasPrefix(s, open) {
		return nil, "", fmt.Errorf("missing frontmatter: the file must start with \"---\"")
	}
	rest := s[len(open):]
	for pos := 0; pos <= len(rest); {
		line, next := rest[pos:], len(rest)
		if nl := strings.IndexByte(rest[pos:], '\n'); nl >= 0 {
			line, next = rest[pos:pos+nl], pos+nl+1
		}
		if strings.TrimSuffix(line, "\r") == "---" {
			return []byte(rest[:pos]), rest[next:], nil
		}
		if next == len(rest) && next == pos {
			break
		}
		pos = next
	}
	return nil, "", fmt.Errorf("unterminated frontmatter: no closing \"---\"")
}

// parseFields reads the frontmatter block into ordered raw fields. A line is a continuation of
// the previous field when it is indented or starts with "-". A CRLF frontmatter is read like
// an LF one; the canonical form writes LF.
func parseFields(fm []byte) ([]rawField, error) {
	lines := strings.Split(string(fm), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}

	var fields []rawField
	for i, line := range lines {
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "-") {
			if len(fields) == 0 {
				return nil, fmt.Errorf("line %d: indented value without a key", i+1)
			}
			fields[len(fields)-1].extra = append(fields[len(fields)-1].extra, line)
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("line %d: expected \"key: value\", got %q", i+1, line)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return nil, fmt.Errorf("line %d: empty key", i+1)
		}
		if !validKey(key) {
			return nil, fmt.Errorf("line %d: invalid key %q", i+1, key)
		}
		fields = append(fields, rawField{key: key, value: strings.TrimRight(value, " \t")})
	}
	return fields, nil
}

func validKey(key string) bool {
	for _, r := range key {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

// scalar returns the field's value as one string. A continuation line means the field is not a
// scalar.
func (f rawField) scalar() (string, error) {
	if len(f.extra) > 0 {
		return "", fmt.Errorf("%s: expected a single value, got a block", f.key)
	}
	v, err := unquote(strings.TrimSpace(f.value))
	if err != nil {
		return "", fmt.Errorf("%s: %w", f.key, err)
	}
	return v, nil
}

// list returns the field's value as a list: either inline ([a, b]) or as block items (- a).
func (f rawField) list() ([]string, error) {
	if len(f.extra) > 0 {
		return f.blockList()
	}

	v := strings.TrimSpace(f.value)
	if v == "" || v == "[]" {
		return nil, nil
	}
	if len(v) < 2 || v[0] != '[' || v[len(v)-1] != ']' {
		return nil, fmt.Errorf("%s: expected a list, got %q", f.key, v)
	}
	inner := strings.TrimSpace(v[1 : len(v)-1])
	if inner == "" {
		return nil, nil
	}
	items := make([]string, 0, strings.Count(inner, ",")+1)
	parts, err := splitInlineList(inner)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", f.key, err)
	}
	for _, part := range parts {
		item, err := unquote(strings.TrimSpace(part))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.key, err)
		}
		if item == "" {
			return nil, fmt.Errorf("%s: empty list item", f.key)
		}
		items = append(items, item)
	}
	return items, nil
}

// splitInlineList splits on commas that are not inside a quoted item, so that a value
// containing a comma survives the round trip.
func splitInlineList(s string) ([]string, error) {
	var parts []string
	var cur strings.Builder
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			cur.WriteByte(c)
			if c == '\\' && quote == '"' && i+1 < len(s) {
				i++
				cur.WriteByte(s[i])
				continue
			}
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
			cur.WriteByte(c)
		case c == ',':
			parts = append(parts, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("unbalanced quotes in list")
	}
	return append(parts, cur.String()), nil
}

// blockList reads the "- item" form. It refuses a field that carries both forms, because the
// inline part would be dropped without a trace.
func (f rawField) blockList() ([]string, error) {
	if strings.TrimSpace(f.value) != "" {
		return nil, fmt.Errorf("%s: expected either an inline list or block items, got both", f.key)
	}
	items := make([]string, 0, len(f.extra))
	for _, line := range f.extra {
		item, ok := strings.CutPrefix(strings.TrimSpace(line), "-")
		if !ok {
			return nil, fmt.Errorf("%s: expected a list item, got %q", f.key, line)
		}
		v, err := unquote(strings.TrimSpace(item))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.key, err)
		}
		if v == "" {
			return nil, fmt.Errorf("%s: empty list item", f.key)
		}
		items = append(items, v)
	}
	return items, nil
}

// unquote removes the quotes from a quoted scalar and returns a plain one unchanged.
func unquote(s string) (string, error) {
	if len(s) < 2 {
		return s, nil
	}
	switch s[0] {
	case '"':
		if s[len(s)-1] != '"' {
			return "", fmt.Errorf("unbalanced quotes in %q", s)
		}
		v, err := strconv.Unquote(s)
		if err != nil {
			return "", fmt.Errorf("invalid quoted value %q", s)
		}
		return v, nil
	case '\'':
		if s[len(s)-1] != '\'' {
			return "", fmt.Errorf("unbalanced quotes in %q", s)
		}
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'"), nil
	}
	return s, nil
}

// yamlScalar renders a value as a bare scalar, quoting it only when a bare value would not read
// back as the same string.
func yamlScalar(s string) string {
	if !needsQuotes(s) {
		return s
	}
	return strconv.Quote(s)
}

// needsQuotes applies to a scalar that sits alone on its line. A comma, an apostrophe or a colon
// without a space is not a reason to quote it: only a leading character that starts another
// YAML construct, an embedded quote, a colon-space, a comment marker or surrounding space is.
func needsQuotes(s string) bool {
	if s == "" || strings.TrimSpace(s) != s {
		return true
	}
	if strings.ContainsAny(s, "\"\n\t[]{}") {
		return true
	}
	if strings.Contains(s, ": ") || strings.Contains(s, " #") || strings.HasSuffix(s, ":") {
		return true
	}
	return strings.ContainsRune("-?:#&*!|>%@`'", rune(s[0]))
}

// needsItemQuotes applies to an item inside an inline list, where a comma, a quote or a bracket
// would end the item early.
func needsItemQuotes(s string) bool {
	return needsQuotes(s) || strings.ContainsAny(s, ",'\"")
}

func yamlList(items []string) string {
	if len(items) == 0 {
		return "[]"
	}
	parts := make([]string, len(items))
	for i, item := range items {
		if needsItemQuotes(item) {
			parts[i] = strconv.Quote(item)
			continue
		}
		parts[i] = item
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// NormalizeTags lowercases, trims, deduplicates and sorts tags. It is applied on parse and on
// write, so the stored form is canonical either way.
func NormalizeTags(tags []string) []string {
	seen := make(map[string]bool, len(tags))
	out := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" || seen[tag] {
			continue
		}
		seen[tag] = true
		out = append(out, tag)
	}
	sort.Strings(out)
	if len(out) == 0 {
		return nil
	}
	return out
}

// AddAndRemove applies an add and a remove list to list, keeping its order: the removed items
// go, the added items append when they are not there already. It is what the add/remove flags
// of `update` and the MCP tool share.
func AddAndRemove(list, add, remove []string) []string {
	out := make([]string, 0, len(list)+len(add))
	for _, item := range list {
		if !containsFold(remove, item) {
			out = append(out, item)
		}
	}
	for _, item := range add {
		if !containsFold(out, item) {
			out = append(out, item)
		}
	}
	return out
}

// containsFold reports whether list holds item, case-insensitively, so a tag is not added twice
// under two spellings.
func containsFold(list []string, item string) bool {
	for _, have := range list {
		if strings.EqualFold(have, item) {
			return true
		}
	}
	return false
}

// normalizeList trims and deduplicates, keeping the first occurrence's order.
func normalizeList(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Slug turns a title into a file-name-safe id: lowercase ASCII letters, digits and single
// dashes, at most 60 characters, no leading or trailing dash.
func Slug(s string) string {
	const maxLen = 60

	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.TrimRight(b.String(), "-")
	if len(out) > maxLen {
		out = strings.TrimRight(out[:maxLen], "-")
	}
	return out
}
