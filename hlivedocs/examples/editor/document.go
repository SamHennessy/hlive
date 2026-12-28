package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const untitled = "untitled.go"

const sample = `package main

import "fmt"

// Edit me, or open a file with File > Open.
func main() {
	fmt.Println("Hello, 世界")
}
`

// Document is the file being edited. It's shared by every page, so a window can be reloaded without losing anything.
type Document struct {
	mu sync.Mutex
	// Empty until it's been saved or opened
	path string
	// Line endings are always \n here, as that's what a textarea uses
	text  string
	saved string
	crlf  bool
	// Called, without the lock, when the name or the modified state changes
	onChange func()
}

func NewDocument() *Document {
	return &Document{text: sample, saved: sample}
}

func (d *Document) Text() string {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.text
}

func (d *Document) Path() string {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.path
}

// Name is the file name, used to pick the language.
func (d *Document) Name() string {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.path == "" {
		return untitled
	}

	return filepath.Base(d.path)
}

func (d *Document) Modified() bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.text != d.saved
}

func (d *Document) SetText(text string) {
	d.mu.Lock()
	was := d.text != d.saved
	d.text = text
	changed := was != (d.text != d.saved)
	d.mu.Unlock()

	if changed {
		d.changed()
	}
}

func (d *Document) Open(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	text := string(data)

	d.mu.Lock()
	d.path = path
	d.crlf = strings.Contains(text, "\r\n")
	d.text = strings.ReplaceAll(text, "\r\n", "\n")
	d.saved = d.text
	d.mu.Unlock()

	d.changed()

	return nil
}

// Save writes to path, which becomes the document's file.
func (d *Document) Save(path string) error {
	d.mu.Lock()
	text := d.text
	out := text
	if d.crlf {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}
	d.mu.Unlock()

	if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
		return err
	}

	d.mu.Lock()
	d.path = path
	d.saved = text
	d.mu.Unlock()

	d.changed()

	return nil
}

func (d *Document) changed() {
	if d.onChange != nil {
		d.onChange()
	}
}
