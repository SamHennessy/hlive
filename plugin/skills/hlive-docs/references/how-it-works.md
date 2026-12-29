<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# How It Works

What happens between a click in the browser and your Go code. You only need to know some Go, and what HTML is.

## How We Got Here

There have been a few answers to the question of where a web page's program runs:

1. **On the server, once per page.** The browser asks for a page, and a program, like a CGI script, prints HTML and exits. To change anything the browser has to ask for a whole new page. It's simple, but the page is like a printout.
2. **Some of it in the browser.** The browser turns HTML into the DOM, a tree of objects in memory with one for each tag. JavaScript in the page can change that tree, and what's on the screen changes with it, without a new page. You now have two programs, and what each of them knows has to be kept the same.
3. **Most of it in the browser.** Finding and changing the right parts of the tree by hand gets hard as a page grows. With a library like React you describe what the page should look like, and it works out what to change. The server mostly sends data. There are still two programs, and the one in the browser is now the large one.
4. **Back on the server, but it stays running.** This is what HLive does, and Phoenix LiveView before it. You still describe what the page should look like, but on the server. A small script in the browser, that you don't write or change, sends what the user does to the server and makes the changes that come back.

## The Idea

All of your program is on the server, and it's written in Go. The browser is used as a screen, a keyboard, and a mouse.

We'll follow one button, that counts how many times it's been clicked:

```go
func home() *l.Page {
	count := l.Box(0)

	page := l.NewPage()
	page.DOM().Body().Add(
		l.C("button", "Clicks: ", count, l.On("click", func(context.Context, l.Event) {
			count.Lock(func(v int) int { return v + 1 })
		})),
	)

	return page
}
```

- `l.NewPage()` makes the tags that every page has, like `body`.
- `l.C("button", ...)` makes a `<button>` tag. What follows is what goes in it.
- `l.On` says which function to call when the button is clicked.
- `l.Box` holds a value that can change. The button has the box in it, not a copy of the number, so it always shows what's in the box now.

Nothing here tells the browser to change the text. The handler only changes the number.

### If You've Written Desktop Programs

This should look familiar. You make a window with a button in it, give the button a handler, and keep what you need in variables. HLive runs the loop that waits for events. The difference is that the window is in a browser, on another computer.

It's also a little like an immediate mode GUI, as you don't update the button yourself, you only change the data. But your code doesn't draw the page again each time. `home` makes the page once, and HLive keeps it and looks for what's different.

## Step by Step

These are the messages that matter, from opening the page to the number changing:

```
Browser                                Server

  1.  ──── GET / ───────────────────▶  home() makes a page
      ◀─── the page as HTML ─────────  and throws it away

  2.  ──── open a WebSocket ────────▶  home() makes a page
                                       and keeps it

  3.  ──── "5-1 was clicked" ───────▶  your handler runs
  4.                                   what's different?
  5.  ◀─── "change this text" ───────
```

### 1. The Browser Asks for the Page

This is a normal HTTP request. HLive calls `home`, turns the page into HTML, and sends it. That's all this `Page` is for, so it's then thrown away. The user can already see the page:

```html
<button hid="5" hon="5-1|click">Clicks: 0</button>
```

HLive added two attributes. `hid` is the component's ID, and `hon` says that there's a handler for clicks, with its own ID.

### 2. The Browser Connects

A small script in the page opens a WebSocket, a connection that stays open so that both sides can send messages at any time. HLive calls `home` again. This time the `Page` is kept in memory for as long as the user is connected. It belongs to this one browser tab, so `count` can be a simple variable.

### 3. The User Clicks

The script sends a message with the ID of the handler (we've left out the mouse position):

```javascript
{"t": "e", "i": "5-1"}
```

HLive finds the handler with that ID and calls it. It's your Go function, so it can use your database, or anything else on the server.

### 4. HLive Works Out What Changed

The browser has its tree of tags, the DOM. HLive has a tree of the same tags on the server, often called a virtual DOM. It also remembers what it last sent. After your handler returns, it compares the two:

```
What the browser has      What the page is now

body                      body
└─ button                 └─ button
   └─ "Clicks: 0"            └─ "Clicks: 1"   ◀─ different
```

This is called a diff. Only the button's text is different, so that's all it sends:

```
d|u|5|>0|t|Clicks: 1
```

It says: a difference (`d`), update (`u`), in component `5`, its first child (`>0`), the text (`t`). The last part is the new text.

### 5. The Browser Makes the Change

The script finds the button and changes its text. Nothing else on the page is touched, so the user keeps their place and anything they've typed. Steps 3 to 5 are repeated for each event.

The server can also start at step 4, without the user doing anything. That's how you'd show a clock, or a message from another user. See [Async and Do](concepts.md).

## Performance Goals

- **Show the page quickly.** The first response is complete HTML, so there's something to read before any script has run.
- **Download very little.** An empty page is about 17 KB, or 6 KB if it's compressed. That includes all of HLive's JavaScript, and it doesn't grow with the amount of Go code you write.
- **Only send what changed.** The update above is 21 bytes. The user's device doesn't have to work out what to do, so it can be an old phone.
- **Be fast without you thinking about it.** Rendering the whole page after each event should be quick enough for most pages. See [Performance](concepts.md) for when it isn't.

This has a price, so it's not right for everything:

- **Every event goes to the server and back.** It's hard to notice if the server is near the user. If it's far away there's a delay before anything changes. For the few things that can't wait, use CSS or a [preempt](plugins.md).
- **It needs a connection.** The page can't be used offline, or for things that need to be smooth, like a game or a drawing app.
- **Each open tab uses memory on the server.** How much depends on the size of the page, and what you keep for it.

## Why Not WebAssembly?

Go can be compiled to WebAssembly (WASM) and run in the browser. That also lets you avoid JavaScript, but it doesn't fit the goals above:

- **It's a large download.** A Go program that only prints "hi" is about 2.4 MB, or 700 KB compressed. That's over 100 times the size of an empty HLive page, and it grows with your code and the packages it uses.
- **Nothing works until it's loaded.** The browser has to download it and start it before your code can do anything.
- **You still need an API.** Your code is on the user's device, so it can't use your database or be trusted with secrets. You have to write a server for it to talk to, and keep the two in step.
- **It can't change the page by itself.** WebAssembly has to go through JavaScript to do that.

It's a better choice than HLive if your app has to work offline, or does a lot of work on the user's device, like editing images.
