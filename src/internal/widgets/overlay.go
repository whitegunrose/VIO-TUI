package widgets

import (
	"VIO/internal/keys"
	"VIO/internal/theme"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// ShowOverlay draws box centered over page and focuses it; the page stays
// visible around it (Flex spacers don't clear what's under them). close puts page
// back on screen with focus where it was. The caller decides which keys
// call close.
func ShowOverlay(app *tview.Application, page tview.Primitive, box tview.Primitive, width, height int) (close func()) {
	before := app.GetFocus()
	centered := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(box, height, 0, true).
			AddItem(nil, 0, 1, false),
			width, 0, true).
		AddItem(nil, 0, 1, false)

	layers := tview.NewPages().
		AddPage("page", page, true, true).
		AddPage("overlay", centered, true, true)
	app.SetRoot(layers, true).SetFocus(box)

	return func() {
		app.SetRoot(page, true)
		if before != nil {
			app.SetFocus(before)
		} else {
			app.SetFocus(page)
		}
	}
}

// showKeys is ?: the overlay listing the focused page's keys, then the
// global ones (1–6 only where the router can switch pages). ? or Esc
// closes it.
func (r *Router) showKeys(name string, page tview.Primitive, bindings []keys.Binding) {
	global := keys.Global
	if r.canSwitch() {
		global = keys.RouterGlobal
	}
	text := keys.OverlayText(bindings, global)

	view := tview.NewTextView().SetDynamicColors(true).SetScrollable(true).SetWrap(false).SetText(text)
	theme.FramePanel(view.Box, "Keys · "+name, true)
	view.SetBorderPadding(1, 1, 2, 2)

	width := 0
	for _, l := range strings.Split(text, "\n") {
		width = max(width, tview.TaggedStringWidth(l))
	}
	height := strings.Count(text, "\n") + 1 + 4 // borders and padding

	close := ShowOverlay(r.app, page, view, min(width+6, 90), min(height, 40))
	view.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch {
		case event.Key() == tcell.KeyEsc, event.Key() == tcell.KeyRune && event.Rune() == '?':
			close()
			return nil
		case event.Key() == tcell.KeyRune && event.Rune() == 'j':
			return tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone)
		case event.Key() == tcell.KeyRune && event.Rune() == 'k':
			return tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone)
		}
		return nil // everything else is ignored while the list is open
	})
}
