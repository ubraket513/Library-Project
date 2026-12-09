package ui

import (
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"library-tui/library"
)

// Width of the field labels, in cells.
const fieldLabelWidth = 11

// Fields of the "Can I borrow?" form, in tab order.
const (
	fieldStudent = iota
	fieldBook
	fieldStart
	fieldDays
	fieldCount
)

// borrowForm is the "Can I borrow?" screen.
type borrowForm struct {
	student, start, days textinput.Model
	book                 int // index into lib.Books
	field                int // focused field
	errs                 map[int]string
	answer               *library.Decision
}

func newInput() textinput.Model {
	in := textinput.New()
	in.Prompt = ""
	in.SetWidth(22)
	return in
}

func newBorrowForm() borrowForm {
	return borrowForm{student: newInput(), start: newInput(), days: newInput()}
}

// input returns the text field for a field index, or nil for the Book field.
func (f *borrowForm) input(field int) *textinput.Model {
	switch field {
	case fieldStudent:
		return &f.student
	case fieldStart:
		return &f.start
	case fieldDays:
		return &f.days
	}
	return nil
}

// focus moves the cursor to the given field.
func (f borrowForm) focus(field int) (borrowForm, tea.Cmd) {
	for i := range fieldCount {
		if in := f.input(i); in != nil {
			in.Blur()
		}
	}
	f.field = field
	if in := f.input(field); in != nil {
		return f, in.Focus()
	}
	return f, nil
}

func (f borrowForm) blur() borrowForm {
	for i := range fieldCount {
		if in := f.input(i); in != nil {
			in.Blur()
		}
	}
	return f
}

func (f borrowForm) update(msg tea.KeyPressMsg, lib *library.Library) (borrowForm, tea.Cmd) {
	switch msg.String() {
	case "tab":
		return f.focus((f.field + 1) % fieldCount)
	case "shift+tab":
		return f.focus((f.field + fieldCount - 1) % fieldCount)
	case "enter":
		f.check(lib)
		return f, nil
	}
	if f.field == fieldBook {
		switch msg.String() {
		case "right", "l":
			f.book = (f.book + 1) % len(lib.Books)
			f.answer, f.errs = nil, nil
		case "left", "h":
			f.book = (f.book + len(lib.Books) - 1) % len(lib.Books)
			f.answer, f.errs = nil, nil
		}
		return f, nil
	}
	in := f.input(f.field)
	before := in.Value()
	var cmd tea.Cmd
	*in, cmd = in.Update(msg)
	if in.Value() != before {
		f.answer, f.errs = nil, nil
	}
	return f, cmd
}

// check validates the fields and, if they are valid, asks the library.
func (f *borrowForm) check(lib *library.Library) {
	f.answer, f.errs = nil, map[int]string{}
	student := strings.TrimSpace(f.student.Value())
	if student == "" {
		f.errs[fieldStudent] = "Enter a student name"
	}
	start, err := strconv.Atoi(strings.TrimSpace(f.start.Value()))
	if err != nil {
		f.errs[fieldStart] = "Enter a whole number"
	}
	days, err := strconv.Atoi(strings.TrimSpace(f.days.Value()))
	if err != nil {
		f.errs[fieldDays] = "Enter a whole number"
	}
	if len(f.errs) > 0 {
		return
	}
	d := lib.CanBorrow(student, lib.Books[f.book].Name, start, days)
	f.answer = &d
}

func (f borrowForm) view(lib *library.Library, focused bool) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("Can I borrow?") + "\n\n")
	labels := []string{"Student", "Book", "Start day", "Days"}
	for i, label := range labels {
		style := dimStyle
		if focused && i == f.field {
			style = titleStyle
		}
		b.WriteString(style.Render(padRight(label, fieldLabelWidth)))
		if i == fieldBook {
			b.WriteString(textStyle.Render("◂ " + lib.Books[f.book].Name + " ▸"))
		} else {
			b.WriteString(f.input(i).View())
		}
		b.WriteString("\n")
		if e, ok := f.errs[i]; ok {
			b.WriteString(strings.Repeat(" ", fieldLabelWidth) + errorStyle.Render(e) + "\n")
		}
	}
	if f.answer != nil {
		b.WriteString("\n")
		if f.answer.Allowed {
			b.WriteString(okStyle.Render("✓ You can borrow"))
		} else {
			b.WriteString(failStyle.Render("✗ You cannot borrow"))
			for _, r := range f.answer.Reasons {
				b.WriteString("\n" + textStyle.Render("  • "+r))
			}
		}
	}
	return b.String()
}

// padRight pads s with spaces to width cells.
func padRight(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-len([]rune(s))))
}
