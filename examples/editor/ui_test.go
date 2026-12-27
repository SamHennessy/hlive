//go:build uitest && darwin

// Tests that use the real window. They open it on your screen and bring it to the front, so they aren't run unless
// asked for:
//
//	go test -tags uitest -run UI .
//
// Set UITEST_SNAPSHOTS to a folder to keep pictures of the window, and a video of the whole run. The tests are slowed
// down when it's set, so the video can be followed.

package main

import (
	"fmt"
	"math"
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
	uiPath   string
)

func init() {
	// The app has to run on the main thread, which is the one TestMain is called on
	runtime.LockOSThread()
}

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "editor-uitest")
	if err != nil {
		panic(err)
	}
	// More than a window of code
	var source strings.Builder
	source.WriteString("package main\n")
	for i := 1; strings.Count(source.String(), "\n") < uiLines-1; i++ {
		fmt.Fprintf(&source, "\nfunc f%d() string {\n\treturn \"%d\" // a comment\n}\n", i, i)
	}

	path := filepath.Join(dir, "big.go")
	if err := os.WriteFile(path, []byte(source.String()), 0o644); err != nil {
		panic(err)
	}

	// Started with no file, then one is opened, as that's how it's mostly used
	uiPath = path
	uiDoc = NewDocument()

	app, window, editor := newApp(uiDoc)
	uiEditor = editor

	go func() {
		code := 1

		// Quitting the app ends the process, so that's done here
		defer func() {
			os.RemoveAll(dir)
			os.Exit(code)
		}()

		if ui, err = wailstest.Attach(window); err != nil {
			fmt.Println(err)

			return
		}

		// The page is connected
		if err := ui.WaitFor(`typeof hlive !== "undefined" && hlive.conn && hlive.conn.readyState === 1 && hlive.ready`); err != nil {
			fmt.Println(err)

			return
		}

		if dir := os.Getenv("UITEST_SNAPSHOTS"); dir != "" {
			ui.Pause = 150 * time.Millisecond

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
}

func uiRead(t *testing.T) uiState {
	t.Helper()

	var state uiState

	err := ui.Eval(`
		const input = document.querySelector("textarea.input");
		const editor = document.querySelector(".editor");
		const highlight = document.querySelector(".highlight");
		const style = getComputedStyle(input);
		const lineHeight = parseFloat(style.lineHeight);
		const line = input.value.slice(0, input.selectionEnd).split("\n").length;
		const lineTop = input.getBoundingClientRect().top + parseFloat(style.paddingTop) + (line - 1) * lineHeight;
		const coloured = highlight.children[line - 1];

		return {
			scrollTop: editor.scrollTop, lineHeight, line, lineTop, lineBottom: lineTop + lineHeight,
			height: editor.clientHeight,
			text: input.value.split("\n")[line - 1],
			coloured: coloured ? coloured.textContent : "(no line)",
			aligned: !!coloured && Math.abs(coloured.getBoundingClientRect().top - lineTop) < 1,
		};`, &state)
	if err != nil {
		t.Fatal(err)
	}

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

// What File > Open does, without the dialog.
func TestUIOpenAFile(t *testing.T) {
	if err := uiDoc.Open(uiPath); err != nil {
		t.Fatal(err)
	}

	uiEditor.Reload()

	if err := ui.WaitFor(`document.querySelectorAll(".highlight .line").length > 100
		&& document.querySelector("textarea.input").value.split("\n").length > 100`); err != nil {
		t.Fatal(err)
	}

	uiSnapshot(t, "opened")
}

// Scrolled there with the mouse, not the keyboard.
func TestUITypingAfterScrollingToTheEnd(t *testing.T) {
	err := ui.Eval(`const editor = document.querySelector(".editor"); editor.scrollTop = editor.scrollHeight;`, nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := ui.Frame(); err != nil {
		t.Fatal(err)
	}

	// The last line of the file
	var y float64
	if err := ui.Eval(`const box = document.querySelector(".highlight").lastElementChild.getBoundingClientRect();
		return box.top + box.height / 2`, &y); err != nil {
		t.Fatal(err)
	}

	ui.Click(300, y)

	state := uiCheckCursorVisible(t, "clicked the last line")
	if state.Line < uiLines {
		t.Fatalf("the cursor is on line %d, not at the end", state.Line)
	}

	for i := 1; i <= 3; i++ {
		if err := ui.Type("\n// line " + fmt.Sprint(i)); err != nil {
			t.Fatal(err)
		}

		// Every message from the server has been dealt with
		if err := ui.WaitFor(`[...document.querySelectorAll(".highlight .line")].map((el) => el.textContent).join("\n")
			=== document.querySelector("textarea.input").value
			&& document.querySelector(".highlight").lastElementChild.querySelector("span")`); err != nil {
			t.Fatal(err)
		}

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

func TestUITypingAtTheEndStaysInView(t *testing.T) {
	ui.Click(300, 300)

	// To the end of the file
	if err := ui.Key("ArrowDown", wailstest.Command); err != nil {
		t.Fatal(err)
	}

	state := uiCheckCursorVisible(t, "moved to the end")
	if state.Line < uiLines {
		t.Fatalf("the cursor is on line %d, not at the end", state.Line)
	}

	for i := 1; i <= 3; i++ {
		before := state

		if err := ui.Key("Enter"); err != nil {
			t.Fatal(err)
		}

		state = uiCheckCursorVisible(t, fmt.Sprintf("new line %d", i))
		if state.Line != before.Line+1 {
			t.Fatalf("new line %d: the cursor went from line %d to %d", i, before.Line, state.Line)
		}

		if moved := state.ScrollTop - before.ScrollTop; moved > state.LineHeight+0.5 {
			t.Errorf("new line %d: scrolled %.1f, more than a line", i, moved)
		}
	}

	if err := ui.Type("// typed at the end"); err != nil {
		t.Fatal(err)
	}

	// The server has caught up
	if err := ui.WaitFor(`[...document.querySelectorAll(".highlight .line")].map((el) => el.textContent).join("\n")
		=== document.querySelector("textarea.input").value`); err != nil {
		t.Fatal(err)
	}

	state = uiCheckCursorVisible(t, "typed a comment")
	if state.Text != "// typed at the end" || state.Coloured != state.Text {
		t.Errorf("the line is %q, and %q in the coloured copy", state.Text, state.Coloured)
	}

	if !state.Aligned {
		t.Error("the coloured copy isn't where the textarea is")
	}

	uiSnapshot(t, "typed-at-the-end")
}

// The cursor is at the end of the comment that the last test typed.
func TestUITypingKeepsItsColours(t *testing.T) {
	// Counts each time the line is shown with text that has no colour
	err := ui.Eval(`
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
	if err != nil {
		t.Fatal(err)
	}

	if err := ui.Type(", and some more"); err != nil {
		t.Fatal(err)
	}

	if err := ui.WaitFor(`document.querySelector(".highlight").lastElementChild.textContent
		=== "// typed at the end, and some more"`); err != nil {
		t.Fatal(err)
	}

	// Long enough for the parser to have had its say
	time.Sleep(300 * time.Millisecond)

	var counts struct {
		Plain   int `json:"plain"`
		Changes int `json:"changes"`
	}

	if err := ui.Eval(`return {plain: window.uiPlain, changes: window.uiChanges}`, &counts); err != nil {
		t.Fatal(err)
	}

	if counts.Changes == 0 {
		t.Fatal("the line never changed")
	}

	if counts.Plain != 0 {
		t.Errorf("the comment lost its colour %d times while it was typed, in %d changes", counts.Plain, counts.Changes)
	}

	uiSnapshot(t, "kept-its-colours")
}

func TestUIArrowKeysScrollALineAtATime(t *testing.T) {
	// To the start of the file, then the last line that's showing
	if err := ui.Key("ArrowUp", wailstest.Command); err != nil {
		t.Fatal(err)
	}

	state := uiCheckCursorVisible(t, "moved to the start")
	if state.Line != 1 || state.ScrollTop != 0 {
		t.Fatalf("at line %d, scrolled %.1f", state.Line, state.ScrollTop)
	}

	ui.Click(300, state.Height-30)

	state = uiCheckCursorVisible(t, "clicked the last line showing")
	if state.Line < 10 {
		t.Fatalf("the click put the cursor on line %d", state.Line)
	}

	scrolled := 0.0

	for i := 1; i <= 8; i++ {
		before := state

		if err := ui.Key("ArrowDown"); err != nil {
			t.Fatal(err)
		}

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

	if math.Abs(scrolled) < state.LineHeight {
		t.Errorf("only scrolled %.1f in 8 lines", scrolled)
	}

	uiSnapshot(t, "arrowed-down")
}

// The last test left it scrolled down.
func TestUIOpeningAFileScrollsToTheTop(t *testing.T) {
	var before float64
	if err := ui.Eval(`return document.querySelector(".editor").scrollTop`, &before); err != nil {
		t.Fatal(err)
	}

	if before == 0 {
		t.Fatal("it should be scrolled down to start with")
	}

	if err := uiDoc.Open(uiPath); err != nil {
		t.Fatal(err)
	}

	uiEditor.Reload()

	// At the top, and it won't be sent back there when the page next changes
	if err := ui.WaitFor(`document.querySelector(".editor").scrollTop === 0
		&& !document.querySelector(".editor").hasAttribute("data-scrollTop")
		&& !document.querySelector("textarea.input").value.includes("typed at the end")`); err != nil {
		t.Fatal(err)
	}

	uiSnapshot(t, "opened-again")
}
