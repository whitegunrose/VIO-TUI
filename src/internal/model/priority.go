package model

import (
	"slices"
	"sort"
	"strings"
	"time"
)

// Priority levels (US-22). Empty means no priority: the default, which
// sorts last. Tasks and assignments use the same levels so both lists
// sort the same way.
const (
	PriorityLow    = "low"
	PriorityMedium = "medium"
	PriorityHigh   = "high"
)

// Priorities are the levels in the order forms list them: none first.
var Priorities = []string{"", PriorityLow, PriorityMedium, PriorityHigh}

// MaxEstimateMinutes caps an assignment's time estimate at 999 hours.
const MaxEstimateMinutes = 999 * 60

// NormalizePriority turns a stored priority into a level, ignoring case
// and spaces ("High" is "high"). Anything else is no priority.
func NormalizePriority(p string) string {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case PriorityHigh:
		return PriorityHigh
	case PriorityMedium, "med":
		return PriorityMedium
	case PriorityLow:
		return PriorityLow
	}
	return ""
}

// PriorityRank orders priorities: high 3, medium 2, low 1, none 0.
func PriorityRank(p string) int {
	switch NormalizePriority(p) {
	case PriorityHigh:
		return 3
	case PriorityMedium:
		return 2
	case PriorityLow:
		return 1
	}
	return 0
}

// Empty reports whether the entry holds nothing the user entered.
func (m AssignmentMeta) Empty() bool {
	return NormalizePriority(m.Priority) == "" && !m.Started && m.EstimateMinutes <= 0 && strings.TrimSpace(m.Note) == ""
}

// Meta is the user's fields for an assignment, or a zero entry.
func (d *AppData) Meta(id string) AssignmentMeta {
	return d.AssignmentMeta[id]
}

// SetMeta stores the user's fields for an assignment, or removes the
// entry when m holds nothing. The assignment is on screen, so any orphan
// stamp is cleared.
func (d *AppData) SetMeta(id string, m AssignmentMeta) {
	m.OrphanedAt = nil
	if m.Empty() {
		delete(d.AssignmentMeta, id)
		if len(d.AssignmentMeta) == 0 {
			d.AssignmentMeta = nil
		}
		return
	}
	if d.AssignmentMeta == nil {
		d.AssignmentMeta = map[string]AssignmentMeta{}
	}
	d.AssignmentMeta[id] = m
}

// DeleteAssignment removes Assignments[i] and the user's fields for it.
func (d *AppData) DeleteAssignment(i int) {
	if i < 0 || i >= len(d.Assignments) {
		return
	}
	id := d.Assignments[i].ID
	d.Assignments = slices.Delete(d.Assignments, i, i+1)
	if slices.IndexFunc(d.Assignments, func(a Assignment) bool { return a.ID == id }) < 0 {
		d.SetMeta(id, AssignmentMeta{})
	}
}

// AssignmentGroups splits the assignments into the Assignments page's
// groups, as indexes into Assignments: ones that need attention (missing
// or past due), upcoming ones (including undated), and submitted ones.
// Inside each group they sort by priority (high, medium, low, none), then
// by due date: oldest first, except submitted ones newest first; undated
// last. Ties go by name and ID, so the order doesn't depend on the order
// assignments are saved in.
func (d *AppData) AssignmentGroups(now time.Time) (attention, upcoming, done []int) {
	for i, a := range d.Assignments {
		switch {
		case a.Done():
			done = append(done, i)
		case a.NeedsAttention(now):
			attention = append(attention, i)
		default:
			upcoming = append(upcoming, i)
		}
	}
	d.sortAssignments(attention, false)
	d.sortAssignments(upcoming, false)
	d.sortAssignments(done, true)
	return attention, upcoming, done
}

func (d *AppData) sortAssignments(idx []int, newestFirst bool) {
	sort.SliceStable(idx, func(x, y int) bool {
		a, b := d.Assignments[idx[x]], d.Assignments[idx[y]]
		if ra, rb := PriorityRank(d.Meta(a.ID).Priority), PriorityRank(d.Meta(b.ID).Priority); ra != rb {
			return ra > rb
		}
		switch {
		case a.DueAt == nil && b.DueAt != nil:
			return false
		case a.DueAt != nil && b.DueAt == nil:
			return true
		case a.DueAt != nil && !a.DueAt.Equal(*b.DueAt):
			if newestFirst {
				return a.DueAt.After(*b.DueAt)
			}
			return a.DueAt.Before(*b.DueAt)
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.ID < b.ID
	})
}
