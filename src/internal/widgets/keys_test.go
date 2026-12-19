package widgets

import (
	"VIO/internal/keys"
	"VIO/internal/views/assignments"
	"VIO/internal/views/calendar"
	"VIO/internal/views/courses"
	"VIO/internal/views/detail"
	"VIO/internal/views/notes"
	"VIO/internal/views/schedule"
	"VIO/internal/views/tasks"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// No page binds a key twice, counting the keys that work everywhere
// (US-30). Pages on the shared frame also have 1–6.
func TestPageKeysHaveNoDuplicatesUS30(t *testing.T) {
	pages := map[string]struct {
		bindings []keys.Binding
		global   []keys.Binding
	}{
		"Home":                    {HomeKeys, keys.RouterGlobal},
		"Tasks":                   {TasksKeys, keys.RouterGlobal},
		"School":                  {SchoolKeys, keys.RouterGlobal},
		"Placeholder":             {PlaceholderKeys, keys.RouterGlobal},
		"Calendar week":           {calendar.WeekKeys, keys.RouterGlobal},
		"Calendar month":          {calendar.MonthKeys, keys.RouterGlobal},
		"Courses":                 {courses.ListKeys, keys.RouterGlobal},
		"Courses editor":          {courses.EditKeys, keys.Global},
		"Course page":             {courses.CourseKeys, keys.RouterGlobal},
		"Course page with m":      {courses.CourseEditKeys, keys.RouterGlobal},
		"Notes":                   {notes.ListKeys, keys.RouterGlobal},
		"Notes editor":            {notes.EditKeys, keys.Global},
		"Day schedule":            {schedule.DayKeys, keys.RouterGlobal},
		"Assignments":             {assignments.ListKeys(false), keys.RouterGlobal},
		"Assignments (submitted)": {assignments.ListKeys(true), keys.RouterGlobal},
		"Canvas assignment":       {assignments.CanvasAssignmentKeys, keys.RouterGlobal},
		"Manual assignment":       {assignments.ManualAssignmentKeys, keys.RouterGlobal},
		"Task":                    {tasks.TaskPageKeys, keys.RouterGlobal},
		"Missing assignment":      {[]keys.Binding{detail.Back}, keys.RouterGlobal},
	}
	for name, p := range pages {
		if d := keys.Duplicates(p.bindings, p.global, []keys.Binding{keys.QuitAlias}); len(d) != 0 {
			t.Errorf("%s binds %v more than once", name, d)
		}
		for _, b := range p.bindings {
			if b.Key == "" || b.Label == "" {
				t.Errorf("%s has a binding without a key or label: %+v", name, b)
			}
		}
	}
}

// ? opens the key list for the page on screen, and ? or Esc closes it,
// with focus back where it was.
func TestQuestionMarkShowsPageKeysUS30(t *testing.T) {
	data, _ := homeTestData(useLA(t))
	app := tview.NewApplication()
	r := NewRouter(app, data)
	r.Show(SectionHome)

	if ev := r.Capture(digit('?')); ev != nil {
		t.Fatal("? on Home wasn't handled")
	}
	view, ok := app.GetFocus().(*tview.TextView)
	if !ok {
		t.Fatalf("focus after ? is %T, want the key list", app.GetFocus())
	}
	text := plain(view.GetText(false))
	for _, want := range []string{"On this page", "open the selected task or assignment", "Everywhere", "1–6", "quit VIO"} {
		if !strings.Contains(text, want) {
			t.Errorf("key list doesn't mention %q:\n%s", want, text)
		}
	}
	if title := view.GetTitle(); !strings.Contains(title, "Keys · Home") {
		t.Errorf("key list title = %q", title)
	}

	// While it's open, digits and q don't fire: the list has focus
	if ev := r.Capture(digit('2')); ev == nil {
		t.Error("2 switched pages while the key list was open")
	}
	if ev := r.Capture(digit('q')); ev == nil {
		t.Error("q was taken while the key list was open")
	}

	// ? closes it
	view.InputHandler()(digit('?'), func(p tview.Primitive) { app.SetFocus(p) })
	if app.GetFocus() != r.home.list {
		t.Fatalf("focus after closing is %T, want Home's list", app.GetFocus())
	}

	// On the Tasks page it lists the Tasks keys; Esc closes it
	r.Show(SectionTasks)
	r.Capture(digit('?'))
	view = app.GetFocus().(*tview.TextView)
	if text := plain(view.GetText(false)); !strings.Contains(text, "next bucket") {
		t.Errorf("Tasks key list:\n%s", text)
	}
	view.InputHandler()(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone), func(p tview.Primitive) { app.SetFocus(p) })
	if app.GetFocus() != r.tasks.list {
		t.Errorf("focus after Esc is %T, want the Tasks list", app.GetFocus())
	}
}

// ? and q are typed, not taken, in text fields and on screens with no
// key list.
func TestGlobalKeysLeaveTypingAloneUS30(t *testing.T) {
	data, _ := homeTestData(useLA(t))
	app := tview.NewApplication()
	r := NewRouter(app, data)
	r.Show(SectionHome)

	field := tview.NewInputField()
	page := tview.NewFlex().AddItem(field, 0, 1, true)
	keys.Register("Test page with a field", page, func() []keys.Binding { return nil })
	r.setPage(page, field)
	for _, ch := range []rune{'?', 'q', 'Q'} {
		if ev := r.Capture(digit(ch)); ev == nil {
			t.Errorf("%c in a text field was taken", ch)
		}
	}

	// A form put on screen over a page
	form := tview.NewForm().AddFormItem(tview.NewInputField())
	app.SetRoot(form, true).SetFocus(form)
	if ev := r.Capture(digit('?')); ev == nil {
		t.Error("? in a form was taken")
	}

	// A screen that never registered keys
	box := tview.NewTextView()
	app.SetRoot(box, true).SetFocus(box)
	if ev := r.Capture(digit('?')); ev == nil {
		t.Error("? was taken on a screen with no key list")
	}

	// q on Home quits (Stop on an app that isn't running does nothing)
	r.Show(SectionHome)
	if ev := r.Capture(digit('q')); ev != nil {
		t.Error("q on Home wasn't handled")
	}
}
