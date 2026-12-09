package ui

import (
	"math"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// BarRow is one line of a bar chart.
type BarRow struct {
	Label     string
	Value     float64 // bar length relative to the largest Value
	Text      string  // number shown on the right, e.g. "399" or "81.2%"
	Highlight bool    // label in the title color (the top book)
}

// Column widths, in terminal cells.
const (
	labelWidth = 18
	textWidth  = 7
)

// fitLabel pads or cuts s to exactly labelWidth cells.
func fitLabel(s string) string {
	s = ansi.Truncate(s, labelWidth, "…")
	return s + strings.Repeat(" ", labelWidth-lipgloss.Width(s))
}

// renderBars draws one line per row, each exactly width cells wide:
// label, a space, the bar track, a space, the number right-aligned.
func renderBars(rows []BarRow, width int) string {
	track := max(1, width-labelWidth-textWidth-2)
	top := 0.0
	for _, r := range rows {
		top = max(top, r.Value)
	}
	lines := make([]string, len(rows))
	for i, r := range rows {
		n := 1
		if top > 0 {
			n = max(1, int(math.Round(r.Value/top*float64(track))))
		}
		var bar strings.Builder
		for _, c := range lipgloss.Blend1D(n, colorBarFrom, colorBarTo) {
			bar.WriteString(lipgloss.NewStyle().Foreground(c).Render("█"))
		}
		label := textStyle.Render(fitLabel(r.Label))
		if r.Highlight {
			label = titleStyle.Render(fitLabel(r.Label))
		}
		number := strings.Repeat(" ", max(0, textWidth-lipgloss.Width(r.Text))) + r.Text
		lines[i] = label + " " + bar.String() + strings.Repeat(" ", track-n) + " " + textStyle.Render(number)
	}
	return strings.Join(lines, "\n")
}
