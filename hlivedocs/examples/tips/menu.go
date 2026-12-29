package main

import (
	"fmt"
	"runtime"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// choosePercent changes the page. It's nil until the page has connected.
var choosePercent atomic.Pointer[func(percent int)]

func connectMenu(choose func(percent int)) {
	choosePercent.Store(&choose)
}

func newMenu(app *application.App) *application.Menu {
	menu := app.Menu.New()

	if runtime.GOOS == "darwin" {
		// The one with the app's name, which has Quit
		menu.AddRole(application.AppMenu)
	} else {
		menu.AddSubmenu("File").Add("Quit").SetAccelerator("CmdOrCtrl+Q").OnClick(func(*application.Context) {
			app.Quit()
		})
	}

	// Copy, paste, and undo need this
	menu.AddRole(application.EditMenu)

	tip := menu.AddSubmenu("Tip")
	for i, percent := range []int{10, 15, 20} {
		tip.Add(fmt.Sprintf("%d%%", percent)).
			SetAccelerator(fmt.Sprintf("CmdOrCtrl+%d", i+1)).
			OnClick(func(*application.Context) {
				if choose := choosePercent.Load(); choose != nil {
					(*choose)(percent)
				}
			})
	}

	return menu
}
