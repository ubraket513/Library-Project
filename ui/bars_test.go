package ui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func plainLines(s string) []string {
	return strings.Split(ansi.Strip(s), "\n")
}

func TestBarsAlign(t *testing.T) {
	rows := []BarRow{
		{Label: "Intro to c", Value: 399, Text: "399"},
		{Label: "Lord of chaos", Value: 323, Text: "323"},
		{Label: "Intro to csharp", Value: 5, Text: "5"},
	}
	lines := plainLines(renderBars(rows, 60))
	if len(lines) != 3 {
		t.Fatalf("%d lines, want 3:\n%s", len(lines), strings.Join(lines, "\n"))
	}
	for i, line := range lines {
		if w := lipgloss.Width(line); w != 60 {
			t.Errorf("line %d width = %d, want 60: %q", i, w, line)
		}
		col := strings.Index(line, "█")
		if col < 0 {
			t.Fatalf("line %d has no bar: %q", i, line)
		}
		if got := lipgloss.Width(line[:col]); got != labelWidth+1 {
			t.Errorf("line %d bar starts at column %d, want %d: %q", i, got, labelWidth+1, line)
		}
	}
	count := func(s string) int { return strings.Count(s, "█") }
	if !(count(lines[0]) > count(lines[1]) && count(lines[2]) >= 1) {
		t.Errorf("bar lengths %d, %d, %d not proportional", count(lines[0]), count(lines[1]), count(lines[2]))
	}
	if !strings.HasSuffix(lines[0], "399") {
		t.Errorf("line 0 should end with the number: %q", lines[0])
	}
}

func TestBarsLongLabelTruncated(t *testing.T) {
	rows := []BarRow{{Label: strings.Repeat("x", 30), Value: 1, Text: "1"}}
	line := plainLines(renderBars(rows, 60))[0]
	if w := lipgloss.Width(line); w != 60 {
		t.Errorf("width = %d, want 60: %q", w, line)
	}
	label := []rune(line)[:labelWidth]
	if string(label[labelWidth-1]) != "…" {
		t.Errorf("label %q should be cut to %d cells ending in …", string(label), labelWidth)
	}
}
