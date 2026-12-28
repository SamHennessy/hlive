// The to-do list as an iPhone app.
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
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed assets/*
var assets embed.FS

// The page's --grouped-background, in ios.css
var (
	lightBackground = application.NewRGB(242, 242, 247)
	darkBackground  = application.NewRGB(0, 0, 0)
)

func main() {
	app, bridge := hlivewails.New(application.Options{Name: "To-Do"}, assets)

	// The app's own folder on the phone. When it's run on a computer, that's the folder it was started in.
	list, err := todo.Open(filepath.Join(application.Mobile.StoragePath(), "todo.json"))
	if err != nil {
		log.Fatal(err)
	}

	bridge.AddPage("/", func(context.Context) *l.Page { return Page(list) })

	// A phone app has one window, and it fills the screen. The size is for when it's run on a computer.
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "To-Do", URL: "/", Width: 390, Height: 844, BackgroundColour: lightBackground,
	})

	// It's seen before the page is there, and behind the clock. Without one it's black.
	setBackground := func(*application.ApplicationEvent) {
		if app.Env.IsDarkMode() {
			window.SetBackgroundColour(darkBackground)
		} else {
			window.SetBackgroundColour(lightBackground)
		}
	}

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, setBackground)
	app.Event.OnApplicationEvent(events.Common.ThemeChanged, setBackground)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
