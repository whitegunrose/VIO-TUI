package model

import (
	"testing"
	"time"
)

// x on a daily or weekly task records the done time and moves it out of
// Now; on a one-off task it toggles complete as before (US-39).
func TestCheckOffUS39(t *testing.T) {
	la := useLA(t)
	now := time.Date(2026, 12, 16, 15, 0, 0, 0, la) // Wednesday 3 PM
	past := time.Date(2026, 12, 10, 9, 0, 0, 0, la)
	future := time.Date(2026, 12, 18, 9, 0, 0, 0, la)

	daily := Task{Cadence: CadenceDaily, Status: TaskInProgress}
	CheckOff(&daily, now)
	if daily.LastDone == nil || !daily.LastDone.Equal(now) {
		t.Errorf("daily LastDone = %v, want %v", daily.LastDone, now)
	}
	if daily.Status != TaskInProgress {
		t.Errorf("daily status changed to %q", daily.Status)
	}
	if got := Bucket(daily, now); got != BucketLater {
		t.Errorf("daily after x: %q, want later", got)
	}

	weekly := Task{Cadence: " Weekly ", Status: TaskInProgress}
	CheckOff(&weekly, now)
	if weekly.LastDone == nil || weekly.Status != TaskInProgress {
		t.Errorf("weekly after x: %+v", weekly)
	}

	open := Task{Status: TaskInProgress, DueAt: &future}
	CheckOff(&open, now)
	if open.Status != TaskComplete || open.LastDone != nil {
		t.Errorf("one-off after x: %+v, want complete with no LastDone", open)
	}
	CheckOff(&open, now)
	if open.Status != TaskInProgress {
		t.Errorf("one-off after second x: %q, want in progress", open.Status)
	}

	late := Task{Status: TaskComplete, DueAt: &past}
	CheckOff(&late, now)
	if late.Status != TaskOverdue {
		t.Errorf("reopened past-due one-off: %q, want overdue", late.Status)
	}
}

// u clears this period's check-off only (US-39).
func TestUndoDoneUS39(t *testing.T) {
	la := useLA(t)
	now := time.Date(2026, 12, 16, 15, 0, 0, 0, la) // Wednesday
	yesterday := time.Date(2026, 12, 15, 22, 0, 0, 0, la)
	monday := time.Date(2026, 12, 14, 8, 0, 0, 0, la)

	daily := Task{Cadence: CadenceDaily}
	CheckOff(&daily, now)
	if !UndoDone(&daily, now) || daily.LastDone != nil {
		t.Errorf("undo of today's check-off: %+v", daily)
	}
	if got := Bucket(daily, now); got != BucketNow {
		t.Errorf("daily after u: %q, want now", got)
	}

	old := Task{Cadence: CadenceDaily, LastDone: &yesterday}
	if UndoDone(&old, now) || old.LastDone == nil {
		t.Error("u cleared a check-off from yesterday")
	}

	weekly := Task{Cadence: CadenceWeekly, LastDone: &monday}
	if !UndoDone(&weekly, now) || Bucket(weekly, now) != BucketNow {
		t.Errorf("u on a weekly task done Monday: %+v", weekly)
	}

	oneOff := Task{Status: TaskComplete, LastDone: &now}
	if UndoDone(&oneOff, now) || oneOff.LastDone == nil {
		t.Error("u changed a one-off task")
	}
}

// z snoozes until tomorrow's midnight; z again un-snoozes (US-39).
func TestToggleSnoozeUS39(t *testing.T) {
	la := useLA(t)
	now := time.Date(2026, 12, 16, 15, 0, 0, 0, la)
	soon := time.Date(2026, 12, 17, 9, 0, 0, 0, la)
	tomorrow := time.Date(2026, 12, 17, 0, 0, 0, 0, la)

	task := Task{Status: TaskInProgress, DueAt: &soon}
	if !ToggleSnooze(&task, now) {
		t.Fatal("first z didn't snooze")
	}
	if task.SnoozeUntil == nil || !task.SnoozeUntil.Equal(tomorrow) {
		t.Errorf("SnoozeUntil = %v, want %v", task.SnoozeUntil, tomorrow)
	}
	if got := Bucket(task, now); got != BucketLater {
		t.Errorf("snoozed: %q, want later", got)
	}
	if got := Bucket(task, tomorrow); got != BucketNow {
		t.Errorf("snoozed, next day: %q, want now", got)
	}
	if ToggleSnooze(&task, now) || task.SnoozeUntil != nil {
		t.Errorf("second z didn't un-snooze: %+v", task)
	}
	if got := Bucket(task, now); got != BucketNow {
		t.Errorf("un-snoozed: %q, want now", got)
	}

	// A snooze that has run out counts as not snoozed: z snoozes again
	stale := time.Date(2026, 12, 10, 0, 0, 0, 0, la)
	task.SnoozeUntil = &stale
	if !ToggleSnooze(&task, now) || !task.SnoozeUntil.Equal(tomorrow) {
		t.Errorf("z on an expired snooze: %v", task.SnoozeUntil)
	}
}

// Daily and weekly tasks always read as in progress: they reset instead of
// finishing or falling behind (US-39).
func TestTaskStatusUS39(t *testing.T) {
	la := useLA(t)
	now := time.Date(2026, 12, 16, 15, 0, 0, 0, la)
	past := time.Date(2026, 12, 10, 9, 0, 0, 0, la)
	future := time.Date(2026, 12, 20, 9, 0, 0, 0, la)
	for _, c := range []struct {
		name string
		task Task
		want string
	}{
		{"one-off open", Task{Status: TaskInProgress, DueAt: &future}, TaskInProgress},
		{"one-off undated", Task{Status: TaskInProgress}, TaskInProgress},
		{"one-off past due", Task{Status: TaskInProgress, DueAt: &past}, TaskOverdue},
		{"one-off complete", Task{Status: " Complete ", DueAt: &past}, TaskComplete},
		{"daily past due", Task{Cadence: CadenceDaily, Status: TaskOverdue, DueAt: &past}, TaskInProgress},
		{"weekly marked complete", Task{Cadence: CadenceWeekly, Status: TaskComplete}, TaskInProgress},
	} {
		if got := TaskStatus(c.task, now); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestNormalizeCadenceUS39(t *testing.T) {
	for in, want := range map[string]string{
		"daily": CadenceDaily, " DAILY ": CadenceDaily, "weekly": CadenceWeekly, "Weekly": CadenceWeekly,
		"": "", "one-off": "", "monthly": "", "day": "",
	} {
		if got := NormalizeCadence(in); got != want {
			t.Errorf("NormalizeCadence(%q) = %q, want %q", in, got, want)
		}
	}
}

// Laws B4 and B5 on the DST weekends: a day is 23 or 25 hours long, and the
// reset still lands at local midnight (daily) or Monday midnight (weekly).
func TestRepeatOnDSTChangeDaysUS39(t *testing.T) {
	la := useLA(t)
	for _, c := range []struct {
		name          string
		doneAt        time.Time
		dailyBack     time.Time // first instant a daily task is in Now again
		weeklyBack    time.Time // next Monday midnight
		sundayEvening time.Time // weekly task still done here
	}{
		{
			name:          "spring forward",
			doneAt:        time.Date(2027, 3, 14, 0, 30, 0, 0, la), // Sunday, before 2 AM jumps to 3 AM
			dailyBack:     time.Date(2027, 3, 15, 0, 0, 0, 0, la),
			weeklyBack:    time.Date(2027, 3, 15, 0, 0, 0, 0, la),
			sundayEvening: time.Date(2027, 3, 14, 23, 59, 0, 0, la),
		},
		{
			name:          "fall back",
			doneAt:        time.Date(2027, 11, 7, 1, 30, 0, 0, la), // Sunday, 1 AM hour happens twice
			dailyBack:     time.Date(2027, 11, 8, 0, 0, 0, 0, la),
			weeklyBack:    time.Date(2027, 11, 8, 0, 0, 0, 0, la),
			sundayEvening: time.Date(2027, 11, 7, 23, 59, 0, 0, la),
		},
		{
			name:          "Saturday before spring forward",
			doneAt:        time.Date(2027, 3, 13, 23, 30, 0, 0, la),
			dailyBack:     time.Date(2027, 3, 14, 0, 0, 0, 0, la),
			weeklyBack:    time.Date(2027, 3, 15, 0, 0, 0, 0, la),
			sundayEvening: time.Date(2027, 3, 14, 23, 59, 0, 0, la),
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			daily := Task{Cadence: CadenceDaily}
			CheckOff(&daily, c.doneAt)
			if got := Bucket(daily, c.dailyBack.Add(-time.Minute)); got == BucketNow {
				t.Errorf("daily in Now a minute before midnight")
			}
			if got := Bucket(daily, c.dailyBack); got != BucketNow {
				t.Errorf("daily at midnight: %q, want now", got)
			}

			weekly := Task{Cadence: CadenceWeekly}
			CheckOff(&weekly, c.doneAt)
			if got := Bucket(weekly, c.sundayEvening); got == BucketNow {
				t.Errorf("weekly in Now on Sunday evening")
			}
			if got := Bucket(weekly, c.weeklyBack); got != BucketNow {
				t.Errorf("weekly on Monday midnight: %q, want now", got)
			}

			task := Task{Cadence: CadenceDaily}
			ToggleSnooze(&task, c.doneAt)
			if !task.SnoozeUntil.Equal(c.dailyBack) {
				t.Errorf("snooze until %v, want %v", task.SnoozeUntil, c.dailyBack)
			}
		})
	}
}
