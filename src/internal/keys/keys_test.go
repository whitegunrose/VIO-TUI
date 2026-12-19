package keys

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/rivo/tview"
)

var tagRe = regexp.MustCompile(`\[[^\[\]]*\]`)

func plain(s string) string { return tagRe.ReplaceAllString(s, "") }

func TestFooterUS30(t *testing.T) {
	page := []Binding{
		{Key: "enter", Label: "open", Footer: true},
		{Key: "j/k", Label: "move"}, // overlay only
		{Key: "x", Label: "done", Footer: true},
	}
	if got, want := plain(Footer(page, Global)), "enter open   x done   ? keys   q quit"; got != want {
		t.Errorf("Footer = %q, want %q", got, want)
	}

	// Wraps after 7 keys
	var many []Binding
	for _, k := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		many = append(many, Binding{Key: k, Label: k + "!", Footer: true})
	}
	lines := strings.Split(plain(Footer(many, nil)), "\n")
	if len(lines) != 2 || lines[1] != "h h!" {
		t.Errorf("Footer of 8 keys = %q, want 7 then 1", lines)
	}
	if got := Footer(nil, nil); got != "" {
		t.Errorf("Footer of nothing = %q", got)
	}
}

func TestTokensAndDuplicatesUS30(t *testing.T) {
	if got, want := Tokens("←/→/↑/↓"), []string{"←", "→", "↑", "↓"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tokens = %v, want %v", got, want)
	}
	if got, want := Tokens(" g / G "), []string{"g", "G"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tokens = %v, want %v", got, want)
	}
	page := []Binding{{Key: "j/k"}, {Key: "x"}}
	if d := Duplicates(page, Global); len(d) != 0 {
		t.Errorf("Duplicates = %v, want none", d)
	}
	// Case matters; Q collides only with QuitAlias
	if d := Duplicates([]Binding{{Key: "g/G"}}, Global); len(d) != 0 {
		t.Errorf("Duplicates of g/G = %v, want none", d)
	}
	if d := Duplicates([]Binding{{Key: "k"}, {Key: "Q"}}, page, Global, []Binding{QuitAlias}); !reflect.DeepEqual(d, []string{"k", "Q"}) {
		t.Errorf("Duplicates = %v, want [k Q]", d)
	}
}

func TestOverlayTextUS30(t *testing.T) {
	page := []Binding{
		{Key: "enter", Label: "open", Help: "open the selected task", Footer: true},
		{Key: "j/k", Label: "move"},
	}
	got := plain(OverlayText(page, Global))
	want := "On this page\n" +
		"  enter   open the selected task\n" +
		"  j/k     move\n" +
		"\nEverywhere\n" +
		"  ?       show or hide this list of keys\n" +
		"  q       quit VIO\n" +
		"\n? or esc to close"
	if got != want {
		t.Errorf("OverlayText =\n%s\nwant\n%s", got, want)
	}
}

func TestRegisterUS30(t *testing.T) {
	old := registry
	registry = map[string]entry{}
	t.Cleanup(func() { registry = old })

	app := tview.NewApplication()
	first := tview.NewTextView()
	second := tview.NewTextView()
	mode := "a"
	Register("Page", first, func() []Binding { return []Binding{{Key: mode}} })
	Register("Other", second, func() []Binding { return nil })

	app.SetRoot(first, true).SetFocus(first)
	name, page, keys, ok := Focused()
	if !ok || name != "Page" || page != first || len(keys) != 1 || keys[0].Key != "a" {
		t.Fatalf("Focused = %q %v %v %v", name, page, keys, ok)
	}
	// The key list is read when asked, so a page's mode shows
	mode = "b"
	if _, _, keys, _ := Focused(); keys[0].Key != "b" {
		t.Errorf("keys after the mode changed = %v", keys)
	}

	// A page registered again under its name replaces the old one
	rebuilt := tview.NewTextView()
	Register("Page", rebuilt, func() []Binding { return nil })
	if len(registry) != 2 {
		t.Errorf("registry has %d pages, want 2", len(registry))
	}
	if _, _, _, ok := Focused(); ok {
		t.Error("the replaced page still counts as focused")
	}

	// Focus on something never registered (a form, the overlay)
	app.SetFocus(tview.NewInputField())
	if _, _, _, ok := Focused(); ok {
		t.Error("Focused found a page while an unregistered field had focus")
	}
}
