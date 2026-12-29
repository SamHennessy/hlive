<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Component List

Manage a dynamic collection of components, like the rows of a table.

## Overview

`hlivekit.ComponentList` holds a growing and shrinking set of child components — search results, table rows, chat messages, anything added and removed at runtime. It keeps track of them for you, and tells them when they're removed. Every item you add is required to be an `l.Teardowner` (what you get back from `l.CM`), and the list calls `Teardown` on an item the moment it's removed. [PubSub](hlivekit-pubsub.md) needs this to know that an item won't be used again, so that it can unsubscribe it.

Items are matched by their component ID, so adding or removing one doesn't change any of the others in the browser. See [Lists](concepts.md) for how this works. If the rows are only a view of some data, like a page of search results, it can be faster to [reuse the same components](concepts.md) and change what's in them.

You don't need a list for `Unmount` to be called, or for event bindings to be cleaned up. The page does that for [any component that leaves it](concepts.md). If your items don't use PubSub, or a teardown function of their own, there's a lighter-weight `hlivekit.ComponentListSimple`, which doesn't call `Teardown`.

## API

- `hlivekit.NewComponentList(name string, elements ...any) *ComponentList` — create a list. (Shortcut: `hlivekit.List`.)
- `(*ComponentList).AddItem(items ...l.Teardowner)` — add one or more items to the list.
- `(*ComponentList).RemoveItems(items ...l.Teardowner)` — remove specific items and call `Teardown` on each.
- `(*ComponentList).RemoveAllItems()` — clear the list, tearing down every item.

## Use case

A to-do list where each task is its own component with its own edit/delete buttons and event bindings. Tasks come and go as the user adds and deletes them, so each one needs to be an `l.CM` component (a `Teardowner`), and `ComponentList` makes sure that deleting a task also calls its `Teardown`.

## Code sample

Adapted from the [To Do List example](examples-to-do-list.md):

```go
taskList := hlivekit.NewComponentList("div")

func addTask(label string) {
	// A ComponentMountable satisfies Teardowner, so it can be added to the list.
	task := l.NewComponentMountable("div")

	task.Add(
		Span(label), " ",
		Button("Delete", l.On("click", func(_ context.Context, _ l.Event) {
			// Removes the item and calls its Teardown. After the next
			// render, the page drops its event bindings.
			taskList.RemoveItems(task)
		})),
	)

	taskList.AddItem(task)
}
```
