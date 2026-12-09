// Modified in the NumbBoi12/jsonui continuation: model-based navigation,
// interactive search, terminal resizing and JSON Lines/file input.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"runtime/debug"
	"strings"

	"github.com/awesome-gocui/gocui"
)

const (
	treeView   = "tree"
	textView   = "text"
	pathView   = "path"
	searchView = "search"
	helpView   = "help"
	smallView  = "small"
)

const helpMessage = `JSONUI — keyboard shortcuts
j/k or Up/Down   Move one row
J/K or PgDn/PgUp Move 15 rows
Home / End      First / last row
e               Expand or collapse
E / C           Expand / collapse all
Enter           Inspect JSON in a string
/               Search keys and values
n / N           Next / previous result
Left / Right    Scroll preview sideways
h or ?          Toggle help
Esc             Close overlay or go back
q / Ctrl+C      Quit
`

// version is set by the packaging build with -ldflags.
var version = ""

func versionString() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func main() {
	log.SetFlags(0)
	var lines, showVersion bool
	flag.BoolVar(&showVersion, "version", false, "print version and exit")
	flag.BoolVar(&lines, "jsonl", false, "read one JSON value per line")
	flag.BoolVar(&lines, "line", false, "alias for -jsonl")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: jsonui [-jsonl] [file|-] or jsonui -version")
		flag.PrintDefaults()
	}
	flag.Parse()
	if showVersion {
		fmt.Println("jsonui " + versionString())
		return
	}
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}
	var reader io.Reader = os.Stdin
	if flag.NArg() == 1 && flag.Arg(0) != "-" {
		f, err := os.Open(flag.Arg(0))
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		reader = f
	} else if info, err := os.Stdin.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
		flag.Usage()
		os.Exit(2)
	}

	var root treeNode
	var err error
	if lines {
		root, err = fromJSONLines(reader)
	} else {
		root, err = fromReader(reader)
	}
	if err != nil {
		log.Fatal(err)
	}

	g, err := gocui.NewGui(gocui.OutputNormal, false)
	if err != nil {
		log.Fatal(err)
	}
	defer g.Close()
	app := &terminalUI{documentView: documentView{browser: newBrowser(root)}}
	g.SetManagerFunc(app.layout)
	if err := app.bind(g); err != nil {
		g.Close()
		log.Fatal(err)
	}
	if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
		g.Close()
		log.Fatal(err)
	}
}

type documentView struct {
	browser       *browser
	top           int
	lastPreview   treeNode
	previewLines  []string
	previewWidths []int
	previewOffset int
}

type terminalUI struct {
	documentView
	history        []documentView
	inspectTarget  treeNode
	inspectMessage string
	searchOpen     bool
	helpOpen       bool
}

func ensureView(g *gocui.Gui, name string, x0, y0, x1, y1 int) (*gocui.View, bool, error) {
	v, err := g.SetView(name, x0, y0, x1, y1, 0)
	if err == gocui.ErrUnknownView {
		return v, true, nil
	}
	return v, false, err
}

func (a *terminalUI) layout(g *gocui.Gui) error {
	width, height := g.Size()
	if width < 44 || height < 15 {
		for _, name := range []string{treeView, textView, pathView, searchView, helpView} {
			_ = g.DeleteView(name)
		}
		a.lastPreview = nil
		a.previewLines = nil
		a.previewWidths = nil
		a.previewOffset = 0
		a.searchOpen = false
		a.helpOpen = false
		g.Cursor = false
		if width < 3 || height < 3 {
			return nil
		}
		v, _, err := ensureView(g, smallView, 0, 0, width-1, height-1)
		if err != nil {
			return err
		}
		v.Clear()
		v.Wrap = true
		fmt.Fprint(v, "Resize terminal to at least 44 columns and 15 rows. Ctrl+C to exit.")
		_, err = g.SetCurrentView(smallView)
		return err
	}
	_ = g.DeleteView(smallView)
	split := max(17, width/3)
	treePane, _, err := ensureView(g, treeView, 0, 0, split, height-5)
	if err != nil {
		return err
	}
	treePane.Title = " tree "
	treePane.Highlight = true
	treePane.SelFgColor = gocui.ColorBlack
	treePane.SelBgColor = gocui.ColorGreen

	preview, _, err := ensureView(g, textView, split, 0, width-1, height-5)
	if err != nil {
		return err
	}
	preview.Title = " JSON "
	if len(a.history) > 0 {
		preview.Title = fmt.Sprintf(" decoded JSON (%d) ", len(a.history))
	}
	preview.Wrap = false

	status, _, err := ensureView(g, pathView, 0, height-4, width-1, height-1)
	if err != nil {
		return err
	}
	status.Title = " path "

	// Render only rows in the visible viewport; preserve the selected node.
	b := a.browser
	treeWidth, visible := treePane.Size()
	if b.selected < a.top {
		a.top = b.selected
	}
	if b.selected >= a.top+visible {
		a.top = b.selected - visible + 1
	}
	a.top = max(0, min(a.top, max(0, len(b.rows)-visible)))
	end := min(len(b.rows), a.top+visible)
	treePane.Clear()
	for _, row := range b.rows[a.top:end] {
		fmt.Fprintln(treePane, clipLine(row.display(), 0, treeWidth))
	}
	_ = treePane.SetOrigin(0, 0)
	_ = treePane.SetCursor(0, b.selected-a.top)

	row := b.current()
	if a.lastPreview != row.node {
		a.previewLines = strings.Split(row.node.String(2, 0), "\n")
		a.previewWidths = measurePreviewLines(a.previewLines)
		a.previewOffset = 0
		a.lastPreview = row.node
	}
	if a.inspectTarget != row.node {
		a.inspectTarget, a.inspectMessage = nil, ""
	}
	previewWidth, previewHeight := preview.Size()
	a.previewOffset = boundedPreviewOffset(a.previewWidths, a.previewOffset, 0, previewWidth, previewHeight)
	preview.Clear()
	for _, line := range a.previewLines[:min(previewHeight, len(a.previewLines))] {
		fmt.Fprintln(preview, clipLine(line, a.previewOffset, previewWidth))
	}
	status.Clear()
	statusWidth, _ := status.Size()
	fmt.Fprintln(status, a.displayPath(statusWidth))
	fmt.Fprint(status, clipLine(a.statusMessage(), 0, statusWidth))

	focus := treeView
	g.Cursor = false
	if a.helpOpen {
		help, _, err := ensureView(g, helpView, max(0, (width-54)/2), 0, min(width-1, (width+54)/2), height-1)
		if err != nil {
			return err
		}
		help.Title = " help "
		help.Clear()
		fmt.Fprint(help, helpMessage)
		_, _ = g.SetViewOnTop(helpView)
		focus = helpView
	} else {
		_ = g.DeleteView(helpView)
	}
	if a.searchOpen {
		search, created, err := ensureView(g, searchView, 2, height/2-2, width-3, height/2+1)
		if err != nil {
			return err
		}
		search.Title = " Search keys and values (Enter/Esc) "
		if created {
			search.Editable = true
			search.Editor = gocui.EditorFunc(singleLineEdit)
			search.Wrap = false
		}
		_, _ = g.SetViewOnTop(searchView)
		g.Cursor = true
		focus = searchView
	} else {
		_ = g.DeleteView(searchView)
	}
	_, err = g.SetCurrentView(focus)
	return err
}

func (a *terminalUI) statusMessage() string {
	if a.inspectMessage != "" {
		return a.inspectMessage
	}
	var hints []string
	b := a.browser
	if embeddedJSONCandidate(b.current().node) != "" {
		hints = append(hints, "Enter Decode")
	}
	if len(a.history) > 0 {
		hints = append(hints, "Esc Back")
	}
	switch {
	case b.query == "":
		hints = append(hints, "/ Search", "? Help", "q Quit")
	case len(b.matches) == 0:
		hints = append(hints, "No matches — / to search again")
	default:
		hints = append(hints, fmt.Sprintf("Match %d/%d — n/N to navigate", b.matchIndex+1, len(b.matches)))
	}
	return strings.Join(hints, "  |  ")
}

// The query is single-line; Enter and Escape are handled by key bindings.
func singleLineEdit(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) {
	if ch != 0 || key == gocui.KeySpace || key == gocui.KeyBackspace ||
		key == gocui.KeyBackspace2 || key == gocui.KeyDelete ||
		key == gocui.KeyArrowLeft || key == gocui.KeyArrowRight {
		gocui.DefaultEditor.Edit(v, key, ch, mod)
	}
}

func (a *terminalUI) bind(g *gocui.Gui) error {
	type handler func(*gocui.Gui, *gocui.View) error
	action := func(fn func()) handler {
		return func(*gocui.Gui, *gocui.View) error {
			fn()
			return nil
		}
	}
	quit := func(*gocui.Gui, *gocui.View) error { return gocui.ErrQuit }
	move := func(delta int) handler { return action(func() { a.browser.move(delta) }) }
	scroll := func(delta int) handler {
		return func(g *gocui.Gui, _ *gocui.View) error {
			v, err := g.View(textView)
			if err != nil {
				return err
			}
			width, height := v.Size()
			a.previewOffset = boundedPreviewOffset(a.previewWidths, a.previewOffset+delta, 0, width, height)
			return nil
		}
	}
	toggleHelp := action(func() { a.helpOpen = !a.helpOpen })
	bindings := []struct {
		view string
		key  interface{}
		fn   handler
	}{
		{"", gocui.KeyCtrlC, quit},
		{smallView, 'q', quit},
		{treeView, 'q', quit},
		{treeView, 'j', move(1)},
		{treeView, 'k', move(-1)},
		{treeView, gocui.KeyArrowDown, move(1)},
		{treeView, gocui.KeyArrowUp, move(-1)},
		{treeView, 'J', move(15)},
		{treeView, 'K', move(-15)},
		{treeView, gocui.KeyPgdn, move(15)},
		{treeView, gocui.KeyPgup, move(-15)},
		{treeView, gocui.KeyHome, action(func() { a.browser.selected = 0 })},
		{treeView, gocui.KeyEnd, action(func() { a.browser.selected = len(a.browser.rows) - 1 })},
		{treeView, 'e', action(func() { a.browser.toggle() })},
		{treeView, 'E', action(func() { a.browser.expandAll() })},
		{treeView, 'C', action(func() { a.browser.collapseAll() })},
		{treeView, gocui.KeyEnter, action(a.inspect)},
		{treeView, gocui.KeyEsc, action(a.back)},
		{treeView, '/', action(func() { a.searchOpen = true })},
		{treeView, 'n', action(func() { a.browser.nextMatch(1) })},
		{treeView, 'N', action(func() { a.browser.nextMatch(-1) })},
		{treeView, gocui.KeyArrowLeft, scroll(-8)},
		{treeView, gocui.KeyArrowRight, scroll(8)},
		{treeView, 'h', toggleHelp},
		{treeView, '?', toggleHelp},
		{helpView, 'h', toggleHelp},
		{helpView, '?', toggleHelp},
		{helpView, 'q', quit},
		{helpView, gocui.KeyEsc, toggleHelp},
		{searchView, gocui.KeyEsc, action(func() { a.searchOpen = false })},
		{searchView, gocui.KeyEnter, func(_ *gocui.Gui, v *gocui.View) error {
			a.browser.search(strings.TrimSuffix(v.Buffer(), "\n"))
			a.searchOpen = false
			return nil
		}},
	}
	for _, binding := range bindings {
		if err := g.SetKeybinding(binding.view, binding.key, gocui.ModNone, binding.fn); err != nil {
			return err
		}
	}
	return nil
}
