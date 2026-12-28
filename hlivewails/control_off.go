//go:build !uitest || !(ios || android)

package hlivewails

import "github.com/wailsapp/wails/v3/pkg/application"

// startControl does nothing. Only an app that's built for a test can be controlled.
func startControl(*application.App) {}
