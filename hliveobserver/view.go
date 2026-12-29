package hliveobserver

import (
	"context"
	"strconv"
	"sync/atomic"
	"time"

	l "github.com/SamHennessy/hlive"
)

const defaultRefresh = 2 * time.Second

var refreshChoices = []time.Duration{time.Second, defaultRefresh, 5 * time.Second, 15 * time.Second}

// view is one browser's dashboard. It's only used by the page's event handlers and Do functions, which are never run at
// the same time.
//
// The first render of a page must be the same each time, or HLive sends the whole page again when the browser connects.
// So nothing that changes is shown until it has, when the refreshes are run.
type view struct {
	o    *observer
	page *l.Page

	refreshes []func()
	paused    bool
	updated   *l.LockBox[string]
	notice    *l.LockBox[string]
	// Changes to how often the data is refreshed
	intervals chan time.Duration
}

// onRefresh adds something to be run each time the data is refreshed.
func (v *view) onRefresh(f func()) {
	v.refreshes = append(v.refreshes, f)
}

func (v *view) refresh() {
	for _, f := range v.refreshes {
		f()
	}

	v.updated.Set("Updated " + time.Now().Format(time.TimeOnly))
}

// log records an action that someone has taken.
func (v *view) log(message string, args ...any) {
	l.Logger.Info("observer: "+message, args...)
}

func (o *observer) page(tab int) *l.Page {
	page := l.NewPage()
	v := &view{
		o: o, page: page, updated: l.NewLockBox("Connecting…"), notice: l.NewLockBox(""),
		intervals: make(chan time.Duration, 1),
	}

	page.DOM().HTML().Add(l.Attrs{"lang": "en"})
	page.DOM().Title().Add(tabs[tab].name + " - " + o.config.Title)
	page.DOM().Head().Add(
		l.T("meta", l.Attrs{"charset": "utf-8"}),
		l.T("meta", attrs("name", "viewport", "content", "width=device-width, initial-scale=1")),
		l.T("style", l.HTML(observerCSS)),
	)

	nav := l.T("nav", l.Class("tabs"), l.Attrs{"aria-label": "Sections"})

	for i, t := range tabs {
		link := l.T("a", attrs("href", "./"+t.path, "data-key", strconv.Itoa(i+1)), t.name)
		if i == tab {
			link.Add(l.Class("on"), l.Attrs{"aria-current": "page"})
		}

		nav.Add(link)
	}

	links := l.T("span", l.Class("links"))
	for _, link := range o.config.Links {
		links.Add(l.T("a", l.Attrs{"href": link.URL}, link.Label))
	}

	main := l.CM("main", tabs[tab].build(v))
	// The refreshes only start once a browser has connected
	main.SetMount(v.start)

	page.DOM().Body().Add(
		l.T("header",
			l.T("h1", o.config.Title),
			links,
			l.T("div", l.Class("controls"), l.T("span", l.Class("muted"), v.updated), v.intervalControls()),
		),
		nav,
		l.T("p", l.Class("notice"), l.Attrs{"role": "status"}, v.notice),
		main,
		l.T("div", l.Class("tooltip"), attrs("id", "tooltip", "hidden", "")),
		l.T("script", l.HTML(observerJS)),
	)

	return page
}

// intervalControls change how often the data is refreshed, or stop it.
func (v *view) intervalControls() l.Adder {
	selector := l.C("select", attrs("id", "interval", "aria-label", "Refresh every"))

	for _, choice := range refreshChoices {
		option := l.T("option", l.Attrs{"value": choice.String()}, "Every "+choice.String())
		if choice == defaultRefresh {
			option.Add(l.Attrs{"selected": ""})
		}

		selector.Add(option)
	}

	selector.Add(l.On("change", func(_ context.Context, e l.Event) {
		every, err := time.ParseDuration(e.Value)
		if err != nil || every < time.Second {
			return
		}

		// Only the latest one matters
		select {
		case <-v.intervals:
		default:
		}

		v.intervals <- every
	}))

	label := l.NewLockBox("Pause")
	pause := button(label, func() {
		v.paused = !v.paused

		if v.paused {
			label.Set("Resume")

			return
		}

		label.Set("Pause")
		v.refresh()
	}, l.Attrs{"id": "pause"})

	return l.T("span", l.Class("interval"), selector, pause)
}

// start shows the first data, and then keeps it up to date.
func (v *view) start(ctx context.Context) {
	l.Do(ctx, func(context.Context) { v.refresh() })

	go v.tick(ctx)
}

// tick refreshes the data until the page is closed.
func (v *view) tick(ctx context.Context) {
	ticker := time.NewTicker(defaultRefresh)
	defer ticker.Stop()

	// So that they don't pile up when a refresh is slow
	var waiting atomic.Bool

	for {
		select {
		case <-ctx.Done():
			return
		case every := <-v.intervals:
			ticker.Reset(every)
		case <-ticker.C:
			if !waiting.CompareAndSwap(false, true) {
				continue
			}

			l.Do(ctx, func(context.Context) {
				waiting.Store(false)

				if !v.paused {
					v.refresh()
				}
			})
		}
	}
}
