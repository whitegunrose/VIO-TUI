package model

import (
	"reflect"
	"testing"
	"time"
)

// Example tests for the Tasks page (US-46). Laws B8 and B9 are in
// fuzz_test.go.

func TestBucketTasksUS46(t *testing.T) {
	la := useLA(t)
	// Tuesday Dec 15 2026, 4:03 PM
	now := time.Date(2026, 12, 15, 16, 3, 0, 0, la)
	at := func(month time.Month, day, hour int) *time.Time {
		v := time.Date(2026, month, day, hour, 0, 0, 0, la)
		return &v
	}
	yesterday := now.Add(-24 * time.Hour)
	tomorrow := time.Date(2026, 12, 16, 9, 0, 0, 0, la)
	d := AppData{
		Courses: []Course{{ID: "c440", Code: "COMP 440"}, {ID: "g112", Code: "GEOL 112"}},
		Tasks: []Task{
			{ID: "t1", Title: "Study for final", CourseID: "c440", Status: "in_progress", DueAt: at(12, 17, 9)},
			{ID: "t2", Title: "Gym", Cadence: CadenceDaily, Status: "in_progress"},
			{ID: "t3", Title: "Lab report", CourseID: "g112", Status: "overdue", DueAt: at(12, 14, 23)},
			{ID: "t4", Title: "Read ahead", CourseID: "g112", Status: "in_progress", DueAt: at(12, 30, 9)},
			{ID: "t5", Title: "Laundry", Status: "in_progress", DueAt: at(12, 16, 9), SnoozeUntil: &tomorrow},
			{ID: "t6", Title: "Water plants", Cadence: CadenceWeekly, Status: "in_progress", LastDone: &yesterday},
			{ID: "t7", Title: "Zine idea", Status: "in_progress"},
			{ID: "t8", Title: "App idea", CourseID: "c440", Status: "in_progress"},
			{ID: "t9", Title: "Old quiz", CourseID: "c440", Status: "complete", DueAt: at(12, 1, 9)},
			{ID: "t10", Title: "Undated done", Status: "complete"},
			{ID: "t11", Title: "Lost course", CourseID: "gone", Status: "in_progress", DueAt: at(12, 16, 9)},
		},
	}

	ids := func(items []NowItem) []string {
		var out []string
		for _, it := range items {
			out = append(out, it.ID)
		}
		return out
	}
	want := map[TaskBucket][]string{
		// Overdue first, then by due date; the undated daily task last
		BucketNow: {"t3", "t11", "t1", "t2"},
		// Snoozed, done this week and due after the 7-day window
		BucketLater: {"t5", "t4", "t6"},
		// Undated one-off tasks, by title
		BucketBrainDump: {"t8", "t7"},
		// Done one-off tasks, dated before undated
		BucketArchive: {"t9", "t10"},
	}
	for _, b := range Buckets {
		if got := ids(d.BucketTasks(b, now)); !reflect.DeepEqual(got, want[b]) {
			t.Errorf("BucketTasks(%s) = %v, want %v", b, got, want[b])
		}
	}

	// Grouped by course: course order, "no course" last, due order inside
	type row struct {
		course int
		id     string
	}
	var got []row
	for _, g := range d.GroupByCourse(d.BucketTasks(BucketNow, now)) {
		for _, it := range g.Items {
			got = append(got, row{g.CourseIndex, it.ID})
		}
	}
	wantRows := []row{{0, "t1"}, {1, "t3"}, {-1, "t11"}, {-1, "t2"}}
	if !reflect.DeepEqual(got, wantRows) {
		t.Errorf("Now grouped by course = %v, want %v", got, wantRows)
	}
}

func TestBucketTasksEmptyUS46(t *testing.T) {
	la := useLA(t)
	now := time.Date(2026, 12, 15, 16, 3, 0, 0, la)
	var d AppData
	for _, b := range Buckets {
		if items := d.BucketTasks(b, now); len(items) != 0 {
			t.Errorf("BucketTasks(%s) on no tasks = %+v, want empty", b, items)
		}
	}
	if groups := d.GroupByCourse(nil); len(groups) != 0 {
		t.Errorf("GroupByCourse(nil) = %+v, want empty", groups)
	}
}

// The Tasks page cycles Now, Later, Brain Dump, Archive with Tab.
func TestBucketsOrderUS46(t *testing.T) {
	want := []TaskBucket{BucketNow, BucketLater, BucketBrainDump, BucketArchive}
	if !reflect.DeepEqual(Buckets, want) {
		t.Fatalf("Buckets = %v, want %v", Buckets, want)
	}
}
