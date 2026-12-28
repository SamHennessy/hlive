package main

import (
	"encoding/json"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivedocs/examples/todo/internal/browsertest"
	"github.com/SamHennessy/hlive/hlivedocs/examples/todo/todo"
)

// open shows a list with Milk and Eggs, where Eggs is done.
func open(t *testing.T) (page *browsertest.Page, url string) {
	t.Helper()

	list, _ := todo.Open("")
	_ = list.Add("Milk")
	_ = list.Add("Eggs")
	_ = list.Toggle(2)

	url = browsertest.Site(t, func() *l.Page { return Page(list) }, assets)

	return browsertest.Open(t, url, 900, 700), url
}

func waitForTitles(page *browsertest.Page, want ...string) {
	data, _ := json.Marshal(append([]string{}, want...))
	page.WaitFor(`JSON.stringify([...document.querySelectorAll("button.title")].map((el) => el.textContent)) === ` +
		"`" + string(data) + "`")
}

func TestAdd(t *testing.T) {
	page, _ := open(t)

	page.Fill(".new", "Bread")
	page.Press("Enter")
	waitForTitles(page, "Milk", "Eggs", "Bread")
	page.WaitFor(`document.querySelector(".new").value === ""`)
	page.WaitFor(`document.querySelector(".left").textContent === "2 items left"`)

	// It still has the focus, for the next one
	page.Fill(".new", " ")
	page.Press("Enter")
	page.WaitFor(`document.querySelector(".message").textContent.includes("needs a title")`)
	waitForTitles(page, "Milk", "Eggs", "Bread")
	page.Snapshot("web-message.png")
}

func TestToggleAndFilter(t *testing.T) {
	page, _ := open(t)
	page.Snapshot("web.png")

	page.Click(`li:has-text("Milk") input`)
	page.WaitFor(`document.querySelector(".left").textContent === "0 items left"`)
	page.WaitFor(`document.querySelectorAll("li.done input:checked").length === 2`)

	page.Click(`li:has-text("Eggs") input`)
	page.WaitFor(`document.querySelector(".left").textContent === "1 item left"`)

	page.Click(`nav button:text("Active")`)
	waitForTitles(page, "Eggs")
	page.Click(`nav button:text("Done")`)
	waitForTitles(page, "Milk")
	page.WaitFor(`document.querySelector("nav [aria-pressed=true]").textContent === "Done"`)

	// It goes back to all of them, as a new item isn't done
	page.Fill(".new", "Bread")
	page.Press("Enter")
	waitForTitles(page, "Milk", "Eggs", "Bread")
	page.WaitFor(`document.querySelector("nav [aria-pressed=true]").textContent === "All"`)
}

func TestRename(t *testing.T) {
	page, _ := open(t)

	rename := func(title, key string) {
		page.Click("button.title")
		page.WaitFor(`document.activeElement.matches("input.title")`)
		page.Fill("input.title", title)
		page.Press(key)
		page.WaitFor(`!document.querySelector("input.title")`)
	}

	rename("Oat milk", "Enter")
	waitForTitles(page, "Oat milk", "Eggs")
	rename("Soy milk", "Escape")
	waitForTitles(page, "Oat milk", "Eggs")
	rename("Rice milk", "Tab")
	waitForTitles(page, "Rice milk", "Eggs")
	rename("", "Enter")
	page.WaitFor(`document.querySelector(".message").textContent.includes("needs a title")`)
	waitForTitles(page, "Rice milk", "Eggs")
}

func TestDelete(t *testing.T) {
	page, _ := open(t)

	page.Click(".remove")
	waitForTitles(page, "Eggs")

	page.Click("footer .link")
	waitForTitles(page)
	page.WaitFor(`getComputedStyle(document.querySelector("footer .link")).visibility === "hidden"`)
}

// Everyone with the page open sees a change.
func TestLive(t *testing.T) {
	page, url := open(t)
	other := browsertest.Open(t, url, 390, 844)

	page.Fill(".new", "Bread")
	page.Press("Enter")
	waitForTitles(other, "Milk", "Eggs", "Bread")
	other.Snapshot("web-narrow.png")

	other.Click(`li:has-text("Bread") input`)
	page.WaitFor(`document.querySelectorAll("li.done input:checked").length === 2`)
}
