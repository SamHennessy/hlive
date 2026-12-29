package page

import (
	"slices"
	"strings"

	l "github.com/SamHennessy/hlive"
)

// sidebarID is what the menu buttons open on narrow screens.
const sidebarID = "site-nav"

// menuButton opens the sidebar on narrow screens, where it's otherwise hidden. It's a popover, so the browser does the
// opening and closing, including when Escape is pressed or something outside it is tapped.
func menuButton() *l.Tag {
	return l.T("button", l.Class("menu-button"),
		l.Attrs{"type": "button", "popovertarget": sidebarID, "aria-label": "Menu"},
		"☰",
	)
}

// Header is the home page's header.
func Header() *l.Tag {
	return l.T("header", l.Class("header"),
		l.T("div", l.Class("header-content"),
			l.T("div", l.Class("header-start"),
				menuButton(),
				l.T("a", l.Class("logo"), l.Attrs{"href": "/"},
					l.T("div", l.Class("logo-icon"),
						"H",
					),
					"HLive",
				),
			),
			searchBox(""),
		),
	)
}

// navLink is a single entry in the site navigation.
type navLink struct {
	label string
	href  string
}

// navSection is a titled group of navLinks shown in the sidebar.
type navSection struct {
	title string
	links []navLink
}

// siteNav is the single source of truth for the site's navigation. It covers
// the new documentation pages along with the existing pages and demos so
// every page in the app is reachable from the sidebar.
func siteNav() []navSection {
	return []navSection{
		{
			title: "Getting Started",
			links: []navLink{
				{"Introduction", "/"},
				{"Coding Agents", "/coding-agents"},
			},
		},
		{
			title: "Quick Start",
			links: []navLink{
				{"Web", "/tutorial"},
				{"macOS", "/macos-apps"},
				{"iOS", "/ios-apps"},
				{"Android", "/android-apps"},
				{"Windows", "/windows-apps"},
				{"Linux", "/linux-apps"},
			},
		},
		{
			title: "Guides",
			links: []navLink{
				{"How It Works", "/how-it-works"},
				{"Concepts", "/concepts"},
				{"App Concepts", "/app-concepts"},
				{"Multi Platform", "/multi-platform"},
				{"Plugins", "/plugins"},
				{"Debugging", "/debugging"},
				{"Security", "/security"},
				{"Known Issues", "/known-issues"},
				{"Inspiration", "/inspiration"},
				{"Similar Projects", "/similar-projects"},
			},
		},
		{
			title: "Tools",
			links: []navLink{
				{"Observer", "/observer"},
				{"HTML to HLive", "/htmltohlive"},
			},
		},
		{
			title: "Demos",
			links: []navLink{
				{"Overview", "/demos"},
				{"Data Table", "/demos/data-table"},
				{"10,000 Clickers", "/demos/clickers"},
				{"Latency", "/demos/latency"},
				{"Code Editor", "/demos/editor"},
				{"To-Do Apps", "/demos/todo"},
			},
		},
		{
			title: "Examples",
			links: []navLink{
				{"Overview", "/examples"},
				{"Click", "/examples/click"},
				{"Hover", "/examples/hover"},
				{"Diff Apply", "/examples/diff-apply"},
				{"Animation", "/examples/animation"},
				{"Clock", "/examples/clock"},
				{"Background Work", "/examples/background-work"},
				{"Sortable List", "/examples/sortable-list"},
				{"File Upload", "/examples/file-upload"},
				{"Initial Sync", "/examples/initial-sync"},
				{"Local Render", "/examples/local-render"},
				{"Session", "/examples/session"},
				{"To Do List", "/examples/to-do-list"},
				{"URL Parameters", "/examples/url-parameters"},
				{"Preempt", "/examples/preempt"},
				{"PubSub", "/examples/pubsub"},
			},
		},
		{
			title: "HLiveKit",
			links: []navLink{
				{"Overview", "/hlivekit"},
				{"Component List", "/hlivekit/component-list"},
				{"Component Get Nodes", "/hlivekit/component-get-nodes"},
				{"Focus", "/hlivekit/focus"},
				{"Reset Field", "/hlivekit/reset-field"},
				{"Diff Apply", "/hlivekit/diff-apply"},
				{"Element Visibility", "/hlivekit/element-visibility"},
				{"Scroll", "/hlivekit/scroll"},
				{"Redirect", "/hlivekit/redirect"},
				{"Preempt Disable", "/hlivekit/preempt-disable"},
				{"PubSub", "/hlivekit/pubsub"},
				{"Cache", "/hlivekit/cache"},
			},
		},
	}
}

// NavPaths are the paths of this site that the sidebar links to.
func NavPaths() []string {
	var paths []string

	for _, sec := range siteNav() {
		for _, link := range sec.links {
			if strings.HasPrefix(link.href, "/") {
				paths = append(paths, link.href)
			}
		}
	}

	return paths
}

// sidebar renders the site-wide navigation. activeHref, if it matches a
// link's href, marks that link as the current page. Only the section with the
// current page starts open, or the first one if the page isn't in any.
func Sidebar(activeHref string) *l.Tag {
	var sections []any

	nav := siteNav()

	open := 0
	for i, sec := range nav {
		if slices.ContainsFunc(sec.links, func(link navLink) bool { return link.href == activeHref }) {
			open = i
		}
	}

	for i, sec := range nav {
		items := make([]any, 0, len(sec.links))

		for _, link := range sec.links {
			a := l.T("a", l.Attrs{"href": link.href}, link.label)
			if link.href == activeHref {
				a.Add(l.Class("active"))
			}

			items = append(items, l.T("li", a))
		}

		section := l.T("details", l.Class("nav-section"),
			l.T("summary", l.T("h3", sec.title)),
			l.T("ul", items...),
		)
		if i == open {
			section.Add(l.Attrs{"open": ""})
		}

		sections = append(sections, section)
	}

	closeButton := l.T("button", l.Class("menu-close"),
		l.Attrs{"type": "button", "popovertarget": sidebarID, "popovertargetaction": "hide", "aria-label": "Close menu"},
		"✕",
	)

	// These are outside the sections, so they're always shown
	external := l.T("ul", l.Class("nav-links"),
		l.T("li", l.T("a", l.Attrs{"href": "https://pkg.go.dev/github.com/SamHennessy/hlive"}, "API Docs")),
		l.T("li", l.T("a", l.Attrs{"href": "https://github.com/SamHennessy/hlive"}, "GitHub")),
	)

	return l.T("aside", append(append([]any{
		l.Class("sidebar"), l.Attrs{"id": sidebarID, "popover": "auto"}, closeButton,
	}, sections...), external)...)
}

// docHeader renders the breadcrumb style header used by the documentation
// pages, e.g. "Home / Concepts".
func DocHeader(crumbLabel, query string) *l.Tag {
	return l.T("header", l.Class("header"),
		l.T("div", l.Class("header-content"),
			l.T("div", l.Class("header-start"),
				menuButton(),
				l.T("div", l.Class("logo"),
					l.T("div", l.Class("logo-icon"), "H"),
					"HLive",
				),
			),
			l.T("div", l.Class("breadcrumb"),
				l.T("a", l.Attrs{"href": "/"}, "Home"),
				l.T("span", "/"),
				l.T("span", crumbLabel),
			),
			searchBox(query),
		),
	)
}

// pageInteractivityScript wires up smooth scrolling to in-page anchors,
// scroll-based active nav highlighting, and click-to-copy on code blocks.
// It's shared by all the content.css pages.
func PageInteractivityScript() *l.Tag {
	return l.T("script", l.HTML(`
		// Smooth scrolling for anchor links
		document.querySelectorAll('a[href^="#"]').forEach(anchor => {
			anchor.addEventListener('click', function (e) {
				e.preventDefault();
				const target = document.querySelector(this.getAttribute('href'));
				if (target) {
					target.scrollIntoView({
						behavior: 'smooth',
						block: 'start'
					});
				}
			});
		});

		// Mark the heading that's being read in the table of contents
		const tocLinks = Array.from(document.querySelectorAll('.toc a'));

		function updateTOC() {
			let current;
			tocLinks.forEach(link => {
				const heading = document.getElementById(link.hash.slice(1));
				// A heading that's hidden, like one for another computer, has no boxes
				if (heading && heading.getClientRects().length && heading.getBoundingClientRect().top <= 120) {
					current = link;
				}
			});

			tocLinks.forEach(link => link.classList.toggle('active', link === current));
		}

		window.addEventListener('scroll', updateTOC, { passive: true });
		updateTOC();

		// A link to somewhere on the same page doesn't load a new one, so close the menu
		document.querySelectorAll('.sidebar a').forEach(link => {
			link.addEventListener('click', function () {
				const menu = this.closest('.sidebar');
				if (menu.matches(':popover-open')) {
					menu.hidePopover();
				}
			});
		});

		// Mark the words that a search result linked here for. This doesn't change the page's elements, which HLive
		// has to find again when it changes them.
		const words = (new URLSearchParams(location.search).get('hl') || '').split(',').filter(Boolean);
		const content = document.querySelector('.content');

		if (words.length && content && window.Highlight && CSS.highlights) {
			const escaped = words.map(word => word.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'));
			// Only from the start of a word
			const match = new RegExp('(?<![\\p{L}\\p{N}_])(' + escaped.join('|') + ')(?![\\p{L}\\p{N}_])', 'giu');
			const highlight = new Highlight();
			const walker = document.createTreeWalker(content, NodeFilter.SHOW_TEXT);

			while (walker.nextNode()) {
				for (const found of walker.currentNode.data.matchAll(match)) {
					const range = new Range();
					range.setStart(walker.currentNode, found.index);
					range.setEnd(walker.currentNode, found.index + found[0].length);
					highlight.add(range);
				}
			}

			CSS.highlights.set('search', highlight);
		}

		// Copy code to clipboard
		document.querySelectorAll('.code-block').forEach(block => {
			block.addEventListener('click', function () {
				const code = this.querySelector('code');
				if (!code) {
					return;
				}
				navigator.clipboard.writeText(code.textContent).then(() => {
					const originalBorder = this.style.borderColor;
					this.style.borderColor = 'var(--success)';
					setTimeout(() => {
						this.style.borderColor = originalBorder;
					}, 1000);
				});
			});
		});
	`))
}

// Describe gives a page its title, and the description that search engines and link previews show.
func Describe(p *l.Page, title, description string) {
	p.DOM().Title().Add(title)
	p.DOM().Head().Add(l.T("meta", l.Attrs{"name": "description", "content": description}))
}

// pageHead is what every page of the site has in its head.
func pageHead(p *l.Page) {
	p.DOM().Head().Add(
		l.T("meta", l.Attrs{"charset": "UTF-8"}),
		l.T("meta", l.Attrs{"name": "viewport", "content": "width=device-width, initial-scale=1.0"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/reset.css"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/content.css"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/gild.css"}),
	)
}

// DocPage assembles the shared head links and container chrome (header,
// sidebar, main) used by every documentation page. crumbLabel is also the page's heading, and description is shown under
// it.
func DocPage(p *l.Page, title, crumbLabel, activeHref, description string, sections ...any) {
	Describe(p, title, description)

	sections = append([]any{
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), crumbLabel),
			l.T("p", l.Class("page-subtitle"), description),
		),
	}, sections...)

	layout(p, DocHeader(crumbLabel, ""), activeHref, sections)
}

// layout puts a page together: the header, the sidebar, the content, and the content's table of contents.
func layout(p *l.Page, header *l.Tag, activeHref string, content []any) {
	pageHead(p)

	container := l.T("div", l.Class("container"),
		header,
		Sidebar(activeHref),
		l.T("main", l.Class("main"),
			l.T("div", append([]any{l.Class("content")}, content...)...),
		),
	)

	// The headings get their anchors on every page, as search results link to them
	entries := anchorHeadings(content)

	// The home page has no table of contents
	if toc := tableOfContents(entries); toc != nil && activeHref != "/" {
		container.Add(l.Class("has-toc"), toc)
	}

	p.DOM().Body().Add(container, PageInteractivityScript())
}
