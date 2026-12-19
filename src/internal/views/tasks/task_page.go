package tasks

import (
	"VIO/internal/dates"
	"VIO/internal/keys"
	"VIO/internal/model"
	"VIO/internal/store"
	"VIO/internal/theme"
	"VIO/internal/views/detail"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/rivo/tview"
)

// TaskPageKeys are the task page's keys (US-30).
var TaskPageKeys = []keys.Binding{
	{Key: "e", Label: "edit", Help: "edit the task", Footer: true},
	{Key: "x", Label: "done", Help: "check it off, or reopen it (also space)", Footer: true},
	{Key: "u", Label: "undo done", Help: "undo a daily or weekly task's check-off", Footer: true},
	{Key: "z", Label: "snooze", Help: "snooze it until tomorrow, or un-snooze it", Footer: true},
	{Key: "-", Label: "delete", Help: "delete the task (also d)", Footer: true},
	detail.Scroll,
	detail.Back,
}

// TaskDetailPage shows one task. From here: e edits it, x checks it off
// (toggles complete, or marks a daily or weekly task done), u undoes a
// daily or weekly check-off, z snoozes or un-snoozes, - deletes it. returnTo runs on Esc and after a delete.
func TaskDetailPage(app *tview.Application, data *model.AppData, taskID string, returnTo func()) tview.Primitive {
	var page tview.Primitive
	var body, footer *tview.TextView

	index := func() int {
		return slices.IndexFunc(data.Tasks, func(t model.Task) bool { return t.ID == taskID })
	}

	hints := detail.Hints(TaskPageKeys)
	show := func() { app.SetRoot(page, true).SetFocus(body) }
	refresh := func() {
		if i := index(); i >= 0 {
			body.SetText(renderTaskDetail(data, data.Tasks[i]))
		}
	}
	save := func() bool {
		if err := store.SaveAppData(*data); err != nil {
			footer.SetText(hints + "\n" + theme.TagRed + "Saving failed: " + tview.Escape(err.Error()) + theme.TagReset)
			return false
		}
		footer.SetText(hints)
		return true
	}

	onKey := func(r rune) bool {
		i := index()
		if i < 0 {
			returnTo()
			return true
		}
		switch r {
		case 'e', 'E':
			form := TaskForm(data, data.Tasks[i], "[ EDIT TASK ]", func(saved model.Task) {
				data.Tasks[i] = saved
				save()
				refresh()
				show()
			}, show)
			app.SetRoot(form, true).SetFocus(form)
			return true
		case 'x', 'X', ' ':
			model.CheckOff(&data.Tasks[i], time.Now())
			save()
			refresh()
			return true
		case 'u', 'U':
			if !model.UndoDone(&data.Tasks[i], time.Now()) {
				footer.SetText(hints + "\n" + theme.TagYellow + "Nothing to undo: u works on a daily or weekly task checked off this period." + theme.TagReset)
				return true
			}
			save()
			refresh()
			return true
		case 'z', 'Z':
			model.ToggleSnooze(&data.Tasks[i], time.Now())
			save()
			refresh()
			return true
		case '-', 'd', 'D':
			modal := tview.NewModal().
				SetText(fmt.Sprintf("Delete task \"%s\"?", data.Tasks[i].Title)).
				AddButtons([]string{"Delete", "Cancel"}).
				SetDoneFunc(func(_ int, label string) {
					if label == "Delete" {
						data.Tasks = slices.Delete(data.Tasks, i, i+1)
						save()
						returnTo()
						return
					}
					show()
				})
			app.SetRoot(modal, true).SetFocus(modal)
			return true
		}
		return false
	}

	i := index()
	text := theme.TagMuted + "This task no longer exists." + theme.TagReset
	if i >= 0 {
		text = renderTaskDetail(data, data.Tasks[i])
	}
	page, body, footer = detail.Page("Task", text, TaskPageKeys, onKey, returnTo)
	return page
}

// RepeatBadges are the short labels for a task's repeat and snooze state,
// shown under it in lists: "↻ daily", "✓ done today", "snoozed until Thu".
func RepeatBadges(t model.Task, now time.Time) []string {
	var badges []string
	switch model.NormalizeCadence(t.Cadence) {
	case model.CadenceDaily:
		badges = append(badges, "↻ daily")
		if model.DoneThisPeriod(t, now) {
			badges = append(badges, "✓ done today")
		}
	case model.CadenceWeekly:
		badges = append(badges, "↻ weekly")
		if model.DoneThisPeriod(t, now) {
			badges = append(badges, "✓ done this week")
		}
	}
	if model.Snoozed(t, now) {
		badges = append(badges, "snoozed until "+t.SnoozeUntil.In(time.Local).Format("Mon"))
	}
	return badges
}

func renderTaskDetail(data *model.AppData, t model.Task) string {
	now := time.Now()
	var b strings.Builder

	b.WriteString(theme.TagBold + tview.Escape(t.Title) + theme.TagReset + "\n\n")

	status := effectiveTaskStatus(t)
	statusText := map[string]string{
		"complete":    theme.TagGreen + "✓ complete" + theme.TagReset,
		"overdue":     theme.TagRed + "● overdue" + theme.TagReset,
		"in_progress": theme.TagYellow + "● in progress" + theme.TagReset,
	}[status]
	b.WriteString(detail.Field("Status", statusText))

	if ci := data.CourseIndexByID(t.CourseID); ci >= 0 {
		c := data.Courses[ci]
		b.WriteString(detail.Field("Course", theme.ColorTag(theme.CourseColor(ci))+"▌ "+theme.TagReset+
			tview.Escape(model.ShortCode(c.Code, c.Name))+theme.TagMuted+"  "+tview.Escape(c.Name)+theme.TagReset))
	}
	if t.DueAt != nil {
		due := t.DueAt.In(time.Local)
		b.WriteString(detail.Field("Due", due.Format("Mon Jan 2 2006, 3:04 PM")+theme.TagMuted+"  ("+dates.Relative(due, now)+")"+theme.TagReset))
	}
	b.WriteString(detail.Field("Priority", PriorityText(t.Priority)))
	if t.StartsAt != nil {
		b.WriteString(detail.Field("Starts", t.StartsAt.In(time.Local).Format("Mon Jan 2, 3:04 PM")))
	}
	if model.IsRecurring(t) {
		repeats, period := "Daily", "today"
		if model.NormalizeCadence(t.Cadence) == model.CadenceWeekly {
			repeats, period = "Weekly", "this week"
		}
		if model.DoneThisPeriod(t, now) {
			repeats += theme.TagGreen + "  ✓ done " + period + theme.TagReset
		}
		b.WriteString(detail.Field("Repeats", repeats))
		if t.LastDone != nil {
			b.WriteString(detail.Field("Last done", t.LastDone.In(time.Local).Format("Mon Jan 2, 3:04 PM")))
		}
	}
	if model.Snoozed(t, now) {
		b.WriteString(detail.Field("Snoozed", "until "+t.SnoozeUntil.In(time.Local).Format("Mon Jan 2")+theme.TagMuted+"  (z to un-snooze)"+theme.TagReset))
	}

	b.WriteString(detail.Section("Description"))
	if strings.TrimSpace(t.Description) == "" {
		b.WriteString(theme.TagMuted + "No description. Press " + theme.TagKey + "e" + theme.TagMuted + " to add one." + theme.TagReset + "\n")
	} else {
		b.WriteString(tview.Escape(t.Description) + "\n")
	}
	return b.String()
}

// effectiveTaskStatus is the status a task shows right now. Daily and
// weekly tasks always show as in progress (US-39).
func effectiveTaskStatus(task model.Task) string {
	return model.TaskStatus(task, time.Now())
}
