package model

import (
	"reflect"
	"testing"
	"time"
)

// Fuzz tests check laws: rules that must hold for every input. See
// docs/testing.md. To search for new failing
// inputs: go test -run '^$' -fuzz FuzzParseMeeting -fuzztime 30s ./internal/model

// Law M1: ParseMeeting never panics.
// Law M2: a parsed meeting is valid: at least one day, days in week order
// with no repeats, and an end after its start.
// Law M3: a parsed meeting round-trips: ParseMeeting(m.String()) == m, so the
// meeting editor shows exactly what was saved.
func FuzzParseMeeting(f *testing.F) {
	for _, s := range []string{
		"Tue Thu 10:00 AM - 11:15 AM @ JD 1234", "MW 2:30-3:45pm", "TTh 10-11:15",
		"MWF 9am to 9:50am", "Thursday 13:00-14:15", "Tue 11:30 - 1", "mon, wed 1-2",
		"F 9 to 8", "Xyz 1-2", "", "@", "M 1-2 @ ", "Mon 12-12:01am", "TR 0:00-23:59",
		"Mon Wed 9am to 10:15am @ JD 1600 - Lab", "su sa 7 - 8 @ Gym @ North",
		"T 1-17", // regression, found by fuzzing: end became 29:00
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		m, err := ParseMeeting(s)
		if err != nil {
			return
		}
		if len(m.Days) == 0 {
			t.Fatalf("ParseMeeting(%q) has no days", s)
		}
		last := -1
		for _, d := range m.Days {
			i := dayIndex(d)
			if i <= last {
				t.Fatalf("ParseMeeting(%q) days %v not in week order or repeated", s, m.Days)
			}
			last = i
		}
		if _, _, ok := m.Minutes(); !ok {
			t.Fatalf("ParseMeeting(%q) = %+v, end not after start", s, m)
		}
		back, err := ParseMeeting(m.String())
		if err != nil {
			t.Fatalf("ParseMeeting(%q) gave %q, which doesn't parse back: %v", s, m.String(), err)
		}
		if !reflect.DeepEqual(back, m) {
			t.Fatalf("round trip changed the meeting:\n input %q\n first %+v\n shown %q\n back  %+v", s, m, m.String(), back)
		}
	})
}

// Law M4: overlap detection is symmetric and ignores back-to-back classes:
// two meetings on the same day conflict exactly when one starts before the
// other ends, whichever course is listed first.
func FuzzMeetingConflicts(f *testing.F) {
	f.Add(600, 675, 675, 750) // back to back
	f.Add(600, 675, 660, 735) // overlap
	f.Add(600, 675, 600, 675) // identical
	f.Fuzz(func(t *testing.T, s1, e1, s2, e2 int) {
		clamp := func(n int) int { return ((n % 1440) + 1440) % 1440 }
		s1, e1, s2, e2 = clamp(s1), clamp(e1), clamp(s2), clamp(e2)
		if e1 <= s1 || e2 <= s2 {
			return // not a valid meeting
		}
		a := Course{Meetings: []Meeting{{Days: []string{"Tue"}, Start: hhmm(s1), End: hhmm(e1)}}}
		b := Course{Meetings: []Meeting{{Days: []string{"Tue"}, Start: hhmm(s2), End: hhmm(e2)}}}
		want := max(s1, s2) < min(e1, e2)
		ab := len(MeetingConflicts([]Course{a, b})) == 1
		ba := len(MeetingConflicts([]Course{b, a})) == 1
		if ab != want || ba != want {
			t.Fatalf("%s-%s vs %s-%s: conflict a,b=%v b,a=%v, want %v", hhmm(s1), hhmm(e1), hhmm(s2), hhmm(e2), ab, ba, want)
		}
	})
}

// Law M5: Agenda is always in time order and only holds items from that day.
func FuzzAgendaOrder(f *testing.F) {
	f.Add(600, 675, 30, 1439)
	f.Fuzz(func(t *testing.T, start, end, taskMin, assignMin int) {
		clamp := func(n int) int { return ((n % 1440) + 1440) % 1440 }
		start, end, taskMin, assignMin = clamp(start), clamp(end), clamp(taskMin), clamp(assignMin)
		day := time.Date(2026, 11, 17, 0, 0, 0, 0, time.Local) // a Tuesday
		taskDue := day.Add(time.Duration(taskMin) * time.Minute)
		assignDue := day.Add(time.Duration(assignMin) * time.Minute)
		other := day.AddDate(0, 0, 1)
		d := AppData{
			Courses:     []Course{{ID: "c", Code: "COMP 440", Meetings: []Meeting{{Days: []string{"Tue"}, Start: hhmm(start), End: hhmm(end)}}}},
			Assignments: []Assignment{{ID: "a", CourseID: "c", DueAt: &assignDue}, {ID: "b", DueAt: &other}},
			Tasks:       []Task{{ID: "t", DueAt: &taskDue}},
		}
		items := d.Agenda(day.Add(12*time.Hour), true)
		for i, it := range items {
			if !SameLocalDay(it.At, day) {
				t.Fatalf("item %d %+v is not on %s", i, it, day.Format("Jan 2"))
			}
			if i > 0 && it.At.Before(items[i-1].At) {
				t.Fatalf("items out of order: %+v", items)
			}
		}
	})
}

func dayIndex(d string) int {
	for i, name := range dayOrder {
		if name == d {
			return i
		}
	}
	return -1
}

// Law B1: every task is in exactly one bucket: Bucket always returns one
// of Now, Later, Brain Dump or Archive.
// Law B2: Bucket never panics and gives the same answer for the same task
// and instant, whatever location the time value carries.
// Law B3: a task snoozed until a day after today is never in Now.
func FuzzBucket(f *testing.F) {
	const day = int64(24 * 60 * 60)
	f.Add(int64(1797462000), uint8(0), uint8(0), int64(-1), int64(-1), int64(-1)) // undated
	f.Add(int64(1797462000), uint8(1), uint8(0), day, int64(-1), int64(-1))       // done one-off
	f.Add(int64(1797462000), uint8(0), uint8(1), int64(-1), int64(0), day)        // daily, snoozed
	f.Add(int64(1805102400), uint8(2), uint8(2), int64(-1), 3*day, int64(-1))     // weekly, DST day
	f.Add(int64(1805102400), uint8(0), uint8(0), 7*day, int64(-1), 2*day/3)       // one-off near the window
	f.Fuzz(func(t *testing.T, nowSec int64, status, cadence uint8, dueIn, doneAgo, snoozeIn int64) {
		// Keep times within a few centuries so time arithmetic stays exact.
		const span = int64(1) << 33
		nowSec %= span
		now := time.Unix(nowSec, 0)
		rel := func(off int64) *time.Time {
			if off < 0 && off != -1 {
				off = -(-off % span)
			}
			if off == -1 {
				return nil
			}
			v := now.Add(time.Duration(off%span) * time.Second)
			return &v
		}
		task := Task{
			Status:      []string{"in_progress", "complete", "overdue", "Complete", ""}[int(status)%5],
			Cadence:     []string{"", CadenceDaily, CadenceWeekly, "one-off", "Weekly"}[int(cadence)%5],
			DueAt:       rel(dueIn),
			LastDone:    rel(-doneAgo),
			SnoozeUntil: rel(snoozeIn),
		}

		got := Bucket(task, now)
		// Law B1
		switch got {
		case BucketNow, BucketLater, BucketBrainDump, BucketArchive:
		default:
			t.Fatalf("Bucket(%+v, %v) = %q, not a bucket", task, now, got)
		}
		// Law B2
		if again := Bucket(task, now); again != got {
			t.Fatalf("Bucket gave %q then %q for the same task and time", got, again)
		}
		if utc := Bucket(task, now.UTC()); utc != got {
			t.Fatalf("Bucket gave %q for local time but %q for the same instant in UTC", got, utc)
		}
		// Law B3
		if task.SnoozeUntil != nil && localDayStart(*task.SnoozeUntil).After(localDayStart(now)) && got == BucketNow {
			t.Fatalf("task snoozed until %v is in Now at %v", task.SnoozeUntil, now)
		}

		// Law B4: a daily task checked off now is not in Now for the rest of
		// today, and is back in Now all of tomorrow, also across DST changes.
		daily := Task{Cadence: CadenceDaily}
		CheckOff(&daily, now)
		tomorrow := tomorrowStart(now)
		endOfTomorrow := tomorrowStart(tomorrow).Add(-time.Minute)
		for _, at := range []time.Time{now, tomorrow.Add(-time.Minute)} {
			if at.Before(now) {
				continue // checked off in the last minute of the day
			}
			if b := Bucket(daily, at); b == BucketNow {
				t.Fatalf("daily task checked off at %v is in Now at %v, the same day", now, at)
			}
		}
		for _, at := range []time.Time{tomorrow, endOfTomorrow} {
			if b := Bucket(daily, at); b != BucketNow {
				t.Fatalf("daily task checked off at %v is %q at %v, want now", now, b, at)
			}
		}

		// Law B5: a weekly task checked off now stays out of Now until the
		// Monday after, and is back in Now from that Monday's start.
		weekly := Task{Cadence: CadenceWeekly}
		CheckOff(&weekly, now)
		nextMonday := weekStart(localDayStart(now)).AddDate(0, 0, 7)
		for _, at := range []time.Time{now, nextMonday.Add(-time.Minute)} {
			if b := Bucket(weekly, at); b == BucketNow {
				t.Fatalf("weekly task checked off at %v is in Now at %v, before the next Monday", now, at)
			}
		}
		if nextMonday.Weekday() != time.Monday {
			t.Fatalf("week reset day for %v is a %v", now, nextMonday.Weekday())
		}
		if b := Bucket(weekly, nextMonday); b != BucketNow {
			t.Fatalf("weekly task checked off at %v is %q on Monday %v, want now", now, b, nextMonday)
		}
	})
}

// fuzzHomeData builds tasks and assignments from fuzzer bytes, 5 bytes an
// item: kind (with title and priority), flags, a due offset from now (in
// 17-minute steps, up to about a year either way) and a course. Titles
// and priorities come from small sets so ties are common; an
// assignment's priority and started flag go in AssignmentMeta.
func fuzzHomeData(now time.Time, raw []byte) AppData {
	d := AppData{Courses: []Course{{ID: "c0", Code: "COMP 440"}, {ID: "c1", Code: "COMP 467"}, {ID: "c2", Code: "GEOL 112"}}}
	titles := []string{"Lab", "Quiz", "Lab "}
	courses := []string{"", "c0", "c1", "c2", "gone"}
	priorities := []string{"", PriorityLow, PriorityMedium, PriorityHigh, " High", "urgent"}
	for i := 0; i+5 <= len(raw) && i < 5*60; i += 5 {
		b := raw[i : i+5]
		var due *time.Time
		if b[1]&1 == 0 {
			off := time.Duration(int16(uint16(b[2])<<8|uint16(b[3]))) * 17 * time.Minute
			v := now.Add(off)
			due = &v
		}
		id := string(rune('a'+i%26)) + string(rune('a'+i/26%26))
		title := titles[int(b[0]>>1)%len(titles)]
		course := courses[int(b[4])%len(courses)]
		priority := priorities[int(b[0]>>3)%len(priorities)]
		if b[0]%2 == 0 {
			d.Tasks = append(d.Tasks, Task{
				ID: id, Title: title, CourseID: course, DueAt: due, Priority: priority,
				Status:  []string{"in_progress", "complete", "overdue"}[int(b[1]>>1)%3],
				Cadence: []string{"", CadenceDaily, CadenceWeekly}[int(b[1]>>3)%3],
			})
			continue
		}
		if course == "" {
			course = "c0"
		}
		d.Assignments = append(d.Assignments, Assignment{
			ID: id, Name: title, CourseID: course, DueAt: due,
			HasSubmitted: b[1]&2 != 0, IsMissing: b[1]&4 != 0, IsLate: b[1]&8 != 0,
		})
		if m := (AssignmentMeta{Priority: priority, Started: b[1]&16 != 0}); !m.Empty() {
			if d.AssignmentMeta == nil {
				d.AssignmentMeta = map[string]AssignmentMeta{}
			}
			d.AssignmentMeta[id] = m
		}
	}
	return d
}

func fuzzHomeSeeds(f *testing.F) {
	f.Add(int64(1797379380), []byte{0, 0, 0, 10, 1, 1, 0, 255, 200, 2, 1, 4, 255, 0, 3, 2, 8, 0, 0, 0})
	f.Add(int64(1805102400), []byte{1, 0, 0, 0, 1, 1, 0, 0, 0, 2, 3, 2, 1, 0, 3, 0, 1, 0, 0, 4, 4, 16, 0, 1, 0})
	f.Add(int64(1793520000), []byte{1, 0, 255, 0, 1, 1, 0, 254, 200, 2, 0, 9, 0, 0, 0, 2, 17, 0, 0, 1})
	f.Add(int64(0), []byte{})
	// US-22: tasks and assignments with each priority, some started
	f.Add(int64(1797379380), []byte{24, 0, 0, 40, 1, 8, 0, 0, 20, 1, 16, 1, 0, 0, 0, 33, 16, 0, 9, 2, 25, 18, 255, 0, 3, 41, 0, 0, 3, 4})
}

// Law B6: the Now list holds exactly the tasks whose bucket is Now plus
// every assignment in the Now window, each once, grouped by course in
// course order with "no course" last and ordered by due date inside a
// group; reversing the saved order of tasks and assignments doesn't
// change it.
// Law B7: a submitted, undated or out-of-window assignment is never in
// the Now list, and the window's edges are local midnights (14 days back,
// after the 7th day ahead), also across daylight-saving changes.
func FuzzNowList(f *testing.F) {
	fuzzHomeSeeds(f)
	f.Fuzz(func(t *testing.T, nowSec int64, raw []byte) {
		const span = int64(1) << 33
		now := time.Unix(nowSec%span, 0)
		d := fuzzHomeData(now, raw)
		groups := d.NowList(now)

		type key struct{ kind, id string }
		seen := map[key]int{}
		var order []key
		lastRank := -1
		for _, g := range groups {
			rank := g.CourseIndex
			if rank < 0 {
				rank = len(d.Courses)
			}
			// Law B6: groups in course order, no course last, none empty or repeated
			if rank <= lastRank || len(g.Items) == 0 {
				t.Fatalf("groups out of course order or empty: %+v", groups)
			}
			lastRank = rank
			for j, it := range g.Items {
				if it.CourseIndex != g.CourseIndex {
					t.Fatalf("item %+v in group for course %d", it, g.CourseIndex)
				}
				if j > 0 && nowItemLess(it, g.Items[j-1]) {
					t.Fatalf("items out of order in group %d: %+v", g.CourseIndex, g.Items)
				}
				k := key{it.Kind, it.ID}
				seen[k]++
				order = append(order, k)
				// Law B7: only unsubmitted, dated assignments inside the window
				if it.Kind == ItemAssignment {
					a := d.Assignments[it.Index]
					y, m, dd := now.In(time.Local).Date()
					from := time.Date(y, m, dd-14, 0, 0, 0, 0, time.Local)
					until := time.Date(y, m, dd+8, 0, 0, 0, 0, time.Local)
					if a.Done() || a.DueAt == nil || a.DueAt.Before(from) || !a.DueAt.Before(until) {
						t.Fatalf("assignment %+v is in Now at %v, outside %v – %v", a, now, from, until)
					}
				}
			}
		}
		// Law B6: exactly the Now tasks and in-window assignments, each once
		want := 0
		for _, tk := range d.Tasks {
			if Bucket(tk, now) == BucketNow {
				want++
				if seen[key{ItemTask, tk.ID}] != 1 {
					t.Fatalf("task %+v (bucket Now) appears %d times", tk, seen[key{ItemTask, tk.ID}])
				}
			} else if seen[key{ItemTask, tk.ID}] != 0 {
				t.Fatalf("task %+v (bucket %s) is in the Now list", tk, Bucket(tk, now))
			}
		}
		for _, a := range d.Assignments {
			if AssignmentInNowWindow(a, now) {
				want++
				if seen[key{ItemAssignment, a.ID}] != 1 {
					t.Fatalf("assignment %+v appears %d times", a, seen[key{ItemAssignment, a.ID}])
				}
			}
		}
		if len(order) != want {
			t.Fatalf("Now list has %d items, want %d", len(order), want)
		}
		// Law B6: saved order doesn't matter
		rev := AppData{Courses: d.Courses}
		for i := len(d.Tasks) - 1; i >= 0; i-- {
			rev.Tasks = append(rev.Tasks, d.Tasks[i])
		}
		for i := len(d.Assignments) - 1; i >= 0; i-- {
			rev.Assignments = append(rev.Assignments, d.Assignments[i])
		}
		var revOrder []key
		for _, g := range rev.NowList(now) {
			for _, it := range g.Items {
				revOrder = append(revOrder, key{it.Kind, it.ID})
			}
		}
		if !reflect.DeepEqual(order, revOrder) {
			t.Fatalf("Now list order depends on saved order:\n %v\n %v", order, revOrder)
		}

		// Law B7: the edges are local midnights
		y, m, dd := now.In(time.Local).Date()
		from := time.Date(y, m, dd-14, 0, 0, 0, 0, time.Local)
		until := time.Date(y, m, dd+8, 0, 0, 0, 0, time.Local)
		for _, c := range []struct {
			due  time.Time
			want bool
		}{{from, true}, {from.Add(-time.Minute), false}, {until.Add(-time.Minute), true}, {until, false}} {
			due := c.due
			if got := AssignmentInNowWindow(Assignment{DueAt: &due}, now); got != c.want {
				t.Fatalf("at %v, due %v in window = %v, want %v", now, due, got, c.want)
			}
		}
	})
}

// Law B8: the Tasks page's four bucket lists together hold every task
// exactly once, each in the bucket Bucket gives it, ordered by priority
// (high, medium, low, none), then due date (undated last), then title and
// ID; reversing the saved order of tasks doesn't change any list.
// Law B9: grouping a bucket list by course keeps every item once, puts
// groups in course order with "no course" last and none empty, puts each
// item in its own course's group and keeps the priority and due-date
// order inside a group.
func FuzzBucketTasks(f *testing.F) {
	fuzzHomeSeeds(f)
	f.Fuzz(func(t *testing.T, nowSec int64, raw []byte) {
		const span = int64(1) << 33
		now := time.Unix(nowSec%span, 0)
		d := fuzzHomeData(now, raw)

		rev := AppData{Courses: d.Courses}
		for i := len(d.Tasks) - 1; i >= 0; i-- {
			rev.Tasks = append(rev.Tasks, d.Tasks[i])
		}

		seen := map[string]int{}
		total := 0
		for _, b := range Buckets {
			items := d.BucketTasks(b, now)
			ids := make([]string, 0, len(items))
			for j, it := range items {
				// Law B8: only tasks, each in the bucket Bucket gives it
				if it.Kind != ItemTask || it.Index < 0 || it.Index >= len(d.Tasks) || d.Tasks[it.Index].ID != it.ID {
					t.Fatalf("bucket %s item %+v doesn't point at its task", b, it)
				}
				if got := Bucket(d.Tasks[it.Index], now); got != b {
					t.Fatalf("task %+v is listed in %s but its bucket is %s", d.Tasks[it.Index], b, got)
				}
				// Law B8: priority, then due date order
				if j > 0 && PriorityItemLess(it, items[j-1]) {
					t.Fatalf("bucket %s out of order: %+v", b, items)
				}
				seen[it.ID]++
				ids = append(ids, it.ID)
			}
			total += len(items)

			// Law B8: saved order doesn't matter
			var revIDs []string
			for _, it := range rev.BucketTasks(b, now) {
				revIDs = append(revIDs, it.ID)
			}
			if len(ids) != len(revIDs) || (len(ids) > 0 && !reflect.DeepEqual(ids, revIDs)) {
				t.Fatalf("bucket %s order depends on saved order:\n %v\n %v", b, ids, revIDs)
			}

			// Law B9: grouping keeps every item once, in course order, sorted inside
			groups := d.GroupByCourse(items)
			var flat []NowItem
			lastRank := -1
			for _, g := range groups {
				rank := g.CourseIndex
				if rank < 0 {
					rank = len(d.Courses)
				}
				if rank <= lastRank || len(g.Items) == 0 {
					t.Fatalf("bucket %s groups out of course order or empty: %+v", b, groups)
				}
				lastRank = rank
				for j, it := range g.Items {
					if it.CourseIndex != g.CourseIndex {
						t.Fatalf("item %+v in group for course %d", it, g.CourseIndex)
					}
					if j > 0 && PriorityItemLess(it, g.Items[j-1]) {
						t.Fatalf("bucket %s group %d out of order: %+v", b, g.CourseIndex, g.Items)
					}
				}
				flat = append(flat, g.Items...)
			}
			if len(flat) != len(items) {
				t.Fatalf("bucket %s: grouping has %d items, want %d", b, len(flat), len(items))
			}
			inGroups := map[string]int{}
			for _, it := range flat {
				inGroups[it.ID]++
			}
			for _, it := range items {
				if inGroups[it.ID] != 1 {
					t.Fatalf("bucket %s: task %s is in the groups %d times", b, it.ID, inGroups[it.ID])
				}
			}
		}

		// Law B8: every task exactly once across the four buckets
		if total != len(d.Tasks) {
			t.Fatalf("bucket lists hold %d tasks, want %d", total, len(d.Tasks))
		}
		for _, tk := range d.Tasks {
			if seen[tk.ID] != 1 {
				t.Fatalf("task %+v is listed %d times", tk, seen[tk.ID])
			}
		}
		counts := d.BucketCounts(now)
		for _, b := range Buckets {
			if n := len(d.BucketTasks(b, now)); n != counts[b] {
				t.Fatalf("bucket %s lists %d tasks but BucketCounts says %d", b, n, counts[b])
			}
		}
	})
}

// Law M8: the Assignments page's groups hold every assignment exactly
// once: submitted ones in done, others that need attention in attention,
// the rest in upcoming. Inside each group they are ordered by the user's
// priority (high, medium, low, none), then due date (oldest first, but
// newest first for submitted; undated last), then name and ID, and
// reversing the saved order of assignments doesn't change any group.
func FuzzAssignmentGroups(f *testing.F) {
	fuzzHomeSeeds(f)
	f.Fuzz(func(t *testing.T, nowSec int64, raw []byte) {
		const span = int64(1) << 33
		now := time.Unix(nowSec%span, 0)
		d := fuzzHomeData(now, raw)
		attention, upcoming, done := d.AssignmentGroups(now)

		seen := map[int]int{}
		ordered := func(name string, idx []int, newestFirst bool, in func(Assignment) bool) []string {
			var ids []string
			for j, i := range idx {
				a := d.Assignments[i]
				seen[i]++
				ids = append(ids, a.ID)
				if !in(a) {
					t.Fatalf("assignment %+v is in %s", a, name)
				}
				if j == 0 {
					continue
				}
				p := d.Assignments[idx[j-1]]
				rp, ra := PriorityRank(d.Meta(p.ID).Priority), PriorityRank(d.Meta(a.ID).Priority)
				if rp != ra {
					if rp < ra {
						t.Fatalf("%s: %s (priority %d) before %s (priority %d)", name, p.ID, rp, a.ID, ra)
					}
					continue
				}
				switch {
				case p.DueAt == nil && a.DueAt != nil:
					t.Fatalf("%s: undated %s before dated %s", name, p.ID, a.ID)
				case p.DueAt != nil && a.DueAt != nil && !p.DueAt.Equal(*a.DueAt):
					if newestFirst == p.DueAt.Before(*a.DueAt) {
						t.Fatalf("%s: %s due %v and %s due %v out of order", name, p.ID, p.DueAt, a.ID, a.DueAt)
					}
				case (p.DueAt == nil) == (a.DueAt == nil) && (p.DueAt == nil || p.DueAt.Equal(*a.DueAt)):
					if p.Name > a.Name || (p.Name == a.Name && p.ID > a.ID) {
						t.Fatalf("%s: tie between %s and %s not broken by name and ID", name, p.ID, a.ID)
					}
				}
			}
			return ids
		}
		var got [][]string
		got = append(got, ordered("attention", attention, false, func(a Assignment) bool { return !a.Done() && a.NeedsAttention(now) }))
		got = append(got, ordered("upcoming", upcoming, false, func(a Assignment) bool { return !a.Done() && !a.NeedsAttention(now) }))
		got = append(got, ordered("done", done, true, func(a Assignment) bool { return a.Done() }))
		for i := range d.Assignments {
			if seen[i] != 1 {
				t.Fatalf("assignment %+v is in the groups %d times", d.Assignments[i], seen[i])
			}
		}

		// Saved order doesn't matter
		rev := AppData{Courses: d.Courses, AssignmentMeta: d.AssignmentMeta}
		for i := len(d.Assignments) - 1; i >= 0; i-- {
			rev.Assignments = append(rev.Assignments, d.Assignments[i])
		}
		ra, ru, rd := rev.AssignmentGroups(now)
		for gi, idx := range [][]int{ra, ru, rd} {
			for j, i := range idx {
				if rev.Assignments[i].ID != got[gi][j] {
					t.Fatalf("group %d order depends on saved order:\n %v\n at %d: %s", gi, got[gi], j, rev.Assignments[i].ID)
				}
			}
		}
	})
}

// Law M6: NextClass never returns a class that has already ended, and no
// other class today that hasn't ended starts before the one it returns.
func FuzzNextClass(f *testing.F) {
	f.Add(int64(1797379380), 510, 585, 930, 1005, 1080, 1215)
	f.Add(int64(1805102400), 600, 675, 600, 640, 0, 1439)
	f.Fuzz(func(t *testing.T, nowSec int64, s1, e1, s2, e2, s3, e3 int) {
		const span = int64(1) << 33
		now := time.Unix(nowSec%span, 0)
		clamp := func(n int) int { return ((n % 1440) + 1440) % 1440 }
		day := []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}[now.In(time.Local).Weekday()]
		var d AppData
		for i, se := range [][2]int{{s1, e1}, {s2, e2}, {s3, e3}} {
			d.Courses = append(d.Courses, Course{ID: string(rune('a' + i)), Code: "C", Meetings: []Meeting{
				{Days: []string{day}, Start: hhmm(clamp(se[0])), End: hhmm(clamp(se[1]))},
			}})
		}
		it, ok := d.NextClass(now)
		var open []AgendaItem
		for _, a := range d.Agenda(now, false) {
			if a.Kind == ItemClass && a.End.After(now) {
				open = append(open, a)
			}
		}
		if !ok {
			if len(open) > 0 {
				t.Fatalf("NextClass found nothing at %v but %+v hasn't ended", now, open[0])
			}
			return
		}
		if it.Kind != ItemClass || !it.End.After(now) || !SameLocalDay(it.At, now) {
			t.Fatalf("NextClass at %v = %+v: not a class today that is still on", now, it)
		}
		for _, o := range open {
			if o.At.Before(it.At) {
				t.Fatalf("NextClass at %v = %+v, but %+v starts earlier and hasn't ended", now, it, o)
			}
		}
	})
}

// Law M7: NextDue returns a task or assignment that isn't done and is due
// at or after now, and nothing else like that is due before it.
func FuzzNextDue(f *testing.F) {
	fuzzHomeSeeds(f)
	f.Fuzz(func(t *testing.T, nowSec int64, raw []byte) {
		const span = int64(1) << 33
		now := time.Unix(nowSec%span, 0)
		d := fuzzHomeData(now, raw)
		it, ok := d.NextDue(now)

		var open []time.Time
		for _, a := range d.Assignments {
			if !a.Done() && a.DueAt != nil && !a.DueAt.Before(now) {
				open = append(open, *a.DueAt)
			}
		}
		for _, tk := range d.Tasks {
			if !TaskDone(tk, now) && tk.DueAt != nil && !tk.DueAt.Before(now) {
				open = append(open, *tk.DueAt)
			}
		}
		if !ok {
			if len(open) > 0 {
				t.Fatalf("NextDue found nothing at %v, but something is due %v", now, open[0])
			}
			return
		}
		switch it.Kind {
		case ItemAssignment:
			if d.Assignments[it.Index].Done() {
				t.Fatalf("NextDue returned submitted assignment %+v", d.Assignments[it.Index])
			}
		case ItemTask:
			if TaskDone(d.Tasks[it.Index], now) {
				t.Fatalf("NextDue returned done task %+v", d.Tasks[it.Index])
			}
		default:
			t.Fatalf("NextDue returned kind %q", it.Kind)
		}
		if it.DueAt == nil || it.DueAt.Before(now) {
			t.Fatalf("NextDue at %v returned %+v, not due at or after now", now, it)
		}
		for _, due := range open {
			if due.Before(*it.DueAt) {
				t.Fatalf("NextDue at %v returned one due %v, but something is due %v", now, it.DueAt, due)
			}
		}
	})
}
