package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivedocs/examples/todo/internal/browsertest"
	"github.com/SamHennessy/hlive/hlivedocs/examples/todo/todo"
)

// open shows a list with Milk and Eggs, where Eggs is done.
func open(t *testing.T) *browsertest.Page {
	t.Helper()

	list, _ := todo.Open("")
	_ = list.Add("Milk")
	_ = list.Add("Eggs")
	_ = list.Toggle(2)

	return browsertest.Open(t, browsertest.Site(t, func() *l.Page { return Page(list) }, assets), 390, 844)
}

func waitForTitles(page *browsertest.Page, want ...string) {
	data, _ := json.Marshal(append([]string{}, want...))
	page.WaitFor(`JSON.stringify([...document.querySelectorAll("li:not(.new) .title")].map((el) => el.value)) === ` +
		"`" + string(data) + "`")
}

func TestAdd(t *testing.T) {
	page := open(t)

	// The field keeps the focus, for the next one
	page.Click(".new .title")

	for _, title := range []string{"Bread", "Tea"} {
		page.Type(title)
		page.Press("Enter")
		page.WaitFor(`document.activeElement.matches(".new .title") && document.activeElement.value === ""`)
	}

	waitForTitles(page, "Milk", "Eggs", "Bread", "Tea")

	// Leaving it adds the item too
	page.Type("Jam")
	page.Press("Tab")
	waitForTitles(page, "Milk", "Eggs", "Bread", "Tea", "Jam")
	page.WaitFor(`document.querySelector(".message").textContent === ""`)
}

// What was typed is still there if it couldn't be saved, so that it can be tried again.
func TestAddNotSaved(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "list")

	list, err := todo.Open(filepath.Join(folder, "todo.json"))
	if err != nil {
		t.Fatal(err)
	}

	page := browsertest.Open(t, browsertest.Site(t, func() *l.Page { return Page(list) }, assets), 390, 844)

	// There's no folder to save it in
	page.Click(".new .title")
	page.Type("Bread")
	page.Press("Enter")
	page.WaitFor(`document.querySelector(".message").textContent.startsWith("Sorry")`)
	page.WaitFor(`document.querySelector(".new .title").value === "Bread"`)
	waitForTitles(page)

	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}

	page.Press("Enter")
	waitForTitles(page, "Bread")
	page.WaitFor(`document.querySelector(".new .title").value === ""`)
	page.WaitFor(`document.querySelector(".message").textContent === ""`)
}

func TestToggleFilterAndClear(t *testing.T) {
	page := open(t)
	page.Snapshot("ios.png")

	page.Click(".check")
	page.WaitFor(`document.querySelectorAll(".check[aria-checked=true]").length === 2`)
	page.WaitFor(`document.querySelector(".completed span").textContent === "2 Completed"`)

	page.Click(".check")
	page.Click(`.segmented button:text("Active")`)
	waitForTitles(page, "Milk")
	page.Click(`.segmented button:text("Done")`)
	waitForTitles(page, "Eggs")
	page.Click(`.segmented button:text("All")`)

	page.Click(".completed button")
	waitForTitles(page, "Milk")
	page.WaitFor(`document.querySelector(".completed button").disabled`)
}

func TestRename(t *testing.T) {
	page := open(t)

	page.Fill(".title", "Oat milk")
	page.Press("Enter")
	page.Fill(".title", "")
	page.Press("Enter")

	// An empty one is put back
	waitForTitles(page, "Oat milk", "Eggs")
}

func TestSwipeToDelete(t *testing.T) {
	page := open(t)

	page.WaitFor(`document.querySelector(".delete").getBoundingClientRect().left >= document.querySelector(".group").getBoundingClientRect().right`)
	page.WaitFor(`(document.querySelector("li").scrollLeft = 500) && document.querySelector("li").scrollLeft > 0`)
	page.Snapshot("ios-swiped.png")
	page.Click(".delete")
	waitForTitles(page, "Eggs")
}
