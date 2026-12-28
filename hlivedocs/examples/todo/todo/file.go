package todo

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Open reads the list that's saved in a file, and saves each change to it. There doesn't have to be a file yet. If path
// is empty the list is only kept in memory, which is what tests want.
func Open(path string) (*List, error) {
	list := &List{path: path}

	if path == "" {
		return list, nil
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return list, nil
	}

	if err != nil {
		return nil, fmt.Errorf("open to-do list: %w", err)
	}

	if err := json.Unmarshal(data, &list.items); err != nil {
		return nil, fmt.Errorf("read to-do list %s: %w", path, err)
	}

	for _, item := range list.items {
		list.lastID = max(list.lastID, item.ID)
	}

	return list, nil
}

// writeFile replaces the file in one step, so that a crash can't leave half a list.
func writeFile(path string, items []Item) error {
	if path == "" {
		return nil
	}

	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return fmt.Errorf("save to-do list: %w", err)
	}

	file, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*")
	if err != nil {
		return fmt.Errorf("save to-do list: %w", err)
	}

	// Does nothing once it's been renamed
	defer os.Remove(file.Name())

	_, err = file.Write(data)
	if err := errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("save to-do list: %w", err)
	}

	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("save to-do list: %w", err)
	}

	return nil
}
