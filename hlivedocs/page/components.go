package page

import l "github.com/SamHennessy/hlive"

func Header() *l.Tag {
	return l.T("header", l.Class("header"),
		l.T("div", l.Class("header-content"),
			l.T("a", l.Class("logo"), l.Attrs{"href": "/"},
				l.T("div", l.Class("logo-icon"),
					"H",
				),
				"HLive",
			),
			l.T("nav",
				l.T("ul", l.Class("nav-links"),
					l.T("li", l.T("a", l.Attrs{"href": "/tutorial"}, "Tutorial")),
					l.T("li", l.T("a", l.Attrs{"href": "/examples"}, "Examples")),
					l.T("li", l.T("a", l.Attrs{"href": "/concepts"}, "Concepts")),
					l.T("li", l.T("a", l.Attrs{"href": "https://github.com/SamHennessy/hlive"}, "GitHub")),
				),
			),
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
				{"Introduction", "/#intro"},
				{"Installation", "/#installation"},
				{"Claude Code Plugin", "/claude-code-plugin"},
				{"Quick Start Tutorial", "/tutorial"},
			},
		},
		{
			title: "Guide",
			links: []navLink{
				{"How It Works", "/how-it-works"},
				{"Concepts", "/concepts"},
				{"Plugins", "/plugins"},
				{"Debugging", "/debugging"},
				{"Security", "/security"},
				{"Known Issues", "/known-issues"},
				{"Inspiration", "/inspiration"},
				{"Similar Projects", "/similar-projects"},
			},
		},
		{
			title: "Apps",
			links: []navLink{
				{"App Concepts", "/app-concepts"},
				{"macOS Apps", "/macos-apps"},
				{"iOS Apps", "/ios-apps"},
				{"Android Apps", "/android-apps"},
				{"Windows Apps (soon)", "/windows-apps"},
				{"Linux Apps (soon)", "/linux-apps"},
			},
		},
		{
			title: "Tools",
			links: []navLink{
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

// sidebar renders the site-wide navigation. activeHref, if it matches a
// link's href, marks that link as the current page.
func Sidebar(activeHref string) *l.Tag {
	var sections []any

	for _, sec := range siteNav() {
		items := make([]any, 0, len(sec.links))

		for _, link := range sec.links {
			a := l.T("a", l.Attrs{"href": link.href}, link.label)
			if link.href == activeHref {
				a.Add(l.Class("active"))
			}

			items = append(items, l.T("li", a))
		}

		sections = append(sections, l.T("div", l.Class("nav-section"),
			l.T("h3", sec.title),
			l.T("ul", items...),
		))
	}

	return l.T("aside", append([]any{l.Class("sidebar")}, sections...)...)
}

// docHeader renders the breadcrumb style header used by the documentation
// pages, e.g. "Home / Concepts".
func DocHeader(crumbLabel string) *l.Tag {
	return l.T("header", l.Class("header"),
		l.T("div", l.Class("header-content"),
			l.T("div", l.Class("logo"),
				l.T("div", l.Class("logo-icon"), "H"),
				"HLive",
			),
			l.T("div", l.Class("breadcrumb"),
				l.T("a", l.Attrs{"href": "/"}, "Home"),
				l.T("span", "/"),
				l.T("span", crumbLabel),
			),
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

		// Active navigation highlighting
		const sections = document.querySelectorAll('.content-section');
		const navLinks = document.querySelectorAll('.nav-section a');

		function updateActiveNav() {
			let current = '';
			sections.forEach(section => {
				const sectionTop = section.offsetTop;
				if (scrollY >= sectionTop - 200) {
					current = section.getAttribute('id');
				}
			});

			navLinks.forEach(link => {
				if (link.getAttribute('href') === '#' + current) {
					link.classList.add('active');
				} else if (link.getAttribute('href') && link.getAttribute('href').startsWith('#')) {
					link.classList.remove('active');
				}
			});
		}

		window.addEventListener('scroll', updateActiveNav);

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

// docPage assembles the shared head links and container chrome (header,
// sidebar, main) used by every documentation page built from the HLive
// README.
func DocPage(p *l.Page, title, crumbLabel, activeHref string, sections ...any) {
	p.DOM().Title().Add(title)
	p.DOM().Head().Add(
		l.T("meta", l.Attrs{"charset": "UTF-8"}),
		l.T("meta", l.Attrs{"name": "viewport", "content": "width=device-width, initial-scale=1.0"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/reset.css"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/content.css"}),
		l.T("link", l.Attrs{"rel": "stylesheet", "href": "/assets/gild.css"}),
	)

	p.DOM().Body().Add(
		l.T("div", l.Class("container"),
			DocHeader(crumbLabel),
			Sidebar(activeHref),
			l.T("main", l.Class("main"),
				l.T("div", append([]any{l.Class("content")}, sections...)...),
			),
		),
		PageInteractivityScript(),
	)
}
