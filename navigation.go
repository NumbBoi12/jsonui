// Navigation state for the independent continuation of JSONUI.
package main

import (
	"sort"
	"strconv"
	"strings"
)

type treeRow struct {
	node  treeNode
	path  string
	label string
	depth int
}

type browser struct {
	root       treeNode
	rows       []treeRow
	selected   int
	matches    []treeNode
	matchIndex int
	query      string
}

func newBrowser(root treeNode) *browser {
	b := &browser{root: root, matchIndex: -1}
	b.rebuild(root)
	return b
}

func sortedKeys(n *complexNode) []string {
	keys := make([]string, 0, len(n.data))
	for k := range n.data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Rows carry actual node references and paths; display text is never parsed.
func visibleRows(root treeNode) []treeRow {
	var rows []treeRow
	var visit func(treeNode, string, string, int)
	visit = func(n treeNode, path, label string, depth int) {
		rows = append(rows, treeRow{n, path, label, depth})
		if !n.isCollapsable() || !n.isExpanded() {
			return
		}
		switch v := n.(type) {
		case *complexNode:
			for _, key := range sortedKeys(v) {
				q := quoteJSON(key)
				visit(v.data[key], path+"["+q+"]", q, depth+1)
			}
		case *listNode:
			for i, child := range v.data {
				index := "[" + strconv.Itoa(i) + "]"
				visit(child, path+index, index, depth+1)
			}
		}
	}
	visit(root, "$", "root", 0)
	return rows
}

func (r treeRow) display() string {
	marker := "  "
	if r.node.isCollapsable() {
		if r.node.isExpanded() {
			marker = "- "
		} else {
			marker = "+ "
		}
	}
	return strings.Repeat("  ", r.depth) + marker + r.label
}

func (b *browser) rebuild(target treeNode) {
	b.rows = visibleRows(b.root)
	b.selected = 0
	for i, row := range b.rows {
		if row.node == target {
			b.selected = i
			break
		}
	}
}

func (b *browser) current() treeRow {
	return b.rows[b.selected]
}

func (b *browser) move(delta int) {
	b.selected = max(0, min(len(b.rows)-1, b.selected+delta))
}

func (b *browser) toggle() {
	n := b.current().node
	if n.isCollapsable() {
		n.toggleExpanded()
		b.rebuild(n)
	}
}

func (b *browser) expandAll() {
	n := b.current().node
	b.root.expandAll()
	b.rebuild(n)
}

func (b *browser) collapseAll() {
	b.root.collapseAll()
	b.rebuild(b.root)
}

// Search keys and scalar values throughout the document, even in closed nodes.
// Each matching node appears once, in deterministic document-tree order.
func searchNodes(root treeNode, query string) []treeNode {
	q := strings.ToLower(query)
	if q == "" {
		return nil
	}
	var matches []treeNode
	var visit func(treeNode, string, bool)
	visit = func(n treeNode, key string, hasKey bool) {
		match := hasKey && strings.Contains(strings.ToLower(key), q)
		switch v := n.(type) {
		case *stringNode:
			match = match || strings.Contains(strings.ToLower(v.data), q)
		case *numberNode, *boolNode, *nilNode:
			match = match || strings.Contains(strings.ToLower(n.String(0, 0)), q)
		}
		if match {
			matches = append(matches, n)
		}
		switch v := n.(type) {
		case *complexNode:
			for _, k := range sortedKeys(v) {
				visit(v.data[k], k, true)
			}
		case *listNode:
			for _, child := range v.data {
				visit(child, "", false)
			}
		}
	}
	visit(root, "", false)
	return matches
}

// Reveal only the matching node's ancestors, keeping unrelated branches closed.
func revealNode(n, target treeNode) bool {
	if n == target {
		return true
	}
	switch v := n.(type) {
	case *complexNode:
		for _, child := range v.data {
			if revealNode(child, target) {
				v.expanded = true
				return true
			}
		}
	case *listNode:
		for _, child := range v.data {
			if revealNode(child, target) {
				v.expanded = true
				return true
			}
		}
	}
	return false
}

func (b *browser) search(query string) {
	b.query = query
	b.matches = searchNodes(b.root, query)
	b.matchIndex = -1
	b.nextMatch(1)
}

func (b *browser) nextMatch(delta int) {
	if len(b.matches) == 0 {
		return
	}
	if b.matchIndex < 0 {
		if delta < 0 {
			b.matchIndex = len(b.matches) - 1
		} else {
			b.matchIndex = 0
		}
	} else {
		b.matchIndex = (b.matchIndex + delta + len(b.matches)) % len(b.matches)
	}
	target := b.matches[b.matchIndex]
	if revealNode(b.root, target) {
		b.rebuild(target)
	}
}
