// The to-do list as an Android app.
package main

import (
	"context"
	"embed"
	"log"
	"path/filepath"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivedocs/examples/todo/todo"
	"github.com/SamHennessy/hlive/hlivewails"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed assets/*
var assets embed.FS

func main() {
	app, bridge := hlivewails.New(application.Options{Name: "To-do"}, assets)

	// The app's own folder on the phone. When it's run on a computer, that's the folder it was started in.
	list, err := todo.Open(filepath.Join(application.Mobile.StoragePath(), "todo.json"))
	if err != nil {
		log.Fatal(err)
	}

	bridge.AddPage("/", func(context.Context) *l.Page { return Page(list) })

	// A phone app has one window, and it fills the screen. The size is for when it's run on a computer.
	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "To-do", URL: "/", Width: 412, Height: 915})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
