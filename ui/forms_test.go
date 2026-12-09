package ui

import (
	tea "charm.land/bubbletea/v2"
	"regexp"

	"strings"
	"testing"
)

// fillBorrow opens "Can I borrow?" and fills it in. bookSteps is how many
// times to press right on the Book field (0 = the first book, Intro to python).
func fillBorrow(t *testing.T, student string, bookSteps int, start, days string) string {
	t.Helper()
	m := press(newApp(t), "enter")
	m = typeText(m, student)
	m = press(m, "tab")
	for range bookSteps {
		m = press(m, "right")
	}
	m = press(m, "tab")
	m = typeText(m, start)
	m = press(m, "tab")
	m = typeText(m, days)
	return screen(press(m, "enter"))
}

func mustNotContain(t *testing.T, s string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if strings.Contains(s, p) {
			t.Errorf("screen should not contain %q:\n%s", p, s)
		}
	}
}

func TestBorrowAnswer(t *testing.T) {
	s := fillBorrow(t, "Yonke", 0, "3", "2")
	mustContain(t, s, "◂ Intro to python ▸", "✗ You cannot borrow",
		"• the student already holds 3 books", "• no copy is available for the requested days")
}

func TestBorrowBookCycles(t *testing.T) {
	m := press(newApp(t), "enter", "tab")
	mustContain(t, screen(m), "◂ Intro to python ▸")
	m = press(m, "right")
	mustContain(t, screen(m), "◂ Eye of the world ▸")
	m = press(m, "left", "left")
	mustContain(t, screen(m), "◂ Cooking 101 ▸") // wraps to the last book
}

func TestBorrowAllowed(t *testing.T) {
	// Dragon reborn is the 6th book (5 steps right from Intro to python).
	s := fillBorrow(t, "Zed", 5, "199", "3")
	mustContain(t, s, "◂ Dragon reborn ▸", "✓ You can borrow")
}

func TestBorrowBadNumber(t *testing.T) {
	for _, start := range []string{"abc", ""} {
		s := fillBorrow(t, "Zed", 0, start, "3")
		mustContain(t, s, "Enter a whole number")
		mustNotContain(t, s, "You can borrow", "You cannot borrow")
	}
}

func TestBorrowStudentName(t *testing.T) {
	s := fillBorrow(t, "   ", 0, "5", "3")
	mustContain(t, s, "Enter a student name")
	mustNotContain(t, s, "You can borrow", "You cannot borrow")

	// Cooking 101 is the 10th book: 9 steps right.
	s = fillBorrow(t, " Kendra ", 9, "150", "3")
	mustContain(t, s, "◂ Cooking 101 ▸", "• the student has a pending fine")
}

func TestBorrowAnswerClearsOnEdit(t *testing.T) {
	m := press(newApp(t), "enter")
	m = typeText(m, "Zed")
	m = press(m, "tab", "tab")
	m = typeText(m, "199")
	m = press(m, "tab")
	m = typeText(m, "3")
	m = press(m, "enter")
	mustContain(t, screen(m), "You can borrow")
	m = press(m, "backspace")
	mustNotContain(t, screen(m), "You can borrow")
}

func TestQInFieldIsTyped(t *testing.T) {
	m := press(newApp(t), "enter")
	m, cmd := m.Update(key("q"))
	if quits(cmd) {
		t.Fatal("typing q in a field quit the app")
	}
	m = press(m, "j", "k")
	s := screen(m)
	mustContain(t, s, "qjk", "› Can I borrow?")
}

func TestEscReturnsToMenu(t *testing.T) {
	m := press(newApp(t), "enter")
	mustContain(t, screen(m), "tab next field · enter check · esc back")
	m = press(m, "esc")
	mustContain(t, screen(m), "↑/↓ choose")
	if _, cmd := m.Update(key("q")); !quits(cmd) {
		t.Error("q on the menu after esc did not quit")
	}
}

func TestFinesDefaultEndOfLog(t *testing.T) {
	m := press(newApp(t), "down", "down", "down")
	s := screen(m)
	mustContain(t, s, "200", "(end of log)", "4 students · $22 total")
	last := -1
	for _, row := range []string{"Kendra", "$10", "Piotr", "$5", "Billy", "$5", "Bob", "$2"} {
		i := strings.Index(s[last+1:], row)
		if i < 0 {
			t.Fatalf("row part %q missing or out of order:\n%s", row, s)
		}
		last += i + 1
	}
	m = press(m, "enter")
	mustContain(t, screen(m), "enter check · esc back")
}

func clearAndType(m tea.Model, text string) tea.Model {
	m = press(m, "backspace", "backspace", "backspace", "backspace")
	return typeText(m, text)
}

func TestFinesOtherDay(t *testing.T) {
	m := press(newApp(t), "down", "down", "down", "enter")
	m = press(clearAndType(m, "158"), "enter")
	s := screen(m)
	mustContain(t, s, "Kendra", "$10", "Piotr", "Bob", "3 students · $20 total")
	mustNotContain(t, s, "(end of log)", "Billy")
}

func TestFinesBadDay(t *testing.T) {
	m := press(newApp(t), "down", "down", "down", "enter")
	m = press(clearAndType(m, "x"), "enter")
	mustContain(t, screen(m), "Enter a whole number")
	m = press(clearAndType(m, "1"), "enter")
	mustContain(t, screen(m), "No pending fines on day 1")
}

func TestFinesEndOfLogNoteBesideDay(t *testing.T) {
	s := screen(press(newApp(t), "down", "down", "down"))
	if !regexp.MustCompile(`200 {1,6}\(end of log\)`).MatchString(s) {
		t.Errorf("(end of log) is not next to the day:\n%s", s)
	}
}

func TestFinesListHiddenWhileDayEdited(t *testing.T) {
	m := press(newApp(t), "down", "down", "down", "enter")
	m = clearAndType(m, "205")
	s := screen(m)
	mustNotContain(t, s, "$22 total", "Kendra")
	mustContain(t, s, "Press enter to see fines on day 205")
}
