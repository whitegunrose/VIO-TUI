package model

import (
	"reflect"
	"testing"
	"time"
)

// Example tests for the Home page (US-41). Laws B6, B7, M6 and M7 are in
// fuzz_test.go.

func TestAssignmentNowWindowUS41(t *testing.T) {
	la := useLA(t)
	// Tuesday Dec 15 2026, 4:03 PM
	now := time.Date(2026, 12, 15, 16, 3, 0, 0, la)
	at := func(month time.Month, day, hour, min int) *time.Time {
		v := time.Date(2026, month, day, hour, min, 0, 0, la)
		return &v
	}

	cases := []struct {
		name string
		a    Assignment
		want bool
	}{
		{"due tomorrow night", Assignment{DueAt: at(12, 16, 23, 59)}, true},
		{"missed 3 days ago", Assignment{DueAt: at(12, 12, 23, 59), IsMissing: true}, true},
		{"earlier on the 14th day back, before now's clock time", Assignment{DueAt: at(12, 1, 14, 15), IsMissing: true}, true},
		{"midnight 14 days ago", Assignment{DueAt: at(12, 1, 0, 0)}, true},
		{"last minute of the 15th day back", Assignment{DueAt: at(11, 30, 23, 59), IsMissing: true}, false},
		{"end of the 7th day ahead", Assignment{DueAt: at(12, 22, 23, 59)}, true},
		{"midnight after the 7th day ahead", Assignment{DueAt: at(12, 23, 0, 0)}, false},
		{"submitted, due tomorrow", Assignment{DueAt: at(12, 16, 23, 59), HasSubmitted: true}, false},
		{"submitted late, due last week", Assignment{DueAt: at(12, 10, 23, 59), HasSubmitted: true, IsLate: true}, false},
		{"undated", Assignment{}, false},
		{"undated and missing", Assignment{IsMissing: true}, false},
	}
	for _, c := range cases {
		if got := AssignmentInNowWindow(c.a, now); got != c.want {
			t.Errorf("%s: in window = %v, want %v", c.name, got, c.want)
		}
	}
}

// The window's edges are local midnights, also when a daylight-saving
// change falls inside it.
func TestAssignmentNowWindowOnDSTChangesUS41(t *testing.T) {
	la := useLA(t)
	cases := []struct {
		name      string
		now       time.Time
		firstIn   time.Time // midnight 14 days back
		firstOut  time.Time // midnight after the 7th day ahead
		lastIn    time.Time
		lastOutBk time.Time
	}{
		{
			// DST ends Sunday Nov 1 2026, inside the look-back.
			name:      "fall back in the look-back",
			now:       time.Date(2026, 11, 10, 12, 0, 0, 0, la),
			firstIn:   time.Date(2026, 10, 27, 0, 0, 0, 0, la),
			lastOutBk: time.Date(2026, 10, 26, 23, 59, 0, 0, la),
			lastIn:    time.Date(2026, 11, 17, 23, 59, 0, 0, la),
			firstOut:  time.Date(2026, 11, 18, 0, 0, 0, 0, la),
		},
		{
			// DST starts Sunday Mar 14 2027, inside the look-ahead.
			name:      "spring forward in the look-ahead",
			now:       time.Date(2027, 3, 10, 9, 0, 0, 0, la),
			firstIn:   time.Date(2027, 2, 24, 0, 0, 0, 0, la),
			lastOutBk: time.Date(2027, 2, 23, 23, 59, 0, 0, la),
			lastIn:    time.Date(2027, 3, 17, 23, 59, 0, 0, la),
			firstOut:  time.Date(2027, 3, 18, 0, 0, 0, 0, la),
		},
	}
	for _, c := range cases {
		check := func(due time.Time, want bool) {
			t.Helper()
			if got := AssignmentInNowWindow(Assignment{DueAt: &due}, c.now); got != want {
				t.Errorf("%s: due %s in window = %v, want %v", c.name, due.Format("Jan 2 15:04 MST"), got, want)
			}
		}
		check(c.firstIn, true)
		check(c.lastOutBk, false)
		check(c.lastIn, true)
		check(c.firstOut, false)
	}
}

func TestNowListGroupsAndOrderUS41(t *testing.T) {
	la := useLA(t)
	now := time.Date(2026, 12, 15, 16, 3, 0, 0, la)
	at := func(day, hour, min int) *time.Time {
		v := time.Date(2026, 12, day, hour, min, 0, 0, la)
		return &v
	}
	d := AppData{
		Courses: []Course{{ID: "c440", Code: "COMP 440"}, {ID: "c467", Code: "COMP 467"}, {ID: "g112", Code: "GEOL 112"}},
		Assignments: []Assignment{
			{ID: "a1", CourseID: "g112", Name: "The Great Mass Extinctions", DueAt: at(1, 23, 59), IsMissing: true},
			{ID: "a2", CourseID: "c467", Name: `Project 4 "The Crucible"`, DueAt: at(16, 23, 59)},
			{ID: "a3", CourseID: "g112", Name: "Chasing Coral Lab", DueAt: at(1, 14, 15), IsMissing: true},
			{ID: "a4", CourseID: "c440", Name: "Final Integrated Database System", DueAt: at(12, 23, 59)},
			{ID: "a5", CourseID: "c440", Name: "Old quiz", DueAt: at(0, 23, 59), IsMissing: true},
			{ID: "a6", CourseID: "c440", Name: "Submitted", DueAt: at(16, 9, 0), HasSubmitted: true},
			{ID: "a7", CourseID: "c440", Name: "No due date"},
		},
		Tasks: []Task{
			{ID: "t1", Title: "Gym", Cadence: CadenceDaily, Status: "in_progress"},
			{ID: "t2", Title: "Study for final", CourseID: "c440", Status: "in_progress", DueAt: at(16, 9, 0)},
			{ID: "t3", Title: "Brain dump idea", Status: "in_progress"},
			{ID: "t4", Title: "Done already", Status: "complete", DueAt: at(16, 9, 0)},
			{ID: "t5", Title: "Lost course", CourseID: "gone", Status: "in_progress", DueAt: at(14, 9, 0)},
		},
	}

	type row struct{ course, id string }
	var got []row
	for _, g := range d.NowList(now) {
		code := "none"
		if g.CourseIndex >= 0 {
			code = d.Courses[g.CourseIndex].Code
		}
		for _, it := range g.Items {
			got = append(got, row{code, it.ID})
		}
	}
	want := []row{
		{"COMP 440", "a4"}, {"COMP 440", "t2"},
		{"COMP 467", "a2"},
		{"GEOL 112", "a3"}, {"GEOL 112", "a1"},
		{"none", "t5"}, {"none", "t1"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Now list =\n %v\nwant\n %v", got, want)
	}

	if n := d.OlderMissed(now); n != 1 {
		t.Errorf("OlderMissed = %d, want 1 (the quiz due before Dec 1)", n)
	}
	counts := d.BucketCounts(now)
	if counts[BucketNow] != 3 || counts[BucketBrainDump] != 1 || counts[BucketArchive] != 1 || counts[BucketLater] != 0 {
		t.Errorf("BucketCounts = %v", counts)
	}
}

func TestNowListEmptyUS41(t *testing.T) {
	la := useLA(t)
	now := time.Date(2026, 12, 15, 16, 3, 0, 0, la)
	due := time.Date(2026, 11, 8, 23, 59, 0, 0, la)
	d := AppData{Tasks: []Task{
		{ID: "t1", Title: "Get lunch", Status: "complete", DueAt: &due},
		{ID: "t2", Title: "Art night", Status: "complete", DueAt: &due},
	}}
	if groups := d.NowList(now); len(groups) != 0 {
		t.Fatalf("Now list = %+v, want empty", groups)
	}
	if c := d.BucketCounts(now); c[BucketArchive] != 2 || c[BucketNow] != 0 {
		t.Errorf("BucketCounts = %v, want 2 in Archive", c)
	}
}

func TestNextClassUS41(t *testing.T) {
	la := useLA(t)
	d := AppData{Courses: []Course{
		{ID: "g110", Code: "GEOL 110", Meetings: []Meeting{{Days: []string{"Tue", "Thu"}, Start: "08:30", End: "09:45"}}},
		{ID: "c490l", Code: "COMP 490L", Meetings: []Meeting{{Days: []string{"Tue", "Thu"}, Start: "15:30", End: "16:45"}}},
		{ID: "c521", Code: "COMP 521", Meetings: []Meeting{{Days: []string{"Tue", "Thu"}, Start: "18:00", End: "20:15"}}},
		{ID: "c440", Code: "COMP 440", Meetings: []Meeting{{Days: []string{"Mon", "Wed"}, Start: "11:30", End: "12:45"}}},
	}}
	cases := []struct {
		name string
		now  time.Time
		code string // "" when none is left
	}{
		{"before the first class", time.Date(2026, 12, 15, 7, 0, 0, 0, la), "GEOL 110"},
		{"in the middle of a class", time.Date(2026, 12, 15, 16, 3, 0, 0, la), "COMP 490L"},
		{"the minute a class ends", time.Date(2026, 12, 15, 16, 45, 0, 0, la), "COMP 521"},
		{"after the last class", time.Date(2026, 12, 15, 20, 15, 0, 0, la), ""},
		{"a day with no classes", time.Date(2026, 12, 19, 9, 0, 0, 0, la), ""},
	}
	for _, c := range cases {
		it, ok := d.NextClass(c.now)
		got := ""
		if ok {
			got = d.Courses[it.CourseIndex].Code
		}
		if got != c.code {
			t.Errorf("%s: next class %q, want %q", c.name, got, c.code)
		}
	}
}

func TestNextDueUS41(t *testing.T) {
	la := useLA(t)
	now := time.Date(2026, 12, 15, 16, 3, 0, 0, la)
	at := func(day, hour, min int) *time.Time {
		v := time.Date(2026, 12, day, hour, min, 0, 0, la)
		return &v
	}
	d := AppData{
		Assignments: []Assignment{
			{ID: "past", Name: "Missed", DueAt: at(12, 23, 59), IsMissing: true},
			{ID: "sub", Name: "Submitted", DueAt: at(15, 20, 0), HasSubmitted: true},
			{ID: "crucible", Name: `Project 4 "The Crucible"`, DueAt: at(16, 23, 59)},
		},
		Tasks: []Task{
			{ID: "done", Title: "Done task", Status: "complete", DueAt: at(15, 18, 0)},
			{ID: "later", Title: "Later task", Status: "in_progress", DueAt: at(18, 9, 0)},
		},
	}
	it, ok := d.NextDue(now)
	if !ok || it.ID != "crucible" || it.Kind != ItemAssignment {
		t.Fatalf("NextDue = %+v, %v; want the Crucible assignment", it, ok)
	}

	d.Tasks = append(d.Tasks, Task{ID: "soon", Title: "Soon task", Status: "in_progress", DueAt: at(15, 17, 0)})
	if it, ok := d.NextDue(now); !ok || it.ID != "soon" {
		t.Errorf("NextDue = %+v, %v; want the task due at 5 PM", it, ok)
	}

	// Due exactly now still counts.
	d.Tasks = append(d.Tasks, Task{ID: "now", Title: "Right now", Status: "in_progress", DueAt: &now})
	if it, _ := d.NextDue(now); it.ID != "now" {
		t.Errorf("NextDue = %q, want the task due this minute", it.ID)
	}

	if _, ok := (&AppData{}).NextDue(now); ok {
		t.Error("NextDue on empty data reported an item")
	}
}

func TestSchoolHubCountsUS41(t *testing.T) {
	la := useLA(t)
	now := time.Date(2026, 12, 15, 16, 3, 0, 0, la)
	at := func(day int) *time.Time {
		v := time.Date(2026, 12, day, 23, 59, 0, 0, la)
		return &v
	}
	d := AppData{
		Courses: []Course{
			{ID: "a", Meetings: []Meeting{{Days: []string{"Mon", "Wed"}, Start: "11:30", End: "12:45"}}},
			{ID: "b", Meetings: []Meeting{{Days: []string{"Wed"}, Start: "19:00", End: "21:45"}}},
			{ID: "c"},
		},
		Assignments: []Assignment{
			{DueAt: at(16)},                     // due soon
			{DueAt: at(30)},                     // later
			{DueAt: at(12)},                     // overdue
			{DueAt: at(1), IsMissing: true},     // missing
			{},                                  // undated
			{IsMissing: true},                   // undated but missing
			{DueAt: at(16), HasSubmitted: true}, // submitted
		},
	}
	soon, attention, undated := d.AssignmentCounts(now)
	if soon != 1 || attention != 3 || undated != 1 {
		t.Errorf("AssignmentCounts = %d, %d, %d; want 1, 3, 1", soon, attention, undated)
	}
	if m, c := d.WeeklyMeetings(); m != 3 || c != 2 {
		t.Errorf("WeeklyMeetings = %d meetings, %d courses; want 3, 2", m, c)
	}
}
