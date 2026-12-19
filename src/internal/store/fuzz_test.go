package store

import (
	"VIO/internal/model"
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// Fuzz tests check laws: rules that must hold for every input. See
// docs/testing.md. To search for new failing
// inputs: go test -run '^$' -fuzz FuzzNormalize -fuzztime 30s ./internal/store

func fuzzSeeds(f *testing.F) {
	for _, d := range []model.AppData{defaultAppData(), validData()} {
		b, _ := json.Marshal(d)
		f.Add(b)
	}
	for _, s := range []string{
		`{}`,
		`{"tasks": []}`,
		`{"courses": [{"id": "a"}, {"id": "a"}], "tasks": [{"id": "t", "course_id": "gone", "status": "Done"}]}`,
		`{"courses": [{"id": "c", "meeting_times": ["Mon 12:34 PM", "whenever"]}]}`,
		`{"notes": [{"id": ""}, {"id": ""}, {"title": "x", "course_id": "nope"}]}`,
		`{"assignments": [{"id": "x", "course_id": ""}, {"id": "x"}]}`,
		`{"courses": [{"id": "c"}], "assignments": [{"id": "r", "course_id": "c", "name": "Reading", "due_at": null}], "tasks": []}`,
		`{"courses": [{"id": "comp123-2"}, {"id": "comp123"}, {"id": "comp123"}]}`,
		`{"student": {"name": "x"`,
		``,
		// regression, found by fuzzing: an assignment's fallback course didn't exist
		`{"Courses":[{}],"Assignments":[{},{}],"tAsks":[]}`,
		// regression, found by fuzzing: an already-overdue task reported a change on every pass
		`{"tasks": [{"id": "t", "title": "late", "status": "overdue", "due_at": "2020-01-01T00:00:00Z"}]}`,
		// regression, found by fuzzing (weekly run 2026-11-30): a task due in the
		// first hour of year 0 got a start time in year -1, which can't be saved
		`{"tasks": [{"id": "t", "title": "x", "status": "in_progress", "due_at": "0000-01-01T00:30:00+01:00"}]}`,
		`{"tasks": [{"id": "b", "title": "someday"}, {"id": "d", "title": "gym", "cadence": "daily", "last_done": "2026-03-08T09:00:00-07:00", "snooze_until": "2026-03-09T00:00:00-07:00"}]}`,
		// US-39: cadence spelled oddly, a recurring task marked done and overdue,
		// and done / snooze times JSON can't save
		// US-22: priorities spelled oddly or unknown, overlay entries that are
		// empty, keyless, over the estimate cap or stamped at a time JSON can't save
		`{"courses": [{"id": "c"}], "assignments": [{"id": "a", "course_id": "c", "name": "Lab"}], "tasks": [{"id": "t", "title": "x", "priority": " HIGH "}, {"id": "u", "title": "y", "priority": "urgent"}], "assignment_meta": {"a": {"priority": "Med", "started": true, "estimate_minutes": 90, "note": "ask TA"}, "gone": {"priority": "low", "orphaned_at": "2026-11-01T00:00:00Z"}, "": {"started": true}, "empty": {"priority": "nope", "estimate_minutes": -5, "note": "  "}, "big": {"estimate_minutes": 99999999, "orphaned_at": "0000-01-01T00:30:00+01:00"}}}`,
		`{"assignment_meta": {}}`,
		`{"tasks": [{"id": "a", "title": "run", "cadence": " Weekly ", "status": "complete"}, {"id": "b", "title": "read", "cadence": "monthly", "status": "overdue", "due_at": "2020-01-01T00:00:00Z"}, {"id": "c", "title": "walk", "cadence": "daily", "status": "overdue", "due_at": "2020-01-01T00:00:00Z", "last_done": "0000-01-01T00:30:00+01:00", "snooze_until": "0000-01-01T00:10:00+01:00"}]}`,
	} {
		f.Add([]byte(s))
	}
}

// Law S1: normalizing is idempotent. Cleaning already-clean data changes
// nothing and reports no change, so a clean file is never rewritten on load.
// Law S4: an assignment with no due date stays undated, and one with a due
// date keeps it.
// Law S6: a task with no due date stays undated, and one with a due date
// keeps it, so undated tasks land in Brain Dump (US-38).
// Law S7: after normalizing, every task's cadence is daily, weekly or empty,
// a daily or weekly task is in progress (never overdue or complete), and a
// done or snooze time is one JSON can save (US-39).
// Law S2: after normalizing, IDs are unique within courses, assignments,
// tasks and notes, and every course reference points at a real course.
// Law S8: after normalizing, every task and overlay priority is low,
// medium, high or empty, every overlay estimate is from 0 to 999 hours,
// an orphan stamp is one JSON can save, and no overlay entry is keyless
// or empty (US-22).
func FuzzNormalize(f *testing.F) {
	fuzzSeeds(f)
	f.Fuzz(func(t *testing.T, raw []byte) {
		var in model.AppData
		if json.Unmarshal(raw, &in) != nil {
			return
		}
		once, _ := normalizeAppData(in)
		if len(in.Assignments) == len(once.Assignments) {
			for i := range in.Assignments {
				if (in.Assignments[i].DueAt == nil) != (once.Assignments[i].DueAt == nil) {
					t.Fatalf("assignment %d: due date presence changed (undated assignments must stay undated)", i)
				}
			}
		}
		if len(in.Tasks) == len(once.Tasks) {
			for i := range in.Tasks {
				// Law S6
				if (in.Tasks[i].DueAt == nil) != (once.Tasks[i].DueAt == nil) {
					t.Fatalf("task %d: due date presence changed (undated tasks must stay undated)", i)
				}
			}
		}
		twice, changed := normalizeAppData(once)
		if changed || !reflect.DeepEqual(once, twice) {
			t.Fatalf("second normalize changed the data (changed=%v)\nonce:  %+v\ntwice: %+v", changed, once, twice)
		}

		unique := func(kind string, ids []string) {
			seen := map[string]bool{}
			for _, id := range ids {
				if seen[id] {
					t.Fatalf("duplicate %s ID %q after normalize", kind, id)
				}
				seen[id] = true
			}
		}
		var courses, assignments, tasks, notes []string
		valid := map[string]bool{}
		for _, c := range once.Courses {
			courses = append(courses, c.ID)
			valid[c.ID] = true
		}
		for _, a := range once.Assignments {
			assignments = append(assignments, a.ID)
			if !valid[a.CourseID] {
				t.Fatalf("assignment %q points at missing course %q", a.ID, a.CourseID)
			}
		}
		for _, x := range once.Tasks {
			// Law S7
			switch x.Cadence {
			case "", model.CadenceDaily, model.CadenceWeekly:
			default:
				t.Fatalf("task %q kept cadence %q after normalize", x.ID, x.Cadence)
			}
			if model.IsRecurring(x) && x.Status != model.TaskInProgress {
				t.Fatalf("%s task %q has status %q, want %q", x.Cadence, x.ID, x.Status, model.TaskInProgress)
			}
			for _, tm := range []*time.Time{x.LastDone, x.SnoozeUntil} {
				if tm != nil && (tm.Year() < 0 || tm.Year() > 9999) {
					t.Fatalf("task %q kept a time JSON can't save: %v", x.ID, tm)
				}
			}
			tasks = append(tasks, x.ID)
			if x.CourseID != "" && !valid[x.CourseID] {
				t.Fatalf("task %q points at missing course %q", x.ID, x.CourseID)
			}
		}
		for _, n := range once.Notes {
			notes = append(notes, n.ID)
		}
		// Law S8
		validPriority := func(p string) bool {
			return p == "" || p == model.PriorityLow || p == model.PriorityMedium || p == model.PriorityHigh
		}
		for _, x := range once.Tasks {
			if !validPriority(x.Priority) {
				t.Fatalf("task %q kept priority %q after normalize", x.ID, x.Priority)
			}
		}
		if once.AssignmentMeta != nil && len(once.AssignmentMeta) == 0 {
			t.Fatalf("an empty overlay map was kept instead of nil")
		}
		for id, m := range once.AssignmentMeta {
			switch {
			case id == "" || m.Empty():
				t.Fatalf("overlay entry %q = %+v kept after normalize", id, m)
			case !validPriority(m.Priority):
				t.Fatalf("overlay %q kept priority %q", id, m.Priority)
			case m.EstimateMinutes < 0 || m.EstimateMinutes > model.MaxEstimateMinutes:
				t.Fatalf("overlay %q kept estimate %d", id, m.EstimateMinutes)
			case m.OrphanedAt != nil && (m.OrphanedAt.Year() < 0 || m.OrphanedAt.Year() > 9999):
				t.Fatalf("overlay %q kept a stamp JSON can't save: %v", id, m.OrphanedAt)
			}
		}
		unique("course", courses)
		unique("assignment", assignments)
		unique("task", tasks)
		unique("note", notes)
	})
}

// Law S3: loading any bytes never panics. If the file can't be decoded, the
// load reports a CorruptDataError and leaves the file exactly as it was. If
// it can, saving what was loaded and loading again gives the same data.
func FuzzLoad(f *testing.F) {
	fuzzSeeds(f)
	f.Fuzz(func(t *testing.T, raw []byte) {
		path := filepath.Join(t.TempDir(), "vio", dataFileName)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}

		data, err := loadAppDataFrom(path)
		if err != nil {
			var corrupt *CorruptDataError
			if !errors.As(err, &corrupt) {
				t.Fatalf("load error is not a CorruptDataError: %v", err)
			}
			after, _ := os.ReadFile(path)
			if !bytes.Equal(after, raw) {
				t.Fatalf("an unreadable file was modified by load")
			}
			return
		}

		if err := saveAppDataTo(path, *data); err != nil {
			t.Fatalf("save after load: %v", err)
		}
		again, err := loadAppDataFrom(path)
		if err != nil {
			t.Fatalf("reload: %v", err)
		}
		a, _ := json.Marshal(data)
		b, _ := json.Marshal(again)
		if !bytes.Equal(a, b) {
			t.Fatalf("save + load changed the data\nfirst:  %s\nsecond: %s", a, b)
		}
	})
}

// Law S5: loading any config.json bytes never panics. If the file can't be
// used (bad JSON, or a token that won't decrypt with this computer's key),
// the load reports an UnreadableConfigError and leaves the file exactly as it
// was. If it can, saving what was loaded and loading again gives the same
// config.
func FuzzLoadCanvasConfig(f *testing.F) {
	key := keyFor("laptop")
	for _, cfg := range []CanvasConfig{
		{Domain: "school.instructure.com", Token: fakeToken, PollMinutes: 5},
		{Domain: "", Token: "", PollMinutes: 0},
	} {
		enc, err := encryptString(cfg.Token, key)
		if err != nil {
			f.Fatal(err)
		}
		b, _ := json.Marshal(storedConfig{CanvasDomain: cfg.Domain, TokenEnc: enc, PollMinutes: cfg.PollMinutes})
		f.Add(b)
	}
	// A token saved under another key: the US-37 startup crash
	other, _ := encryptString(fakeToken, keyFor("old-hostname"))
	b, _ := json.Marshal(storedConfig{CanvasDomain: "school.instructure.com", TokenEnc: other, PollMinutes: 10})
	f.Add(b)
	for _, s := range []string{
		``,
		`{}`,
		`null`,
		`{"canvas_domain": "x", "canvas_token_enc": "not base64!", "poll_minutes": -3}`,
		`{"canvas_domain": "x", "canvas_token_enc": "AAAA"}`,
		`{"canvas_domain": "x", "canvas_token_enc": "sec`,
		`{"poll_minutes": "five"}`,
	} {
		f.Add([]byte(s))
	}

	f.Fuzz(func(t *testing.T, raw []byte) {
		path := filepath.Join(t.TempDir(), "vio", configFileName)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Fatal(err)
		}

		cfg, exists, err := loadCanvasConfigFrom(path, key)
		if !exists {
			t.Fatalf("an existing file was reported missing")
		}
		if err != nil {
			var unreadable *UnreadableConfigError
			if !errors.As(err, &unreadable) {
				t.Fatalf("load error is not an UnreadableConfigError: %v", err)
			}
			if cfg.Token != "" {
				t.Fatalf("an unreadable config returned a token")
			}
			after, _ := os.ReadFile(path)
			if !bytes.Equal(after, raw) {
				t.Fatalf("an unreadable config file was modified by load")
			}
			return
		}

		if err := saveCanvasConfigTo(path, cfg, key); err != nil {
			t.Fatalf("save after load: %v", err)
		}
		again, _, err := loadCanvasConfigFrom(path, key)
		if err != nil {
			t.Fatalf("reload: %v", err)
		}
		if again != cfg {
			t.Fatalf("save + load changed the config\nfirst:  %+v\nsecond: %+v", cfg, again)
		}
	})
}
