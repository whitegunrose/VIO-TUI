package widgets

import (
	"VIO/internal/keys"
	"VIO/internal/model"
	"VIO/internal/views/assignments"
	"VIO/internal/views/calendar"
	"VIO/internal/views/courses"
	"VIO/internal/views/notes"
	"VIO/internal/views/schedule"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Router switches between VIO's pages (US-41). Keys 1–6 open the nav
// bar's sections from any page, except while typing; Esc on a page goes
// back to where it was opened from.
type Router struct {
	app    *tview.Application
	data   *model.AppData
	status *SyncStatus
	canvas func()

	home  *homePage
	tasks *tasksPage
	// current is the page the router last put on screen. Digits only
	// switch pages while focus is inside it, so they never fire in a form,
	// pop-up or open dropdown that a page put on screen over itself.
	current tview.Primitive
}

// NewRouter builds the router and the Home page. Call SetCanvasSettings
// before showing anything.
func NewRouter(app *tview.Application, data *model.AppData) *Router {
	r := &Router{app: app, data: data, status: newSyncStatus()}
	r.home = newHomePage(r)
	r.tasks = newTasksPage(r)
	return r
}

// Status is the Canvas sync indicator shown in every frame's nav bar.
func (r *Router) Status() *SyncStatus { return r.status }

// SetCanvasSettings sets what the c key opens.
func (r *Router) SetCanvasSettings(open func()) { r.canvas = open }

func (r *Router) openCanvasSettings() {
	if r.canvas != nil {
		r.canvas()
	}
}

// Refresh redraws Home from the data, after a Canvas sync or as the clock
// moves on, and the Tasks page too while it is on screen. Both keep the
// selected row.
func (r *Router) Refresh() {
	r.home.render()
	if r.current == r.tasks.page {
		r.tasks.render()
	}
}

// Show opens one of the nav bar's sections.
func (r *Router) Show(s Section) {
	home := func() { r.Show(SectionHome) }
	switch s {
	case SectionHome:
		r.home.show()
	case SectionTasks:
		r.tasks.open()
	case SectionSchool:
		r.setPage(schoolHubPage(r))
	case SectionApplications:
		r.setPage(placeholderPage(r, s, "Grad-school applications aren't in VIO yet."))
	case SectionOrgs:
		r.setPage(placeholderPage(r, s, "Orgs and extracurriculars aren't in VIO yet."))
	case SectionMisc:
		r.setPage(notes.NotesPage(r.app, r.data, home), nil)
	}
}

func (r *Router) openAssignments(back func()) {
	r.setPage(assignments.AssignmentsPage(r.app, r.data, back), nil)
}

func (r *Router) openCalendar(back func()) {
	r.setPage(calendar.CalendarPage(r.app, r.data, back), nil)
}

func (r *Router) openCourses(back func()) {
	r.setPage(courses.CoursesPage(r.app, r.data, back), nil)
}

// openToday opens today's schedule; label names where Esc goes back to.
func (r *Router) openToday(label string, back func()) {
	r.setPage(schedule.DayPage(r.app, r.data, time.Now(), label, back), nil)
}

// setPage puts a page on screen and focuses focus (the page itself when
// nil).
func (r *Router) setPage(page, focus tview.Primitive) {
	if focus == nil {
		focus = page
	}
	r.current = page
	r.app.SetRoot(page, true).SetFocus(focus)
}

// Capture is the app-wide key handler (US-30). On any page with a key
// list (keys.Register), ? shows that list and q quits; 1–6 open a section
// from a page the router opened. None of them fire while the user is
// typing or a form or pop-up is on screen.
func (r *Router) Capture(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() != tcell.KeyRune || event.Modifiers()&(tcell.ModAlt|tcell.ModCtrl) != 0 {
		return event
	}
	ch := event.Rune()
	if ch == '?' || ch == 'q' || ch == 'Q' {
		if IsTyping(r.app.GetFocus()) {
			return event
		}
		name, page, bindings, ok := keys.Focused()
		if !ok {
			return event
		}
		if ch == '?' {
			r.showKeys(name, page, bindings)
		} else {
			r.app.Stop()
		}
		return nil
	}
	if ch < '1' || ch > '6' || !r.canSwitch() {
		return event
	}
	r.Show(Section(ch - '0'))
	return nil
}

func (r *Router) canSwitch() bool {
	if r.current == nil || !r.current.HasFocus() {
		return false
	}
	return !IsTyping(r.app.GetFocus())
}

// IsTyping reports whether keys sent to p are text or form input, where
// a digit must not switch pages.
func IsTyping(p tview.Primitive) bool {
	switch p.(type) {
	case *tview.InputField, *tview.TextArea, *tview.DropDown, *tview.Checkbox,
		*tview.Form, *tview.Button, *tview.Modal:
		return true
	}
	return false
}
