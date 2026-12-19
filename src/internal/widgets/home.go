package widgets

import (
	"VIO/internal/keys"
	"VIO/internal/model"
	"VIO/internal/store"
	"VIO/internal/theme"
	"VIO/internal/views/assignments"
	"VIO/internal/views/tasks"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// homeRow is what a Now list row shows: a task or assignment by kind and
// ID, or a heading or spacer (kind "").
type homeRow struct{ kind, id string }

// homePage is the Home page (US-41): the Today strips and the Now list.
type homePage struct {
	r *Router

	page      *tview.Flex
	hero      *tview.Flex
	list      *tview.List
	empty     *tview.TextView
	older     *tview.TextView
	nextClass *tview.TextView
	nextDue   *tview.TextView
	footer    *tview.TextView

	rows    []homeRow
	lastRow int
	message string
}

// HomeKeys are Home's keys (US-30): its footer and ? overlay.
var HomeKeys = []keys.Binding{
	{Key: "enter", Label: "open", Help: "open the selected task or assignment", Footer: true},
	{Key: "x", Label: "done", Help: "check off the selected task (also space)", Footer: true},
	{Key: "u", Label: "undo", Help: "undo a daily or weekly task's check-off", Footer: true},
	{Key: "z", Label: "snooze", Help: "snooze the selected task until tomorrow, or un-snooze it", Footer: true},
	{Key: "e", Label: "edit", Help: "edit the selected task or manual assignment, or your notes on a Canvas one", Footer: true},
	{Key: "+", Label: "add task", Help: "add a task", Footer: true},
	{Key: "t", Label: "today", Help: "today's schedule", Footer: true},
	{Key: "a", Label: "assignments", Help: "the Assignments page", Footer: true},
	{Key: "c", Label: "canvas", Help: "Canvas settings", Footer: true},
	{Key: "j/k", Label: "move", Help: "move through the Now list (or ↑/↓)"},
}

func newHomePage(r *Router) *homePage {
	h := &homePage{r: r}

	h.list = tview.NewList().
		ShowSecondaryText(false).
		SetHighlightFullLine(true).
		SetSelectedStyle(tcell.StyleDefault.Background(theme.ColSurface).Foreground(theme.ColFg)).
		SetMainTextStyle(tcell.StyleDefault.Foreground(theme.ColFg)).
		SetWrapAround(false)
	h.empty = tview.NewTextView().SetDynamicColors(true).SetTextAlign(tview.AlignCenter)
	h.older = tview.NewTextView().SetDynamicColors(true)

	h.hero = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(h.list, 0, 1, true).
		AddItem(h.empty, 0, 0, false).
		AddItem(h.older, 1, 0, false)
	theme.FramePanel(h.hero.Box, "Now", true)

	addTask := strip(theme.TagKey + "+" + theme.TagReset + " add task")
	h.nextClass = strip("")
	h.nextDue = strip("")
	today := strip(theme.TagKey + "t" + theme.TagReset + " today")
	strips := tview.NewFlex().SetDirection(tview.FlexColumn).
		AddItem(addTask, 14, 0, false).
		AddItem(tview.NewBox(), 1, 0, false).
		AddItem(h.nextClass, 0, 1, false).
		AddItem(tview.NewBox(), 1, 0, false).
		AddItem(h.nextDue, 0, 1, false).
		AddItem(tview.NewBox(), 1, 0, false).
		AddItem(today, 11, 0, false)

	h.footer = newFooter()
	h.page = Frame(SectionHome, r.status, strips, h.hero, h.footer)

	// Skip heading and spacer rows, moving the way the cursor went
	h.list.SetChangedFunc(func(i int, _, _ string, _ rune) {
		if i < 0 || i >= len(h.rows) || h.rows[i].kind != "" {
			h.lastRow = i
			return
		}
		dir := 1
		if i < h.lastRow {
			dir = -1
		}
		next := firstItemRow(h.rows, i, dir)
		if next < 0 {
			next = h.lastRow
		}
		h.lastRow = next
		h.list.SetCurrentItem(next)
	})

	h.page.SetInputCapture(h.handleKey)
	keys.Register("Home", h.page, func() []keys.Binding { return HomeKeys })
	return h
}

// render rebuilds the strips and the Now list as of now, keeping the
// selected row when it is still there.
func (h *homePage) render() {
	keep, keepAt := h.selected(), h.list.GetCurrentItem()
	now := time.Now()
	data := h.r.data

	h.nextClass.SetText(NextClassText(data, now))
	h.nextDue.SetText(NextDueText(data, now))

	groups := data.NowList(now)
	h.list.Clear()
	h.rows = h.rows[:0]
	total := 0
	for gi, g := range groups {
		if gi > 0 {
			h.list.AddItem("", "", 0, nil)
			h.rows = append(h.rows, homeRow{})
		}
		h.list.AddItem(GroupHeading(data, g.CourseIndex), "", 0, nil)
		h.rows = append(h.rows, homeRow{})
		for _, it := range g.Items {
			h.list.AddItem(NowRowText(data, it, now), "", 0, nil)
			h.rows = append(h.rows, homeRow{it.Kind, it.ID})
			total++
		}
	}

	h.hero.SetTitle(fmt.Sprintf(" Now · %d ", total))
	if total == 0 {
		h.hero.ResizeItem(h.list, 0, 0).ResizeItem(h.empty, 0, 1)
		h.empty.SetText(EmptyNowText(data.BucketCounts(now)))
	} else {
		h.hero.ResizeItem(h.list, 0, 1).ResizeItem(h.empty, 0, 0)
	}
	h.older.SetText(OlderMissedText(data.OlderMissed(now)))

	// Stay on the same item; if it left the list (checked off or
	// snoozed), stay at the same place, on the next item or the one above.
	row := -1
	if i := slices.Index(h.rows, keep); keep.kind != "" && i >= 0 {
		row = i
	} else if keepAt >= 0 {
		row = firstItemRow(h.rows, min(keepAt, len(h.rows)-1), 1)
		if row < 0 {
			row = firstItemRow(h.rows, min(keepAt, len(h.rows)-1), -1)
		}
	}
	if row < 0 {
		row = firstItemRow(h.rows, 0, 1)
	}
	if row >= 0 {
		h.lastRow = row
		h.list.SetCurrentItem(row)
	}
	h.showMessage()
}

func (h *homePage) selected() homeRow {
	i := h.list.GetCurrentItem()
	if i < 0 || i >= len(h.rows) {
		return homeRow{}
	}
	return h.rows[i]
}

func (h *homePage) setMessage(msg string) {
	h.message = msg
	h.showMessage()
}

func (h *homePage) showMessage() {
	text := keys.Footer(HomeKeys, keys.RouterGlobal)
	if h.message != "" {
		text += "\n" + h.message
	}
	h.footer.SetText(text)
}

// show puts Home on screen with the Now list focused.
func (h *homePage) show() {
	h.render()
	h.r.setPage(h.page, h.list)
}

func (h *homePage) save() bool {
	if err := store.SaveAppData(*h.r.data); err != nil {
		h.setMessage(theme.TagRed + "Saving failed: " + tview.Escape(err.Error()) + theme.TagReset)
		return false
	}
	h.setMessage("")
	return true
}

func (h *homePage) taskIndex(id string) int {
	return slices.IndexFunc(h.r.data.Tasks, func(t model.Task) bool { return t.ID == id })
}

func (h *homePage) assignmentIndex(id string) int {
	return slices.IndexFunc(h.r.data.Assignments, func(a model.Assignment) bool { return a.ID == id })
}

func (h *homePage) handleKey(event *tcell.EventKey) *tcell.EventKey {
	row := h.selected()
	switch event.Key() {
	case tcell.KeyEnter:
		h.open(row)
		return nil
	case tcell.KeyRune:
		switch event.Rune() {
		case 'j':
			return tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone)
		case 'k':
			return tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone)
		case 'c', 'C':
			h.r.openCanvasSettings()
			return nil
		case 'a', 'A':
			h.r.openAssignments(h.show)
			return nil
		case 't', 'T':
			h.r.openToday("HOME", h.show)
			return nil
		case '+', '=':
			h.editTask(-1)
			return nil
		case 'e', 'E':
			switch row.kind {
			case model.ItemTask:
				if i := h.taskIndex(row.id); i >= 0 {
					h.editTask(i)
				}
			case model.ItemAssignment:
				// A manual assignment opens its form; a Canvas one, the
				// user's notes on it (US-22)
				if i := h.assignmentIndex(row.id); i >= 0 {
					h.editAssignment(row.id, h.show)
				}
			}
			return nil
		case 'x', 'X', ' ', 'u', 'U', 'z', 'Z':
			h.taskAction(row, event.Rune())
			return nil
		}
	}
	return event
}

// taskAction is x (done), u (undo done) and z (snooze) on the selected
// row. Assignments can't be checked off or snoozed in VIO.
func (h *homePage) taskAction(row homeRow, key rune) {
	if row.kind == model.ItemAssignment {
		h.setMessage(theme.TagYellow + "Assignments can't be checked off or snoozed here." + theme.TagReset)
		return
	}
	i := h.taskIndex(row.id)
	if row.kind != model.ItemTask || i < 0 {
		return
	}
	task := &h.r.data.Tasks[i]
	now := time.Now()
	switch key {
	case 'x', 'X', ' ':
		model.CheckOff(task, now)
	case 'u', 'U':
		if !model.UndoDone(task, now) {
			h.setMessage(theme.TagYellow + "Nothing to undo: u works on a daily or weekly task checked off this period." + theme.TagReset)
			return
		}
	case 'z', 'Z':
		model.ToggleSnooze(task, now)
	}
	if h.save() {
		h.render()
	}
}

// editTask opens the task form for data.Tasks[i], or a new task when i < 0.
func (h *homePage) editTask(i int) {
	task := model.Task{Status: model.TaskInProgress}
	title := "[ NEW TASK ]"
	if i >= 0 {
		task = h.r.data.Tasks[i]
		title = "[ EDIT TASK ]"
	}
	form := tasks.TaskForm(h.r.data, task, title, func(saved model.Task) {
		if j := h.taskIndex(saved.ID); j >= 0 && i >= 0 {
			h.r.data.Tasks[j] = saved
		} else {
			h.r.data.Tasks = append(h.r.data.Tasks, saved)
		}
		h.save()
		h.show()
	}, h.show)
	h.r.app.SetRoot(form, true).SetFocus(form)
}

func (h *homePage) editAssignment(id string, cancel func()) {
	if h.assignmentIndex(id) < 0 {
		h.show()
		return
	}
	form := assignments.EditForm(h.r.data, id, func(string) {
		h.save()
		h.show()
	}, cancel)
	if form != nil {
		h.r.app.SetRoot(form, true).SetFocus(form)
	}
}

// open is Enter: the task or assignment page for the selected row.
func (h *homePage) open(row homeRow) {
	app := h.r.app
	switch row.kind {
	case model.ItemTask:
		h.r.setPage(tasks.TaskDetailPage(app, h.r.data, row.id, h.show), nil)
	case model.ItemAssignment:
		var page tview.Primitive
		page = assignments.AssignmentDetailPage(app, h.r.data, row.id, func(action string) {
			switch action {
			case "edit":
				h.editAssignment(row.id, func() { app.SetRoot(page, true).SetFocus(page) })
			case "delete":
				h.confirmDeleteAssignment(row.id)
			default:
				h.show()
			}
		})
		h.r.setPage(page, nil)
	}
}

func (h *homePage) confirmDeleteAssignment(id string) {
	i := h.assignmentIndex(id)
	if i < 0 {
		h.show()
		return
	}
	modal := tview.NewModal().
		SetText(fmt.Sprintf("Delete assignment \"%s\"?", h.r.data.Assignments[i].Name)).
		AddButtons([]string{"Delete", "Cancel"}).
		SetDoneFunc(func(_ int, label string) {
			if j := h.assignmentIndex(id); label == "Delete" && j >= 0 {
				h.r.data.DeleteAssignment(j)
				h.save()
			}
			h.show()
		})
	h.r.app.SetRoot(modal, true).SetFocus(modal)
}

// firstItemRow finds the first task or assignment row from start going in
// dir, or -1 if there is none that way.
func firstItemRow(rows []homeRow, start, dir int) int {
	for i := start; i >= 0 && i < len(rows); i += dir {
		if rows[i].kind != "" {
			return i
		}
	}
	return -1
}

// GroupHeading is a Now list group's heading: the course's short code in
// its color and its full name, or "No course".
func GroupHeading(data *model.AppData, courseIndex int) string {
	if courseIndex < 0 || courseIndex >= len(data.Courses) {
		return theme.TagMuted + "▌ " + theme.TagBold + "No course" + theme.TagReset
	}
	c := data.Courses[courseIndex]
	code := model.ShortCode(c.Code, c.Name)
	s := theme.ColorTag(theme.CourseColor(courseIndex)) + "▌ " + theme.TagBold + tview.Escape(code) + theme.TagReset
	if name := strings.TrimSpace(c.Name); name != "" && name != code {
		s += "  " + theme.TagMuted + tview.Escape(name) + theme.TagReset
	}
	return s
}

// NowRowText is one Now list row: a colored dot, the title with its
// priority (and "started" on an assignment), whether it's a task or an
// assignment, and its due date and state.
func NowRowText(data *model.AppData, it model.NowItem, now time.Time) string {
	var details []string
	dot := theme.TagYellow
	badge := ""
	marks := tasks.PriorityBadge(it.Priority)

	switch it.Kind {
	case model.ItemTask:
		details = append(details, "task")
		if it.Index >= 0 && it.Index < len(data.Tasks) {
			t := data.Tasks[it.Index]
			if model.TaskStatus(t, now) == model.TaskOverdue {
				dot = theme.TagRed
				badge = theme.TagRed + "overdue" + theme.TagReset
			}
			if t.DueAt != nil {
				details = append(details, "due "+DueWhen(*t.DueAt, now))
			}
			details = append(details, tasks.RepeatBadges(t, now)...)
		}
	case model.ItemAssignment:
		details = append(details, "assignment")
		if it.Index >= 0 && it.Index < len(data.Assignments) {
			a := data.Assignments[it.Index]
			state := a.State(now)
			if state != model.AssignmentOpen {
				dot = theme.TagRed
			}
			badge = assignments.StateBadge(state)
			marks = assignments.MetaBadges(data.Meta(a.ID))
			if a.DueAt != nil {
				details = append(details, "due "+DueWhen(*a.DueAt, now))
			}
			if a.Manual {
				details = append(details, "manual")
			}
		}
	}

	s := "  " + dot + "●" + theme.TagReset + " " + tview.Escape(it.Title)
	if marks != "" {
		s += " " + marks
	}
	s += "   " + theme.TagMuted + tview.Escape(strings.Join(details, " · ")) + theme.TagReset
	if badge != "" {
		s += "  " + badge
	}
	return s
}

// EmptyNowText is the hero when nothing is in Now.
func EmptyNowText(counts map[model.TaskBucket]int) string {
	return "\n\n" + theme.TagBold + "Nothing in Now" + theme.TagReset + "\n\n" +
		theme.TagMuted + fmt.Sprintf("Later %d · Brain Dump %d · Archive %d",
		counts[model.BucketLater], counts[model.BucketBrainDump], counts[model.BucketArchive]) + theme.TagReset + "\n\n" +
		theme.TagKey + "+" + theme.TagReset + " to add a task, " + theme.TagKey + "2" + theme.TagReset + " to see every task"
}

// OlderMissedText is the line under the Now list about missed assignments
// too old for it; empty when there are none.
func OlderMissedText(n int) string {
	if n == 0 {
		return ""
	}
	noun := "assignments"
	if n == 1 {
		noun = "assignment"
	}
	return theme.TagMuted + fmt.Sprintf("%d older missing or overdue %s · ", n, noun) + theme.TagReset +
		theme.TagKey + "a" + theme.TagReset + theme.TagMuted + " to see them" + theme.TagReset
}

// NextClassText is the Next class strip: the class on now or the next one
// today, with its course color.
func NextClassText(data *model.AppData, now time.Time) string {
	label := theme.TagMuted + "Next class" + theme.TagReset + "  "
	it, ok := data.NextClass(now)
	if !ok {
		return label + theme.TagMuted + "none left today" + theme.TagReset
	}
	return label + theme.ColorTag(theme.CourseColor(it.CourseIndex)) + "▌" + theme.TagReset + tview.Escape(ClassWhen(it, now))
}

// ClassWhen describes a class meeting: "COMP 490L · now, until 4:45 PM"
// or "COMP 521 · 6:00 PM – 8:15 PM".
func ClassWhen(it model.AgendaItem, now time.Time) string {
	s := it.Title + " · "
	if !it.At.After(now) {
		s += "now, until " + it.End.Format("3:04 PM")
	} else {
		s += it.At.Format("3:04 PM") + " – " + it.End.Format("3:04 PM")
	}
	if it.Location != "" {
		s += " @ " + it.Location
	}
	return s
}

// NextDueText is the Next due strip: the item's name and when it's due.
// The course is left out; the name usually says it.
func NextDueText(data *model.AppData, now time.Time) string {
	label := theme.TagMuted + "Next due" + theme.TagReset + "  "
	it, ok := data.NextDue(now)
	if !ok {
		return label + theme.TagMuted + "nothing coming up" + theme.TagReset
	}
	return label + tview.Escape(it.Title) + theme.TagMuted + " · " + DueWhen(*it.DueAt, now) + theme.TagReset
}

// DueWhen says when something is due relative to now, in local calendar
// days: "today 5:00 PM", "tomorrow 11:59 PM", "yesterday 9:00 AM",
// "Fri 11:59 PM" within the next week, otherwise "Sat Dec 12" (past) or
// "Mon Jan 4, 11:59 PM" (future).
func DueWhen(due, now time.Time) string {
	due, now = due.In(time.Local), now.In(time.Local)
	clock := due.Format("3:04 PM")
	switch days := dayDiff(now, due); {
	case days == 0:
		return "today " + clock
	case days == 1:
		return "tomorrow " + clock
	case days == -1:
		return "yesterday " + clock
	case days > 1 && days < 7:
		return due.Format("Mon") + " " + clock
	case days < 0:
		return due.Format("Mon Jan 2")
	default:
		return due.Format("Mon Jan 2, 3:04 PM")
	}
}

// dayDiff is how many local calendar days b is after a.
func dayDiff(a, b time.Time) int {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	da := time.Date(ay, am, ad, 0, 0, 0, 0, time.UTC)
	db := time.Date(by, bm, bd, 0, 0, 0, 0, time.UTC)
	return int(db.Sub(da).Hours() / 24)
}
