package model

import (
	"testing"
	"time"
)

// useLA runs a test in America/Los_Angeles so day boundaries and DST
// change days behave as they do for a student there.
func useLA(t *testing.T) *time.Location {
	t.Helper()
	la, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Skipf("time zone not available: %v", err)
	}
	old := time.Local
	time.Local = la
	t.Cleanup(func() { time.Local = old })
	return la
}

func TestBucketRulesUS38(t *testing.T) {
	la := useLA(t)
	// Wednesday Dec 16 2026, 3 PM
	now := time.Date(2026, 12, 16, 15, 0, 0, 0, la)
	at := func(day, hour int) *time.Time {
		v := time.Date(2026, 12, day, hour, 0, 0, 0, la)
		return &v
	}

	cases := []struct {
		name string
		task Task
		want TaskBucket
	}{
		{"done one-off", Task{Status: "complete", DueAt: at(17, 9)}, BucketArchive},
		{"done one-off, any case", Task{Status: " Complete ", DueAt: at(17, 9)}, BucketArchive},
		{"done undated one-off", Task{Status: "complete"}, BucketArchive},
		{"done and snoozed one-off", Task{Status: "complete", SnoozeUntil: at(20, 0)}, BucketArchive},

		{"snoozed until tomorrow", Task{DueAt: at(16, 9), SnoozeUntil: at(17, 0)}, BucketLater},
		{"snoozed until late tomorrow", Task{DueAt: at(16, 9), SnoozeUntil: at(17, 23)}, BucketLater},
		{"snoozed daily", Task{Cadence: CadenceDaily, SnoozeUntil: at(18, 0)}, BucketLater},
		{"snoozed undated", Task{SnoozeUntil: at(17, 0)}, BucketLater},
		{"snooze ending today has passed", Task{DueAt: at(16, 9), SnoozeUntil: at(16, 8)}, BucketNow},
		{"snooze ending later today", Task{DueAt: at(16, 9), SnoozeUntil: at(16, 23)}, BucketNow},

		{"no cadence, no due date", Task{Title: "someday"}, BucketBrainDump},
		{"unknown cadence, no due date", Task{Cadence: "monthly"}, BucketBrainDump},
		{"in progress, no due date", Task{Status: "in_progress"}, BucketBrainDump},

		{"daily never done", Task{Cadence: CadenceDaily}, BucketNow},
		{"daily done yesterday", Task{Cadence: CadenceDaily, LastDone: at(15, 22)}, BucketNow},
		{"daily done this morning", Task{Cadence: CadenceDaily, LastDone: at(16, 7)}, BucketLater},
		{"daily marked complete is still daily", Task{Cadence: CadenceDaily, Status: "complete"}, BucketNow},
		{"daily, any case", Task{Cadence: " Daily ", LastDone: at(15, 22)}, BucketNow},
		{"weekly never done", Task{Cadence: CadenceWeekly}, BucketNow},
		{"weekly done Monday this week", Task{Cadence: CadenceWeekly, LastDone: at(14, 9)}, BucketLater},
		{"weekly done last Sunday", Task{Cadence: CadenceWeekly, LastDone: at(13, 20)}, BucketNow},

		{"overdue one-off", Task{Status: "overdue", DueAt: at(10, 9)}, BucketNow},
		{"due today", Task{DueAt: at(16, 23)}, BucketNow},
		{"due in 7 days, last hour", Task{DueAt: at(23, 23)}, BucketNow},
		{"due in 8 days", Task{DueAt: at(24, 0)}, BucketLater},
		{"due in a month", Task{DueAt: at(31, 12)}, BucketLater},
		{"explicit one-off cadence", Task{Cadence: "one-off", DueAt: at(17, 9)}, BucketNow},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Bucket(c.task, now); got != c.want {
				t.Errorf("Bucket = %q, want %q", got, c.want)
			}
		})
	}
}

// Tasks saved before US-38 have no cadence or snooze: dated ones land in
// Now or Later, undated ones in Brain Dump, with no migration.
func TestBucketExistingTasksNeedNoMigrationUS38(t *testing.T) {
	la := useLA(t)
	now := time.Date(2026, 12, 16, 15, 0, 0, 0, la)
	soon, far := now.Add(24*time.Hour), now.AddDate(0, 1, 0)
	for _, c := range []struct {
		task Task
		want TaskBucket
	}{
		{Task{ID: "a", Status: "in_progress", DueAt: &soon}, BucketNow},
		{Task{ID: "b", Status: "in_progress", DueAt: &far}, BucketLater},
		{Task{ID: "c", Status: "in_progress"}, BucketBrainDump},
		{Task{ID: "d", Status: "complete", DueAt: &soon}, BucketArchive},
	} {
		if got := Bucket(c.task, now); got != c.want {
			t.Errorf("task %s: Bucket = %q, want %q", c.task.ID, got, c.want)
		}
	}
}

// Day boundaries are local calendar days, also on DST change days, where a
// day is 23 or 25 hours long.
func TestBucketOnDSTChangeDaysUS38(t *testing.T) {
	la := useLA(t)
	for _, day := range []time.Time{
		time.Date(2027, 3, 14, 0, 30, 0, 0, la),  // spring forward
		time.Date(2027, 11, 7, 23, 30, 0, 0, la), // fall back
	} {
		y, m, d := day.Date()
		tomorrow := time.Date(y, m, d+1, 0, 0, 0, 0, la)
		lastNow := time.Date(y, m, d+7, 23, 59, 0, 0, la)
		firstLater := time.Date(y, m, d+8, 0, 0, 0, 0, la)
		doneToday := time.Date(y, m, d, 0, 1, 0, 0, la)

		if got := Bucket(Task{DueAt: &lastNow, SnoozeUntil: &tomorrow}, day); got != BucketLater {
			t.Errorf("%s: snoozed until tomorrow: %q, want later", day.Format("Jan 2"), got)
		}
		if got := Bucket(Task{DueAt: &lastNow}, day); got != BucketNow {
			t.Errorf("%s: due end of 7th day: %q, want now", day.Format("Jan 2"), got)
		}
		if got := Bucket(Task{DueAt: &firstLater}, day); got != BucketLater {
			t.Errorf("%s: due start of 8th day: %q, want later", day.Format("Jan 2"), got)
		}
		if got := Bucket(Task{Cadence: CadenceDaily, LastDone: &doneToday}, day); got != BucketLater {
			t.Errorf("%s: daily done today: %q, want later", day.Format("Jan 2"), got)
		}
	}
}
