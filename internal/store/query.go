package store

import (
	"errors"
	"sort"
	"strings"
)

// ErrEmptyTag is what FilterTags returns for an empty tag.
var ErrEmptyTag = errors.New("empty tag")

// FilterTags normalises a tag filter: lowercase and trimmed, and an empty tag is refused
// because a filter that matches nothing is a mistake, not a query. Writing a task drops an empty
// tag instead — see NormalizeTags — because there it means the field was left blank.
func FilterTags(tags []string) ([]string, error) {
	if len(tags) == 0 {
		return nil, nil
	}
	out := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" {
			return nil, ErrEmptyTag
		}
		out = append(out, tag)
	}
	return out, nil
}

// Query is the filter that list, search and next share: the groups and fields a task must
// match. The zero value matches every task.
type Query struct {
	// Group is a group directory, and ByGroup says whether it is a filter at all: the project
	// root is "" and so is "every group", which is why the two cannot be one field.
	Group    string
	ByGroup  bool
	Statuses []Status
	Tags     []string
	Priority int
}

// Matches reports whether t passes the filter.
func (q Query) Matches(t *Task) bool {
	if t == nil {
		return false
	}
	if q.ByGroup && t.Group != q.Group {
		return false
	}
	if len(q.Statuses) > 0 && !hasStatus(q.Statuses, t.Status) {
		return false
	}
	for _, tag := range q.Tags {
		if !hasTag(t, tag) {
			return false
		}
	}
	if q.Priority != 0 && t.Priority != q.Priority {
		return false
	}
	return true
}

// matchesTags reports whether t carries every tag: the tag half of Matches on its own, for the
// hints, which have no status or priority to match.
func matchesTags(t *Task, tags []string) bool {
	for _, tag := range tags {
		if !hasTag(t, tag) {
			return false
		}
	}
	return true
}

// Query returns the tasks that pass the filter, by group order then id: the order the list
// command prints and the MCP tool returns.
func (s *Store) Query(q Query) []*Task {
	ranks := s.groupRanks()
	out := make([]*Task, 0, len(s.Tasks))
	for _, t := range s.Tasks {
		if q.Matches(t) {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := rankIn(ranks, out[i]), rankIn(ranks, out[j])
		if ri != rj {
			return ri < rj
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Search returns the tasks that pass the filter and carry every keyword, best match first. A
// keyword adds 5 for a title hit, 4 for a tag hit and 1 for a body hit; ties go to the most
// recently updated task, then the id.
func (s *Store) Search(q Query, keywords []string) []*Task {
	type hit struct {
		task  *Task
		score int
	}
	var hits []hit
	for _, t := range s.Tasks {
		if !q.Matches(t) {
			continue
		}
		if score, ok := scoreTask(t, keywords); ok {
			hits = append(hits, hit{task: t, score: score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if a.score != b.score {
			return a.score > b.score
		}
		if !a.task.Updated.Equal(b.task.Updated) {
			return a.task.Updated.After(b.task.Updated)
		}
		return a.task.ID < b.task.ID
	})

	out := make([]*Task, len(hits))
	for i, h := range hits {
		out[i] = h.task
	}
	return out
}

// scoreTask reports whether every keyword is in the task and how strongly it matches.
func scoreTask(t *Task, keywords []string) (int, bool) {
	title := strings.ToLower(t.Title)
	body := strings.ToLower(t.Body)
	tags := make([]string, len(t.Tags))
	for i, tag := range t.Tags {
		tags[i] = strings.ToLower(tag)
	}

	score := 0
	for _, keyword := range keywords {
		k := strings.ToLower(keyword)
		hit := false
		if strings.Contains(title, k) {
			score += 5
			hit = true
		}
		for _, tag := range tags {
			if strings.Contains(tag, k) {
				score += 4
				hit = true
				break
			}
		}
		if strings.Contains(body, k) {
			score += 1
			hit = true
		}
		if !hit {
			return 0, false
		}
	}
	return score, true
}

// Ready reports whether a task is todo and every dependency exists and is done.
func (s *Store) Ready(t *Task) bool {
	if t == nil || t.Status != StatusTodo {
		return false
	}
	for _, dep := range t.Deps {
		d := s.Task(dep)
		if d == nil || d.Status != StatusDone {
			return false
		}
	}
	return true
}

// Next returns the ready tasks that pass the filter, by priority, then group order, then id,
// limited to limit when it is positive.
func (s *Store) Next(q Query, limit int) []*Task {
	ranks := s.groupRanks()
	out := make([]*Task, 0, len(s.Tasks))
	for _, t := range s.Tasks {
		if q.Matches(t) && s.Ready(t) {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Priority != b.Priority {
			return a.Priority < b.Priority
		}
		ri, rj := rankIn(ranks, a), rankIn(ranks, b)
		if ri != rj {
			return ri < rj
		}
		return a.ID < b.ID
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// TasksInReview returns the tasks waiting for a verdict, by priority, then group order, then id.
// They are open but not ready, so `next` names them in a hint instead of offering them as work.
func (s *Store) TasksInReview() []*Task {
	ranks := s.groupRanks()
	out := make([]*Task, 0)
	for _, t := range s.Tasks {
		if t.Status == StatusReview {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Priority != b.Priority {
			return a.Priority < b.Priority
		}
		if ri, rj := rankIn(ranks, a), rankIn(ranks, b); ri != rj {
			return ri < rj
		}
		return a.ID < b.ID
	})
	return out
}

// GroupsReadyForReview returns the groups that have tasks, no open task, and are neither done
// nor dropped: the ones whose next step is an exit review. The check rules and the `next` hints
// both read it, so the two cannot disagree.
func (s *Store) GroupsReadyForReview() []*Group {
	var out []*Group
	for _, g := range s.Groups {
		if g.Status == GroupDone || g.Status == GroupDropped {
			continue
		}
		tasks := s.TasksIn(g.Dir)
		if len(tasks) > 0 && !hasOpenTask(tasks) {
			out = append(out, g)
		}
	}
	return out
}

// Hint kinds: the two things `next` cannot offer, because neither is ready work — a group whose
// next step is its exit review, and a task waiting for a verdict.
const (
	HintGroupReview = "group-review"
	HintTaskReview  = "task-review"
)

// Hint is one next step `next` cannot list. It carries the facts, not a sentence: the CLI and the
// MCP tool word it for their own caller, and a hint never enters the ready list.
//
// A group gets its exit review when it has tasks and no open task; a task waits for a verdict
// when it is in review. Both are open work in the store, and neither is work to offer.
type Hint struct {
	Kind  string
	Group string // group directory
	ID    string // task id; empty for HintGroupReview
}

// Hints returns what `next` cannot offer, narrowed the way the ready list is: --group to that
// group, --tag to the tasks carrying it. A tag narrows only the task hints — a group carries no
// tags, and its hint is about the group. First the groups ready for their exit review, then the
// tasks waiting for a verdict. The order is the CLI's, which prints group hints first.
func (s *Store) Hints(q Query) []Hint {
	out := make([]Hint, 0)
	for _, g := range s.GroupsReadyForReview() {
		if q.ByGroup && g.Dir != q.Group {
			continue
		}
		out = append(out, Hint{Kind: HintGroupReview, Group: g.Dir})
	}
	for _, t := range s.TasksInReview() {
		if q.ByGroup && t.Group != q.Group {
			continue
		}
		if !matchesTags(t, q.Tags) {
			continue
		}
		out = append(out, Hint{Kind: HintTaskReview, Group: t.Group, ID: t.ID})
	}
	return out
}

// hasStatus reports whether the list carries status.
func hasStatus(statuses []Status, status Status) bool {
	for _, want := range statuses {
		if want == status {
			return true
		}
	}
	return false
}

// hasTag reports whether the task carries tag.
func hasTag(t *Task, tag string) bool {
	for _, have := range t.Tags {
		if have == tag {
			return true
		}
	}
	return false
}

// groupRanks numbers the groups in the order the store sorts them; root tasks come first.
func (s *Store) groupRanks() map[string]int {
	ranks := make(map[string]int, len(s.Groups)+1)
	ranks[""] = 0
	for i, g := range s.Groups {
		ranks[g.Dir] = i + 1
	}
	return ranks
}

// rankIn is the position of a task's group; a task in a directory that is not a group comes
// last.
func rankIn(ranks map[string]int, t *Task) int {
	if r, ok := ranks[t.Group]; ok {
		return r
	}
	return len(ranks)
}
