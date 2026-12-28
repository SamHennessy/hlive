package page

import l "github.com/SamHennessy/hlive"

// hkFeature describes one HLiveKit feature page, for both the Overview
// listing and the section's pagination sequence.
type hkFeature struct {
	href     string
	title    string
	subtitle string
}

// hkFeatures lists every HLiveKit feature page, in reading order.
func hkFeatures() []hkFeature {
	return []hkFeature{
		{"/hlivekit/component-list", "Component List", "Manage a dynamic collection of components, like the rows of a table."},
		{"/hlivekit/component-get-nodes", "Component Get Nodes", "Swap in a custom GetNodes function when a component's children can't be fixed at construction time."},
		{"/hlivekit/focus", "Focus", "Give an input browser focus from the server, with no JavaScript of your own."},
		{"/hlivekit/reset-field", "Reset Field", "Clear or reset an input, textarea, or select after the user has changed it."},
		{"/hlivekit/diff-apply", "Diff Apply", "Run server-side logic the instant a DOM change actually lands in the browser."},
		{"/hlivekit/element-visibility", "Element Visibility", "Fire a server handler when an element scrolls into or out of the viewport."},
		{"/hlivekit/scroll", "Scroll", "Move the browser's scroll position from the server, either to an element or to a pixel offset."},
		{"/hlivekit/redirect", "Redirect", "Send the browser to a new URL from a server-side event handler."},
		{"/hlivekit/preempt-disable", "Preempt Disable", "Disable a control in the browser the instant it's clicked, before the round trip to the server even starts."},
		{"/hlivekit/pubsub", "PubSub", "A shared publish/subscribe bus for pushing real-time updates to components, sessions, or both."},
		{"/hlivekit/cache", "Cache", "Cache a page's SSR output so repeat requests skip rendering entirely."},
	}
}

// hkStep is one stop in the HLiveKit section's reading order, used to
// compute prev/next pagination links.
type hkStep struct {
	href  string
	label string
}

// hkSequence is the full ordered walk through the HLiveKit section, bounded
// at the start by the page that comes immediately before it in the site nav
// (the last Examples page). It's the last section in the nav, so there's no
// bound needed after its final page.
func hkSequence() []hkStep {
	steps := []hkStep{
		{"/examples/pubsub", "PubSub Example"},
		{"/hlivekit", "Overview"},
	}

	for _, f := range hkFeatures() {
		steps = append(steps, hkStep{f.href, f.title})
	}

	return steps
}

// hkPagination renders the prev/next links for the HLiveKit page at href.
func hkPagination(href string) *l.Tag {
	steps := hkSequence()

	idx := -1
	for i, s := range steps {
		if s.href == href {
			idx = i

			break
		}
	}

	var links []any
	if idx > 0 {
		links = append(links, l.T("a", l.Attrs{"href": steps[idx-1].href}, "← "+steps[idx-1].label))
	}
	if idx >= 0 && idx < len(steps)-1 {
		links = append(links, l.T("a", l.Attrs{"href": steps[idx+1].href}, steps[idx+1].label+" →"))
	}

	return l.T("div", append([]any{l.Class("pagination")}, links...)...)
}

// hkPageHeader renders the standard title + one-line subtitle + short intro
// paragraph shared by every HLiveKit feature page.
func hkPageHeader(title, subtitle string) *l.Tag {
	return l.T("div", l.Class("page-header"),
		l.T("h1", l.Class("page-title"), title),
		l.T("p", l.Class("page-subtitle"), subtitle),
	)
}

// hkPage assembles a standalone HLiveKit feature page: the doc chrome, a
// header, the feature's own sections, and prev/next pagination.
func hkPage(title, crumbLabel, href string, sections ...any) *l.Page {
	page := l.NewPage()

	all := append([]any{}, sections...)
	all = append(all, hkPagination(href))

	DocPage(page, "HLive - "+crumbLabel, crumbLabel, href, all...)

	return page
}
