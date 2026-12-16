package widgets

import (
	"VIO/internal/theme"
	"fmt"
	"strings"

	"github.com/rivo/tview"
)

// Section is one of the six places in the nav bar, opened with keys 1–6.
type Section int

const (
	SectionHome Section = iota + 1
	SectionTasks
	SectionSchool
	SectionApplications
	SectionOrgs
	SectionMisc
)

var sectionNames = map[Section]string{
	SectionHome:         "Home",
	SectionTasks:        "Tasks",
	SectionSchool:       "School",
	SectionApplications: "Applications",
	SectionOrgs:         "Orgs",
	SectionMisc:         "Misc",
}

// sectionReady reports whether a section has a page yet. Applications and
// Orgs show a one-line message until their stories ship.
func sectionReady(s Section) bool {
	return s != SectionApplications && s != SectionOrgs
}

// NavText renders the nav bar: the active section highlighted, the others
// with their key, and sections not built yet dimmed.
func NavText(active Section) string {
	var parts []string
	for s := SectionHome; s <= SectionMisc; s++ {
		name := sectionNames[s]
		switch {
		case s == active:
			parts = append(parts, fmt.Sprintf("%s %d %s %s", theme.TagActive, s, name, theme.TagReset))
		case sectionReady(s):
			parts = append(parts, fmt.Sprintf(" %s%d%s %s ", theme.TagKey, s, theme.TagReset, name))
		default:
			parts = append(parts, fmt.Sprintf(" %s%d %s%s ", theme.TagMuted, s, name, theme.TagReset))
		}
	}
	return strings.Join(parts, " ")
}

// Frame is the page layout shared by Home, the School hub and the
// placeholder pages: the nav bar with the Canvas sync status on its
// right, optional slim strips, the hero (which gets the rest of the
// screen) and a footer for key hints and messages.
func Frame(active Section, status *SyncStatus, strips tview.Primitive, hero tview.Primitive, footer *tview.TextView) *tview.Flex {
	nav := tview.NewTextView().SetDynamicColors(true).SetText(NavText(active))
	navRow := tview.NewFlex().SetDirection(tview.FlexColumn).
		AddItem(nav, 0, 1, false).
		AddItem(status.view, 46, 0, false)

	body := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tview.NewBox(), 1, 0, false).
		AddItem(navRow, 1, 0, false).
		AddItem(tview.NewBox(), 1, 0, false)
	if strips != nil {
		body.AddItem(strips, 3, 0, false)
	}
	body.AddItem(hero, 0, 1, true).
		AddItem(footer, 3, 0, false)

	return tview.NewFlex().SetDirection(tview.FlexColumn).
		AddItem(tview.NewBox(), 2, 0, false).
		AddItem(body, 0, 1, true).
		AddItem(tview.NewBox(), 2, 0, false)
}

// newFooter is a centered footer for key hints and one status message.
func newFooter() *tview.TextView {
	return tview.NewTextView().SetDynamicColors(true).SetTextAlign(tview.AlignCenter)
}

// strip is a slim bordered box with one line of text.
func strip(text string) *tview.TextView {
	tv := tview.NewTextView().SetDynamicColors(true).SetText(text)
	tv.SetBorder(true).SetBorderPadding(0, 0, 1, 1)
	theme.SetPaneFocus(tv.Box, false)
	return tv
}
