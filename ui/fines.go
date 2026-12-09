package ui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"library-tui/library"
)

// finesForm is the "Pending fines" screen.
type finesForm struct {
	day   textinput.Model
	shown int    // day the list below is for
	err   string // shown under the field instead of the list
}

func newFinesForm(lib *library.Library) finesForm {
	in := newInput()
	in.SetWidth(6) // days are short; keeps the "(end of log)" note close
	in.SetValue(strconv.Itoa(lib.LastDay))
	in.CursorEnd()
	return finesForm{day: in, shown: lib.LastDay}
}

func (f finesForm) focus() (finesForm, tea.Cmd) {
	return f, f.day.Focus()
}

func (f finesForm) blur() finesForm {
	f.day.Blur()
	return f
}

func (f finesForm) update(msg tea.KeyPressMsg) (finesForm, tea.Cmd) {
	if msg.String() == "enter" {
		day, err := strconv.Atoi(strings.TrimSpace(f.day.Value()))
		if err != nil {
			f.err = "Enter a whole number"
		} else {
			f.err, f.shown = "", day
		}
		return f, nil
	}
	var cmd tea.Cmd
	f.day, cmd = f.day.Update(msg)
	return f, cmd
}

func (f finesForm) view(lib *library.Library, focused bool) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("Pending fines") + "\n\n")
	label := dimStyle
	if focused {
		label = titleStyle
	}
	b.WriteString(label.Render(padRight("On day", fieldLabelWidth)) + f.day.View())
	if strings.TrimSpace(f.day.Value()) == strconv.Itoa(lib.LastDay) {
		b.WriteString(dimStyle.Render(" (end of log)"))
	}
	b.WriteString("\n")
	if f.err != "" {
		b.WriteString(strings.Repeat(" ", fieldLabelWidth) + errorStyle.Render(f.err))
		return b.String()
	}
	b.WriteString("\n")
	if typed := strings.TrimSpace(f.day.Value()); typed != strconv.Itoa(f.shown) {
		b.WriteString(dimStyle.Render(fmt.Sprintf("Press enter to see fines on day %s", typed)))
		return b.String()
	}
	fines := lib.PendingFines(f.shown)
	if len(fines) == 0 {
		b.WriteString(textStyle.Render(fmt.Sprintf("No pending fines on day %d", f.shown)))
		return b.String()
	}
	total := 0
	for _, fine := range fines {
		total += fine.Amount
		b.WriteString(textStyle.Render(fitLabel(fine.Student)+" $"+strconv.Itoa(fine.Amount)) + "\n")
	}
	students := "students"
	if len(fines) == 1 {
		students = "student"
	}
	b.WriteString("\n" + dimStyle.Render(fmt.Sprintf("%d %s · $%d total", len(fines), students, total)))
	return b.String()
}
