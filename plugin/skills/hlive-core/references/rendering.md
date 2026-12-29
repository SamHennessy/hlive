# Rendering, and what is sent to the browser

## Rendering model

- **AutoRender** is on by default: every triggered event binding re-renders and
  diffs the page automatically.
- To render manually, set a component's AutoRender off and call
  `hlive.Render(ctx)` (re-renders the whole page).
- To re-render just one component and its children, call
  `hlive.RenderComponent(ctx, comp)`. This is powerful but easy to get subtly
  wrong — only reach for it when whole-page renders are a measured problem.

The `ctx` passed to your handler is what `Render`/`RenderComponent` need.

When the render happens depends on where you call it from:

- **In an event handler**: straight away, so you can show a loading state part way
  through.
- **Anywhere else** (a goroutine, a ticker, `Mount`, another user's session): soon
  after. The call doesn't wait, and several requests may be done by one render.

## Keeping the diff small and right

- **Make list rows components, and keep them.** Siblings that are components (`l.C`,
  `l.CM`) are matched by their ID, so adding, removing, or sorting rows only sends what
  changed, and each row keeps its focus and typed text. Plain tags (`l.T`) are matched
  by position: insert one at the top and every row below it is updated. Keep the
  component values between renders, as a new `l.C` gets a new ID each time.
- **A new component can be given the old one's element.** When a component is swapped for
  a new one in the same place, the browser's element is kept and changed to match, so the
  user keeps their focus. It also keeps what they typed and its undo history. To start
  clean, as when a textarea is given a different file to edit, add
  `l.Attrs{l.AttrOwnElement: ""}` to the new component.
- **Reuse components when showing different data in the same place.** Paging a table by
  making new `l.C` cells gives each one a new ID and event binding, and those are sent
  as well as the text. Make the cells once, with an `l.NewLockBox` for the content, and
  `Set` it for each page. That's about a third of the changes, and less than half the server time.
  Plain `l.T` cells don't have this problem.
- **Every event checks the whole page**, even if nothing changed. Only what's different is
  copied, so that's well under a millisecond for a thousand components. A pipeline
  processor with an `AfterTagger` or `AfterAttribute` makes it copy everything, which is
  several times slower. If that's a measured problem, turn off
  `AutoRender` for the component and call `RenderComponent` on the part that changed.
- **HLive is blind to the real browser DOM.** It assumes the DOM matches what it
  last set. If your own JavaScript mutates the DOM, diffing can break.
- **Invalid HTML / browser quirks break path-finding.** Browsers silently drop
  invalid HTML and "fix" some structures (e.g. injecting `<tbody>`, merging
  adjacent text nodes). HLive locates elements by path, so these surprises can
  make updates land in the wrong place. Keep markup valid and well-formed.
- **Setting a field to the value it already has does nothing.** What the user typed or
  picked isn't in the server's copy of the page, so there's no change to send. Use
  `hlivekit.ResetField()` to clear or reset a field.
