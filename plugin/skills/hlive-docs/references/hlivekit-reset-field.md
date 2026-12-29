<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Reset Field

Clear or reset an input, textarea, or select after the user has changed it.

## Overview

HLive only sends the browser what has changed on the server, and it doesn't know what the user has entered. If an input was empty and the user types in it, setting its value to an empty string isn't a change. Nothing is sent, and their text stays. It's the same for a checkbox that the user has clicked, or a select where they've picked another option.

Add `hlivekit.ResetField()` to the field, along with any value you want it to have. The browser will then show what the server has, whatever the user has done.

## API

- `hlivekit.ResetField() l.Attributer` — add to an input, textarea, or select to reset it on the next diff.

What it's reset to depends on the type of field:

- **Text inputs and textareas:** the value that you last set.
- **Checkboxes and radio buttons:** checked if they have the `checked` attribute.
- **Selects:** the options with the `selected` attribute.
- **File inputs:** emptied, as a browser doesn't allow anything else.

It happens once each time you add it. There's nothing to remove, and later renders won't touch what the user enters next. The browser doesn't send an event for the change, so update your own state at the same time.

> Add it in an event handler, not when creating the page. Otherwise it will remove anything the user entered while the page was still connecting.

## Use case

A chat box that's emptied after each message is sent, a "Clear filters" button, or an "action" select that goes back to its first option once the action is done.

You don't need it if your event handler already saves each change to the field, like the [To Do List example](examples-to-do-list.md) does. The server then has the same value as the browser, so clearing it is a change.

## Code sample

```go
message := ""

input := l.C("input", l.Attrs{"type": "text"})
input.Add(l.On("input", func(_ context.Context, e l.Event) {
	message = e.Value
}))

send := l.C("button", "Send", l.On("click", func(ctx context.Context, _ l.Event) {
	pubSub.Publish("chat_message", message)

	message = ""
	input.Add(l.Attrs{"value": ""}, hlivekit.ResetField())
}))
```
