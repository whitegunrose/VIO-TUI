package store

import (
	"VIO/internal/model"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func ptr(t time.Time) *time.Time { return &t }

// futureDue is fixed per test run so two validData() calls compare equal.
var futureDue = time.Now().Add(48 * time.Hour).Round(time.Second)

// validData is already normal: normalizeAppData should leave it alone.
func validData() model.AppData {
	due := futureDue
	start := due.Add(-time.Hour)
	return model.AppData{
		Student: model.Student{Name: "Ada", School: "CSUN"},
		Courses: []model.Course{
			{ID: "c1", Name: "Databases", Code: "COMP 440"},
			{ID: "c2", Name: "Multimedia", Code: "COMP 467"},
		},
		Assignments: []model.Assignment{
			{ID: "a1", CourseID: "c1", Name: "HW 1", DueAt: ptr(due)},
		},
		Tasks: []model.Task{
			{ID: "t1", Title: "Read ch. 3", CourseID: "c1", Status: "in_progress", StartsAt: &start, DueAt: &due},
		},
		Notes: []model.Note{
			{ID: "n1", Title: "Ideas", CourseID: "c2"},
		},
	}
}

func TestNormalizeLeavesValidDataAlone(t *testing.T) {
	in := validData()
	out, changed := normalizeAppData(validData())
	if changed {
		t.Fatal("changed = true for already-valid data")
	}
	if !reflect.DeepEqual(in, out) {
		t.Fatalf("valid data was modified:\n got %+v\nwant %+v", out, in)
	}
}

func TestNormalizeFillsStudentDefaults(t *testing.T) {
	in := validData()
	in.Student = model.Student{Name: "  ", School: ""}
	out, changed := normalizeAppData(in)
	if !changed {
		t.Fatal("changed = false")
	}
	if out.Student.Name != "Student Name" || out.Student.School != "School" {
		t.Fatalf("student = %+v", out.Student)
	}
}

func TestNormalizeCourses(t *testing.T) {
	t.Run("empty list seeds sample courses", func(t *testing.T) {
		in := validData()
		in.Courses = nil
		out, changed := normalizeAppData(in)
		if !changed || len(out.Courses) != len(defaultAppData().Courses) {
			t.Fatalf("changed=%v courses=%d", changed, len(out.Courses))
		}
	})

	t.Run("duplicate IDs are made unique", func(t *testing.T) {
		in := validData()
		in.Courses = []model.Course{
			{ID: "dup", Name: "A", Code: "A 1"},
			{ID: "dup", Name: "B", Code: "B 2"},
		}
		out, changed := normalizeAppData(in)
		if !changed {
			t.Fatal("changed = false")
		}
		if out.Courses[0].ID == out.Courses[1].ID {
			t.Fatalf("IDs still collide: %q", out.Courses[0].ID)
		}
		if out.Courses[0].ID != "dup" {
			t.Fatalf("first course ID = %q, want it kept as dup", out.Courses[0].ID)
		}
	})

	t.Run("missing fields filled", func(t *testing.T) {
		in := validData()
		in.Courses = []model.Course{{}}
		out, _ := normalizeAppData(in)
		c := out.Courses[0]
		if c.ID == "" || c.Name == "" || c.Code == "" {
			t.Fatalf("course = %+v", c)
		}
	})
}

func TestNormalizeMigratesLegacyMeetingTimes(t *testing.T) {
	in := validData()
	in.Courses[0].MeetingTimes = []string{"Mon 12:30 PM", "whenever"}
	out, changed := normalizeAppData(in)
	if !changed {
		t.Fatal("changed = false")
	}
	c := out.Courses[0]
	if len(c.Meetings) != 1 {
		t.Fatalf("meetings = %+v, want one migrated meeting", c.Meetings)
	}
	m := c.Meetings[0]
	if !reflect.DeepEqual(m.Days, []string{"Mon"}) || m.Start != "12:30" {
		t.Fatalf("migrated meeting = %+v", m)
	}
	// Unreadable strings are kept so nothing is silently lost
	if !reflect.DeepEqual(c.MeetingTimes, []string{"whenever"}) {
		t.Fatalf("MeetingTimes = %v, want [whenever]", c.MeetingTimes)
	}

	// A second pass must not migrate the same meeting again, nor report a
	// change for the unreadable string it keeps (regression, FuzzNormalize)
	again, changed2 := normalizeAppData(out)
	if len(again.Courses[0].Meetings) != 1 {
		t.Fatalf("second pass duplicated meetings: %+v", again.Courses[0].Meetings)
	}
	if changed2 {
		t.Fatal("second pass reported a change for an unreadable legacy string")
	}
}

func TestNormalizeAssignments(t *testing.T) {
	in := validData()
	in.Assignments = []model.Assignment{
		{ID: "a1", CourseID: "gone", Name: "Orphan", DueAt: ptr(time.Now())},
		{ID: "a1", CourseID: "c1", Name: "", DueAt: nil},
	}
	out, changed := normalizeAppData(in)
	if !changed {
		t.Fatal("changed = false")
	}
	valid := map[string]bool{"c1": true, "c2": true}
	if out.Assignments[0].ID == out.Assignments[1].ID {
		t.Fatal("duplicate assignment IDs kept")
	}
	for _, a := range out.Assignments {
		if a.Name == "" {
			t.Fatalf("assignment not filled in: %+v", a)
		}
		if !valid[a.CourseID] {
			// The fallback is the sample data's course, which may not exist
			// in the user's list; it must at least not be the dangling ID
			if a.CourseID == "gone" {
				t.Fatalf("dangling course ref kept: %+v", a)
			}
		}
	}
}

func TestNormalizeTaskStatus(t *testing.T) {
	future := time.Now().Add(24 * time.Hour)
	past := time.Now().Add(-24 * time.Hour)

	cases := []struct {
		status string
		due    time.Time
		want   string
	}{
		{"done", future, "complete"},
		{"Completed", future, "complete"},
		{"todo", future, "in_progress"},
		{"not started", future, "in_progress"},
		{"", future, "in_progress"},
		{"something odd", future, "in_progress"},
		{"overdue", future, "overdue"},
		{"in_progress", past, "overdue"},
		{"todo", past, "overdue"},
		{"complete", past, "complete"}, // finished work is never marked overdue
	}
	for _, tc := range cases {
		in := validData()
		due := tc.due
		in.Tasks = []model.Task{{ID: "t", Title: "x", Status: tc.status, DueAt: &due}}
		out, _ := normalizeAppData(in)
		if got := out.Tasks[0].Status; got != tc.want {
			t.Errorf("status %q due %s: got %q, want %q", tc.status, tc.due.Format(time.Kitchen), got, tc.want)
		}
	}
}

func TestNormalizeTasks(t *testing.T) {
	due := time.Now().Add(48 * time.Hour)

	t.Run("start time defaults to an hour before due", func(t *testing.T) {
		in := validData()
		in.Tasks = []model.Task{{ID: "t", Title: "x", DueAt: &due}}
		out, _ := normalizeAppData(in)
		if s := out.Tasks[0].StartsAt; s == nil || !s.Equal(due.Add(-time.Hour)) {
			t.Fatalf("StartsAt = %v", s)
		}
	})

	t.Run("dangling course ref cleared", func(t *testing.T) {
		in := validData()
		in.Tasks[0].CourseID = "gone"
		out, changed := normalizeAppData(in)
		if !changed || out.Tasks[0].CourseID != "" {
			t.Fatalf("changed=%v CourseID=%q", changed, out.Tasks[0].CourseID)
		}
	})

	t.Run("duplicate IDs made unique", func(t *testing.T) {
		in := validData()
		in.Tasks = append(in.Tasks, in.Tasks[0])
		out, _ := normalizeAppData(in)
		if out.Tasks[0].ID == out.Tasks[1].ID {
			t.Fatal("duplicate task IDs kept")
		}
	})

	t.Run("nil list seeds samples, empty list stays empty", func(t *testing.T) {
		in := validData()
		in.Tasks = nil
		out, _ := normalizeAppData(in)
		if len(out.Tasks) == 0 {
			t.Fatal("nil task list was not seeded")
		}

		in = validData()
		in.Tasks = []model.Task{}
		out, _ = normalizeAppData(in)
		if len(out.Tasks) != 0 {
			t.Fatalf("deleting every task didn't stick: %d tasks", len(out.Tasks))
		}
	})
}

func TestNormalizeNotes(t *testing.T) {
	in := validData()
	in.Notes = []model.Note{
		{ID: "n1", Title: "", CourseID: "gone"},
		{ID: "n1", Title: "Second"},
		{ID: "", Title: "Third"},
	}
	out, changed := normalizeAppData(in)
	if !changed {
		t.Fatal("changed = false")
	}
	seen := map[string]bool{}
	for _, n := range out.Notes {
		if n.ID == "" || seen[n.ID] {
			t.Fatalf("note IDs not unique and non-empty: %+v", out.Notes)
		}
		seen[n.ID] = true
	}
	if out.Notes[0].Title != "Untitled" || out.Notes[0].CourseID != "" {
		t.Fatalf("first note = %+v", out.Notes[0])
	}

	// Notes are never seeded
	in = validData()
	in.Notes = nil
	out, _ = normalizeAppData(in)
	if out.Notes != nil {
		t.Fatalf("notes were seeded: %+v", out.Notes)
	}
}

// Regression, found by FuzzNormalize: sample data used to be added after the
// checks, so it came out uncleaned (status "todo", no start time, links to
// courses that don't exist in the file).
func TestNormalizeCleansSampleData(t *testing.T) {
	in := model.AppData{Courses: []model.Course{{ID: "mine", Name: "Mine", Code: "MINE 1"}}}
	out, _ := normalizeAppData(in)
	if len(out.Tasks) == 0 || len(out.Assignments) == 0 {
		t.Fatalf("sample tasks/assignments not added: %+v", out)
	}
	for _, task := range out.Tasks {
		if task.Status != "in_progress" && task.Status != "overdue" {
			t.Errorf("sample task %q status %q, want normalized", task.ID, task.Status)
		}
		if task.StartsAt == nil {
			t.Errorf("sample task %q has no start time", task.ID)
		}
		if task.CourseID != "" && task.CourseID != "mine" {
			t.Errorf("sample task %q links to missing course %q", task.ID, task.CourseID)
		}
	}
	for _, a := range out.Assignments {
		if a.CourseID != "mine" {
			t.Errorf("sample assignment %q links to %q, want the only real course", a.ID, a.CourseID)
		}
	}
	if _, changed := normalizeAppData(out); changed {
		t.Error("normalizing the result again reported a change")
	}
}

// Regression, found by FuzzNormalize: an assignment whose course is missing
// was pointed at a sample course ID that didn't exist either.
func TestNormalizeFallbackCourseExists(t *testing.T) {
	in := validData()
	in.Courses = []model.Course{{ID: "only", Name: "Only", Code: "ONLY 1"}}
	in.Assignments = []model.Assignment{
		{ID: "a1", CourseID: "dropped", Name: "Old", DueAt: ptr(futureDue)},
		{ID: "a2", CourseID: "", Name: "No course", DueAt: ptr(futureDue)},
	}
	in.Tasks = []model.Task{}
	out, _ := normalizeAppData(in)
	for _, a := range out.Assignments {
		if a.CourseID != "only" {
			t.Errorf("assignment %q links to %q, want the real course", a.ID, a.CourseID)
		}
	}
}

// Regression, found by FuzzNormalize: an already-overdue task was reported
// as changed on every pass, so data.json was rewritten on every launch.
func TestNormalizeOverdueTaskIsStable(t *testing.T) {
	past := futureDue.AddDate(-1, 0, 0)
	in := validData()
	in.Tasks = []model.Task{{ID: "t", Title: "late", Status: "in_progress", StartsAt: &past, DueAt: &past}}
	once, changed := normalizeAppData(in)
	if !changed || once.Tasks[0].Status != "overdue" {
		t.Fatalf("first pass: changed=%v status=%q, want true and overdue", changed, once.Tasks[0].Status)
	}
	if _, changed := normalizeAppData(once); changed {
		t.Fatal("second pass reported a change for a task that is already overdue")
	}
}

// Canvas assignments can have no due date until a professor sets one, so
// normalizing must keep them undated (it used to copy in a sample date).
func TestNormalizeKeepsUndatedAssignment(t *testing.T) {
	in := validData()
	in.Assignments = []model.Assignment{{ID: "a1", CourseID: "c1", Name: "Reading", CanvasID: 42}}
	out, changed := normalizeAppData(in)
	if out.Assignments[0].DueAt != nil {
		t.Fatalf("undated assignment got a due date: %v", out.Assignments[0].DueAt)
	}
	if changed {
		t.Error("an undated assignment was reported as a change")
	}
}

// US-38: an undated task belongs in Brain Dump, so normalizing must keep it
// undated (it used to copy in a sample due date). Law S6.
func TestNormalizeKeepsUndatedTaskUS38(t *testing.T) {
	in := validData()
	in.Tasks = []model.Task{{ID: "t1", Title: "someday", Status: "in_progress"}}
	out, changed := normalizeAppData(in)
	if out.Tasks[0].DueAt != nil || out.Tasks[0].StartsAt != nil {
		t.Fatalf("undated task got dates: due %v, start %v", out.Tasks[0].DueAt, out.Tasks[0].StartsAt)
	}
	if changed {
		t.Error("an undated task was reported as a change")
	}
	if got := model.Bucket(out.Tasks[0], time.Now()); got != model.BucketBrainDump {
		t.Errorf("Bucket = %q, want %q", got, model.BucketBrainDump)
	}
}

// US-38: the new optional task fields survive normalizing unchanged.
func TestNormalizeKeepsTaskCadenceFieldsUS38(t *testing.T) {
	done := time.Date(2026, 12, 14, 9, 0, 0, 0, time.Local)
	snooze := done.AddDate(0, 0, 1)
	in := validData()
	in.Tasks[0].Cadence = model.CadenceDaily
	in.Tasks[0].LastDone = &done
	in.Tasks[0].SnoozeUntil = &snooze
	out, changed := normalizeAppData(in)
	if changed {
		t.Error("cadence fields were reported as a change")
	}
	got := out.Tasks[0]
	if got.Cadence != model.CadenceDaily || !got.LastDone.Equal(done) || !got.SnoozeUntil.Equal(snooze) {
		t.Fatalf("fields changed: %+v", got)
	}
}

// US-33 regression (found by the weekly fuzz run, 2026-11-30): a task due in
// the first hour of year 0 got a start time an hour earlier, in year -1.
// time.Time can't write that as JSON, so the file could never be saved and
// loading it failed with a plain error instead of a CorruptDataError.
func TestLoadTaskDueAtStartOfYearZeroUS33(t *testing.T) {
	raw := `{"tasks": [{"id": "t", "title": "x", "status": "in_progress", "due_at": "0000-01-01T00:30:00Z"}]}`
	path := filepath.Join(t.TempDir(), "vio", dataFileName)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := loadAppDataFrom(path)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if data.Tasks[0].DueAt == nil || data.Tasks[0].StartsAt != nil {
		t.Fatalf("want the due date kept and no start time, got due %v start %v", data.Tasks[0].DueAt, data.Tasks[0].StartsAt)
	}
}

// US-39: cadence is cleaned to daily, weekly or one-off, and a daily or
// weekly task is never overdue or complete, even when its due date passed.
func TestNormalizeCadenceUS39(t *testing.T) {
	past := time.Date(2020, 1, 1, 9, 0, 0, 0, time.Local)
	cases := []struct {
		name                    string
		in                      model.Task
		wantCadence, wantStatus string
	}{
		{"weekly with spaces and capitals", model.Task{Cadence: " Weekly ", Status: "in_progress"}, model.CadenceWeekly, model.TaskInProgress},
		{"daily marked complete", model.Task{Cadence: "daily", Status: "complete"}, model.CadenceDaily, model.TaskInProgress},
		{"daily past its due date", model.Task{Cadence: "daily", Status: "in_progress", DueAt: &past}, model.CadenceDaily, model.TaskInProgress},
		{"daily stored as overdue", model.Task{Cadence: "daily", Status: "overdue", DueAt: &past}, model.CadenceDaily, model.TaskInProgress},
		{"unknown cadence is one-off", model.Task{Cadence: "monthly", Status: "in_progress", DueAt: &past}, "", model.TaskOverdue},
		{"one-off spelled out", model.Task{Cadence: "one-off", Status: "complete"}, "", model.TaskComplete},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := validData()
			c.in.ID, c.in.Title = "t1", "x"
			in.Tasks = []model.Task{c.in}
			out, _ := normalizeAppData(in)
			got := out.Tasks[0]
			if got.Cadence != c.wantCadence || got.Status != c.wantStatus {
				t.Errorf("cadence %q status %q, want cadence %q status %q", got.Cadence, got.Status, c.wantCadence, c.wantStatus)
			}
			if again, changed := normalizeAppData(out); changed || again.Tasks[0] != out.Tasks[0] {
				t.Error("second normalize changed the task")
			}
		})
	}
}

// US-39: a done or snooze time JSON can't save is dropped, so the file
// can always be written; a normal one is kept.
func TestNormalizeDropsUnsavableRepeatTimesUS39(t *testing.T) {
	bad := time.Date(-1, 12, 31, 23, 0, 0, 0, time.UTC)
	good := time.Date(2026, 12, 15, 9, 0, 0, 0, time.Local)
	in := validData()
	in.Tasks = []model.Task{
		{ID: "a", Title: "x", Status: "in_progress", Cadence: "daily", LastDone: &bad, SnoozeUntil: &bad},
		{ID: "b", Title: "y", Status: "in_progress", Cadence: "daily", LastDone: &good, SnoozeUntil: &good},
	}
	out, changed := normalizeAppData(in)
	if !changed {
		t.Error("dropping bad times wasn't reported as a change")
	}
	if out.Tasks[0].LastDone != nil || out.Tasks[0].SnoozeUntil != nil {
		t.Errorf("bad times kept: %v, %v", out.Tasks[0].LastDone, out.Tasks[0].SnoozeUntil)
	}
	if out.Tasks[1].LastDone == nil || !out.Tasks[1].LastDone.Equal(good) || out.Tasks[1].SnoozeUntil == nil {
		t.Errorf("good times lost: %+v", out.Tasks[1])
	}
	if _, err := json.Marshal(out); err != nil {
		t.Errorf("normalized data can't be saved: %v", err)
	}
}
