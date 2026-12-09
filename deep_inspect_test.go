package main

import (
	"strings"
	"testing"
)

func TestDeepInspectRestoresEachDocument(t *testing.T) {
	inner := `[9007199254740993,1.2300e+100,"\u96ea"]`
	outer := `{"nested":` + quoteJSON(inner) + `,"other":{"x":1}}`
	lines := "{\"response\":null}\n" + `{"response":` + quoteJSON(outer) + `,"unused":{}}`
	root, err := fromJSONLines(strings.NewReader(lines))
	if err != nil {
		t.Fatal(err)
	}
	originalJSON := root.String(2, 0)
	source := newBrowser(root)
	source.search("response")
	source.nextMatch(1)
	encoded := source.current().node
	unused := root.find(treePosition{"[1]", "unused"})
	unused.toggleExpanded()
	source.rebuild(encoded)
	app := &terminalUI{documentView: documentView{
		browser:       source,
		top:           2,
		lastPreview:   encoded,
		previewLines:  []string{encoded.String(2, 0)},
		previewOffset: 8,
	}}

	app.inspect()
	if len(app.history) != 1 || app.browser == source || app.browser.current().path != "$" ||
		app.browser.query != "" || len(app.browser.matches) != 0 || app.top != 0 || app.previewOffset != 0 {
		t.Fatal("first decoded document did not start at its root with a fresh view")
	}
	decoded := app.browser
	decoded.collapseAll()
	decoded.search("nested")
	if got := app.displayPath(80); got != `$[1]["response"] → $["nested"]` {
		t.Fatalf("decoded path = %q", got)
	}
	if got := app.displayPath(18); got != `… → $["nested"]` {
		t.Fatalf("narrow decoded path = %q", got)
	}

	app.inspect()
	if len(app.history) != 2 {
		t.Fatalf("second decode did not open: %s", app.inspectMessage)
	}
	app.browser.search("雪")
	if got := app.displayPath(80); got != `$[1]["response"] → $["nested"] → $[2]` {
		t.Fatalf("nested decoded path = %q", got)
	}
	for i, want := range []string{"9007199254740993", "1.2300e+100", `"雪"`} {
		if got := app.browser.root.(*listNode).data[i].String(0, 0); got != want {
			t.Errorf("decoded element %d = %q, want %q", i, got, want)
		}
	}

	app.back()
	if app.browser != decoded || decoded.current().path != `$["nested"]` || decoded.query != "nested" ||
		decoded.root.find(treePosition{"other"}).isExpanded() {
		t.Fatal("first decoded document did not recover its selection, search and collapsed branch")
	}
	app.back()
	app.back() // Escape at the source is a no-op.
	if len(app.history) != 0 || app.browser != source || source.current().node != encoded ||
		source.query != "response" || source.matchIndex != 1 || unused.isExpanded() ||
		app.top != 2 || app.lastPreview != encoded || app.previewOffset != 8 {
		t.Fatal("source view did not recover its selection, expansion, search and scroll state")
	}
	source.nextMatch(1)
	if source.current().path != `$[0]["response"]` {
		t.Fatal("source search could not continue from the restored match")
	}
	if got := root.String(2, 0); got != originalJSON {
		t.Fatal("decoding changed the source data")
	}
}

func TestDeepInspectValidatesInput(t *testing.T) {
	paddedObject := " \t\r\n{}"
	atSizeLimit := paddedObject + strings.Repeat(" ", maxInspectBytes-len(paddedObject))
	atDepthLimit := strings.Repeat("[", maxInspectLevels-1) + "0" + strings.Repeat("]", maxInspectLevels-1)
	for _, tc := range []struct {
		name, raw, message string
		opens              bool
	}{
		{name: "non-string", raw: `{"x":1}`},
		{name: "plain string", raw: `"hello"`},
		{name: "encoded scalar", raw: `"true"`},
		{name: "bad syntax", raw: `"{broken}"`, message: "valid JSON"},
		{name: "trailing value", raw: `"[1] {}"`, message: "valid JSON"},
		{name: "trailing non-JSON whitespace", raw: `"[]\u00a0"`, message: "valid JSON"},
		{name: "at size limit", raw: quoteJSON(atSizeLimit), opens: true},
		{name: "over size limit", raw: quoteJSON(atSizeLimit + " "), message: "256 KiB"},
		{name: "at tree depth limit", raw: quoteJSON(atDepthLimit), opens: true},
		{name: "over tree depth limit", raw: quoteJSON("[" + atDepthLimit + "]"), message: "64 tree levels"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := newBrowser(mustTree(t, tc.raw))
			app := &terminalUI{documentView: documentView{browser: source}}
			app.inspect()
			if tc.opens {
				if len(app.history) != 1 || app.browser == source || app.inspectMessage != "" {
					t.Fatalf("valid embedded JSON did not open: %s", app.inspectMessage)
				}
				return
			}
			if len(app.history) != 0 || app.browser != source || source.selected != 0 {
				t.Fatal("unsuccessful decode changed navigation")
			}
			if tc.message == "" {
				if app.inspectMessage != "" {
					t.Errorf("unexpected decode feedback: %q", app.inspectMessage)
				}
			} else if !strings.Contains(app.inspectMessage, tc.message) {
				t.Errorf("decode feedback = %q, expected it to contain %q", app.inspectMessage, tc.message)
			}
		})
	}
}

func TestDeepInspectLimitsViewHistory(t *testing.T) {
	text := `{}`
	for range maxInspectViews {
		text = `[` + quoteJSON(text) + `]`
	}
	source := newBrowser(mustTree(t, quoteJSON(text)))
	app := &terminalUI{documentView: documentView{browser: source}}
	for level := 1; level <= maxInspectViews; level++ {
		app.inspect()
		if len(app.history) != level {
			t.Fatalf("level %d did not open: %s", level, app.inspectMessage)
		}
		app.browser.move(1)
	}
	last := app.browser
	app.inspect()
	if len(app.history) != maxInspectViews || app.browser != last || !strings.Contains(app.inspectMessage, "view limit") {
		t.Fatalf("view limit was not enforced: %s", app.inspectMessage)
	}
	for range maxInspectViews {
		app.back()
	}
	if len(app.history) != 0 || app.browser != source || app.inspectMessage != "" {
		t.Fatal("could not return to the source after reaching the view limit")
	}
}
