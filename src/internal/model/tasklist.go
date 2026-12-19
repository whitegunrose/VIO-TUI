package model

import (
	"sort"
	"time"
)

// The Tasks page (US-46) shows one bucket at a time, ordered by due date
// or grouped by course. Both come from the functions in this file.

// Buckets are the four task buckets in the order the Tasks page cycles
// through them with Tab.
var Buckets = []TaskBucket{BucketNow, BucketLater, BucketBrainDump, BucketArchive}

// BucketTasks is every task whose bucket is b at now, ordered by
// priority (high, medium, low, none), then due date (oldest first,
// undated last), then title and ID, so the order doesn't depend on the
// order tasks are saved in (US-22).
func (d *AppData) BucketTasks(b TaskBucket, now time.Time) []NowItem {
	courseIndex := d.courseIndexes()
	var items []NowItem
	for i, t := range d.Tasks {
		if Bucket(t, now) != b {
			continue
		}
		items = append(items, NowItem{
			Kind: ItemTask, Index: i, CourseIndex: lookupCourse(courseIndex, t.CourseID),
			ID: t.ID, Title: t.Title, DueAt: t.DueAt, Priority: t.Priority,
		})
	}
	sort.SliceStable(items, func(i, j int) bool { return PriorityItemLess(items[i], items[j]) })
	return items
}

// PriorityItemLess orders items by priority (high first, none last), then
// by due date (undated last), title, kind and ID.
func PriorityItemLess(a, b NowItem) bool {
	if ra, rb := PriorityRank(a.Priority), PriorityRank(b.Priority); ra != rb {
		return ra > rb
	}
	return nowItemLess(a, b)
}

// GroupByCourse splits items into one group per course, in course order
// with "no course" (CourseIndex -1) last. Items keep their order inside
// a group, and empty groups are left out.
func (d *AppData) GroupByCourse(items []NowItem) []NowGroup {
	noCourse := len(d.Courses)
	rank := func(it NowItem) int {
		if it.CourseIndex < 0 || it.CourseIndex >= noCourse {
			return noCourse
		}
		return it.CourseIndex
	}
	sorted := append([]NowItem(nil), items...)
	sort.SliceStable(sorted, func(i, j int) bool { return rank(sorted[i]) < rank(sorted[j]) })

	var groups []NowGroup
	for _, it := range sorted {
		ci := rank(it)
		if ci == noCourse {
			ci = -1
		}
		if n := len(groups); n == 0 || groups[n-1].CourseIndex != ci {
			groups = append(groups, NowGroup{CourseIndex: ci})
		}
		groups[len(groups)-1].Items = append(groups[len(groups)-1].Items, it)
	}
	return groups
}
