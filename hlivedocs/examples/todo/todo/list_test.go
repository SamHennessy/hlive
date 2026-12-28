package todo_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/SamHennessy/hlive/hlivedocs/examples/todo/todo"
)

// newList has Milk, Eggs (done), and Bread, with the IDs 1, 2, and 3.
func newList(t *testing.T, path string) *todo.List {
	t.Helper()

	list, err := todo.Open(path)
	must(t, err)

	for _, title := range []string{"Milk", "Eggs", "Bread"} {
		must(t, list.Add(title))
	}

	must(t, list.Toggle(2))

	return list
}

func must(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

func titles(list *todo.List, filter todo.Filter) []string {
	var found []string
	for _, item := range list.Items(filter) {
		found = append(found, item.Title)
	}

	return found
}

func wantTitles(t *testing.T, list *todo.List, filter todo.Filter, want ...string) {
	t.Helper()

	if got := titles(list, filter); !slices.Equal(got, want) {
		t.Errorf("%s: got %q, want %q", filter, got, want)
	}
}

func TestFilters(t *testing.T) {
	t.Parallel()

	list := newList(t, "")

	wantTitles(t, list, todo.All, "Milk", "Eggs", "Bread")
	wantTitles(t, list, todo.Active, "Milk", "Bread")
	wantTitles(t, list, todo.Done, "Eggs")

	if active, done := list.Counts(); active != 2 || done != 1 {
		t.Errorf("got %d active and %d done", active, done)
	}
}

func TestTitles(t *testing.T) {
	t.Parallel()

	list := newList(t, "")

	must(t, list.Add("  Olive\n oil "))
	must(t, list.Rename(1, " Oat milk"))
	wantTitles(t, list, todo.All, "Oat milk", "Eggs", "Bread", "Olive oil")

	if err := list.Add(" \n "); !errors.Is(err, todo.ErrNoTitle) {
		t.Errorf("add: %v", err)
	}

	if err := list.Rename(1, ""); !errors.Is(err, todo.ErrNoTitle) {
		t.Errorf("rename: %v", err)
	}

	wantTitles(t, list, todo.All, "Oat milk", "Eggs", "Bread", "Olive oil")
}

func TestToggle(t *testing.T) {
	t.Parallel()

	list := newList(t, "")

	must(t, list.Toggle(1))
	must(t, list.Toggle(2))
	wantTitles(t, list, todo.Done, "Milk")
}

func TestRemoveAndRestore(t *testing.T) {
	t.Parallel()

	list := newList(t, "")

	removed, err := list.Remove(2)
	must(t, err)
	wantTitles(t, list, todo.All, "Milk", "Bread")

	must(t, list.Restore(removed))
	must(t, list.Restore(removed))
	wantTitles(t, list, todo.All, "Milk", "Eggs", "Bread")
	wantTitles(t, list, todo.Done, "Eggs")

	// Where it was is past the end by the time it's put back
	removed, err = list.Remove(3)
	must(t, err)
	must(t, list.ClearDone())
	must(t, list.Restore(removed))
	wantTitles(t, list, todo.All, "Milk", "Bread")
}

func TestClearDone(t *testing.T) {
	t.Parallel()

	list := newList(t, "")

	must(t, list.ClearDone())
	wantTitles(t, list, todo.All, "Milk", "Bread")
}

func TestNotFound(t *testing.T) {
	t.Parallel()

	list := newList(t, "")
	_, removeErr := list.Remove(9)

	for name, err := range map[string]error{
		"toggle": list.Toggle(9), "rename": list.Rename(9, "Tea"), "remove": removeErr,
	} {
		if !errors.Is(err, todo.ErrNotFound) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestOnChange(t *testing.T) {
	t.Parallel()

	list := newList(t, "")
	calls := 0

	cancel := list.OnChange(func() {
		// A listener can read the list
		list.Counts()

		calls++
	})

	must(t, list.Toggle(1))

	// Nothing changed
	_ = list.Add("")
	_ = list.Toggle(9)

	cancel()
	must(t, list.Toggle(1))

	if calls != 1 {
		t.Errorf("called %d times", calls)
	}
}

func TestSaved(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "todo.json")
	newList(t, path)

	list, err := todo.Open(path)
	must(t, err)
	wantTitles(t, list, todo.Active, "Milk", "Bread")
	wantTitles(t, list, todo.Done, "Eggs")

	// A new item doesn't get the ID of one that was saved
	must(t, list.Add("Tea"))

	if items := list.Items(todo.All); items[3].ID != 4 {
		t.Errorf("got %+v", items)
	}
}

func TestNotSaved(t *testing.T) {
	t.Parallel()

	folder := filepath.Join(t.TempDir(), "lists")
	must(t, os.Mkdir(folder, 0o700))

	list := newList(t, filepath.Join(folder, "todo.json"))
	must(t, os.RemoveAll(folder))

	if err := list.Add("Tea"); err == nil {
		t.Error("no error")
	}

	// So the change wasn't made
	wantTitles(t, list, todo.All, "Milk", "Eggs", "Bread")
}

func TestOpenBrokenFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "todo.json")
	must(t, os.WriteFile(path, []byte("{"), 0o600))

	if _, err := todo.Open(path); err == nil {
		t.Error("no error")
	}
}
