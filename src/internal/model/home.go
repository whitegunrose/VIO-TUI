package model

import (
	"sort"
	"time"
)

// The Home page (US-41) is built from the functions in this file: the Now
// list of tasks and assignments, the Today strip (next class, next due)
// and the counts shown when there is nothing to do.

// assignmentLookBackDays is how far back a missed assignment still shows
// in Now: anything due since midnight 14 days ago. Older ones are only
// counted (OlderMissed) and listed on the Assignments page.
const assignmentLookBackDays = 14

// NowItem is one row of the Now list or the Today strip: a task or an
// assignment. Index points into AppData.Tasks or AppData.Assignments,
// matching Kind; CourseIndex is the item's course in Courses, or -1.
type NowItem struct {
	Kind        string // ItemTask or ItemAssignment
	Index       int
	CourseIndex int
	ID          string
	Title       string
	DueAt       *time.Time
}

// NowGroup is the Now list items of one course. CourseIndex is -1 for
// tasks with no course (or a course that no longer exists).
type NowGroup struct {
	CourseIndex int
	Items       []NowItem
}

// AssignmentInNowWindow reports whether an assignment belongs in the Now
// list: not submitted, and due between midnight 14 days ago and the end
// of the 7th day ahead, in local calendar days. An undated assignment is
// never in it.
func AssignmentInNowWindow(a Assignment, now time.Time) bool {
	if a.Done() || a.DueAt == nil {
		return false
	}
	from, until := nowWindow(now)
	return !a.DueAt.Before(from) && a.DueAt.Before(until)
}

// nowWindow is the Now list's assignment window: from midnight 14 days
// ago up to (not including) midnight after the 7th day ahead.
func nowWindow(now time.Time) (from, until time.Time) {
	today := localDayStart(now)
	return today.AddDate(0, 0, -assignmentLookBackDays), today.AddDate(0, 0, nowWindowDays+1)
}

// NowList is the Home page's hero: every task whose bucket is Now plus
// every assignment in the Now window, grouped by course in course order,
// with "no course" last. Inside a group items are ordered by due date
// (oldest first, undated last), then title, kind and ID, so the order
// doesn't depend on the order things are saved in. Empty groups are left
// out.
func (d *AppData) NowList(now time.Time) []NowGroup {
	courseIndex := d.courseIndexes()
	var items []NowItem
	for i, t := range d.Tasks {
		if Bucket(t, now) != BucketNow {
			continue
		}
		items = append(items, NowItem{
			Kind: ItemTask, Index: i, CourseIndex: lookupCourse(courseIndex, t.CourseID),
			ID: t.ID, Title: t.Title, DueAt: t.DueAt,
		})
	}
	for i, a := range d.Assignments {
		if !AssignmentInNowWindow(a, now) {
			continue
		}
		items = append(items, NowItem{
			Kind: ItemAssignment, Index: i, CourseIndex: lookupCourse(courseIndex, a.CourseID),
			ID: a.ID, Title: a.Name, DueAt: a.DueAt,
		})
	}

	noCourse := len(d.Courses)
	rank := func(it NowItem) int {
		if it.CourseIndex < 0 {
			return noCourse
		}
		return it.CourseIndex
	}
	sort.SliceStable(items, func(i, j int) bool {
		if ri, rj := rank(items[i]), rank(items[j]); ri != rj {
			return ri < rj
		}
		return nowItemLess(items[i], items[j])
	})

	var groups []NowGroup
	for _, it := range items {
		if n := len(groups); n == 0 || groups[n-1].CourseIndex != it.CourseIndex {
			groups = append(groups, NowGroup{CourseIndex: it.CourseIndex})
		}
		groups[len(groups)-1].Items = append(groups[len(groups)-1].Items, it)
	}
	return groups
}

// nowItemLess orders items by due date (undated last), then title, kind
// and ID.
func nowItemLess(a, b NowItem) bool {
	switch {
	case a.DueAt == nil && b.DueAt != nil:
		return false
	case a.DueAt != nil && b.DueAt == nil:
		return true
	case a.DueAt != nil && !a.DueAt.Equal(*b.DueAt):
		return a.DueAt.Before(*b.DueAt)
	}
	if a.Title != b.Title {
		return a.Title < b.Title
	}
	if a.Kind != b.Kind {
		return a.Kind < b.Kind
	}
	return a.ID < b.ID
}

// OlderMissed counts unsubmitted assignments due before the Now window
// starts. Home shows the number and points to the Assignments page.
func (d *AppData) OlderMissed(now time.Time) int {
	from, _ := nowWindow(now)
	n := 0
	for _, a := range d.Assignments {
		if !a.Done() && a.DueAt != nil && a.DueAt.Before(from) {
			n++
		}
	}
	return n
}

// BucketCounts counts the tasks in each bucket, for Home's empty state.
func (d *AppData) BucketCounts(now time.Time) map[TaskBucket]int {
	counts := map[TaskBucket]int{BucketNow: 0, BucketLater: 0, BucketBrainDump: 0, BucketArchive: 0}
	for _, t := range d.Tasks {
		counts[Bucket(t, now)]++
	}
	return counts
}

// NextClass is the class meeting today that is in progress or starts
// next: the earliest-starting one that hasn't ended. ok is false when no
// class is left today.
func (d *AppData) NextClass(now time.Time) (AgendaItem, bool) {
	for _, it := range d.Agenda(now, false) {
		if it.Kind == ItemClass && it.End.After(now) {
			return it, true
		}
	}
	return AgendaItem{}, false
}

// NextDue is the task or assignment due soonest at or after now that
// isn't done: an unsubmitted assignment, a one-off task not complete, or
// a daily or weekly task not done this period. Ties go by title, kind and
// ID. ok is false when nothing dated is coming up.
func (d *AppData) NextDue(now time.Time) (NowItem, bool) {
	courseIndex := d.courseIndexes()
	var best NowItem
	found := false
	consider := func(it NowItem) {
		if it.DueAt == nil || it.DueAt.Before(now) {
			return
		}
		if !found || nowItemLess(it, best) {
			best, found = it, true
		}
	}
	for i, a := range d.Assignments {
		if a.Done() {
			continue
		}
		consider(NowItem{Kind: ItemAssignment, Index: i, CourseIndex: lookupCourse(courseIndex, a.CourseID), ID: a.ID, Title: a.Name, DueAt: a.DueAt})
	}
	for i, t := range d.Tasks {
		if TaskDone(t, now) {
			continue
		}
		consider(NowItem{Kind: ItemTask, Index: i, CourseIndex: lookupCourse(courseIndex, t.CourseID), ID: t.ID, Title: t.Title, DueAt: t.DueAt})
	}
	return best, found
}

// TaskDone reports whether a task needs no more work right now: a one-off
// task marked complete, or a daily or weekly task done this period.
func TaskDone(t Task, now time.Time) bool {
	if IsRecurring(t) {
		return DoneThisPeriod(t, now)
	}
	return isDone(t.Status)
}

// AssignmentCounts sums up assignments for the School hub: unsubmitted
// ones due from now to the end of the 7th day ahead, ones that need
// attention (missing or past due), and unsubmitted ones with no due date
// that don't need attention.
func (d *AppData) AssignmentCounts(now time.Time) (dueSoon, attention, undated int) {
	_, until := nowWindow(now)
	for _, a := range d.Assignments {
		switch {
		case a.Done():
		case a.NeedsAttention(now):
			attention++
		case a.DueAt == nil:
			undated++
		case !a.DueAt.Before(now) && a.DueAt.Before(until):
			dueSoon++
		}
	}
	return dueSoon, attention, undated
}

// WeeklyMeetings counts class meetings in a week (a Mon/Wed meeting is
// two) and how many courses have at least one meeting time.
func (d *AppData) WeeklyMeetings() (meetings, courses int) {
	for _, c := range d.Courses {
		n := 0
		for _, m := range c.Meetings {
			if _, _, ok := m.Minutes(); ok {
				n += len(m.Days)
			}
		}
		meetings += n
		if n > 0 {
			courses++
		}
	}
	return meetings, courses
}

func (d *AppData) courseIndexes() map[string]int {
	idx := make(map[string]int, len(d.Courses))
	for i, c := range d.Courses {
		if _, seen := idx[c.ID]; !seen {
			idx[c.ID] = i
		}
	}
	return idx
}

func lookupCourse(idx map[string]int, id string) int {
	if id == "" {
		return -1
	}
	if i, ok := idx[id]; ok {
		return i
	}
	return -1
}
