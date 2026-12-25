package hlive

import (
	"context"
	"strings"
)

type Event struct {
	// The binding that was listening for this event
	Binding *EventBinding
	// If an input has a value set by the browsers on page load, different to the inputs value attribute this type of
	// event is sent. This typically happens on page reload after data has been inputted to a field.
	IsInitial bool
	// The value of the field, if relevant
	Value string
	// Used when an event source could have multiple values
	Values []string
	// Selected is true, for the element interacted with, if a radio or checkbox is checked or a select option is selected.
	// Most relevant for checkbox as it always has a value, this lets you know if they are currently checked or not.
	Selected bool
	// Key is what was typed, "a" or "Enter" for example. Only used on keyboard related events, like CharCode and KeyCode.
	Key      string
	CharCode int
	KeyCode  int
	// Code is the physical key, "KeyA" for example. It's the same for every keyboard layout. Only used on keyboard related
	// events.
	Code string
	// Repeat is true if this event was sent because a key is being held down
	Repeat bool
	// The keys that were held down, for keyboard and mouse related events. MetaKey is Command on a Mac, or the Windows key.
	ShiftKey bool
	AltKey   bool
	CtrlKey  bool
	MetaKey  bool
	// Used for mouse related events, that includes click, pointer, wheel, and drag events. It's nil for the others.
	Mouse *Mouse
	// Used for file inputs and uploads
	File *File
	// Extra, for non-browser related data, for use by plugins
	Extra map[string]string
}

// Mouse is where the mouse, pen, or finger was, and what was pressed.
//
// Pressing a button using the keyboard is also a click, the position isn't useful for those as ClientX and ClientY are 0.
type Mouse struct {
	// Button is the one that caused the event, for example MouseButtonRight. It's -1 if none did, for example when a pointer
	// is moved.
	Button int `json:"button"`
	// Buttons is all the ones being held down. Add together: 1 left, 2 right, 4 middle, 8 back, and 16 forward.
	Buttons int `json:"buttons"`
	// The position in the browser window, in pixels from the top left
	ClientX int `json:"clientX"`
	ClientY int `json:"clientY"`
	// The position in the element that has the event binding, in pixels from its top left
	OffsetX int `json:"offsetX"`
	OffsetY int `json:"offsetY"`
	// PointerType is "mouse", "pen", or "touch". It's empty if the browser doesn't know, not all of them do for a click.
	PointerType string `json:"pointerType"`
}

// Values for Mouse.Button
const (
	MouseButtonLeft   = 0
	MouseButtonMiddle = 1
	MouseButtonRight  = 2
)

type File struct {
	// File name
	Name string `json:"name"`
	// Size of the file in bytes
	Size int `json:"size"`
	// Mime type
	Type string `json:"type"`
	// The file contents
	Data []byte `json:"data"`
	// Which file is this in the total file count, 0 index
	Index int `json:"index"`
	// How many files are being uploaded in total
	Total int `json:"total"`
}

type EventHandler func(ctx context.Context, e Event)

func NewEventBinding() *EventBinding {
	return &EventBinding{}
}

type EventBinding struct {
	// Unique ID for this binding
	ID string
	// Function to call when binding is triggered
	Handler EventHandler
	// Component we are bound to
	Component Componenter
	// Call this binding once then discard it
	Once bool
	// Name of the JavaScript event that will trigger this binding
	Name string
}

func On(name string, handler EventHandler) *EventBinding {
	binding := NewEventBinding()
	binding.Handler = handler
	binding.Name = strings.ToLower(name)

	return binding
}

func OnOnce(name string, handler EventHandler) *EventBinding {
	binding := On(name, handler)
	binding.Once = true

	return binding
}
