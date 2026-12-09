// JSON Lines input support for the independent continuation of JSONUI.
package main

import (
	"bufio"
	"fmt"
	"io"
)

// Each line must contain exactly one JSON value. A final newline is optional.
// ReadBytes avoids the default Scanner token limit for long log records.
func fromJSONLines(r io.Reader) (treeNode, error) {
	reader := bufio.NewReader(r)
	nodes := make([]treeNode, 0)
	for line := 1; ; line++ {
		data, err := reader.ReadBytes('\n')
		if err != nil && err != io.EOF {
			return nil, fmt.Errorf("read JSON Lines at line %d: %w", line, err)
		}
		if len(data) > 0 {
			node, parseErr := fromBytes(data)
			if parseErr != nil {
				return nil, fmt.Errorf("JSON Lines line %d: %w", line, parseErr)
			}
			nodes = append(nodes, node)
		}
		if err == io.EOF {
			break
		}
	}
	if len(nodes) == 0 {
		return nil, fmt.Errorf("JSON Lines input is empty")
	}
	return &listNode{baseTreeNode{true}, nodes}, nil
}
