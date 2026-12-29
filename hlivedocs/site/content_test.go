package site_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/SamHennessy/hlive/hlivedocs/page"
	"github.com/SamHennessy/hlive/hlivedocs/site"
	"golang.org/x/net/html"
)

func TestNavPagesAreListed(t *testing.T) {
	var listed []string
	for _, p := range site.Pages() {
		listed = append(listed, p.Path)
	}

	for _, path := range page.NavPaths() {
		// An app of its own, and not a page of the docs
		if !slices.Contains(listed, path) && !slices.Contains([]string{"/demos/data-table", "/demos/clickers", "/demos/latency"}, path) {
			t.Errorf("%s is in the sidebar, but not in site.Pages", path)
		}
	}
}

func TestAnchors(t *testing.T) {
	for _, p := range site.Pages() {
		c, err := site.Read(p)
		if err != nil {
			t.Fatal(err)
		}

		if c.Title == "" || c.Description == "" {
			t.Errorf("%s: title %q, description %q", p.Path, c.Title, c.Description)
		}

		ids := map[string]int{}

		var links []string

		var walk func(*html.Node)
		walk = func(n *html.Node) {
			for _, a := range n.Attr {
				switch {
				case a.Key == "id":
					ids[a.Val]++
				case a.Key == "href" && strings.HasPrefix(a.Val, "#"):
					links = append(links, a.Val[1:])
				}
			}

			for child := n.FirstChild; child != nil; child = child.NextSibling {
				walk(child)
			}
		}
		walk(c.Root)

		for id, count := range ids {
			if count > 1 {
				t.Errorf("%s: %d elements have the id %q", p.Path, count, id)
			}
		}

		for _, link := range links {
			if ids[link] == 0 {
				t.Errorf("%s: nothing has the id %q that's linked to", p.Path, link)
			}
		}

		var anchors []string
		for _, s := range c.Sections()[1:] {
			if ids[s.Anchor] == 0 || slices.Contains(anchors, s.Anchor) {
				t.Errorf("%s: heading %q has the anchor %q, which is missing or used twice", p.Path, s.Heading, s.Anchor)
			}

			anchors = append(anchors, s.Anchor)
		}
	}
}

func TestContentHasNoNavigation(t *testing.T) {
	for _, p := range site.Pages() {
		c, err := site.Read(p)
		if err != nil {
			t.Fatal(err)
		}

		var all strings.Builder
		for _, s := range c.Sections() {
			all.WriteString(s.Heading + " " + s.Text + "\n")
		}

		// From the header, the sidebar, the table of contents, and the computer picker
		for _, text := range []string{"☰", "Getting Started Introduction", "On this page", "Your computer:"} {
			if strings.Contains(all.String(), text) {
				t.Errorf("%s: its content has %q, from the site around it", p.Path, text)
			}
		}
	}
}

func TestSearchPages(t *testing.T) {
	x, err := site.NewIndex()
	if err != nil {
		t.Fatal(err)
	}

	results, err := x.Search("ComponentList", 5)
	if err != nil {
		t.Fatal(err)
	}

	if len(results) == 0 || !strings.HasPrefix(results[0].Href, "/hlivekit/component-list") {
		t.Errorf("ComponentList should find its page first, got %+v", results)
	}
}
