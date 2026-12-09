package ui

import (
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"library-tui/library"
)

func loadBundled(t *testing.T) *library.Library {
	t.Helper()
	books, err := os.Open("../data/booklist.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer books.Close()
	log, err := os.Open("../data/librarylog.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	lib, err := library.Load(books, log)
	if err != nil {
		t.Fatal(err)
	}
	return lib
}

// newApp returns the app sized to a 100×30 terminal.
func newApp(t *testing.T) tea.Model {
	t.Helper()
	m, _ := New(loadBundled(t)).Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return m
}

var namedKeys = map[string]tea.KeyPressMsg{
	"up":        {Code: tea.KeyUp},
	"down":      {Code: tea.KeyDown},
	"left":      {Code: tea.KeyLeft},
	"right":     {Code: tea.KeyRight},
	"enter":     {Code: tea.KeyEnter},
	"esc":       {Code: tea.KeyEscape},
	"tab":       {Code: tea.KeyTab},
	"shift+tab": {Code: tea.KeyTab, Mod: tea.ModShift},
	"backspace": {Code: tea.KeyBackspace},
	"ctrl+c":    {Code: 'c', Mod: tea.ModCtrl},
}

func key(k string) tea.KeyPressMsg {
	if msg, ok := namedKeys[k]; ok {
		return msg
	}
	r := []rune(k)[0]
	return tea.KeyPressMsg{Code: r, Text: k}
}

// press sends each key in turn: a named key ("up", "enter", ...) or a single character.
func press(m tea.Model, keys ...string) tea.Model {
	for _, k := range keys {
		m, _ = m.Update(key(k))
	}
	return m
}

// typeText types every character of s.
func typeText(m tea.Model, s string) tea.Model {
	for _, r := range s {
		m = press(m, string(r))
	}
	return m
}

// screen is the rendered view without colors.
func screen(m tea.Model) string {
	return ansi.Strip(m.View().Content)
}

func mustContain(t *testing.T, s string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(s, p) {
			t.Errorf("screen does not contain %q:\n%s", p, s)
		}
	}
}

// quits reports whether a command yields tea.QuitMsg.
func quits(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestMenuShowsEntries(t *testing.T) {
	s := screen(newApp(t))
	mustContain(t, s, "📚 Library", "↑/↓ choose")
	last := -1
	for _, entry := range []string{"Can I borrow?", "Popular books", "Usage ratio", "Pending fines"} {
		i := strings.Index(s, entry)
		if i <= last {
			t.Errorf("menu entry %q missing or out of order", entry)
		}
		last = i
	}
}

func TestMenuMovesAndPanelFollows(t *testing.T) {
	m := press(newApp(t), "down")
	mustContain(t, screen(m), "› Popular books", "Most borrowed books", "Intro to c", "399")

	m = press(m, "down")
	mustContain(t, screen(m), "› Usage ratio", "★ Lord of chaos", "81.2%")

	m = press(m, "k")
	mustContain(t, screen(m), "› Popular books")
	m = press(m, "j")
	mustContain(t, screen(m), "› Usage ratio")

	m = press(m, "up", "up", "up", "up")
	mustContain(t, screen(m), "› Can I borrow?")
	m = press(m, "down", "down", "down", "down", "down")
	mustContain(t, screen(m), "› Pending fines")
}

func TestQuitKeys(t *testing.T) {
	for _, k := range []string{"q", "ctrl+c"} {
		_, cmd := newApp(t).Update(key(k))
		if !quits(cmd) {
			t.Errorf("%q on the menu did not quit", k)
		}
	}
}

func TestTinyTerminal(t *testing.T) {
	m, _ := newApp(t).Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	mustContain(t, screen(m), "Please enlarge the terminal (at least 72×20)")
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	mustContain(t, screen(m), "📚 Library", "Can I borrow?")
}
