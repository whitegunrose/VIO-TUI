package model

import (
	"reflect"
	"testing"
	"time"
)

// Example tests for priority and the user's assignment fields (US-22).
// Laws M8, B8 and B9 are in fuzz_test.go.

func TestPriorityUS22(t *testing.T) {
	cases := map[string]string{
		"high": PriorityHigh, " High ": PriorityHigh, "MEDIUM": PriorityMedium, "med": PriorityMedium,
		"low": PriorityLow, "": "", "urgent": "", "none": "",
	}
	for in, want := range cases {
		if got := NormalizePriority(in); got != want {
			t.Errorf("NormalizePriority(%q) = %q, want %q", in, got, want)
		}
	}
	if !(PriorityRank(PriorityHigh) > PriorityRank(PriorityMedium) &&
		PriorityRank(PriorityMedium) > PriorityRank(PriorityLow) &&
		PriorityRank(PriorityLow) > PriorityRank("")) {
		t.Error("PriorityRank doesn't order high > medium > low > none")
	}
}

func TestSetMetaUS22(t *testing.T) {
	var d AppData
	stamp := time.Now()
	d.SetMeta("a1", AssignmentMeta{Priority: PriorityHigh, OrphanedAt: &stamp})
	if m := d.Meta("a1"); m.Priority != PriorityHigh || m.OrphanedAt != nil {
		t.Errorf("Meta(a1) = %+v, want high with no orphan stamp", m)
	}
	if m := d.Meta("other"); !m.Empty() {
		t.Errorf("Meta(other) = %+v, want empty", m)
	}
	// Clearing every field removes the entry, and the map with it
	d.SetMeta("a1", AssignmentMeta{Note: "   "})
	if d.AssignmentMeta != nil {
		t.Errorf("AssignmentMeta = %+v, want nil", d.AssignmentMeta)
	}
}

func TestDeleteAssignmentRemovesMetaUS22(t *testing.T) {
	d := AppData{
		Assignments: []Assignment{{ID: "m1", Manual: true}, {ID: "m2", Manual: true}},
		AssignmentMeta: map[string]AssignmentMeta{
			"m1": {Note: "draft"},
			"m2": {Started: true},
		},
	}
	d.DeleteAssignment(0)
	if len(d.Assignments) != 1 || d.Assignments[0].ID != "m2" {
		t.Fatalf("Assignments = %+v", d.Assignments)
	}
	if _, ok := d.AssignmentMeta["m1"]; ok {
		t.Error("the deleted assignment's notes were kept")
	}
	if !d.Meta("m2").Started {
		t.Error("another assignment's notes were removed")
	}
	d.DeleteAssignment(5) // out of range: nothing happens
	if len(d.Assignments) != 1 {
		t.Error("an out-of-range delete removed something")
	}
}

func TestAssignmentGroupsUS22(t *testing.T) {
	la := useLA(t)
	now := time.Date(2026, 12, 15, 16, 3, 0, 0, la)
	at := func(day, hour int) *time.Time {
		v := time.Date(2026, 12, day, hour, 0, 0, 0, la)
		return &v
	}
	d := AppData{
		Assignments: []Assignment{
			{ID: "u1", Name: "Reading", DueAt: at(16, 9)},
			{ID: "u2", Name: "Lab", DueAt: at(20, 9)},
			{ID: "u3", Name: "Essay", DueAt: at(18, 9)},
			{ID: "u4", Name: "Undated"},
			{ID: "u5", Name: "Quiz", DueAt: at(17, 9)},
			{ID: "x1", Name: "Missed", DueAt: at(10, 9), IsMissing: true},
			{ID: "x2", Name: "Past due", DueAt: at(14, 9)},
			{ID: "s1", Name: "Old", DueAt: at(1, 9), HasSubmitted: true},
			{ID: "s2", Name: "Newer", DueAt: at(8, 9), HasSubmitted: true},
		},
		AssignmentMeta: map[string]AssignmentMeta{
			"u2": {Priority: PriorityHigh},
			"u4": {Priority: PriorityMedium},
			"u3": {Priority: PriorityMedium, Started: true}, // started doesn't change the group
			"x2": {Priority: PriorityLow},
		},
	}
	ids := func(idx []int) []string {
		var out []string
		for _, i := range idx {
			out = append(out, d.Assignments[i].ID)
		}
		return out
	}
	attention, upcoming, done := d.AssignmentGroups(now)
	if got, want := ids(attention), []string{"x2", "x1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("attention = %v, want %v", got, want)
	}
	// High, then the two mediums (dated before undated), then none by due date
	if got, want := ids(upcoming), []string{"u2", "u3", "u4", "u1", "u5"}; !reflect.DeepEqual(got, want) {
		t.Errorf("upcoming = %v, want %v", got, want)
	}
	if got, want := ids(done), []string{"s2", "s1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("submitted = %v, want %v (newest first)", got, want)
	}
}

// The Tasks page puts priority first; Home's Now list stays in due-date
// order (law B6).
func TestPriorityOrderTasksNotHomeUS22(t *testing.T) {
	la := useLA(t)
	now := time.Date(2026, 12, 15, 16, 3, 0, 0, la)
	at := func(day int) *time.Time {
		v := time.Date(2026, 12, day, 9, 0, 0, 0, la)
		return &v
	}
	d := AppData{Tasks: []Task{
		{ID: "t1", Title: "Soon", Status: TaskInProgress, DueAt: at(16)},
		{ID: "t2", Title: "Low", Status: TaskInProgress, DueAt: at(17), Priority: PriorityLow},
		{ID: "t3", Title: "High", Status: TaskInProgress, DueAt: at(19), Priority: PriorityHigh},
		{ID: "t4", Title: "Medium idea", Status: TaskInProgress, Priority: PriorityMedium},
		{ID: "t5", Title: "Idea", Status: TaskInProgress},
	}}
	var got []string
	for _, it := range d.BucketTasks(BucketNow, now) {
		got = append(got, it.ID)
	}
	if want := []string{"t3", "t2", "t1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Now bucket = %v, want %v", got, want)
	}
	got = got[:0]
	for _, it := range d.BucketTasks(BucketBrainDump, now) {
		got = append(got, it.ID)
	}
	if want := []string{"t4", "t5"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Brain Dump = %v, want %v", got, want)
	}

	got = got[:0]
	for _, g := range d.NowList(now) {
		for _, it := range g.Items {
			got = append(got, it.ID)
		}
	}
	if want := []string{"t1", "t2", "t3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Now list = %v, want %v (due date only)", got, want)
	}
}
