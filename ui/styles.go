// Package ui is the Bubble Tea interface: a menu panel on the left, the
// selected screen on the right and a hint line below.
package ui

import "charm.land/lipgloss/v2"

// Violet & pink palette.
var (
	colorText     = lipgloss.Color("#e6e1f0")
	colorBorder   = lipgloss.Color("#6b5b95")
	colorTitle    = lipgloss.Color("#ff7ab8")
	colorSelected = lipgloss.Color("#b794f6")
	colorDark     = lipgloss.Color("#1a1625")
	colorDim      = lipgloss.Color("#8a80a0")
	colorBarFrom  = lipgloss.Color("#b794f6")
	colorBarTo    = lipgloss.Color("#ff7ab8")
	colorOK       = lipgloss.Color("#7ee0a8")
	colorFail     = lipgloss.Color("#ff6b81")
)

var (
	textStyle         = lipgloss.NewStyle().Foreground(colorText)
	titleStyle        = lipgloss.NewStyle().Foreground(colorTitle).Bold(true)
	dimStyle          = lipgloss.NewStyle().Foreground(colorDim)
	menuItemStyle     = lipgloss.NewStyle().Foreground(colorText).Padding(0, 1)
	menuSelectedStyle = lipgloss.NewStyle().Foreground(colorDark).Background(colorSelected).Padding(0, 1)
	panelStyle        = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colorBorder).Padding(1, 2)
	okStyle           = lipgloss.NewStyle().Foreground(colorOK).Bold(true)
	failStyle         = lipgloss.NewStyle().Foreground(colorFail).Bold(true)
	errorStyle        = lipgloss.NewStyle().Foreground(colorFail)
)
