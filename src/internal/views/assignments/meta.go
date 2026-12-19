package assignments

import (
	"VIO/internal/dates"
	"VIO/internal/model"
	"VIO/internal/theme"
	"VIO/internal/views/detail"
	"VIO/internal/views/tasks"
	"fmt"
	"slices"
	"strings"

	"github.com/rivo/tview"
)

// The user's own fields on an assignment (US-22): priority, started,
// estimate and note. They are stored in AppData.AssignmentMeta, apart from
// the Canvas fields, so sync never erases them.

// MetaBadges are the marks shown after an assignment's name in lists: its
// priority and "▶ started". Started is a badge only; it doesn't change
// the assignment's state or group.
func MetaBadges(m model.AssignmentMeta) string {
	var parts []string
	if b := tasks.PriorityBadge(m.Priority); b != "" {
		parts = append(parts, b)
	}
	if m.Started {
		parts = append(parts, theme.TagAccent+"▶ started"+theme.TagReset)
	}
	return strings.Join(parts, " ")
}

// DurationText spells out minutes: "45 minutes", "2 hours", "1 hour 30 minutes".
func DurationText(minutes int) string {
	unit := func(n int, one, many string) string {
		if n == 1 {
			return fmt.Sprintf("%d %s", n, one)
		}
		return fmt.Sprintf("%d %s", n, many)
	}
	h, m := minutes/60, minutes%60
	switch {
	case minutes <= 0:
		return ""
	case h == 0:
		return unit(m, "minute", "minutes")
	case m == 0:
		return unit(h, "hour", "hours")
	default:
		return unit(h, "hour", "hours") + " " + unit(m, "minute", "minutes")
	}
}

// EstimatePreview is the "reads as" line under the estimate field.
func EstimatePreview(text string) string {
	if strings.TrimSpace(text) == "" {
		return theme.TagMuted + "No estimate. e.g. " + dates.DurationHint + theme.TagReset
	}
	n, err := dates.ParseDuration(text)
	if err != nil {
		return theme.TagYellow + "Can't read that yet. Try " + dates.DurationHint + theme.TagReset
	}
	if n == 0 {
		return theme.TagMuted + "reads as no estimate" + theme.TagReset
	}
	return theme.TagMuted + "reads as " + theme.TagReset + theme.TagGreen + DurationText(n) + theme.TagReset
}

// metaSection is the assignment page's "Your notes" section.
func metaSection(m model.AssignmentMeta) string {
	var b strings.Builder
	b.WriteString(detail.Section("Your notes"))
	if m.Empty() {
		b.WriteString(theme.TagMuted + "No priority, estimate or note yet. Press " + theme.TagKey + "e" + theme.TagMuted + " to add them." + theme.TagReset + "\n")
		return b.String()
	}
	b.WriteString(detail.Field("Priority", tasks.PriorityText(m.Priority)))
	started := theme.TagMuted + "not started" + theme.TagReset
	if m.Started {
		started = theme.TagAccent + "▶ started" + theme.TagReset
	}
	b.WriteString(detail.Field("Started", started))
	if m.EstimateMinutes > 0 {
		b.WriteString(detail.Field("Estimate", DurationText(m.EstimateMinutes)))
	}
	if note := strings.TrimSpace(m.Note); note != "" {
		b.WriteString("\n" + tview.Escape(note) + "\n")
	}
	return b.String()
}

// metaFields adds the Priority, Started, Estimate and Note fields to a
// form. get reads them back, or returns an error for an estimate it can't
// read.
func metaFields(form *tview.Form, m model.AssignmentMeta, preview *tview.TextView) (get func() (model.AssignmentMeta, error)) {
	priorityField, priority := tasks.NewPriorityField(m.Priority)
	startedField := tview.NewCheckbox().SetLabel("Started").SetChecked(m.Started)
	estimateField := tview.NewInputField().SetLabel("Estimate").SetText(dates.FormatDuration(m.EstimateMinutes)).
		SetFieldWidth(16).SetPlaceholder("2h, 1.5h, 45m")
	noteField := tview.NewTextArea().SetLabel("Your note").SetText(m.Note, false).SetSize(3, 40)
	if preview != nil {
		estimateField.SetChangedFunc(func(text string) { preview.SetText(EstimatePreview(text)) })
		estimateField.SetFocusFunc(func() { preview.SetText(EstimatePreview(estimateField.GetText())) })
	}

	form.AddFormItem(priorityField).
		AddFormItem(startedField).
		AddFormItem(estimateField).
		AddFormItem(noteField)

	return func() (model.AssignmentMeta, error) {
		minutes, err := dates.ParseDuration(estimateField.GetText())
		if err != nil {
			return m, fmt.Errorf("Estimate: %w", err)
		}
		m.Priority = priority()
		m.Started = startedField.IsChecked()
		m.EstimateMinutes = minutes
		m.Note = strings.TrimSpace(noteField.GetText())
		return m, nil
	}
}

// NotesForm edits the user's fields on a Canvas assignment. Its Canvas
// fields stay read-only.
func NotesForm(a model.Assignment, m model.AssignmentMeta, onSave func(model.AssignmentMeta), onCancel func()) tview.Primitive {
	errorText := tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true)
	preview := tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true)
	preview.SetText(EstimatePreview(dates.FormatDuration(m.EstimateMinutes)))

	name := tview.NewTextView().SetDynamicColors(true).
		SetText(theme.TagBold + tview.Escape(a.Name) + theme.TagReset + theme.TagMuted + "  (from Canvas; only your notes change here)" + theme.TagReset)
	form := tview.NewForm()
	get := metaFields(form, m, preview)

	form.AddButton("Save", func() {
		saved, err := get()
		if err != nil {
			errorText.SetText(theme.TagRed + tview.Escape(err.Error()) + theme.TagReset)
			return
		}
		onSave(saved)
	})
	form.AddButton("Cancel", onCancel)
	form.SetCancelFunc(onCancel)
	theme.FramePanel(form.Box, "Your notes", true)

	body := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(name, 1, 0, false).
		AddItem(form, 0, 1, true)
	return centerFlex(body, 16, preview, errorText)
}

// EditForm is e on an assignment: the full form for a manual assignment
// (or a new one, when id is ""), or the notes form for a Canvas one. On
// save it updates data (the assignment and the user's fields for it) and
// calls onSaved with the assignment's ID; the caller saves to disk.
func EditForm(data *model.AppData, id string, onSaved func(id string), onCancel func()) tview.Primitive {
	i := -1
	if id != "" {
		i = slices.IndexFunc(data.Assignments, func(a model.Assignment) bool { return a.ID == id })
	}
	if id != "" && i < 0 {
		onCancel()
		return nil
	}
	if i >= 0 && !data.Assignments[i].Manual {
		a := data.Assignments[i]
		return NotesForm(a, data.Meta(a.ID), func(m model.AssignmentMeta) {
			data.SetMeta(a.ID, m)
			onSaved(a.ID)
		}, onCancel)
	}

	a, title := model.Assignment{Manual: true}, "New assignment"
	if i >= 0 {
		a, title = data.Assignments[i], "Edit assignment"
	}
	return AssignmentForm(data, a, data.Meta(a.ID), title, func(saved model.Assignment, m model.AssignmentMeta) {
		if j := slices.IndexFunc(data.Assignments, func(x model.Assignment) bool { return x.ID == saved.ID }); j >= 0 {
			data.Assignments[j] = saved
		} else {
			data.Assignments = append(data.Assignments, saved)
		}
		data.SetMeta(saved.ID, m)
		onSaved(saved.ID)
	}, onCancel)
}

// centerFlex centers a form body like tasks.CenterForm does.
func centerFlex(body tview.Primitive, height int, preview, errorText *tview.TextView) tview.Primitive {
	hints := tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true).
		SetText(theme.KeyHints("tab", "next field", "esc", "cancel"))
	col := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tview.NewBox(), 0, 1, false).
		AddItem(body, height, 0, true).
		AddItem(preview, 1, 0, false).
		AddItem(errorText, 1, 0, false).
		AddItem(hints, 1, 0, false).
		AddItem(tview.NewBox(), 0, 1, false)
	return tview.NewFlex().SetDirection(tview.FlexColumn).
		AddItem(tview.NewBox(), 0, 1, false).
		AddItem(col, 80, 0, true).
		AddItem(tview.NewBox(), 0, 1, false)
}
