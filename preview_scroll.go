package main

import (
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
)

func measurePreviewLines(lines []string) []int {
	widths := make([]int, len(lines))
	for i, line := range lines {
		for _, r := range line {
			widths[i] += runewidth.RuneWidth(r)
		}
	}
	return widths
}

// gocui's origin counts runes. Clip in terminal columns before writing to the view.
func clipLine(line string, offset, width int) string {
	padding := ""
	for offset > 0 && line != "" {
		r, size := utf8.DecodeRuneInString(line)
		offset -= runewidth.RuneWidth(r)
		line = line[size:]
	}
	if offset < 0 {
		// Leave a blank column where the viewport bisects a wide rune.
		padding = " "
		width--
	}
	for i, r := range line {
		width -= runewidth.RuneWidth(r)
		if width < 0 {
			return padding + line[:i]
		}
	}
	return padding + line
}

// Only visible lines contribute to the horizontal limit. A longer line
// below the viewport must not allow the current preview to scroll away.
func boundedPreviewOffset(lineWidths []int, requested, top, width, height int) int {
	if width <= 0 || height <= 0 || top < 0 || top >= len(lineWidths) {
		return 0
	}
	longest := 0
	for _, lineWidth := range lineWidths[top : top+min(height, len(lineWidths)-top)] {
		longest = max(longest, lineWidth)
	}
	return max(0, min(requested, max(0, longest-width)))
}
