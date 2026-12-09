package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"library-tui/library"
)

// Smallest terminal the panels fit in.
const minWidth, minHeight = 72, 20

// Width of the menu panel's content, in cells.
const menuWidth = 24

// The screens, in menu order.
const (
	screenBorrow = iota
	screenPopular
	screenRatio
	screenFines
)

var menuEntries = []string{"Can I borrow?", "Popular books", "Usage ratio", "Pending fines"}

// Hint lines under the panels.
const (
	menuHint   = "↑/↓ choose · enter open · q quit"
	borrowHint = "tab next field · enter check · esc back"
	bookHint   = "←/→ change book · tab next field · enter check · esc back"
	finesHint  = "enter check · esc back"
)

// Model is the whole app.
type Model struct {
	lib           *library.Library
	width, height int
	menu          int  // highlighted menu entry
	focused       bool // keys go to the right panel's form
	borrow        borrowForm
	fines         finesForm
}

// New creates the app for a loaded library.
func New(lib *library.Library) Model {
	return Model{lib: lib, borrow: newBorrowForm(), fines: newFinesForm(lib)}
}

// Init starts the app; there is nothing to load.
func (m Model) Init() tea.Cmd { return nil }

// Update handles window size changes and key presses.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		if m.focused {
			return m.updateForm(msg)
		}
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			m.menu = max(0, m.menu-1)
		case "down", "j":
			m.menu = min(len(menuEntries)-1, m.menu+1)
		case "enter":
			return m.openForm()
		}
	}
	return m, nil
}

// openForm moves the keys into the highlighted screen's form, if it has one.
func (m Model) openForm() (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch m.menu {
	case screenBorrow:
		m.borrow, cmd = m.borrow.focus(m.borrow.field)
	case screenFines:
		m.fines, cmd = m.fines.focus()
	default:
		return m, nil
	}
	m.focused = true
	return m, cmd
}

// updateForm handles a key while a form has the keys.
func (m Model) updateForm(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.focused = false
		m.borrow = m.borrow.blur()
		m.fines = m.fines.blur()
	default:
		if m.menu == screenBorrow {
			m.borrow, cmd = m.borrow.update(msg, m.lib)
		} else {
			m.fines, cmd = m.fines.update(msg)
		}
	}
	return m, cmd
}

// View draws the menu panel, the screen panel and the hint line.
func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	return v
}

func (m Model) render() string {
	if m.width < minWidth || m.height < minHeight {
		return fmt.Sprintf("Please enlarge the terminal (at least %d×%d)", minWidth, minHeight)
	}
	frame := panelStyle.GetHorizontalFrameSize()
	innerHeight := m.height - 1 - panelStyle.GetVerticalFrameSize()
	contentWidth := m.width - menuWidth - 2*frame - 1

	side := panelStyle.Render(fixedBox(m.menuView(), menuWidth, innerHeight))
	main := panelStyle.Render(fixedBox(m.screenView(contentWidth), contentWidth, innerHeight))
	panels := lipgloss.JoinHorizontal(lipgloss.Top, side, " ", main)
	return panels + "\n" + dimStyle.Render(m.hint())
}

// fixedBox pads or cuts s to exactly width × height cells.
func fixedBox(s string, width, height int) string {
	return lipgloss.NewStyle().Width(width).Height(height).MaxHeight(height).Render(s)
}

func (m Model) menuView() string {
	lines := []string{titleStyle.Render("📚 Library")}
	for i, entry := range menuEntries {
		lines = append(lines, "")
		if i == m.menu {
			lines = append(lines, menuSelectedStyle.Render("› "+entry))
		} else {
			lines = append(lines, menuItemStyle.Render("  "+entry))
		}
	}
	return strings.Join(lines, "\n")
}

func (m Model) screenView(width int) string {
	switch m.menu {
	case screenPopular:
		return popularView(m.lib, width)
	case screenRatio:
		return ratioView(m.lib, width)
	case screenFines:
		return m.fines.view(m.lib, m.focused)
	default:
		return m.borrow.view(m.lib, m.focused)
	}
}

func (m Model) hint() string {
	switch {
	case !m.focused:
		return menuHint
	case m.menu == screenFines:
		return finesHint
	case m.borrow.field == fieldBook:
		return bookHint
	default:
		return borrowHint
	}
}
