package main

import (
	"embed"
	"flag"
	"log"
	"os"
	"runtime"
	"runtime/pprof"

	"github.com/SamHennessy/hlivedocs/examples/editor/guikit"
	"github.com/wailsapp/wails/v3/pkg/application"
)

var cpuprofile = flag.String("cpuprofile", "", "write cpu profile to `file`")
var memprofile = flag.String("memprofile", "", "write memory profile to `file`")

//go:embed assets/*
var assets embed.FS

func main() {

	flag.Parse()
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			log.Fatal("could not create CPU profile: ", err)
		}
		defer f.Close() // error handling omitted for example
		if err := pprof.StartCPUProfile(f); err != nil {
			log.Fatal("could not start CPU profile: ", err)
		}
		defer pprof.StopCPUProfile()
	}

	options := application.Options{
		Name: "Wails GUIKit: Editor",
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	}

	options.OnShutdown = func() {
		if *memprofile == "" {
			return
		}

		f, err := os.Create(*memprofile)
		if err != nil {
			log.Fatal("could not create memory profile: ", err)
		}
		defer f.Close() // error handling omitted for example
		runtime.GC()    // get up-to-date statistics
		if err := pprof.WriteHeapProfile(f); err != nil {
			log.Fatal("could not write memory profile: ", err)
		}
	}

	app, ah := guikit.NewApp(options, assets)

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:  "home",
		Title: "Wails GUIKit: Editor",
		URL:   "/home",
	})

	menu := app.Menu.New()
	if runtime.GOOS == "darwin" {
		menu.AddRole(application.AppMenu)
	}

	homeHandler, onFileOpen := home()

	// Let's make a "Demo" menu
	openMenu := menu.AddSubmenu("File")
	openMenu.Add("Open").OnClick(func(ctx *application.Context) {
		result, _ := app.Dialog.OpenFile().
			CanChooseFiles(true).
			PromptForSingleSelection()
		if result != "" {
			onFileOpen(result)
		}
	})

	app.Menu.SetApplicationMenu(menu)

	ah.AddPage("/home", homeHandler)

	err := app.Run()

	if err != nil {
		log.Fatal(err)
	}
}
