package main

import (
	"embed"
	"log"
	"os"
	"runtime"

	"github.com/SamHennessy/hlivedocs/examples/editor/hlivewails"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed assets/*
var assets embed.FS

func main() {
	doc := NewDocument()

	// Open a file from the command line
	if len(os.Args) > 1 {
		if err := doc.Open(os.Args[1]); err != nil {
			log.Fatal(err)
		}
	}

	app, _, _ := newApp(doc)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// newApp makes the app, with its window and menus.
func newApp(doc *Document) (*application.App, *application.WebviewWindow, *Editor) {
	editor := NewEditor(doc)

	app, bridge := hlivewails.New(application.Options{
		Name: "HLive Editor",
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	}, assets)

	bridge.AddPage("/", editor.Page)

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:   "editor",
		Title:  title(doc),
		URL:    "/",
		Width:  1000,
		Height: 750,
	})

	doc.onChange = func() { window.SetTitle(title(doc)) }

	showError := func(err error) {
		app.Dialog.Error().SetTitle("HLive Editor").SetMessage(err.Error()).Show()
	}

	saveAs := func() {
		path, err := app.Dialog.SaveFile().SetFilename(doc.Name()).PromptForSingleSelection()
		if err != nil || path == "" {
			return
		}

		if err := doc.Save(path); err != nil {
			showError(err)
		}
	}

	menu := app.Menu.New()
	if runtime.GOOS == "darwin" {
		menu.AddRole(application.AppMenu)
	}

	file := menu.AddSubmenu("File")
	file.Add("Open…").SetAccelerator("CmdOrCtrl+O").OnClick(func(*application.Context) {
		path, err := app.Dialog.OpenFile().CanChooseFiles(true).PromptForSingleSelection()
		if err != nil || path == "" {
			return
		}

		if err := doc.Open(path); err != nil {
			showError(err)

			return
		}

		editor.Reload()
	})
	file.Add("Save").SetAccelerator("CmdOrCtrl+S").OnClick(func(*application.Context) {
		if doc.Path() == "" {
			saveAs()

			return
		}

		if err := doc.Save(doc.Path()); err != nil {
			showError(err)
		}
	})
	file.Add("Save As…").SetAccelerator("CmdOrCtrl+Shift+S").OnClick(func(*application.Context) { saveAs() })

	// Copy, paste, and undo need this on a Mac
	menu.AddRole(application.EditMenu)
	menu.AddRole(application.WindowMenu)

	app.Menu.SetApplicationMenu(menu)

	return app, window, editor
}

func title(doc *Document) string {
	name := doc.Name()
	if doc.Modified() {
		name += " — Edited"
	}

	return name
}
