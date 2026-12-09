package main

import (
	"errors"
	"fmt"
	"strings"
)

const (
	maxInspectBytes  = 256 * 1024
	maxInspectLevels = 64
	maxInspectViews  = 8
)

// Identify candidates without parsing every string as the selection moves.
// Enter validates that the candidate is exactly one JSON object or array.
func embeddedJSONCandidate(node treeNode) string {
	s, ok := node.(*stringNode)
	if !ok {
		return ""
	}
	text := strings.TrimLeft(s.data, " \t\r\n")
	if strings.HasPrefix(text, "{") || strings.HasPrefix(text, "[") {
		return s.data
	}
	return ""
}

func (a *terminalUI) inspect() {
	node := a.browser.current().node
	text := embeddedJSONCandidate(node)
	if text == "" {
		return
	}
	a.inspectTarget = node
	if len(a.history) >= maxInspectViews {
		a.inspectMessage = fmt.Sprintf("Decoded view limit: %d", maxInspectViews)
		return
	}
	if len(text) > maxInspectBytes {
		a.inspectMessage = fmt.Sprintf("Embedded JSON exceeds %d KiB", maxInspectBytes/1024)
		return
	}
	root, err := fromReaderWithDepth(strings.NewReader(text), maxInspectLevels)
	if errors.Is(err, errTreeDepth) {
		a.inspectMessage = fmt.Sprintf("Embedded JSON exceeds %d tree levels", maxInspectLevels)
		return
	}
	if err != nil {
		a.inspectMessage = "Expected one valid JSON object or array"
		return
	}

	a.history = append(a.history, a.documentView)
	a.documentView = documentView{browser: newBrowser(root)}
	a.inspectTarget, a.inspectMessage = nil, ""
}

func (a *terminalUI) back() {
	if len(a.history) == 0 {
		return
	}
	last := len(a.history) - 1
	a.documentView = a.history[last]
	a.history[last] = documentView{}
	a.history = a.history[:last]
	a.inspectTarget, a.inspectMessage = nil, ""
}

func (a *terminalUI) displayPath(width int) string {
	path := a.browser.current().path
	if len(a.history) == 0 {
		return clipLine(path, 0, width)
	}
	var trail []string
	for _, view := range a.history {
		trail = append(trail, view.browser.current().path)
	}
	trail = append(trail, path)
	breadcrumb := strings.Join(trail, " → ")
	if clipLine(breadcrumb, 0, width) == breadcrumb {
		return breadcrumb
	}
	// If the breadcrumb is too long, keep the active document's path visible.
	return clipLine("… → "+path, 0, width)
}
