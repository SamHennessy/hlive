// Package wailstest drives the window of a running Wails app, for tests.
//
// It sends the window the same key and mouse events that macOS does, so the web view reacts as it would to a person:
// the cursor moves, text is typed, and the view scrolls. It can also run JavaScript in the page and get the answer, and
// save a picture of what the web view is showing.
//
// The events are only given to the app's own window. Nothing is typed into other apps, and no permissions are needed.
// The window does come to the front, as a web view ignores the keyboard when it isn't in the active window.
//
// It's macOS only for now.
package wailstest
