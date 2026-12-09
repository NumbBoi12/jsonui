// Horizontal preview bounds for the independent JSONUI continuation.
package main

import (
	"strings"
	"unicode/utf8"
)

// gocui indexes horizontal offsets by rune, not UTF-8 byte. Cache each
// line's length when a different JSON node is rendered.
func measurePreviewLines(text string) []int {
	lines := strings.Split(text, "\n")
	widths := make([]int, len(lines))
	for i, line := range lines {
		widths[i] = utf8.RuneCountInString(line)
	}
	return widths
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
