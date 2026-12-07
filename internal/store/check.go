package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Check returns every problem the store has: the files that did not load, the layout rules, the
// task and dependency rules, the managed blocks and the group states. Findings are sorted by
// path, then message, so that the output is the same on every run. An empty result means the
// store is valid, which is what `atm check` exits 0 on.
func (s *Store) Check() []Finding {
	var out []Finding
	out = append(out, s.Findings...)
	out = append(out, s.checkLayout()...)
	out = append(out, s.checkTasks()...)
	out = append(out, s.checkBlocks()...)
	out = append(out, s.checkGroups()...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Msg < out[j].Msg
	})
	return out
}

// checkLayout checks the project root and that every directory below it is a group.
func (s *Store) checkLayout() []Finding {
	var out []Finding
	index := filepath.Join(s.Dir, "index.md")
	if _, err := os.Stat(index); errors.Is(err, fs.ErrNotExist) {
		out = append(out, Finding{Path: index, Msg: "missing; run atm init"})
	}
	if s.Root != nil && s.Root.Kind != "project" {
		out = append(out, Finding{Path: s.Root.Path, Msg: fmt.Sprintf("kind %q; want %q", s.Root.Kind, "project")})
	}

	walkErr := filepath.WalkDir(s.Dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() || path == s.Dir {
			return nil
		}
		if _, statErr := os.Stat(filepath.Join(path, "index.md")); errors.Is(statErr, fs.ErrNotExist) {
			out = append(out, Finding{
				Path: filepath.Join(path, "index.md"),
				Msg:  "missing; every directory under .tasks is a group",
			})
		}
		if !isSlug(d.Name()) {
			out = append(out, Finding{Path: path, Msg: fmt.Sprintf("group directory %q is not a slug", d.Name())})
		}
		return nil
	})
	if walkErr != nil {
		out = append(out, Finding{Path: s.Dir, Msg: walkErr.Error()})
	}
	return out
}

// checkTasks checks duplicate ids and the dependencies. An id that differs from its file name is
// already a load finding, because ParseTask refuses it.
func (s *Store) checkTasks() []Finding {
	var out []Finding
	ids := make(map[string]int, len(s.Tasks))
	for _, t := range s.Tasks {
		ids[t.ID]++
	}
	for _, t := range s.Tasks {
		if ids[t.ID] > 1 {
			out = append(out, Finding{Path: t.Path, Msg: fmt.Sprintf("duplicate id %q", t.ID)})
		}
		if t.Status == StatusDone {
			// A verdict recorded before the evidence exists is the same half-done state as a
			// group closed over unchecked exit criteria, so the gate is the same.
			if n := uncheckedBoxes(t.Body, "Acceptance"); n > 0 {
				out = append(out, Finding{Path: t.Path, Msg: fmt.Sprintf("done with %d unchecked %s", n, plural(n, "acceptance criterion", "acceptance criteria"))})
			}
		}
		for _, dep := range t.Deps {
			switch {
			case dep == t.ID:
				out = append(out, Finding{Path: t.Path, Msg: "self-dependency"})
			case s.Task(dep) == nil:
				out = append(out, Finding{Path: t.Path, Msg: fmt.Sprintf("dependency %q does not exist", dep)})
			}
		}
	}
	return append(out, s.checkCycles()...)
}

// checkCycles reports every dependency cycle once, on the file of the cycle's first id.
func (s *Store) checkCycles() []Finding {
	const (
		unvisited = 0
		onStack   = 1
		done      = 2
	)
	state := make(map[string]int, len(s.Tasks))
	var stack []string
	seen := make(map[string]bool)
	var out []Finding

	var visit func(t *Task)
	visit = func(t *Task) {
		state[t.ID] = onStack
		stack = append(stack, t.ID)
		for _, dep := range t.Deps {
			if dep == t.ID || s.Task(dep) == nil {
				continue
			}
			switch state[dep] {
			case unvisited:
				visit(s.Task(dep))
			case onStack:
				cycle := canonicalCycle(stack[indexOf(stack, dep):])
				key := strings.Join(cycle, " -> ")
				if seen[key] {
					continue
				}
				seen[key] = true
				path := t.Path
				if first := s.Task(cycle[0]); first != nil {
					path = first.Path
				}
				out = append(out, Finding{Path: path, Msg: "dependency cycle: " + key + " -> " + cycle[0]})
			}
		}
		stack = stack[:len(stack)-1]
		state[t.ID] = done
	}
	for _, t := range s.Tasks {
		if state[t.ID] == unvisited {
			visit(t)
		}
	}
	return out
}

// indexOf returns the position of want in stack, or 0 when it is absent.
func indexOf(stack []string, want string) int {
	for i, id := range stack {
		if id == want {
			return i
		}
	}
	return 0
}

// canonicalCycle rotates a cycle so that it starts at its smallest id, so that the same cycle
// found from another task renders the same way.
func canonicalCycle(cycle []string) []string {
	first := 0
	for i, id := range cycle {
		if id < cycle[first] {
			first = i
		}
	}
	out := make([]string, 0, len(cycle))
	out = append(out, cycle[first:]...)
	return append(out, cycle[:first]...)
}

// checkBlocks reports a managed block that is missing or does not match the store. Only the
// blocks the group should carry are checked: an empty table is not required, but one that is
// there has to be current.
func (s *Store) checkBlocks() []Finding {
	var out []Finding
	groups := append(append([]*Group{}, s.Groups...), s.Root)
	for _, g := range groups {
		if g == nil {
			continue
		}
		blocks, err := s.blocks(g.Dir, g.Body)
		if err != nil {
			out = append(out, Finding{Path: g.Path, Msg: err.Error()})
			continue
		}
		eol := "\n"
		if g.crlf {
			eol = "\r\n"
		}
		for _, b := range blocks {
			start, end, ok, err := blockSpan(g.Body, b.kind)
			switch {
			case err != nil:
				out = append(out, Finding{Path: g.Path, Msg: err.Error()})
			case !ok:
				out = append(out, Finding{Path: g.Path, Msg: "missing managed block " + openMarker(b.kind)})
			case g.Body[start:end] != withLineEnding(b.text, eol):
				out = append(out, Finding{Path: g.Path, Msg: "stale managed block " + openMarker(b.kind) + "; run atm index"})
			}
		}
	}
	return out
}

// checkGroups applies the group rules: a done group must satisfy what closing it requires, and
// a group that is neither done nor dropped and has no open task is reported as ready for
// review. The project root is exempt, and a group with no tasks is silent.
func (s *Store) checkGroups() []Finding {
	var out []Finding
	ready := make(map[*Group]bool)
	for _, g := range s.GroupsReadyForReview() {
		ready[g] = true
	}
	for _, g := range s.Groups {
		switch g.Status {
		case GroupDone:
			for _, msg := range s.CloseBlockers(g) {
				out = append(out, Finding{Path: g.Path, Msg: msg})
			}
		case GroupDropped:
			continue
		default:
			if ready[g] {
				out = append(out, Finding{Path: g.Path, Msg: "no open tasks; ready for review or close"})
			}
		}
	}
	return out
}

// CloseBlockers returns the reasons the group cannot be closed, in the order they are checked:
// open tasks, then the exit review, then the exit criteria (a missing section is a blocker of its
// own, because a review has to verify something). An empty result means the group is closeable.
// `group close` and the group rules of Check share it, so the two can never disagree.
func (s *Store) CloseBlockers(g *Group) []string {
	var out []string
	var open []string
	for _, t := range s.TasksIn(g.Dir) {
		switch t.Status {
		case StatusTodo, StatusDoing, StatusReview, StatusBlocked:
			open = append(open, t.ID)
		}
	}
	if len(open) > 0 {
		out = append(out, fmt.Sprintf("%d %s open (%s)", len(open), plural(len(open), "task", "tasks"), strings.Join(open, ", ")))
	}
	switch review := s.newestExitReview(g); {
	case review == nil:
		out = append(out, fmt.Sprintf("no exit review; run atm group review %s", g.Name))
	case review.Status != StatusDone:
		out = append(out, fmt.Sprintf("newest exit review %s is %s", review.ID, review.Status))
	}
	criteria, unchecked, found := criteriaSection(g.Body)
	switch {
	case !found:
		out = append(out, "no exit criteria; nothing to verify")
	case unchecked > 0:
		out = append(out, fmt.Sprintf("%d %s unchecked", unchecked, plural(unchecked, "exit criterion", "exit criteria")))
	case len(criteria) == 0:
		out = append(out, "no exit criteria; nothing to verify")
	}
	return out
}

// plural picks the singular or the plural word for n.
func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// hasOpenTask reports whether any task is todo, doing, in review or blocked.
func hasOpenTask(tasks []*Task) bool {
	for _, t := range tasks {
		switch t.Status {
		case StatusTodo, StatusDoing, StatusReview, StatusBlocked:
			return true
		}
	}
	return false
}

// newestExitReview returns the group's exit review with the highest number, or nil when it has
// none.
func (s *Store) newestExitReview(g *Group) *Task {
	var newest *Task
	highest := 0
	for _, t := range s.TasksIn(g.Dir) {
		n, ok := exitReviewNumber(t.ID, g.Dir)
		if ok && n > highest {
			newest, highest = t, n
		}
	}
	return newest
}

// exitReviewNumber reports whether id names an exit review of the group in dir and which one:
// the plain "<group>-exit-review" is the first, "<group>-exit-review-N" the N-th. The prefix is
// the group's directory, so nested groups cannot share review ids.
func exitReviewNumber(id, dir string) (int, bool) {
	prefix := exitReviewPrefix(dir)
	if id == prefix {
		return 1, true
	}
	rest, ok := strings.CutPrefix(id, prefix+"-")
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(rest)
	if err != nil || n < 1 {
		return 0, false
	}
	return n, true
}

// criteriaSection scans the "## Exit criteria" heading, matched case-insensitively, once: the
// text of every checkbox below it, how many are unchecked, and whether the heading is there at
// all. The section ends at the next level-1 or level-2 heading, and boxes in a fenced code block
// do not count.
func criteriaSection(body string) (criteria []string, unchecked int, found bool) {
	return boxesSection(body, "Exit criteria")
}

// uncheckedBoxes counts the unchecked boxes of one level-2 section; a body without the section
// has none unchecked.
func uncheckedBoxes(body, title string) int {
	_, unchecked, _ := boxesSection(body, title)
	return unchecked
}

// boxesSection scans one level-2 heading, matched case-insensitively, once: the text of every
// checkbox below it, how many are unchecked, and whether the heading is there at all. The section
// ends at the next level-1 or level-2 heading, and boxes in a fenced code block do not count.
func boxesSection(body, title string) (boxes []string, unchecked int, found bool) {
	in, fence := false, ""
	last := -1
	for _, line := range strings.Split(lfBody(body), "\n") {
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
		if level, text, ok := heading(trimmed); ok {
			if level == 2 && strings.EqualFold(text, title) {
				in, found = true, true
				continue
			}
			if in && level <= 2 {
				in = false
			}
			continue
		}
		if !in {
			continue
		}
		if text, checked, ok := boxText(trimmed); ok {
			boxes = append(boxes, text)
			last = len(boxes) - 1
			if !checked {
				unchecked++
			}
			continue
		}
		// An indented line under a box continues it: the index wraps long criteria, and a
		// truncated copy cannot be verified. A blank line or a paragraph at the margin ends it.
		if trimmed == "" {
			last = -1
			continue
		}
		if last >= 0 && line != trimmed {
			boxes[last] += " " + trimmed
		}
	}
	return boxes, unchecked, found
}

// heading splits a Markdown heading line into its level and trimmed text.
func heading(line string) (level int, text string, ok bool) {
	for level < len(line) && line[level] == '#' {
		level++
	}
	if level == 0 || level >= len(line) || line[level] != ' ' {
		return 0, "", false
	}
	return level, strings.TrimSpace(line[level:]), true
}

// boxText reads a task-list item: its text after the mark, whether it is checked, and whether the
// line is one. `- [x]` and `- [X]` are the same checked box.
func boxText(line string) (text string, checked, ok bool) {
	if len(line) < 5 || !strings.ContainsRune("-*+", rune(line[0])) || line[1] != ' ' || line[2] != '[' || line[4] != ']' {
		return "", false, false
	}
	switch line[3] {
	case ' ':
		return strings.TrimSpace(line[5:]), false, true
	case 'x', 'X':
		return strings.TrimSpace(line[5:]), true, true
	}
	return "", false, false
}
