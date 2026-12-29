package main

import (
	"context"
	"log"
	"runtime"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivewails"
	"github.com/wailsapp/wails/v3/pkg/application"

	"example.com/tips/calculator"
)

func main() {
	app, bridge := hlivewails.New(application.Options{
		Name: "Tips",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	}, calculator.Assets)

	// GOOS is darwin, windows, linux, ios, or android, and each has a stylesheet
	bridge.AddPage("/", func(context.Context) *l.Page {
		return calculator.Page(runtime.GOOS, connectMenu)
	})

	window := application.WebviewWindowOptions{Title: "Tips", URL: "/", Width: 360, Height: 300}

	// Phones don't have a menu bar
	if runtime.GOOS != "ios" && runtime.GOOS != "android" {
		app.Menu.SetApplicationMenu(newMenu(app))

		window.UseApplicationMenu = true
	}

	app.Window.NewWithOptions(window)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
