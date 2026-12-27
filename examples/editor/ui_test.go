//go:build uitest && darwin

// Tests that use the real window. They open it on your screen and bring it to the front, so they aren't run unless
// asked for:
//
//	go test -tags uitest -run UI .
//
// Set UITEST_SNAPSHOTS to a folder to keep pictures of the window, and a video of the whole run. The tests are slowed
// down when it's set, so the video can be followed.
//
// Not covered, as they need a dialog that only a person can answer: File > Open, File > Save As, and saving a document
// that doesn't have a file yet. Copy and paste aren't either, as that would replace what's on your clipboard.

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/SamHennessy/hlivedocs/examples/editor/hlivewails/wailstest"
)

const uiLines = 800

var (
	ui       *wailstest.Window
	uiDoc    *Document
	uiEditor *Editor
	uiDir    string
)

func init() {
	// The app has to run on the main thread, which is the one TestMain is called on
	runtime.LockOSThread()
}

func TestMain(m *testing.M) {
	var err error

	if uiDir, err = os.MkdirTemp("", "editor-uitest"); err != nil {
		panic(err)
	}

	// Started with no file, as that's how it's mostly used
	uiDoc = NewDocument()

	app, window, editor := newApp(uiDoc)
	uiEditor = editor

	go func() {
		code := 1

		// Quitting the app ends the process, so that's done here
		defer func() {
			os.RemoveAll(uiDir)
			os.Exit(code)
		}()

		if ui, err = wailstest.Attach(window); err != nil {
			fmt.Println(err)

			return
		}

		if err := ui.WaitFor(uiConnected); err != nil {
			fmt.Println(err)

			return
		}

		if dir := os.Getenv("UITEST_SNAPSHOTS"); dir != "" {
			ui.Pause = 100 * time.Millisecond

			recording := ui.Record(filepath.Join(dir, "run.mp4"))
			defer func() {
				// So how it ended is in the video
				time.Sleep(time.Second)

				if err := recording.Stop(); err != nil {
					fmt.Println(err)
					code = 1
				}
			}()
		}

		code = m.Run()
	}()

	if err := app.Run(); err != nil {
		fmt.Println(err)
	}
}

// JavaScript that's used a lot
const (
	uiConnected = `typeof hlive !== "undefined" && hlive.conn && hlive.conn.readyState === 1 && hlive.ready`
	uiInput     = `document.querySelector("textarea.input")`
	uiEditorEl  = `document.querySelector(".editor")`
	uiHighlight = `document.querySelector(".highlight")`
	// The text of the coloured copy
	uiColouredText = `[...document.querySelectorAll(".highlight .line")].map((el) => el.textContent).join("\n")`
)

// js is a value as JavaScript.
func js(value any) string {
	b, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}

	return string(b)
}

func uiEval(t *testing.T, script string, result any) {
	t.Helper()

	if err := ui.Eval(script, result); err != nil {
		t.Fatal(err)
	}
}

func uiWait(t *testing.T, expression string) {
	t.Helper()

	if err := ui.WaitFor(expression); err != nil {
		t.Fatal(err)
	}
}

func uiKey(t *testing.T, name string, modifiers ...wailstest.Modifier) {
	t.Helper()

	if err := ui.Key(name, modifiers...); err != nil {
		t.Fatal(err)
	}
}

func uiType(t *testing.T, text string) {
	t.Helper()

	if err := ui.Type(text); err != nil {
		t.Fatal(err)
	}
}

// uiWaitText waits for the textarea, the coloured copy, and the document in Go to all have this text.
func uiWaitText(t *testing.T, text string) {
	t.Helper()

	if err := ui.WaitFor(uiInput + `.value === ` + js(text) + ` && ` + uiColouredText + ` === ` + js(text)); err != nil {
		var value string
		uiEval(t, `return `+uiInput+`.value`, &value)
		t.Fatalf("the textarea has %q, not %q", value, text)
	}

	deadline := time.Now().Add(wailstest.Timeout)
	for uiDoc.Text() != text {
		if time.Now().After(deadline) {
			t.Fatalf("the document has %q, not %q", uiDoc.Text(), text)
		}

		time.Sleep(10 * time.Millisecond)
	}
}

// uiLoad does what File > Open does, without the dialog. The cursor is left at the end.
func uiLoad(t *testing.T, name, text string) string {
	t.Helper()

	path := filepath.Join(uiDir, name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}

	uiOpen(t, path)
	uiEnd(t)

	return path
}

func uiOpen(t *testing.T, path string) {
	t.Helper()

	if err := uiDoc.Open(path); err != nil {
		t.Fatal(err)
	}

	// The text can be the same as the last file's, so the text alone doesn't say it's been opened
	var before string
	uiEval(t, `return `+uiInput+`.getAttribute("hid")`, &before)

	uiEditor.Reload()
	uiWait(t, uiInput+`.getAttribute("hid") !== `+js(before))
	uiWaitText(t, uiDoc.Text())
	// The new textarea is where typing goes, without a click
	uiWait(t, `document.activeElement === `+uiInput)
}

// uiEnd puts the cursor after the last character, without scrolling.
func uiEnd(t *testing.T) {
	t.Helper()

	uiEval(t, `const el = `+uiInput+`; el.focus({preventScroll: true}); el.setSelectionRange(el.value.length, el.value.length)`, nil)
}

// uiBig is more than a window of code.
func uiBig() string {
	var source strings.Builder

	source.WriteString("package main\n")

	for i := 1; strings.Count(source.String(), "\n") < uiLines-1; i++ {
		fmt.Fprintf(&source, "\nfunc f%d() string {\n\treturn \"%d\" // a comment\n}\n", i, i)
	}

	return source.String()
}

// uiCursor puts the cursor before this many characters.
func uiCursor(t *testing.T, offset int) {
	t.Helper()

	uiEval(t, fmt.Sprintf(`%s.focus({preventScroll: true}); %s.setSelectionRange(%d, %d)`, uiInput, uiInput, offset, offset), nil)
}

type uiSpan struct {
	// Empty if it has no colour
	Class string `json:"class"`
	Text  string `json:"text"`
}

// uiLine is the parts of a line of the coloured copy, lines are counted from 1.
func uiLine(t *testing.T, line int) []uiSpan {
	t.Helper()

	var spans []uiSpan

	uiEval(t, fmt.Sprintf(`return [...%s.children[%d].childNodes].map((node) =>
		({class: node.className || "", text: node.textContent}))`, uiHighlight, line-1), &spans)

	return spans
}

// uiWaitColour waits for a line to have this text in this colour, "" for none.
func uiWaitColour(t *testing.T, line int, class, text string) {
	t.Helper()

	err := ui.WaitFor(fmt.Sprintf(`[...%s.children[%d].childNodes].some((node) =>
		(node.className || "") === %s && node.textContent === %s)`, uiHighlight, line-1, js(class), js(text)))
	if err != nil {
		t.Fatalf("line %d doesn't have %q with the class %q, it has %v", line, text, class, uiLine(t, line))
	}
}

// uiState is what the tests look at.
type uiState struct {
	ScrollTop  float64 `json:"scrollTop"`
	LineHeight float64 `json:"lineHeight"`
	// The line the cursor is on, from 1
	Line int `json:"line"`
	// Where that line is in the window
	LineTop    float64 `json:"lineTop"`
	LineBottom float64 `json:"lineBottom"`
	Height     float64 `json:"height"`
	// The line's text, in the textarea and in the coloured copy
	Text     string `json:"text"`
	Coloured string `json:"coloured"`
	// The coloured copy is where the textarea is
	Aligned bool `json:"aligned"`
	// The textarea is being typed in
	Focused bool `json:"focused"`
}

func uiRead(t *testing.T) uiState {
	t.Helper()

	var state uiState

	uiEval(t, `
		const input = document.querySelector("textarea.input");
		const editor = document.querySelector(".editor");
		const highlight = document.querySelector(".highlight");
		const style = getComputedStyle(input);
		const lineHeight = parseFloat(style.lineHeight);
		const line = input.value.slice(0, input.selectionEnd).split("\n").length;
		const lineTop = input.getBoundingClientRect().top + parseFloat(style.paddingTop) + (line - 1) * lineHeight;
		const coloured = highlight.children[line - 1];
		const box = coloured && coloured.getBoundingClientRect();

		return {
			scrollTop: editor.scrollTop, lineHeight, line, lineTop, lineBottom: lineTop + lineHeight,
			height: editor.clientHeight,
			text: input.value.split("\n")[line - 1],
			coloured: coloured ? coloured.textContent : "(no line)",
			aligned: !!coloured && Math.abs(box.top - lineTop) < 1
				&& Math.abs(box.left - input.getBoundingClientRect().left - parseFloat(style.paddingLeft)) < 1,
			focused: document.activeElement === input,
		};`, &state)

	return state
}

func uiSnapshot(t *testing.T, name string) {
	t.Helper()

	dir := os.Getenv("UITEST_SNAPSHOTS")
	if dir == "" {
		return
	}

	if err := ui.Frame(); err != nil {
		t.Fatal(err)
	}

	if err := ui.Snapshot(filepath.Join(dir, name+".png")); err != nil {
		t.Error(err)
	}
}

func uiCheckCursorVisible(t *testing.T, what string) uiState {
	t.Helper()

	if err := ui.Frame(); err != nil {
		t.Fatal(err)
	}

	state := uiRead(t)
	if state.LineTop < -0.5 || state.LineBottom > state.Height+0.5 {
		t.Errorf("%s: the cursor's line %d is out of view, at %.1f to %.1f in a window of %.1f",
			what, state.Line, state.LineTop, state.LineBottom, state.Height)
	}

	return state
}

// uiWaitTitle waits for the window's title bar.
func uiWaitTitle(t *testing.T, want string) {
	t.Helper()

	deadline := time.Now().Add(wailstest.Timeout)
	for ui.Title() != want {
		if time.Now().After(deadline) {
			t.Fatalf("the window's title is %q, not %q", ui.Title(), want)
		}

		time.Sleep(10 * time.Millisecond)
	}
}

// Starting up

// This one has to be first, it's about what's there before anything is done.
func TestUIStartsWithTheSample(t *testing.T) {
	uiWaitText(t, sample)
	uiWaitTitle(t, "untitled.go")

	if uiDoc.Modified() {
		t.Error("nothing has been changed yet")
	}

	// It's Go, so it's coloured as Go
	uiWaitColour(t, 1, "gild-keyword", "package")
	uiWaitColour(t, 5, "gild-comment", "// Edit me, or open a file with File > Open.")

	// Ready to type in, without a click
	if state := uiRead(t); !state.Focused {
		t.Error("the textarea should have the keyboard")
	}

	var numbered bool
	uiEval(t, `return getComputedStyle(`+uiHighlight+`.children[0], "::before").content.includes("counter")`, &numbered)

	if !numbered {
		t.Error("the lines aren't numbered")
	}

	uiSnapshot(t, "sample")
}

// Typing

func TestUITypingChangesTheDocument(t *testing.T) {
	path := uiLoad(t, "typing.go", "package main\n")
	uiWaitTitle(t, "typing.go")

	uiType(t, "\nvar answer = 42")

	want := "package main\n\nvar answer = 42"
	uiWaitText(t, want)

	// The parser has seen it
	uiWaitColour(t, 3, "gild-keyword", "var")
	uiWaitColour(t, 3, "gild-number", "42")

	if !uiDoc.Modified() {
		t.Error("the document should be modified")
	}

	uiWaitTitle(t, "typing.go — Edited")

	// Nothing is saved until it's asked for
	if data, _ := os.ReadFile(path); string(data) != "package main\n" {
		t.Errorf("the file was changed to %q", data)
	}

	uiSnapshot(t, "typed")
}

func TestUITabKeyTypesATab(t *testing.T) {
	uiLoad(t, "tab.go", "package main\n\nfunc main() {\n")

	uiKey(t, "Tab")
	uiType(t, "return")

	uiWaitText(t, "package main\n\nfunc main() {\n\treturn")

	if state := uiRead(t); !state.Focused {
		t.Error("the Tab key moved the keyboard away from the textarea")
	}
}

func TestUIDeletingText(t *testing.T) {
	uiLoad(t, "delete.go", "package main\n\nvar abc = 1\n")

	// After the c
	uiCursor(t, len("package main\n\nvar abc"))

	uiKey(t, "Backspace")
	uiWaitText(t, "package main\n\nvar ab = 1\n")

	uiKey(t, "ArrowLeft")
	uiKey(t, "Delete")
	uiWaitText(t, "package main\n\nvar a = 1\n")

	// Joining two lines
	uiCursor(t, len("package main\n\n"))
	uiKey(t, "Backspace")
	uiWaitText(t, "package main\nvar a = 1\n")

	var lines int
	uiEval(t, `return `+uiHighlight+`.children.length`, &lines)

	if lines != 3 {
		t.Errorf("the coloured copy has %d lines, not 3", lines)
	}
}

func TestUISelectAllThenType(t *testing.T) {
	uiLoad(t, "select.go", "package main\n\nvar a = 1\n")

	uiKey(t, "a", wailstest.Command)
	uiType(t, "x")

	uiWaitText(t, "x")
}

func TestUIUndoAndRedo(t *testing.T) {
	uiLoad(t, "undo.go", "package main\n")

	uiType(t, "x")
	uiWaitText(t, "package main\nx")

	// The window hears about a change a moment after the page makes it, which is too quick for a person to notice
	uiWait(t, `document.queryCommandEnabled("undo")`)
	uiKey(t, "z", wailstest.Command)
	uiWaitText(t, "package main\n")

	uiWait(t, `document.queryCommandEnabled("redo")`)
	uiKey(t, "z", wailstest.Command, wailstest.Shift)
	uiWaitText(t, "package main\nx")
}

// A file that's just been opened has nothing to undo, least of all what was done to the last file.
func TestUIUndoAfterOpeningAFile(t *testing.T) {
	uiLoad(t, "first.go", "package first\n")

	uiType(t, "xyz")
	uiWaitText(t, "package first\nxyz")
	uiWait(t, `document.queryCommandEnabled("undo")`)

	uiLoad(t, "second.go", "package second\n\nvar b = 1\n")

	uiKey(t, "z", wailstest.Command)
	time.Sleep(200 * time.Millisecond)
	uiWaitText(t, "package second\n\nvar b = 1\n")

	if uiDoc.Modified() {
		t.Error("undo changed the new file")
	}

	// And its own changes can be
	uiType(t, "x")
	uiWaitText(t, "package second\n\nvar b = 1\nx")
	uiWait(t, `document.queryCommandEnabled("undo")`)
	uiKey(t, "z", wailstest.Command)
	uiWaitText(t, "package second\n\nvar b = 1\n")
}

func TestUIClickingPutsTheCursorThere(t *testing.T) {
	uiLoad(t, "click.go", "package main\n\nvar a = 1\nvar b = 2\nvar c = 3\n")

	var y float64
	uiEval(t, `const box = `+uiHighlight+`.children[3].getBoundingClientRect(); return box.top + box.height / 2`, &y)

	// Far to the right, so it's the end of the line
	ui.Click(600, y)

	if state := uiCheckCursorVisible(t, "clicked line 4"); state.Line != 4 {
		t.Fatalf("the cursor is on line %d", state.Line)
	}

	uiType(t, "0")
	uiWaitText(t, "package main\n\nvar a = 1\nvar b = 20\nvar c = 3\n")
}

// Colours

func TestUITypingKeepsItsColours(t *testing.T) {
	uiLoad(t, "colours.go", "package main\n\n// a comment")

	// Counts each time the line is shown with text that has no colour
	uiEval(t, `
		const line = document.querySelector(".highlight").lastElementChild;
		const plain = () => [...line.childNodes].some((node) => node.nodeType === Node.TEXT_NODE && node.data.trim());

		window.uiPlain = plain() ? 1 : 0;
		window.uiChanges = 0;

		new MutationObserver(() => {
			window.uiChanges++;

			if (plain()) {
				window.uiPlain++;
			}
		}).observe(line, {subtree: true, childList: true, characterData: true});`, nil)

	uiType(t, ", and some more")
	uiWaitText(t, "package main\n\n// a comment, and some more")

	// Long enough for the parser to have had its say
	time.Sleep(300 * time.Millisecond)

	var counts struct {
		Plain   int `json:"plain"`
		Changes int `json:"changes"`
	}

	uiEval(t, `return {plain: window.uiPlain, changes: window.uiChanges}`, &counts)

	if counts.Changes == 0 {
		t.Fatal("the line never changed")
	}

	if counts.Plain != 0 {
		t.Errorf("the comment lost its colour %d times while it was typed, in %d changes", counts.Plain, counts.Changes)
	}

	uiSnapshot(t, "kept-its-colours")
}

func TestUIParserCorrectsTheColours(t *testing.T) {
	uiLoad(t, "correct.go", "package main\n\n")

	// It's a name until the last letter makes it a keyword
	uiType(t, "func")
	uiWaitColour(t, 3, "gild-keyword", "func")

	uiType(t, "tion")
	uiWaitText(t, "package main\n\nfunction")

	err := ui.WaitFor(`![...` + uiHighlight + `.children[2].childNodes].some((node) => node.className === "gild-keyword")`)
	if err != nil {
		t.Errorf("it's still coloured as a keyword: %v", uiLine(t, 3))
	}
}

func TestUICommentOverSeveralLines(t *testing.T) {
	uiLoad(t, "block.go", "package main\n\n/ first\nsecond */\nfunc b() {}\n")
	uiWaitColour(t, 5, "gild-keyword", "func")

	// Finish the start of a comment that ends on the next line
	uiCursor(t, len("package main\n\n/"))
	uiType(t, "*")
	uiWaitText(t, "package main\n\n/* first\nsecond */\nfunc b() {}\n")

	uiWaitColour(t, 3, "gild-comment", "/* first")
	uiWaitColour(t, 4, "gild-comment", "second */")
	uiWaitColour(t, 5, "gild-keyword", "func")

	uiSnapshot(t, "block-comment")

	// And take it away again
	uiKey(t, "Backspace")
	uiWaitText(t, "package main\n\n/ first\nsecond */\nfunc b() {}\n")

	err := ui.WaitFor(`![...` + uiHighlight + `.children[3].childNodes].some((node) => node.className === "gild-comment")`)
	if err != nil {
		t.Errorf("line 4 is still a comment: %v", uiLine(t, 4))
	}
}

func TestUILanguageIsFromTheFileName(t *testing.T) {
	uiLoad(t, "script.py", "def f():\n    return 1\n")
	uiWaitColour(t, 1, "gild-keyword", "def")
	uiSnapshot(t, "python")

	// One it doesn't know isn't coloured
	uiLoad(t, "notes.unknown", "def f():\n    return 1\n")

	if err := ui.WaitFor(`!` + uiHighlight + `.querySelector("span")`); err != nil {
		t.Errorf("line 1 is %v", uiLine(t, 1))
	}

	// Typing in it still works
	uiType(t, "more")
	uiWaitText(t, "def f():\n    return 1\nmore")
}

func TestUILinesThatAreTheSameKeepTheirElements(t *testing.T) {
	var lines []string
	for i := 1; i <= 30; i++ {
		lines = append(lines, fmt.Sprintf("// line %d", i))
	}

	text := strings.Join(lines, "\n")
	uiLoad(t, "keyed.go", text)

	// Mark the elements of a line above, and one below, where we'll type
	uiEval(t, uiHighlight+`.children[4].uiMark = "above"; `+uiHighlight+`.children[24].uiMark = "below";`, nil)

	uiCursor(t, len(strings.Join(lines[:10], "\n")))
	uiType(t, "\n// new")

	lines = append(lines[:10], append([]string{"// new"}, lines[10:]...)...)
	uiWaitText(t, strings.Join(lines, "\n"))

	var marks struct {
		Above string `json:"above"`
		Below string `json:"below"`
		IDs   int    `json:"ids"`
		Lines int    `json:"lines"`
	}

	// The line below is one further down now
	uiEval(t, `const lines = [...`+uiHighlight+`.children];
		return {above: lines[4].uiMark || "", below: lines[25].uiMark || "", lines: lines.length,
			ids: new Set(lines.map((el) => el.getAttribute("hid"))).size}`, &marks)

	if marks.Above != "above" || marks.Below != "below" {
		t.Errorf("the lines that didn't change were replaced: %+v", marks)
	}

	if marks.IDs != marks.Lines || marks.Lines != 31 {
		t.Errorf("%d lines with %d different IDs", marks.Lines, marks.IDs)
	}
}

// Scrolling

func TestUITypingAfterScrollingToTheEnd(t *testing.T) {
	uiLoad(t, "big.go", uiBig())

	// With the mouse, not the keyboard, so the cursor isn't moved
	uiEval(t, `const editor = `+uiEditorEl+`; editor.scrollTop = editor.scrollHeight;`, nil)

	if err := ui.Frame(); err != nil {
		t.Fatal(err)
	}

	// The last line of the file
	var y float64
	uiEval(t, `const box = `+uiHighlight+`.lastElementChild.getBoundingClientRect(); return box.top + box.height / 2`, &y)

	ui.Click(300, y)

	state := uiCheckCursorVisible(t, "clicked the last line")
	if state.Line < uiLines {
		t.Fatalf("the cursor is on line %d, not at the end", state.Line)
	}

	for i := 1; i <= 3; i++ {
		uiType(t, "\n// line "+fmt.Sprint(i))

		// Every message from the server has been dealt with
		uiWait(t, uiColouredText+` === `+uiInput+`.value && `+uiHighlight+`.lastElementChild.querySelector("span")`)

		state = uiCheckCursorVisible(t, fmt.Sprintf("typed line %d", i))
		if want := "// line " + fmt.Sprint(i); state.Text != want || state.Coloured != want {
			t.Errorf("the line is %q, and %q in the coloured copy", state.Text, state.Coloured)
		}

		if !state.Aligned {
			t.Errorf("typed line %d: the coloured copy isn't where the textarea is", i)
		}
	}

	uiSnapshot(t, "typed-after-scrolling")
}

func TestUINewLinesAtTheEndStayInView(t *testing.T) {
	uiLoad(t, "big.go", uiBig())
	ui.Click(300, 300)

	// To the end of the file
	uiKey(t, "ArrowDown", wailstest.Command)

	state := uiCheckCursorVisible(t, "moved to the end")
	if state.Line < uiLines {
		t.Fatalf("the cursor is on line %d, not at the end", state.Line)
	}

	for i := 1; i <= 3; i++ {
		before := state

		uiKey(t, "Enter")

		// Straight away, not once the server has answered
		state = uiCheckCursorVisible(t, fmt.Sprintf("new line %d", i))
		if state.Line != before.Line+1 {
			t.Fatalf("new line %d: the cursor went from line %d to %d", i, before.Line, state.Line)
		}

		if moved := state.ScrollTop - before.ScrollTop; moved > state.LineHeight+0.5 {
			t.Errorf("new line %d: scrolled %.1f, more than a line", i, moved)
		}
	}

	uiType(t, "// typed at the end")
	uiWait(t, uiColouredText+` === `+uiInput+`.value`)

	state = uiCheckCursorVisible(t, "typed a comment")
	if state.Text != "// typed at the end" || state.Coloured != state.Text {
		t.Errorf("the line is %q, and %q in the coloured copy", state.Text, state.Coloured)
	}

	if !state.Aligned {
		t.Error("the coloured copy isn't where the textarea is")
	}

	uiSnapshot(t, "typed-at-the-end")
}

func TestUIArrowKeysScrollALineAtATime(t *testing.T) {
	uiLoad(t, "big.go", uiBig())

	// To the start of the file, then the last line that's showing
	uiKey(t, "ArrowUp", wailstest.Command)

	state := uiCheckCursorVisible(t, "moved to the start")
	if state.Line != 1 || state.ScrollTop != 0 {
		t.Fatalf("at line %d, scrolled %.1f", state.Line, state.ScrollTop)
	}

	ui.Click(300, state.Height-30)

	state = uiCheckCursorVisible(t, "clicked the last line showing")
	if state.Line < 10 {
		t.Fatalf("the click put the cursor on line %d", state.Line)
	}

	// Down, off the bottom of the window
	scrolled := 0.0

	for i := 1; i <= 8; i++ {
		before := state

		uiKey(t, "ArrowDown")

		state = uiCheckCursorVisible(t, fmt.Sprintf("down %d", i))
		if state.Line != before.Line+1 {
			t.Fatalf("down %d: the cursor went from line %d to %d", i, before.Line, state.Line)
		}

		moved := state.ScrollTop - before.ScrollTop
		if moved < 0 || moved > state.LineHeight+0.5 {
			t.Errorf("down %d: scrolled %.1f, a line is %.1f", i, moved, state.LineHeight)
		}

		scrolled += moved
	}

	if scrolled < state.LineHeight {
		t.Errorf("only scrolled %.1f in 8 lines", scrolled)
	}

	uiSnapshot(t, "arrowed-down")

	// Back up, off the top of it
	ui.Click(300, 30)

	state = uiCheckCursorVisible(t, "clicked the first line showing")
	scrolled = 0

	for i := 1; i <= 6; i++ {
		before := state

		uiKey(t, "ArrowUp")

		state = uiCheckCursorVisible(t, fmt.Sprintf("up %d", i))
		if state.Line != before.Line-1 {
			t.Fatalf("up %d: the cursor went from line %d to %d", i, before.Line, state.Line)
		}

		moved := before.ScrollTop - state.ScrollTop
		if moved < 0 || moved > state.LineHeight+0.5 {
			t.Errorf("up %d: scrolled %.1f, a line is %.1f", i, moved, state.LineHeight)
		}

		scrolled += moved
	}

	if scrolled < state.LineHeight {
		t.Errorf("only scrolled %.1f in 6 lines", scrolled)
	}
}

// On a Mac the Page Down key moves what's shown and leaves the cursor where it was. Typing then brings the cursor back.
func TestUIPageDownThenTyping(t *testing.T) {
	uiLoad(t, "big.go", uiBig())
	uiCursor(t, 0)

	start := uiRead(t)
	if start.ScrollTop != 0 {
		t.Fatalf("it starts scrolled to %.1f", start.ScrollTop)
	}

	uiKey(t, "PageDown")
	uiWait(t, uiEditorEl+`.scrollTop > 0`)

	// It can be animated
	var top float64
	for last := -1.0; top != last; {
		last = top
		time.Sleep(150 * time.Millisecond)
		uiEval(t, `return `+uiEditorEl+`.scrollTop`, &top)
	}

	if top < start.Height/2 {
		t.Errorf("page down scrolled %.1f in a window of %.1f", top, start.Height)
	}

	if state := uiRead(t); state.Line != 1 {
		t.Errorf("the cursor moved to line %d", state.Line)
	}

	uiType(t, "// top\n")
	uiWait(t, uiInput+`.value.startsWith("// top\npackage main")`)

	if state := uiCheckCursorVisible(t, "typed after page down"); state.Line != 2 {
		t.Errorf("the cursor is on line %d", state.Line)
	}
}

func TestUILongLinesScrollSideways(t *testing.T) {
	uiLoad(t, "wide.go", "package main\n\n// ")

	uiType(t, strings.Repeat("wide ", 60))
	uiWait(t, uiColouredText+` === `+uiInput+`.value`)

	var sizes struct {
		ScrollWidth float64 `json:"scrollWidth"`
		Width       float64 `json:"width"`
		Input       float64 `json:"input"`
		Highlight   float64 `json:"highlight"`
	}

	uiEval(t, `const editor = `+uiEditorEl+`; return {scrollWidth: editor.scrollWidth, width: editor.clientWidth,
		input: `+uiInput+`.offsetWidth, highlight: `+uiHighlight+`.offsetWidth}`, &sizes)

	if sizes.ScrollWidth <= sizes.Width {
		t.Errorf("a line of 300 characters fits in %.0f, it should need scrolling", sizes.Width)
	}

	if sizes.Input != sizes.Highlight {
		t.Errorf("the textarea is %.0f wide and the coloured copy %.0f", sizes.Input, sizes.Highlight)
	}

	// Scrolled sideways, the two are still together
	uiEval(t, uiEditorEl+`.scrollLeft = 200`, nil)

	if state := uiCheckCursorVisible(t, "scrolled sideways"); !state.Aligned {
		t.Error("the coloured copy isn't where the textarea is")
	}

	uiSnapshot(t, "long-line")
}

// Files

func TestUIOpeningAFileScrollsToTheTop(t *testing.T) {
	uiOpen(t, filepath.Join(uiDir, "big.go"))

	// The cursor starts at the top
	if state := uiCheckCursorVisible(t, "opened"); state.Line != 1 || state.ScrollTop != 0 {
		t.Fatalf("it opened on line %d, scrolled to %.1f", state.Line, state.ScrollTop)
	}

	uiKey(t, "ArrowDown", wailstest.Command)

	if state := uiCheckCursorVisible(t, "moved to the end"); state.ScrollTop == 0 {
		t.Fatal("it should be scrolled down to start with")
	}

	uiLoad(t, "other.go", uiBig()+"\n// another file\n")

	// At the top, and it won't be sent back there when the page next changes
	uiWait(t, uiEditorEl+`.scrollTop === 0 && !`+uiEditorEl+`.hasAttribute("data-scrollTop")`)
	uiWaitTitle(t, "other.go")

	uiSnapshot(t, "opened-again")
}

func TestUIOpeningAFileAgainThrowsAwayChanges(t *testing.T) {
	path := uiLoad(t, "revert.go", "package main\n")

	uiType(t, "// not wanted")
	uiWaitText(t, "package main\n// not wanted")
	uiWaitTitle(t, "revert.go — Edited")

	uiOpen(t, path)

	uiWaitText(t, "package main\n")
	uiWaitTitle(t, "revert.go")

	if uiDoc.Modified() {
		t.Error("it's the same as the file again, so it isn't modified")
	}
}

func TestUISaveShortcut(t *testing.T) {
	path := uiLoad(t, "save.go", "package main\n")

	uiType(t, "\nvar saved = true\n")
	uiWaitText(t, "package main\n\nvar saved = true\n")
	uiWaitTitle(t, "save.go — Edited")

	// File > Save
	uiKey(t, "s", wailstest.Command)
	uiWaitTitle(t, "save.go")

	if data, _ := os.ReadFile(path); string(data) != "package main\n\nvar saved = true\n" {
		t.Errorf("the file has %q", data)
	}

	if uiDoc.Modified() {
		t.Error("it's been saved, so it isn't modified")
	}

	// And it's modified again by the next change
	uiType(t, "x")
	uiWaitTitle(t, "save.go — Edited")
}

func TestUIWindowsLineEndingsAreKept(t *testing.T) {
	path := filepath.Join(uiDir, "windows.go")
	if err := os.WriteFile(path, []byte("package main\r\n\r\nvar a = 1\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	uiOpen(t, path)
	uiWaitText(t, "package main\n\nvar a = 1\n")
	uiEnd(t)

	uiType(t, "var b = 2\n")
	uiWaitText(t, "package main\n\nvar a = 1\nvar b = 2\n")

	uiKey(t, "s", wailstest.Command)
	uiWaitTitle(t, "windows.go")

	if data, _ := os.ReadFile(path); string(data) != "package main\r\n\r\nvar a = 1\r\nvar b = 2\r\n" {
		t.Errorf("the file has %q", data)
	}
}

// The window and its connection

func TestUIReloadingTheWindowKeepsTheDocument(t *testing.T) {
	uiLoad(t, "reload.go", "package main\n")

	uiType(t, "\n// not saved")
	uiWaitText(t, "package main\n\n// not saved")

	// Mark the page, so we know when it's a new one
	uiEval(t, `window.uiOldPage = true; setTimeout(() => location.reload(), 50)`, nil)
	uiWait(t, `!window.uiOldPage && `+uiConnected)

	uiWaitText(t, "package main\n\n// not saved")
	uiWaitTitle(t, "reload.go — Edited")

	// And it still works
	uiEval(t, `const input = `+uiInput+`; input.focus(); input.setSelectionRange(input.value.length, input.value.length)`, nil)
	ui.Focus()
	uiType(t, ", yet")
	uiWaitText(t, "package main\n\n// not saved, yet")
	uiWaitColour(t, 3, "gild-comment", "// not saved, yet")
}

func TestUIBridgeServesItsFiles(t *testing.T) {
	var statuses map[string]int

	uiEval(t, `const out = {};
		for (const path of ["/", "/assets/app.css", "/assets/editor.js", "/assets/theme.css", "/hlivewails/socket.js",
			"/wails/runtime.js", "/assets/missing.css", "/no-such-page"]) {
			out[path] = (await fetch(path)).status;
		}

		return out;`, &statuses)

	for path, want := range map[string]int{
		"/": 200, "/assets/app.css": 200, "/assets/editor.js": 200, "/assets/theme.css": 200,
		"/hlivewails/socket.js": 200, "/wails/runtime.js": 200, "/assets/missing.css": 404, "/no-such-page": 404,
	} {
		if statuses[path] != want {
			t.Errorf("%s: status %d, want %d", path, statuses[path], want)
		}
	}
}

// A page that's connected can't be connected to again, by another window for example.
func TestUIBridgeRefusesASecondConnection(t *testing.T) {
	var result struct {
		Opened   bool `json:"opened"`
		Closed   bool `json:"closed"`
		Messages int  `json:"messages"`
	}

	uiEval(t, `const {WailsSocket} = await import("/wails/runtime.js");
		const id = document.querySelector('meta[name="hlivewails-page"]').content;
		const out = {opened: false, closed: false, messages: 0};
		const socket = new WailsSocket("hlive");

		await new Promise((done) => {
			socket.onopen = () => { out.opened = true; socket.send(id); };
			socket.onmessage = () => out.messages++;
			socket.onclose = () => { out.closed = true; done(); };
			setTimeout(done, 3000);
		});

		return out;`, &result)

	if !result.Opened || !result.Closed || result.Messages != 0 {
		t.Errorf("the second connection: %+v", result)
	}

	// The first one is still fine
	uiLoad(t, "second.go", "package main\n")
	uiType(t, "// ok")
	uiWaitText(t, "package main\n// ok")
}

// A page the server doesn't know, one from before it was restarted for example, loads a new one.
func TestUIBridgeReloadsAPageItDoesNotKnow(t *testing.T) {
	uiLoad(t, "unknown.go", "package main\n")

	// Give the page an ID that was never handed out, then lose the connection
	uiEval(t, `window.uiOldPage = true; hlive.conn.close()`, nil)
	uiWait(t, `!window.uiOldPage && `+uiConnected)

	uiWaitText(t, "package main\n")
}

// The harness

func TestUIHarnessReportsWhatGoesWrong(t *testing.T) {
	if err := ui.Eval(`throw new Error("on purpose")`, nil); err == nil || !strings.Contains(err.Error(), "on purpose") {
		t.Errorf("a script that throws: %v", err)
	}

	if err := ui.Key("NoSuchKey"); err == nil {
		t.Error("a key that doesn't exist should be an error")
	}

	old := wailstest.Timeout
	wailstest.Timeout = 200 * time.Millisecond

	defer func() { wailstest.Timeout = old }()

	if err := ui.WaitFor(`false`); err == nil {
		t.Error("waiting for something that never happens should be an error")
	}

	var answer struct {
		Text   string    `json:"text"`
		Number float64   `json:"number"`
		List   []float64 `json:"list"`
	}

	wailstest.Timeout = old

	uiEval(t, `return {text: "é 世界", number: 1.5, list: [1, 2]}`, &answer)

	if answer.Text != "é 世界" || answer.Number != 1.5 || len(answer.List) != 2 {
		t.Errorf("got %+v", answer)
	}
}
