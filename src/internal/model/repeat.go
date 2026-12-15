package model

import (
	"strings"
	"time"
)

// Task statuses as stored in data.json.
const (
	TaskInProgress = "in_progress"
	TaskOverdue    = "overdue"
	TaskComplete   = "complete"
)

// NormalizeCadence returns CadenceDaily, CadenceWeekly or "" (one-off)
// for any cadence text, ignoring case and surrounding spaces.
func NormalizeCadence(cadence string) string {
	switch strings.ToLower(strings.TrimSpace(cadence)) {
	case CadenceDaily:
		return CadenceDaily
	case CadenceWeekly:
		return CadenceWeekly
	}
	return ""
}

// IsRecurring reports whether a task repeats daily or weekly.
func IsRecurring(t Task) bool {
	return isRecurring(t.Cadence)
}

// DoneThisPeriod reports whether a daily task was done today, or a weekly
// task this week (weeks start Monday). Always false for a one-off task.
func DoneThisPeriod(t Task, now time.Time) bool {
	if !IsRecurring(t) || t.LastDone == nil {
		return false
	}
	return !t.LastDone.Before(periodStart(t, now))
}

// Snoozed reports whether a task is snoozed past today, which keeps it
// out of Now.
func Snoozed(t Task, now time.Time) bool {
	return t.SnoozeUntil != nil && !t.SnoozeUntil.Before(tomorrowStart(now))
}

// TaskStatus is how a task reads on screen at now: TaskComplete,
// TaskOverdue or TaskInProgress. A daily or weekly task is always in
// progress; it resets itself instead of finishing or falling behind.
func TaskStatus(t Task, now time.Time) string {
	if IsRecurring(t) {
		return TaskInProgress
	}
	if isDone(t.Status) {
		return TaskComplete
	}
	if t.DueAt != nil && t.DueAt.Before(now) {
		return TaskOverdue
	}
	return TaskInProgress
}

// CheckOff is the x key. A daily or weekly task records now as its last
// done time, which moves it out of Now until its next period. A one-off
// task toggles between complete and not complete; reopened, it is overdue
// if its due date has passed.
func CheckOff(t *Task, now time.Time) {
	if IsRecurring(*t) {
		done := now
		t.LastDone = &done
		return
	}
	if TaskStatus(*t, now) == TaskComplete {
		t.Status = TaskInProgress
		if t.DueAt != nil && t.DueAt.Before(now) {
			t.Status = TaskOverdue
		}
		return
	}
	t.Status = TaskComplete
}

// UndoDone is the u key: it clears a daily or weekly task's check-off for
// the current period, so the task is back in Now. It reports whether
// there was a check-off to undo.
func UndoDone(t *Task, now time.Time) bool {
	if !DoneThisPeriod(*t, now) {
		return false
	}
	t.LastDone = nil
	return true
}

// ToggleSnooze is the z key: a task that isn't snoozed is snoozed until
// tomorrow (local midnight); a snoozed one is un-snoozed. It reports
// whether the task is snoozed afterwards.
func ToggleSnooze(t *Task, now time.Time) bool {
	if Snoozed(*t, now) {
		t.SnoozeUntil = nil
		return false
	}
	until := tomorrowStart(now)
	t.SnoozeUntil = &until
	return true
}

// periodStart is the start of a recurring task's current period: today for
// a daily task, this week's Monday for a weekly one.
func periodStart(t Task, now time.Time) time.Time {
	today := localDayStart(now)
	if NormalizeCadence(t.Cadence) == CadenceWeekly {
		return weekStart(today)
	}
	return today
}

// tomorrowStart is midnight at the start of the local day after now's.
// AddDate keeps it on a calendar day even when a DST change makes today
// 23 or 25 hours long.
func tomorrowStart(now time.Time) time.Time {
	return localDayStart(now).AddDate(0, 0, 1)
}
