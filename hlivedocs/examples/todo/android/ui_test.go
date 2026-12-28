//go:build uitest

// Tests that use the app in the Android Emulator. Start it first, then run them, both in this folder:
//
//	wails3 task android:run UITEST=true
//	UITEST_SNAPSHOTS=/tmp/todo-android go test -tags uitest -run UI -v .
//
// The folder gets pictures, a video of the whole run, and a picture of each step. Look at them: a test can pass when the
// page looks wrong. The app's list is deleted.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/SamHennessy/hlive/hlivewails/mobiletest"
)

const uiAppID = "com.example.hlive.todo"

var ui *mobiletest.Phone

func TestMain(m *testing.M) { os.Exit(runUI(m)) }

func runUI(m *testing.M) int {
	var err error

	if ui, err = mobiletest.Attach(mobiletest.Android, uiAppID); err != nil {
		fmt.Println(err)

		return 1
	}

	folder := os.Getenv("UITEST_SNAPSHOTS")
	if folder == "" {
		return m.Run()
	}

	ui.Pause = 300 * time.Millisecond

	video, err := ui.Record(filepath.Join(folder, "run.mp4"))
	if err != nil {
		fmt.Println(err)

		return 1
	}

	code := m.Run()

	if err := video.Stop(); err != nil {
		fmt.Println(err)

		return 1
	}

	return code
}

func uiMust(t *testing.T, errs ...error) {
	t.Helper()

	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func uiSnapshot(t *testing.T, name string) {
	t.Helper()

	if folder := os.Getenv("UITEST_SNAPSHOTS"); folder != "" {
		uiMust(t, ui.Snapshot(filepath.Join(folder, name)))
	}
}

func uiTitles(t *testing.T, want ...string) {
	t.Helper()

	data, _ := json.Marshal(append([]string{}, want...))
	uiMust(t, ui.WaitFor(`JSON.stringify([...document.querySelectorAll(".items .title")].map((el) => el.textContent)) === `+
		"`"+string(data)+"`"))
}

const uiSheetClosed = `!document.querySelector(".sheet")`

func uiAdd(t *testing.T, title string) {
	t.Helper()

	// The field has the focus, and the keyboard is up, without touching it
	uiMust(t, ui.Tap(".fab"), ui.WaitForKeyboard(true), ui.Type(title), ui.Tap(".filled-button"), ui.WaitFor(uiSheetClosed))
}

func TestUIAdd(t *testing.T) {
	uiMust(t, ui.Reset(), ui.SetDark(false))
	uiSnapshot(t, "empty.png")

	uiMust(t, ui.Tap(".fab"), ui.WaitForKeyboard(true), ui.Type("Milk"))
	uiSnapshot(t, "sheet.png")

	// The keyboard doesn't cover the buttons
	uiMust(t, ui.WaitFor(`document.querySelector(".filled-button").getBoundingClientRect().bottom <= visualViewport.height`),
		ui.Enter(), ui.WaitFor(uiSheetClosed), ui.WaitForKeyboard(false))
	uiTitles(t, "Milk")

	uiAdd(t, "Eggs and bread")
	uiTitles(t, "Milk", "Eggs and bread")

	// Not ASCII, which has more ways to go wrong between Go and a web view
	uiMust(t, ui.Tap(".fab"), ui.WaitForKeyboard(true), ui.Type("Crème brûlée 🍮"), ui.Tap(".filled-button"))
	uiTitles(t, "Milk", "Eggs and bread", "Crème brûlée 🍮")
	uiSnapshot(t, "list.png")

	uiMust(t, ui.Tap(".fab"), ui.WaitForKeyboard(true), ui.Tap(".filled-button"),
		ui.WaitFor(`document.querySelector(".problem").textContent.includes("needs a title")`))
	uiSnapshot(t, "problem.png")
}

func TestUIToggleFilterAndClear(t *testing.T) {
	uiMust(t, ui.Reset())
	uiAdd(t, "Milk")
	uiAdd(t, "Eggs")

	uiMust(t, ui.Tap("li:nth-child(2) .check"), ui.WaitFor(`document.querySelectorAll("li.done").length === 1`))
	uiSnapshot(t, "done.png")

	uiMust(t, ui.Tap(".chip:nth-child(2)"))
	uiTitles(t, "Milk")
	uiMust(t, ui.Tap(".chip:nth-child(3)"))
	uiTitles(t, "Eggs")
	uiSnapshot(t, "filtered.png")

	// It goes back to all of them, as a new task isn't done
	uiAdd(t, "Bread")
	uiTitles(t, "Milk", "Eggs", "Bread")

	uiMust(t, ui.Tap("header button"))
	uiTitles(t, "Milk", "Bread")
}

func TestUIRename(t *testing.T) {
	uiMust(t, ui.Reset())
	uiAdd(t, "Milk")

	uiMust(t, ui.Tap("li .title"), ui.WaitForKeyboard(true), ui.Clear(), ui.Type("Oat milk"), ui.Tap(".filled-button"))
	uiTitles(t, "Oat milk")
}

func TestUIDeleteAndUndo(t *testing.T) {
	uiMust(t, ui.Reset())
	uiAdd(t, "Milk")
	uiAdd(t, "Eggs")

	uiMust(t, ui.Tap(`[aria-label="Delete"]`))
	uiTitles(t, "Eggs")
	uiSnapshot(t, "snackbar.png")
	uiMust(t, ui.Tap(".snackbar button"))
	uiTitles(t, "Milk", "Eggs")
}

// The first back closes the keyboard, and the second the sheet. The app is still there afterwards.
func TestUIBack(t *testing.T) {
	uiMust(t, ui.Reset(), ui.Tap(".fab"), ui.WaitForKeyboard(true), ui.Back(), ui.WaitForKeyboard(false))
	uiMust(t, ui.WaitFor(`document.querySelector(".sheet")`), ui.Back(), ui.WaitFor(uiSheetClosed))
	uiAdd(t, "Milk")
	uiTitles(t, "Milk")
}

// A page that's loaded again has no sheet, so there's nothing for going back to close, and it leaves the app.
func TestUIBackAfterReload(t *testing.T) {
	uiMust(t, ui.Reset(), ui.Tap(".fab"), ui.WaitForKeyboard(true), ui.WaitFor("history.state?.hlivewailsBack"))
	uiMust(t, ui.Eval("setTimeout(() => location.reload(), 100)", nil))
	uiMust(t, ui.WaitFor(uiSheetClosed+` && typeof hlive !== "undefined" && hlive.ready`), ui.WaitForKeyboard(false))
	uiMust(t, ui.WaitFor("!history.state?.hlivewailsBack && !navigation.canGoBack"))

	// It still works for the next sheet
	uiMust(t, ui.Tap(".fab"), ui.WaitForKeyboard(true), ui.Back(), ui.WaitForKeyboard(false))
	uiMust(t, ui.WaitFor(`document.querySelector(".sheet")`), ui.Back(), ui.WaitFor(uiSheetClosed))
}

// More than fits on the screen, in dark mode, and still there after a restart.
func TestUILongListRestartAndDark(t *testing.T) {
	uiMust(t, ui.Reset())

	pause := ui.Pause
	ui.Pause = 0

	want := make([]string, 0, 14)

	for i := range 14 {
		title := fmt.Sprintf("Task %d", i+1)
		if i == 2 {
			title = "A long title that needs more than one line so that we can see what happens to it"
		}

		want = append(want, title)
		uiAdd(t, title)
	}

	ui.Pause = pause

	uiMust(t, ui.Restart())
	uiTitles(t, want...)

	uiMust(t, ui.SetDark(true))
	uiSnapshot(t, "dark.png")
	uiMust(t, ui.Swipe("li:nth-child(8) .title", 0, -400), ui.WaitFor("scrollY > 100"))
	uiSnapshot(t, "dark-scrolled.png")
	uiMust(t, ui.Tap(".fab"), ui.WaitForKeyboard(true))
	uiSnapshot(t, "dark-sheet.png")
	uiMust(t, ui.SetDark(false))
}
