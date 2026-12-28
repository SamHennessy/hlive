//go:build uitest

// Tests that use the app in the iOS Simulator. Start it first, then run them, both in this folder:
//
//	wails3 task ios:run UITEST=true
//	UITEST_SNAPSHOTS=/tmp/todo-ios go test -tags uitest -run UI -v .
//
// The folder gets pictures, a video of the whole run, and a picture of each step. Look at them: a test can pass when the
// page looks wrong. The app's list is deleted.
//
// The Simulator can't be sent real touches from here, so try the keyboard and swiping by hand.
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

const uiAppID = "com.example.hlive.todo.dev"

var ui *mobiletest.Phone

func TestMain(m *testing.M) { os.Exit(runUI(m)) }

func runUI(m *testing.M) int {
	var err error

	if ui, err = mobiletest.Attach(mobiletest.IOS, uiAppID); err != nil {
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
	uiMust(t, ui.WaitFor(`JSON.stringify([...document.querySelectorAll("li:not(.new) .title")].map((el) => el.value)) === `+
		"`"+string(data)+"`"))
}

func uiAdd(t *testing.T, titles ...string) {
	t.Helper()

	for _, title := range titles {
		uiMust(t, ui.Tap(".new .title"), ui.Type(title), ui.Enter(), ui.WaitFor(`document.querySelector(".new .title").value === ""`))
	}
}

func TestUIAdd(t *testing.T) {
	uiMust(t, ui.Reset(), ui.SetDark(false))
	uiSnapshot(t, "empty.png")

	// The last isn't ASCII, which has more ways to go wrong between Go and a web view
	uiAdd(t, "Milk", "Eggs and bread", "Crème brûlée 🍮")
	uiTitles(t, "Milk", "Eggs and bread", "Crème brûlée 🍮")
	uiSnapshot(t, "list.png")
}

func TestUIToggleFilterAndClear(t *testing.T) {
	uiMust(t, ui.Reset())
	uiAdd(t, "Milk", "Eggs")

	uiMust(t, ui.Tap("li:nth-child(2) .check"), ui.WaitFor(`document.querySelectorAll("li.done").length === 1`))
	uiSnapshot(t, "done.png")

	uiMust(t, ui.Tap(".segmented button:nth-child(2)"))
	uiTitles(t, "Milk")
	uiMust(t, ui.Tap(".segmented button:nth-child(3)"))
	uiTitles(t, "Eggs")
	uiSnapshot(t, "filtered.png")

	// It goes back to all of them, as a new item isn't done
	uiAdd(t, "Bread")
	uiTitles(t, "Milk", "Eggs", "Bread")

	uiMust(t, ui.Tap(".completed button"))
	uiTitles(t, "Milk", "Bread")
}

func TestUIRename(t *testing.T) {
	uiMust(t, ui.Reset())
	uiAdd(t, "Milk")

	uiMust(t, ui.Tap("li .title"), ui.Clear(), ui.Type("Oat milk"), ui.Enter())
	uiTitles(t, "Oat milk")
}

func TestUISwipeToDelete(t *testing.T) {
	uiMust(t, ui.Reset())
	uiAdd(t, "Milk", "Eggs")

	uiMust(t, ui.Swipe("li .content", -80, 0))
	uiSnapshot(t, "swiped.png")
	uiMust(t, ui.Tap("li .delete"))
	uiTitles(t, "Eggs")
}

// More than fits on the screen, in dark mode, and still there after a restart.
func TestUILongListRestartAndDark(t *testing.T) {
	uiMust(t, ui.Reset())

	pause := ui.Pause
	ui.Pause = 0

	want := make([]string, 0, 20)

	for i := range 20 {
		title := fmt.Sprintf("Item %d", i+1)
		if i == 2 {
			title = "A long title that needs more than one line so that we can see what happens to it"
		}

		want = append(want, title)
	}

	uiAdd(t, want...)

	ui.Pause = pause

	uiMust(t, ui.Restart())
	uiTitles(t, want...)

	uiMust(t, ui.SetDark(true))
	uiSnapshot(t, "dark.png")
	uiMust(t, ui.Swipe("li:nth-child(8) .check", 0, -300), ui.WaitFor("scrollY > 100"))
	uiSnapshot(t, "dark-scrolled.png")
	uiMust(t, ui.SetDark(false))
}
