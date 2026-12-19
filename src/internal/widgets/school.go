package widgets

import (
	"VIO/internal/keys"
	"VIO/internal/model"
	"VIO/internal/theme"
	"fmt"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// School hub entries, in list order.
const (
	hubCalendar = iota
	hubCourses
	hubAssignments
	hubToday
)

// SchoolHubLines are the School hub's entries with a one-line summary
// each, in list order: Calendar, Courses, Assignments, Today's schedule.
func SchoolHubLines(data *model.AppData, now time.Time) [][2]string {
	meetings, withTimes := data.WeeklyMeetings()
	soon, attention, undated := data.AssignmentCounts(now)

	classesToday := 0
	for _, it := range data.Agenda(now, false) {
		if it.Kind == model.ItemClass {
			classesToday++
		}
	}
	today := fmt.Sprintf("%s today", plural(classesToday, "class", "classes"))
	if it, ok := data.NextClass(now); ok {
		today += " · next: " + ClassWhen(it, now)
	}

	return [][2]string{
		{"Calendar", fmt.Sprintf("Week and month views · %s a week", plural(meetings, "class meeting", "class meetings"))},
		{"Courses", fmt.Sprintf("%s · %d with meeting times", plural(len(data.Courses), "course", "courses"), withTimes)},
		{"Assignments", fmt.Sprintf("%d due in the next 7 days · %d missing or overdue · %d with no due date yet", soon, attention, undated)},
		{"Today's schedule", today},
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

// SchoolKeys are the School hub's keys (US-30).
var SchoolKeys = []keys.Binding{
	{Key: "enter", Label: "open", Help: "open the selected page", Footer: true},
	{Key: "j/k", Label: "move", Help: "move through the list (or ↑/↓)", Footer: true},
	{Key: "esc", Label: "home", Help: "back to Home", Footer: true},
}

// PlaceholderKeys are the keys on the Applications and Orgs placeholders.
var PlaceholderKeys = []keys.Binding{
	{Key: "esc", Label: "home", Help: "back to Home", Footer: true},
}

// schoolHubPage is key 3 until the School page grouped by term (US-42):
// a list that opens Calendar, Courses, Assignments and Today's schedule.
func schoolHubPage(r *Router) (tview.Primitive, tview.Primitive) {
	list := tview.NewList().
		SetHighlightFullLine(true).
		SetSelectedStyle(tcell.StyleDefault.Background(theme.ColSurface).Foreground(theme.ColFg)).
		SetMainTextStyle(tcell.StyleDefault.Foreground(theme.ColFg).Bold(true)).
		SetSecondaryTextStyle(tcell.StyleDefault.Foreground(theme.ColMuted)).
		SetWrapAround(false)
	for _, line := range SchoolHubLines(r.data, time.Now()) {
		list.AddItem(" "+line[0], "   "+tview.Escape(line[1]), 0, nil)
	}

	note := tview.NewTextView().SetDynamicColors(true).
		SetText(theme.TagMuted + "Open each school page from here. A School page grouped by semester comes later." + theme.TagReset)
	hero := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(note, 2, 0, false).
		AddItem(list, 0, 1, true)
	theme.FramePanel(hero.Box, "School", true)

	footer := newFooter().SetText(keys.Footer(SchoolKeys, keys.RouterGlobal))
	page := Frame(SectionSchool, r.status, nil, hero, footer)
	keys.Register("School", page, func() []keys.Binding { return SchoolKeys })

	var back func()
	back = func() {
		p, focus := schoolHubPage(r)
		r.setPage(p, focus)
	}
	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEsc:
			r.Show(SectionHome)
			return nil
		case tcell.KeyEnter:
			switch list.GetCurrentItem() {
			case hubCalendar:
				r.openCalendar(back)
			case hubCourses:
				r.openCourses(back)
			case hubAssignments:
				r.openAssignments(back)
			case hubToday:
				r.openToday("SCHOOL", back)
			}
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case 'j':
				return tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone)
			case 'k':
				return tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone)
			}
		}
		return event
	})
	return page, list
}

// placeholderPage is keys 4 and 5 until Applications and Orgs are built:
// the frame with a one-line message.
func placeholderPage(r *Router, s Section, message string) (tview.Primitive, tview.Primitive) {
	hero := tview.NewTextView().SetDynamicColors(true).SetTextAlign(tview.AlignCenter).
		SetText("\n\n" + message)
	theme.FramePanel(hero.Box, sectionNames[s], true)
	footer := newFooter().SetText(keys.Footer(PlaceholderKeys, keys.RouterGlobal))
	page := Frame(s, r.status, nil, hero, footer)
	keys.Register(sectionNames[s], page, func() []keys.Binding { return PlaceholderKeys })
	hero.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc {
			r.Show(SectionHome)
			return nil
		}
		return event
	})
	return page, hero
}
