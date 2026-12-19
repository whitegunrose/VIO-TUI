package widgets

import (
	"VIO/internal/keys"
	"VIO/internal/model"
	"VIO/internal/store"
	"VIO/internal/theme"
	"VIO/internal/views/tasks"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// bucketNames are the Tasks page's tab labels.
var bucketNames = map[model.TaskBucket]string{
	model.BucketNow:       "Now",
	model.BucketLater:     "Later",
	model.BucketBrainDump: "Brain Dump",
	model.BucketArchive:   "Archive",
}

// bucketEmpty is the hero's line when a bucket has no tasks.
var bucketEmpty = map[model.TaskBucket]string{
	model.BucketNow:       "Nothing in Now: no task is due in the next 7 days or overdue.",
	model.BucketLater:     "Nothing in Later: no task is snoozed, done for this period or due after the next 7 days.",
	model.BucketBrainDump: "Nothing in Brain Dump: tasks with no due date land here.",
	model.BucketArchive:   "Nothing in Archive: finished one-off tasks land here.",
}

// tasksPage is the Tasks page (US-46): one bucket at a time, cycled with
// Tab, ordered by priority and due date, or grouped by course (g).
type tasksPage struct {
	r *Router

	page   *tview.Flex
	hero   *tview.Flex
	list   *tview.List
	tabs   *tview.TextView
	order  *tview.TextView
	footer *tview.TextView

	bucket   model.TaskBucket
	byCourse bool // kept while VIO runs, back to priority and due-date order on the next launch

	rows    []homeRow
	lastRow int
	message string
}

// TasksKeys are the Tasks page's keys (US-30): its footer and ? overlay.
var TasksKeys = []keys.Binding{
	{Key: "tab", Label: "bucket", Help: "next bucket: Now, Later, Brain Dump, Archive", Footer: true},
	{Key: "g", Label: "order", Help: "order by priority and due date, or group by course", Footer: true},
	{Key: "enter", Label: "open", Help: "open the selected task", Footer: true},
	{Key: "x", Label: "done", Help: "check off the selected task (also space)", Footer: true},
	{Key: "u", Label: "undo", Help: "undo a daily or weekly task's check-off", Footer: true},
	{Key: "z", Label: "snooze", Help: "snooze the selected task until tomorrow, or un-snooze it", Footer: true},
	{Key: "+", Label: "add", Help: "add a task", Footer: true},
	{Key: "e", Label: "edit", Help: "edit the selected task", Footer: true},
	{Key: "-", Label: "delete", Help: "delete the selected task (also d)", Footer: true},
	{Key: "j/k", Label: "move", Help: "move through the list (or ↑/↓)", Footer: true},
	{Key: "esc", Label: "home", Help: "back to Home", Footer: true},
}

func newTasksPage(r *Router) *tasksPage {
	p := &tasksPage{r: r, bucket: model.BucketNow}

	p.list = tview.NewList().
		ShowSecondaryText(false).
		SetHighlightFullLine(true).
		SetSelectedStyle(tcell.StyleDefault.Background(theme.ColSurface).Foreground(theme.ColFg)).
		SetMainTextStyle(tcell.StyleDefault.Foreground(theme.ColFg)).
		SetWrapAround(false)
	p.hero = tview.NewFlex().SetDirection(tview.FlexRow).AddItem(p.list, 0, 1, true)
	theme.FramePanel(p.hero.Box, "Tasks", true)

	p.tabs = strip("")
	p.order = strip("")
	strips := tview.NewFlex().SetDirection(tview.FlexColumn).
		AddItem(p.tabs, 0, 1, false).
		AddItem(tview.NewBox(), 1, 0, false).
		AddItem(p.order, 30, 0, false)

	p.footer = newFooter()
	p.page = Frame(SectionTasks, r.status, strips, p.hero, p.footer)

	// Skip heading, spacer and empty-state rows, moving the way the cursor went
	p.list.SetChangedFunc(func(i int, _, _ string, _ rune) {
		if i < 0 || i >= len(p.rows) || p.rows[i].kind != "" {
			p.lastRow = i
			return
		}
		dir := 1
		if i < p.lastRow {
			dir = -1
		}
		next := firstItemRow(p.rows, i, dir)
		if next < 0 {
			next = p.lastRow
		}
		p.lastRow = next
		p.list.SetCurrentItem(next)
	})

	p.page.SetInputCapture(p.handleKey)
	keys.Register("Tasks", p.page, func() []keys.Binding { return TasksKeys })
	return p
}

// open is key 2: the page on the Now view, in the order last chosen.
func (p *tasksPage) open() {
	p.bucket = model.BucketNow
	p.list.SetCurrentItem(0)
	p.message = ""
	p.show()
}

// show puts the page on screen as it was, with the list focused.
func (p *tasksPage) show() {
	p.render()
	p.r.setPage(p.page, p.list)
}

// render rebuilds the tabs and the current bucket's list as of now,
// keeping the selected task when it is still in the bucket.
func (p *tasksPage) render() {
	keep, keepAt := p.selected(), p.list.GetCurrentItem()
	p.fill(time.Now())
	p.restore(keep, keepAt)
	p.showMessage()
}

func (p *tasksPage) fill(now time.Time) {
	data := p.r.data
	items := data.BucketTasks(p.bucket, now)

	p.tabs.SetText(BucketTabsText(p.bucket, data.BucketCounts(now)))
	p.order.SetText(TaskOrderText(p.byCourse))
	p.hero.SetTitle(fmt.Sprintf(" %s · %d ", bucketNames[p.bucket], len(items)))

	p.list.Clear()
	p.rows = p.rows[:0]
	add := func(text string, row homeRow) {
		p.list.AddItem(text, "", 0, nil)
		p.rows = append(p.rows, row)
	}
	switch {
	case len(items) == 0:
		add("", homeRow{})
		add("  "+theme.TagMuted+bucketEmpty[p.bucket]+theme.TagReset, homeRow{})
	case p.byCourse:
		for gi, g := range data.GroupByCourse(items) {
			if gi > 0 {
				add("", homeRow{})
			}
			add(GroupHeading(data, g.CourseIndex), homeRow{})
			for _, it := range g.Items {
				add(TaskRowText(data, it, false, now), homeRow{it.Kind, it.ID})
			}
		}
	default:
		for _, it := range items {
			add(TaskRowText(data, it, true, now), homeRow{it.Kind, it.ID})
		}
	}
}

// restore selects keep again, or the row at keepAt (the next task, or the
// one above) when keep left the list.
func (p *tasksPage) restore(keep homeRow, keepAt int) {
	row := -1
	if i := slices.Index(p.rows, keep); keep.kind != "" && i >= 0 {
		row = i
	} else if keepAt >= 0 && len(p.rows) > 0 {
		at := min(keepAt, len(p.rows)-1)
		row = firstItemRow(p.rows, at, 1)
		if row < 0 {
			row = firstItemRow(p.rows, at, -1)
		}
	}
	if row < 0 {
		row = firstItemRow(p.rows, 0, 1)
	}
	if row < 0 {
		row = 0
	}
	p.lastRow = row
	p.list.SetCurrentItem(row)
}

func (p *tasksPage) selected() homeRow {
	i := p.list.GetCurrentItem()
	if i < 0 || i >= len(p.rows) {
		return homeRow{}
	}
	return p.rows[i]
}

// selectTask switches to the bucket the task is in now and selects it.
func (p *tasksPage) selectTask(id string) {
	i := p.taskIndex(id)
	if i < 0 {
		return
	}
	now := time.Now()
	p.bucket = model.Bucket(p.r.data.Tasks[i], now)
	p.fill(now)
	p.restore(homeRow{model.ItemTask, id}, 0)
}

func (p *tasksPage) setMessage(msg string) {
	p.message = msg
	p.showMessage()
}

func (p *tasksPage) showMessage() {
	text := keys.Footer(TasksKeys, keys.RouterGlobal)
	if p.message != "" {
		text += "\n" + p.message
	}
	p.footer.SetText(text)
}

func (p *tasksPage) save() bool {
	if err := store.SaveAppData(*p.r.data); err != nil {
		p.setMessage(theme.TagRed + "Saving failed: " + tview.Escape(err.Error()) + theme.TagReset)
		return false
	}
	p.setMessage("")
	return true
}

func (p *tasksPage) taskIndex(id string) int {
	return slices.IndexFunc(p.r.data.Tasks, func(t model.Task) bool { return t.ID == id })
}

func (p *tasksPage) handleKey(event *tcell.EventKey) *tcell.EventKey {
	row := p.selected()
	switch event.Key() {
	case tcell.KeyEsc:
		p.r.Show(SectionHome)
		return nil
	case tcell.KeyTab:
		p.bucket = NextBucket(p.bucket)
		p.list.SetCurrentItem(0)
		p.setMessage("")
		p.render()
		return nil
	case tcell.KeyEnter:
		if row.kind == model.ItemTask {
			p.r.setPage(tasks.TaskDetailPage(p.r.app, p.r.data, row.id, p.show), nil)
		}
		return nil
	case tcell.KeyRune:
		switch event.Rune() {
		case 'j':
			return tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone)
		case 'k':
			return tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone)
		case 'g', 'G':
			p.byCourse = !p.byCourse
			p.render()
			return nil
		case '+', '=':
			p.editTask(-1)
			return nil
		case 'e', 'E':
			if i := p.taskIndex(row.id); row.kind == model.ItemTask && i >= 0 {
				p.editTask(i)
			}
			return nil
		case '-', 'd', 'D':
			if i := p.taskIndex(row.id); row.kind == model.ItemTask && i >= 0 {
				p.confirmDelete(row.id)
			}
			return nil
		case 'x', 'X', ' ', 'u', 'U', 'z', 'Z':
			p.taskAction(row, event.Rune())
			return nil
		}
	}
	return event
}

// taskAction is x (done), u (undo done) and z (snooze) on the selected
// task. When the task moves to another bucket the footer says where.
func (p *tasksPage) taskAction(row homeRow, key rune) {
	i := p.taskIndex(row.id)
	if row.kind != model.ItemTask || i < 0 {
		return
	}
	task := &p.r.data.Tasks[i]
	now := time.Now()
	switch key {
	case 'x', 'X', ' ':
		model.CheckOff(task, now)
	case 'u', 'U':
		if !model.UndoDone(task, now) {
			p.setMessage(theme.TagYellow + "Nothing to undo: u works on a daily or weekly task checked off this period." + theme.TagReset)
			return
		}
	case 'z', 'Z':
		model.ToggleSnooze(task, now)
	}
	title, moved := task.Title, model.Bucket(*task, now)
	if !p.save() {
		return
	}
	p.render()
	if moved != p.bucket {
		p.setMessage(theme.TagMuted + "\"" + tview.Escape(title) + "\" moved to " + bucketNames[moved] + "." + theme.TagReset)
	}
}

// editTask opens the task form for data.Tasks[i], or a new task when
// i < 0. After saving, the page shows the bucket the task landed in.
func (p *tasksPage) editTask(i int) {
	task := model.Task{Status: model.TaskInProgress}
	title := "[ NEW TASK ]"
	if i >= 0 {
		task = p.r.data.Tasks[i]
		title = "[ EDIT TASK ]"
	}
	form := tasks.TaskForm(p.r.data, task, title, func(saved model.Task) {
		if j := p.taskIndex(saved.ID); j >= 0 && i >= 0 {
			p.r.data.Tasks[j] = saved
		} else {
			p.r.data.Tasks = append(p.r.data.Tasks, saved)
		}
		p.save()
		p.selectTask(saved.ID)
		p.show()
	}, p.show)
	p.r.app.SetRoot(form, true).SetFocus(form)
}

func (p *tasksPage) confirmDelete(id string) {
	i := p.taskIndex(id)
	if i < 0 {
		p.show()
		return
	}
	modal := tview.NewModal().
		SetText(fmt.Sprintf("Delete task \"%s\"?", p.r.data.Tasks[i].Title)).
		AddButtons([]string{"Delete", "Cancel"}).
		SetDoneFunc(func(_ int, label string) {
			if j := p.taskIndex(id); label == "Delete" && j >= 0 {
				p.r.data.Tasks = slices.Delete(p.r.data.Tasks, j, j+1)
				p.save()
			}
			p.show()
		})
	p.r.app.SetRoot(modal, true).SetFocus(modal)
}

// NextBucket is the bucket Tab moves to: Now, Later, Brain Dump, Archive,
// then back to Now.
func NextBucket(b model.TaskBucket) model.TaskBucket {
	i := slices.Index(model.Buckets, b)
	return model.Buckets[(i+1)%len(model.Buckets)]
}

// BucketTabsText is the Tasks page's tab strip: each bucket with its
// count, the active one highlighted.
func BucketTabsText(active model.TaskBucket, counts map[model.TaskBucket]int) string {
	parts := make([]string, 0, len(model.Buckets)+1)
	parts = append(parts, theme.TagKey+"tab"+theme.TagReset)
	for _, b := range model.Buckets {
		label := fmt.Sprintf("%s %d", bucketNames[b], counts[b])
		if b == active {
			parts = append(parts, theme.TagActive+" "+label+" "+theme.TagReset)
		} else {
			parts = append(parts, " "+label+" ")
		}
	}
	return strings.Join(parts, " ")
}

// TaskOrderText is the strip that says how the list is ordered: by
// priority then due date, or grouped by course (priority then due date
// inside each course, US-22).
func TaskOrderText(byCourse bool) string {
	order := "by priority, due"
	if byCourse {
		order = "by course"
	}
	return theme.TagKey + "g" + theme.TagReset + " " + theme.TagMuted + "order:" + theme.TagReset + " " + order
}

// TaskRowText is one Tasks page row: a colored dot, the title and its
// priority, then the course (when the list isn't grouped by course), due
// date and repeat state.
func TaskRowText(data *model.AppData, it model.NowItem, showCourse bool, now time.Time) string {
	if it.Index < 0 || it.Index >= len(data.Tasks) {
		return "  " + tview.Escape(it.Title)
	}
	t := data.Tasks[it.Index]
	dot := theme.TagYellow + "●"
	badge := ""
	switch {
	case model.TaskDone(t, now):
		dot = theme.TagGreen + "✓"
	case model.TaskStatus(t, now) == model.TaskOverdue:
		dot = theme.TagRed + "●"
		badge = theme.TagRed + "overdue" + theme.TagReset
	}

	var details []string
	if showCourse && it.CourseIndex >= 0 && it.CourseIndex < len(data.Courses) {
		c := data.Courses[it.CourseIndex]
		details = append(details, model.ShortCode(c.Code, c.Name))
	}
	if t.DueAt != nil {
		details = append(details, "due "+DueWhen(*t.DueAt, now))
	}
	details = append(details, tasks.RepeatBadges(t, now)...)

	s := "  " + dot + theme.TagReset + " " + tview.Escape(t.Title)
	if mark := tasks.PriorityBadge(t.Priority); mark != "" {
		s += " " + mark
	}
	if len(details) > 0 {
		s += "   " + theme.TagMuted + tview.Escape(strings.Join(details, " · ")) + theme.TagReset
	}
	if badge != "" {
		s += "  " + badge
	}
	return s
}
