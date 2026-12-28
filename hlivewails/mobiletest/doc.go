// Package mobiletest drives an app that's running in the iOS Simulator or the Android Emulator, for tests. It's what
// wailstest is for the desktop.
//
// It takes pictures and videos of the phone's whole screen, with the status bar and the keyboard, so you, or a coding agent,
// can see what a person would. While it's recording it also saves a picture after each step, for a reader who can't play a
// video.
//
// The app has to be built with the uitest tag. That makes hlivewails listen for scripts to run in the page, on localhost, so
// never give an app that's built like that to anyone.
//
// Android gets real touches and key presses. The iOS Simulator has no command for those, so there a tap is a click made by
// JavaScript, and typing is JavaScript changing the field. It's enough to test what the app does, but not how it feels: a
// swipe is only the scrolling that it would have caused. Try those by hand.
package mobiletest
