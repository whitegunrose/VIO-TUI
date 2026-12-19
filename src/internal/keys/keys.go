// Package keys is VIO's key registry (US-30). Each page declares its keys
// once as a list of Bindings; its footer and the ? overlay are both built
// from that list, so they can't drift apart.
package keys

import (
	"VIO/internal/theme"
	"strings"

	"github.com/rivo/tview"
)

// Binding is one key on a page.
type Binding struct {
	Key    string // as shown: "enter", "x", "j/k", "1–6"
	Label  string // short footer text: "done"
	Help   string // longer line for the ? overlay; Label when empty
	Footer bool   // shown in the footer as well as the overlay
}

// Text is the overlay's line for the binding: Help, or Label.
func (b Binding) Text() string {
	if b.Help != "" {
		return b.Help
	}
	return b.Label
}

// The keys that work on every page, outside text fields and forms.
var (
	Help = Binding{Key: "?", Label: "keys", Help: "show or hide this list of keys", Footer: true}
	Quit = Binding{Key: "q", Label: "quit", Help: "quit VIO", Footer: true}
	// Pages works on the pages the router opens (Home, the sections and
	// the pages opened from them).
	Pages = Binding{Key: "1–6", Label: "pages", Help: "open Home, Tasks, School, Applications, Orgs or Misc", Footer: true}
)

// Global is ? and q, which work on every page with a key list.
var Global = []Binding{Help, Quit}

// QuitAlias is Q, which quits like q. It isn't shown anywhere, but no
// page may bind it; tests add it when checking for duplicates.
var QuitAlias = Binding{Key: "Q", Label: "quit"}

// RouterGlobal adds 1–6, for the pages built on the shared frame.
var RouterGlobal = []Binding{Pages, Help, Quit}

// perLine is how many keys a footer line holds before wrapping.
const perLine = 7

// Footer renders the footer bindings of page and then global as key
// hints, wrapping after every 7.
func Footer(page, global []Binding) string {
	var lines []string
	var pairs []string
	for _, b := range append(append([]Binding(nil), page...), global...) {
		if !b.Footer {
			continue
		}
		pairs = append(pairs, b.Key, b.Label)
		if len(pairs) == 2*perLine {
			lines = append(lines, strings.TrimRight(theme.KeyHints(pairs...), " "))
			pairs = nil
		}
	}
	if len(pairs) > 0 {
		lines = append(lines, strings.TrimRight(theme.KeyHints(pairs...), " "))
	}
	return strings.Join(lines, "\n")
}

// Tokens splits a binding's Key into the keys it names: "j/k" is j and
// k, "←/→" is ← and →, "x / space" is x and space.
func Tokens(key string) []string {
	var out []string
	for _, part := range strings.Split(key, "/") {
		if t := strings.TrimSpace(part); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// Duplicates lists the keys bound more than once across the lists given,
// for tests: a page's keys plus the global ones must not collide. Case
// matters: g and G are different keys.
func Duplicates(lists ...[]Binding) []string {
	seen := map[string]bool{}
	var dups []string
	for _, list := range lists {
		for _, b := range list {
			for _, t := range Tokens(b.Key) {
				if seen[t] {
					dups = append(dups, t)
				}
				seen[t] = true
			}
		}
	}
	return dups
}

// OverlayText is the ? overlay's body: the page's keys, then the ones
// that work everywhere.
func OverlayText(page, global []Binding) string {
	width := 0
	for _, b := range append(append([]Binding(nil), page...), global...) {
		width = max(width, len([]rune(b.Key)))
	}
	line := func(b Binding) string {
		pad := strings.Repeat(" ", width-len([]rune(b.Key))+3)
		return "  " + theme.TagKey + tview.Escape(b.Key) + theme.TagReset + pad + tview.Escape(b.Text()) + "\n"
	}
	var s strings.Builder
	s.WriteString(theme.TagAccent + theme.TagBold + "On this page" + theme.TagReset + "\n")
	for _, b := range page {
		s.WriteString(line(b))
	}
	s.WriteString("\n" + theme.TagAccent + theme.TagBold + "Everywhere" + theme.TagReset + "\n")
	for _, b := range global {
		s.WriteString(line(b))
	}
	s.WriteString("\n" + theme.TagMuted + "? or esc to close" + theme.TagReset)
	return s.String()
}

// entry is a registered page: its root and its current keys.
type entry struct {
	page tview.Primitive
	keys func() []Binding
}

// registry holds one entry per page name. It is only used on the UI
// goroutine.
var registry = map[string]entry{}

// Register records a page's root primitive and a function giving its
// keys right now (some pages have modes with different keys). A page
// registered again under the same name replaces the older one, so pages
// rebuilt on every visit don't pile up.
func Register(name string, page tview.Primitive, bindings func() []Binding) {
	registry[name] = entry{page: page, keys: bindings}
}

// Focused returns the registered page that has focus, its name and its
// keys; ok is false when focus is elsewhere (a form, a pop-up, the ?
// overlay).
func Focused() (name string, page tview.Primitive, bindings []Binding, ok bool) {
	for n, e := range registry {
		if e.page.HasFocus() {
			return n, e.page, e.keys(), true
		}
	}
	return "", nil, nil, false
}
