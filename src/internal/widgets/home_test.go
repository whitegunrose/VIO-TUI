package widgets

import (
	"VIO/internal/model"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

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

func TestDueWhenUS41(t *testing.T) {
	la := useLA(t)
	now := time.Date(2026, 12, 15, 16, 3, 0, 0, la) // Tuesday
	cases := []struct {
		due  time.Time
		want string
	}{
		{time.Date(2026, 12, 15, 17, 0, 0, 0, la), "today 5:00 PM"},
		{time.Date(2026, 12, 16, 23, 59, 0, 0, la), "tomorrow 11:59 PM"},
		{time.Date(2026, 12, 14, 9, 0, 0, 0, la), "yesterday 9:00 AM"},
		{time.Date(2026, 12, 18, 23, 59, 0, 0, la), "Fri 11:59 PM"},
		{time.Date(2026, 12, 12, 23, 59, 0, 0, la), "Sat Dec 12"},
		{time.Date(2026, 12, 22, 23, 59, 0, 0, la), "Tue Dec 22, 11:59 PM"},
		// a UTC time is shown on its local day
		{time.Date(2026, 12, 16, 7, 59, 0, 0, time.UTC), "today 11:59 PM"}, // 11:59 PM on Dec 15 in LA
	}
	for _, c := range cases {
		if got := DueWhen(c.due, now); got != c.want {
			t.Errorf("DueWhen(%v) = %q, want %q", c.due, got, c.want)
		}
	}
}

func homeTestData(la *time.Location) (*model.AppData, time.Time) {
	now := time.Date(2026, 12, 15, 16, 3, 0, 0, la)
	crucible := time.Date(2026, 12, 16, 23, 59, 0, 0, la)
	coral := time.Date(2026, 12, 1, 14, 15, 0, 0, la)
	old := time.Date(2026, 10, 6, 23, 59, 0, 0, la)
	return &model.AppData{
		Courses: []model.Course{
			{ID: "c467", Code: "COMP 467-16799-FA2026", Name: "COMP 467 MULTIMEDIA SYSTEM - (16799-FA2026)"},
			{ID: "c490l", Code: "COMP 490L-16848-FA2026", Name: "COMP 490L SR PROJECT LAB I - (16848-FA2026)",
				Meetings: []model.Meeting{{Days: []string{"Tue", "Thu"}, Start: "15:30", End: "16:45"}}},
			{ID: "g112", Code: "GEOL 112-17111-FA2026", Name: "GEOL 112 LIFE THR TIME LAB - (17111-FA2026)"},
		},
		Assignments: []model.Assignment{
			{ID: "a1", CourseID: "c467", Name: `Project 4 "The Crucible"`, DueAt: &crucible},
			{ID: "a2", CourseID: "g112", Name: "Chasing Coral Lab", DueAt: &coral, IsMissing: true},
			{ID: "a3", CourseID: "c490l", Name: "Design Sketch", DueAt: &old, IsMissing: true},
		},
		Tasks: []model.Task{{ID: "t1", Title: "Gym", Cadence: model.CadenceDaily, Status: model.TaskInProgress}},
	}, now
}

func TestHomeStripsUS41(t *testing.T) {
	data, now := homeTestData(useLA(t))

	if got, want := plain(NextClassText(data, now)), "Next class  ▌COMP 490L · now, until 4:45 PM"; got != want {
		t.Errorf("NextClassText = %q, want %q", got, want)
	}
	// Next due shows the name and time, not the course
	if got, want := plain(NextDueText(data, now)), `Next due  Project 4 "The Crucible" · tomorrow 11:59 PM`; got != want {
		t.Errorf("NextDueText = %q, want %q", got, want)
	}

	late := now.Add(5 * time.Hour)
	empty := &model.AppData{}
	if got := plain(NextClassText(data, late)); got != "Next class  none left today" {
		t.Errorf("NextClassText after classes = %q", got)
	}
	if got := plain(NextDueText(empty, now)); got != "Next due  nothing coming up" {
		t.Errorf("NextDueText with nothing due = %q", got)
	}
}

func TestHomeRowsUS41(t *testing.T) {
	data, now := homeTestData(useLA(t))
	groups := data.NowList(now)

	var rows []string
	for _, g := range groups {
		rows = append(rows, plain(GroupHeading(data, g.CourseIndex)))
		for _, it := range g.Items {
			rows = append(rows, plain(NowRowText(data, it, now)))
		}
	}
	want := []string{
		"▌ COMP 467  COMP 467 MULTIMEDIA SYSTEM - (16799-FA2026)",
		`  ● Project 4 "The Crucible"   assignment · due tomorrow 11:59 PM`,
		"▌ GEOL 112  GEOL 112 LIFE THR TIME LAB - (17111-FA2026)",
		"  ● Chasing Coral Lab   assignment · due Tue Dec 1  MISSING",
		"▌ No course",
		"  ● Gym   task · ↻ daily",
	}
	if strings.Join(rows, "\n") != strings.Join(want, "\n") {
		t.Errorf("rows =\n%s\nwant\n%s", strings.Join(rows, "\n"), strings.Join(want, "\n"))
	}

	if got := plain(OlderMissedText(data.OlderMissed(now))); got != "1 older missing or overdue assignment · a to see them" {
		t.Errorf("OlderMissedText = %q", got)
	}
	if got := OlderMissedText(0); got != "" {
		t.Errorf("OlderMissedText(0) = %q, want empty", got)
	}
	empty := plain(EmptyNowText(map[model.TaskBucket]int{model.BucketArchive: 2}))
	if !strings.Contains(empty, "Nothing in Now") || !strings.Contains(empty, "Later 0 · Brain Dump 0 · Archive 2") {
		t.Errorf("EmptyNowText = %q", empty)
	}
}

func TestNavTextUS41(t *testing.T) {
	got := plain(NavText(SectionSchool))
	for _, want := range []string{"1 Home", "2 Tasks", "3 School", "4 Applications", "5 Orgs", "6 Misc"} {
		if !strings.Contains(got, want) {
			t.Errorf("nav %q is missing %q", got, want)
		}
	}
	if !strings.Contains(NavText(SectionSchool), "[#1a1b26:#7aa2f7:b] 3 School ") {
		t.Errorf("nav doesn't highlight the active section: %q", NavText(SectionSchool))
	}
}

func TestSchoolHubLinesUS41(t *testing.T) {
	data, now := homeTestData(useLA(t))
	lines := SchoolHubLines(data, now)
	want := [][2]string{
		{"Calendar", "Week and month views · 2 class meetings a week"},
		{"Courses", "3 courses · 1 with meeting times"},
		{"Assignments", "1 due in the next 7 days · 2 missing or overdue · 0 with no due date yet"},
		{"Today's schedule", "1 class today · next: COMP 490L · now, until 4:45 PM"},
	}
	for i := range want {
		if i >= len(lines) || lines[i] != want[i] {
			t.Errorf("hub line %d = %v, want %v", i, lines, want[i])
		}
	}
}

func digit(r rune) *tcell.EventKey { return tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone) }

// Digits switch pages from a page the router opened, but are left alone
// while a form, a text field or a pop-up is on screen.
func TestDigitsSwitchPagesExceptWhileTypingUS41(t *testing.T) {
	data, _ := homeTestData(useLA(t))
	app := tview.NewApplication()
	r := NewRouter(app, data)
	r.Show(SectionHome)

	if ev := r.Capture(digit('3')); ev != nil {
		t.Fatal("3 on Home didn't switch pages")
	}
	if ev := r.Capture(digit('1')); ev != nil {
		t.Fatal("1 on the School hub didn't switch pages")
	}
	if ev := r.Capture(digit('7')); ev == nil {
		t.Error("7 was swallowed; only 1–6 switch pages")
	}

	// A form put on screen over Home: digits are typed
	field := tview.NewInputField()
	form := tview.NewForm().AddFormItem(field)
	app.SetRoot(form, true).SetFocus(field)
	if ev := r.Capture(digit('2')); ev == nil {
		t.Error("2 in a form's text field switched pages")
	}

	// A text field inside a routed page: digits are typed too
	page := tview.NewFlex().AddItem(field, 0, 1, true)
	r.setPage(page, field)
	if ev := r.Capture(digit('2')); ev == nil {
		t.Error("2 in a page's text field switched pages")
	}

	// Alt+digit is left alone
	r.Show(SectionHome)
	if ev := r.Capture(tcell.NewEventKey(tcell.KeyRune, '2', tcell.ModAlt)); ev == nil {
		t.Error("Alt+2 switched pages")
	}
}
