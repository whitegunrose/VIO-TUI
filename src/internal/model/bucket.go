package model

import (
	"strings"
	"time"
)

// TaskBucket is where a task shows up: what to do now, what can wait,
// raw captures with no date yet, and finished one-off tasks.
type TaskBucket string

const (
	BucketNow       TaskBucket = "now"
	BucketLater     TaskBucket = "later"
	BucketBrainDump TaskBucket = "brain_dump"
	BucketArchive   TaskBucket = "archive"
)

// Task cadences. Any other value, including empty, means a one-off task.
const (
	CadenceDaily  = "daily"
	CadenceWeekly = "weekly"
)

// nowWindowDays is how far ahead a one-off task's due date pulls it into
// Now: anything due today or in the next 7 days.
const nowWindowDays = 7

// Bucket returns the bucket a task belongs in at the given time. It is
// computed from the task's fields every time and never stored. Days are
// local calendar days, so the answer depends on the instant, not on the
// location now happens to carry. The rules, checked in order:
//
//  1. A done one-off task goes to Archive.
//  2. A task snoozed until a day after today goes to Later.
//  3. A one-off task with no due date goes to Brain Dump.
//  4. A daily or weekly task not yet done this period (today, or this
//     week starting Monday) goes to Now; one already done goes to Later.
//  5. A one-off task that is overdue or due within 7 days goes to Now.
//  6. Any other one-off task goes to Later.
func Bucket(t Task, now time.Time) TaskBucket {
	today := localDayStart(now)
	recurring := isRecurring(t.Cadence)

	if !recurring && isDone(t.Status) {
		return BucketArchive
	}
	if t.SnoozeUntil != nil && !t.SnoozeUntil.Before(today.AddDate(0, 0, 1)) {
		return BucketLater
	}
	if !recurring && t.DueAt == nil {
		return BucketBrainDump
	}
	if recurring {
		periodStart := today
		if strings.EqualFold(strings.TrimSpace(t.Cadence), CadenceWeekly) {
			periodStart = weekStart(today)
		}
		if t.LastDone != nil && !t.LastDone.Before(periodStart) {
			return BucketLater
		}
		return BucketNow
	}
	if t.DueAt.Before(today.AddDate(0, 0, nowWindowDays+1)) {
		return BucketNow
	}
	return BucketLater
}

func isRecurring(cadence string) bool {
	c := strings.ToLower(strings.TrimSpace(cadence))
	return c == CadenceDaily || c == CadenceWeekly
}

func isDone(status string) bool {
	return strings.EqualFold(strings.TrimSpace(status), "complete")
}

// localDayStart is midnight at the start of t's local calendar day.
func localDayStart(t time.Time) time.Time {
	y, m, d := t.In(time.Local).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

// weekStart is midnight on the Monday of day's week (day is a day start).
func weekStart(day time.Time) time.Time {
	back := (int(day.Weekday()) + 6) % 7 // Monday 0 ... Sunday 6
	return day.AddDate(0, 0, -back)
}
