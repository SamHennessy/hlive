package main

import (
	"encoding/json"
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

	return browsertest.Open(t, browsertest.Site(t, func() *l.Page { return Page(list) }, assets), 412, 915)
}

func waitForTitles(page *browsertest.Page, want ...string) {
	data, _ := json.Marshal(append([]string{}, want...))
	page.WaitFor(`JSON.stringify([...document.querySelectorAll(".items .title")].map((el) => el.textContent)) === ` +
		"`" + string(data) + "`")
}

const sheetClosed = `!document.querySelector(".sheet")`

func TestAdd(t *testing.T) {
	page := open(t)

	page.Click(".fab")
	page.WaitFor(`document.activeElement.id === "sheet-title"`)
	page.Type("Bread")
	page.Snapshot("android-sheet.png")
	page.Press("Enter")
	page.WaitFor(sheetClosed)
	waitForTitles(page, "Milk", "Eggs", "Bread")

	page.Click(".fab")
	page.Click(".filled-button")
	page.WaitFor(`document.querySelector(".problem").textContent.includes("needs a title")`)
	page.Snapshot("android-problem.png")
	waitForTitles(page, "Milk", "Eggs", "Bread")
}

func TestToggleFilterAndClear(t *testing.T) {
	page := open(t)
	page.Snapshot("android.png")

	page.Click(".check")
	page.WaitFor(`document.querySelectorAll(".check[aria-checked=true]").length === 2`)
	page.Click(".check")

	page.Click(`.chip:text("Active")`)
	waitForTitles(page, "Milk")
	page.Click(`.chip:text("Done")`)
	waitForTitles(page, "Eggs")

	page.Click("header button")
	waitForTitles(page)
	page.WaitFor(`document.querySelector("header button").disabled`)
	page.Snapshot("android-empty.png")
	page.Click(`.chip:text("All")`)
	waitForTitles(page, "Milk")
}

func TestRename(t *testing.T) {
	page := open(t)

	page.Click(".title")
	page.Fill(".sheet input", "Oat milk")
	page.Click(".filled-button")
	waitForTitles(page, "Oat milk", "Eggs")
	page.WaitFor(sheetClosed)
}

func TestDeleteAndUndo(t *testing.T) {
	page := open(t)

	page.Click(`li [aria-label="Delete"]`)
	waitForTitles(page, "Eggs")
	page.Snapshot("android-snackbar.png")
	page.Click(".snackbar button")
	waitForTitles(page, "Milk", "Eggs")
	page.WaitFor(`!document.querySelector(".snackbar")`)
}

// Back closes the sheet, and only once that's closed does it leave the page.
func TestBack(t *testing.T) {
	page := open(t)

	// Closed by its own button, which leaves nothing behind in the history
	page.Click(".fab")
	page.WaitFor(`history.state?.hlivewailsBack`)
	page.Click(".text-button")
	page.WaitFor(sheetClosed)
	page.WaitFor(`!history.state?.hlivewailsBack`)

	page.Click(".fab")
	page.WaitFor(`history.state?.hlivewailsBack`)

	if _, err := page.Evaluate("history.back()"); err != nil {
		t.Fatal(err)
	}

	page.WaitFor(sheetClosed)
	page.WaitFor(`!history.state?.hlivewailsBack`)
	waitForTitles(page, "Milk", "Eggs")
}
