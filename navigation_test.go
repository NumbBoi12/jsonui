package main

import (
	"io"
	"strings"
	"testing"
)

func mustTree(t *testing.T, raw string) treeNode {
	t.Helper()
	n, err := fromBytes([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestJSONLinesPreservesValues(t *testing.T) {
	root, err := fromJSONLines(strings.NewReader("{\"id\":9007199254740993}\r\nnull\ntrue"))
	if err != nil {
		t.Fatal(err)
	}
	list, ok := root.(*listNode)
	if !ok || len(list.data) != 3 {
		t.Fatalf("expected three records, got %v", root)
	}
	if got := root.find(treePosition{"[0]", "id"}).String(0, 0); got != "9007199254740993" {
		t.Fatalf("lost precision: %s", got)
	}
	if list.data[1].String(0, 0) != "null" || list.data[2].String(0, 0) != "true" {
		t.Fatal("scalar records changed")
	}
}

func TestJSONLinesRejectsInvalidRecords(t *testing.T) {
	for _, input := range []string{"{}\nnot-json\n", "{}\n\n", "{}\n{} {}\n"} {
		if _, err := fromJSONLines(strings.NewReader(input)); err == nil || !strings.Contains(err.Error(), "line 2") {
			t.Errorf("expected a line 2 error for %q, got %v", input, err)
		}
	}
	if _, err := fromJSONLines(strings.NewReader("")); err == nil {
		t.Fatal("accepted empty input")
	}
}

func TestJSONLinesLongRecord(t *testing.T) {
	value := strings.Repeat("x", 128*1024)
	root, err := fromJSONLines(strings.NewReader("\""+value+"\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := root.find(treePosition{"[0]"}).(*stringNode).data; got != value {
		t.Fatal("long record was truncated")
	}
}

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestJSONLinesReadError(t *testing.T) {
	if _, err := fromJSONLines(brokenReader{}); err == nil {
		t.Fatal("expected a read error")
	}
}

func TestNavigationPathsForSpecialKeys(t *testing.T) {
	root := mustTree(t, `{"a b":{"[0]":"yes"},"a/b":[{"quote\"key":1}],"line\nbreak":2,"├─":3,"":4}`)
	rows := visibleRows(root)
	found := map[string]string{}
	for _, row := range rows {
		if strings.Contains(row.label, "\n") {
			t.Fatal("unescaped newline in label")
		}
		if !row.node.isCollapsable() {
			found[row.path] = row.node.String(0, 0)
		}
	}
	for path, want := range map[string]string{
		`$["a b"]["[0]"]`: "\"yes\"",
		`$["a/b"][0]["quote\"key"]`: "1",
		`$["line\nbreak"]`: "2",
		`$["├─"]`: "3",
		`$[""]`: "4",
	} {
		if got := found[path]; got != want {
			t.Errorf("path %s: got %q, want %q", path, got, want)
		}
	}
}

func TestSearchRevealsOnlyMatchingAncestors(t *testing.T) {
	root := mustTree(t, `{"a":{"name":"Alpha"},"b":[{"name":"alpha"}],"other":{"x":true}}`)
	b := newBrowser(root)
	b.collapseAll()
	if len(b.rows) != 1 {
		t.Fatal("collapsed root should show one row")
	}
	b.search("ALPHA")
	if len(b.matches) != 2 || b.current().path != `$["a"]["name"]` {
		t.Fatalf("incorrect first search result: %s (%d matches)", b.current().path, len(b.matches))
	}
	if root.find(treePosition{"other"}).isExpanded() {
		t.Fatal("unrelated branch expanded")
	}
	b.nextMatch(1)
	if b.current().path != `$["b"][0]["name"]` {
		t.Fatal("next match did not reveal array element")
	}
	b.nextMatch(1)
	if b.current().path != `$["a"]["name"]` {
		t.Fatal("next match did not wrap")
	}
	b.nextMatch(-1)
	if b.current().path != `$["b"][0]["name"]` {
		t.Fatal("previous match did not wrap")
	}
	b.search("not-found")
	if len(b.matches) != 0 {
		t.Fatal("unexpected search result")
	}
}

func TestSearchKeysAndScalarValues(t *testing.T) {
	root := mustTree(t, `{"name":"NAME","list":[9007199254740993,true,null]}`)
	for q, want := range map[string]int{"name":1,"9007199254740993":1,"true":1,"null":1,"":0} {
		if got := len(searchNodes(root, q)); got != want {
			t.Errorf("query %q: got %d, want %d", q, got, want)
		}
	}
	if len(searchNodes(mustTree(t, `"hello"`), "HELLO")) != 1 {
		t.Fatal("scalar root search failed")
	}
}

func TestNavigationSelectionBounds(t *testing.T) {
	b := newBrowser(mustTree(t, `{"a":1,"b":2}`))
	b.move(100)
	if b.selected != len(b.rows)-1 {
		t.Fatal("move exceeded last row")
	}
	b.move(-100)
	if b.selected != 0 {
		t.Fatal("move exceeded first row")
	}
	b.toggle()
	if len(b.rows) != 1 {
		t.Fatal("root did not collapse")
	}
	b.toggle()
	if len(b.rows) != 3 {
		t.Fatal("root did not expand")
	}
}
