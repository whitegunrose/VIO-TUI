package widgets

import (
	"VIO/internal/model"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func tasksTestData(la *time.Location) (*model.AppData, time.Time) {
	now := time.Date(2026, 12, 15, 16, 3, 0, 0, la) // Tuesday
	at := func(month time.Month, day, hour, min int) *time.Time {
		v := time.Date(2026, month, day, hour, min, 0, 0, la)
		return &v
	}
	tomorrow := time.Date(2026, 12, 16, 9, 0, 0, 0, la)
	return &model.AppData{
		Courses: []model.Course{
			{ID: "c467", Code: "COMP 467-16799-FA2026", Name: "COMP 467 MULTIMEDIA SYSTEM - (16799-FA2026)"},
			{ID: "g112", Code: "GEOL 112-17111-FA2026", Name: "GEOL 112 LIFE THR TIME LAB - (17111-FA2026)"},
		},
		Tasks: []model.Task{
			{ID: "t1", Title: "Gym", Cadence: model.CadenceDaily, Status: model.TaskInProgress},
			{ID: "t2", Title: "Storyboard", CourseID: "c467", Status: model.TaskInProgress, DueAt: at(12, 16, 23, 59)},
			{ID: "t3", Title: "Lab notes", CourseID: "g112", Status: model.TaskOverdue, DueAt: at(12, 14, 17, 0)},
			{ID: "t4", Title: "Laundry", Status: model.TaskInProgress, DueAt: at(12, 15, 20, 0), SnoozeUntil: &tomorrow},
			{ID: "t5", Title: "Zine idea", Status: model.TaskInProgress},
			{ID: "t6", Title: "Old quiz prep", CourseID: "g112", Status: "complete", DueAt: at(12, 1, 9, 0)},
		},
	}, now
}

func TestNextBucketUS46(t *testing.T) {
	want := map[model.TaskBucket]model.TaskBucket{
		model.BucketNow:       model.BucketLater,
		model.BucketLater:     model.BucketBrainDump,
		model.BucketBrainDump: model.BucketArchive,
		model.BucketArchive:   model.BucketNow,
	}
	for from, to := range want {
		if got := NextBucket(from); got != to {
			t.Errorf("NextBucket(%s) = %s, want %s", from, got, to)
		}
	}
}

func TestBucketTabsTextUS46(t *testing.T) {
	data, now := tasksTestData(useLA(t))
	got := plain(BucketTabsText(model.BucketLater, data.BucketCounts(now)))
	if want := "tab  Now 3   Later 1   Brain Dump 1   Archive 1 "; got != want {
		t.Errorf("BucketTabsText = %q, want %q", got, want)
	}
	if got, want := plain(TaskOrderText(false)), "g order: by priority, due"; got != want {
		t.Errorf("TaskOrderText(false) = %q, want %q", got, want)
	}
	if got, want := plain(TaskOrderText(true)), "g order: by course"; got != want {
		t.Errorf("TaskOrderText(true) = %q, want %q", got, want)
	}
}

func TestTaskRowsUS46(t *testing.T) {
	data, now := tasksTestData(useLA(t))
	items := data.BucketTasks(model.BucketNow, now)

	// By due date: each row names its course
	var rows []string
	for _, it := range items {
		rows = append(rows, plain(TaskRowText(data, it, true, now)))
	}
	want := []string{
		"  ● Lab notes   GEOL 112 · due yesterday 5:00 PM  overdue",
		"  ● Storyboard   COMP 467 · due tomorrow 11:59 PM",
		"  ● Gym   ↻ daily",
	}
	if strings.Join(rows, "\n") != strings.Join(want, "\n") {
		t.Errorf("rows by due date =\n%s\nwant\n%s", strings.Join(rows, "\n"), strings.Join(want, "\n"))
	}

	// Grouped by course: the heading names the course, rows don't
	rows = rows[:0]
	for _, g := range data.GroupByCourse(items) {
		rows = append(rows, plain(GroupHeading(data, g.CourseIndex)))
		for _, it := range g.Items {
			rows = append(rows, plain(TaskRowText(data, it, false, now)))
		}
	}
	want = []string{
		"▌ COMP 467  COMP 467 MULTIMEDIA SYSTEM - (16799-FA2026)",
		"  ● Storyboard   due tomorrow 11:59 PM",
		"▌ GEOL 112  GEOL 112 LIFE THR TIME LAB - (17111-FA2026)",
		"  ● Lab notes   due yesterday 5:00 PM  overdue",
		"▌ No course",
		"  ● Gym   ↻ daily",
	}
	if strings.Join(rows, "\n") != strings.Join(want, "\n") {
		t.Errorf("rows by course =\n%s\nwant\n%s", strings.Join(rows, "\n"), strings.Join(want, "\n"))
	}

	// Snoozed, undated and done tasks
	others := map[model.TaskBucket]string{
		model.BucketLater:     "  ● Laundry   due today 8:00 PM · snoozed until Wed",
		model.BucketBrainDump: "  ● Zine idea",
		model.BucketArchive:   "  ✓ Old quiz prep   GEOL 112 · due Tue Dec 1",
	}
	for b, want := range others {
		items := data.BucketTasks(b, now)
		if len(items) != 1 {
			t.Fatalf("bucket %s has %d tasks, want 1", b, len(items))
		}
		if got := plain(TaskRowText(data, items[0], true, now)); got != want {
			t.Errorf("%s row = %q, want %q", b, got, want)
		}
	}
}

// Key 2 opens the Tasks page on Now; Tab cycles the buckets and g the
// order. The order stays when 2 opens the page again, the bucket doesn't.
// Uses only keys that don't save.
func TestTasksPageKeysUS46(t *testing.T) {
	data, _ := tasksTestData(useLA(t))
	r := NewRouter(tview.NewApplication(), data)
	r.Show(SectionHome)
	if ev := r.Capture(digit('2')); ev != nil {
		t.Fatal("2 on Home didn't open the Tasks page")
	}
	p := r.tasks
	if r.current != p.page || p.bucket != model.BucketNow || p.byCourse {
		t.Fatalf("2 opened bucket %s (by course %v), want Now by due date", p.bucket, p.byCourse)
	}
	tab := tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone)
	for _, want := range []model.TaskBucket{model.BucketLater, model.BucketBrainDump, model.BucketArchive, model.BucketNow, model.BucketLater} {
		if ev := p.handleKey(tab); ev != nil {
			t.Fatal("Tab wasn't handled")
		}
		if p.bucket != want {
			t.Fatalf("Tab went to %s, want %s", p.bucket, want)
		}
		if title, prefix := p.hero.GetTitle(), " "+bucketNames[want]+" · "; !strings.HasPrefix(title, prefix) {
			t.Errorf("hero title = %q, want it to start with %q", title, prefix)
		}
	}

	p.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	if !p.byCourse {
		t.Fatal("g didn't switch to grouped by course")
	}
	r.Show(SectionHome)
	r.Capture(digit('2'))
	if p.bucket != model.BucketNow || !p.byCourse {
		t.Errorf("reopened on %s (by course %v), want Now and still by course", p.bucket, p.byCourse)
	}
	p.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	if p.byCourse {
		t.Error("g didn't switch back to due-date order")
	}

	// Heading rows are skipped: the selection is always a task
	p.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	if row := p.selected(); row.kind != model.ItemTask {
		t.Errorf("selected row %+v after grouping, want a task", row)
	}

	// An empty bucket shows its line and selects nothing
	data.Tasks = data.Tasks[:0]
	p.render()
	if row := p.selected(); row.kind != "" {
		t.Errorf("selected %+v in an empty bucket", row)
	}
	if main, _ := p.list.GetItemText(1); !strings.Contains(plain(main), "Nothing in Now") {
		t.Errorf("empty bucket line = %q", main)
	}

	if ev := p.handleKey(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone)); ev != nil || r.current == p.page {
		t.Error("Esc didn't go back to Home")
	}
}

// Rows show the priority after the title, and "started" on assignments
// (US-22). No priority shows nothing.
func TestPriorityBadgesUS22(t *testing.T) {
	data, now := homeTestData(useLA(t))
	data.Tasks[0].Priority = model.PriorityHigh
	data.AssignmentMeta = map[string]model.AssignmentMeta{
		"a1": {Priority: model.PriorityMedium, Started: true},
		"a2": {Priority: model.PriorityLow},
	}
	var rows []string
	for _, g := range data.NowList(now) {
		for _, it := range g.Items {
			rows = append(rows, plain(NowRowText(data, it, now)))
		}
	}
	want := []string{
		`  ● Project 4 "The Crucible" !! ▶ started   assignment · due tomorrow 11:59 PM`,
		"  ● Chasing Coral Lab !   assignment · due Tue Dec 1  MISSING",
		"  ● Gym !!!   task · ↻ daily",
	}
	if strings.Join(rows, "\n") != strings.Join(want, "\n") {
		t.Errorf("Home rows =\n%s\nwant\n%s", strings.Join(rows, "\n"), strings.Join(want, "\n"))
	}

	items := data.BucketTasks(model.BucketNow, now)
	if got, want := plain(TaskRowText(data, items[0], true, now)), "  ● Gym !!!   ↻ daily"; got != want {
		t.Errorf("Tasks row = %q, want %q", got, want)
	}
	data.Tasks[0].Priority = ""
	if got, want := plain(TaskRowText(data, items[0], true, now)), "  ● Gym   ↻ daily"; got != want {
		t.Errorf("Tasks row with no priority = %q, want %q", got, want)
	}
}
