package ui

import (
	"fmt"
	"strconv"

	"library-tui/library"
)

// popularView is the "Popular books" screen: books by total days borrowed.
func popularView(lib *library.Library, width int) string {
	var rows []BarRow
	for _, b := range lib.Popular() {
		rows = append(rows, BarRow{Label: b.Name, Value: float64(b.Days), Text: strconv.Itoa(b.Days)})
	}
	return titleStyle.Render("Most borrowed books") + dimStyle.Render(" · total days out") +
		"\n\n" + renderBars(rows, width)
}

// ratioView is the "Usage ratio" screen: books by usage, the top one starred.
func ratioView(lib *library.Library, width int) string {
	var rows []BarRow
	for i, b := range lib.UsageRatios() {
		row := BarRow{Label: b.Name, Value: b.Percent, Text: fmt.Sprintf("%.1f%%", b.Percent)}
		if i == 0 {
			row.Label = "★ " + b.Name
			row.Highlight = true
		}
		rows = append(rows, row)
	}
	return titleStyle.Render("Usage ratio") + dimStyle.Render(" · days out ÷ days available") +
		"\n\n" + renderBars(rows, width)
}
