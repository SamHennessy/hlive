package site

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var errRead = errors.New("can't read the page")

// Content is a page without the site around it: no header, navigation, or table of contents.
type Content struct {
	Page        Page
	Title       string
	Description string
	// Root is the element that has the page's content
	Root *html.Node
}

// Section is the text under one heading of a page.
type Section struct {
	// Anchor is empty for the text before the first heading
	Anchor  string
	Heading string
	Text    string
}

// Read renders a page and returns its content.
func Read(p Page) (Content, error) {
	w := httptest.NewRecorder()
	p.Static().ServeHTTP(w, httptest.NewRequestWithContext(context.Background(), http.MethodGet, p.Path, nil))

	if w.Code != http.StatusOK {
		return Content{}, fmt.Errorf("%w: render %s: status %d", errRead, p.Path, w.Code)
	}

	doc, err := html.Parse(w.Body)
	if err != nil {
		return Content{}, fmt.Errorf("parse %s: %w", p.Path, err)
	}

	root := find(doc, func(n *html.Node) bool { return n.DataAtom == atom.Div && hasClass(n, "content") })
	if root == nil {
		return Content{}, fmt.Errorf("%w: %s has no content", errRead, p.Path)
	}

	prune(root)

	c := Content{Page: p, Root: root}

	if h := find(root, func(n *html.Node) bool { return hasClass(n, "page-title") }); h != nil {
		c.Title = text(h)
	}

	if n := find(root, func(n *html.Node) bool { return hasClass(n, "page-subtitle") }); n != nil {
		c.Description = text(n)
	}

	return c, nil
}

// prune removes what's there for using the page, and isn't part of what it says.
func prune(n *html.Node) {
	var next *html.Node

	for child := n.FirstChild; child != nil; child = next {
		next = child.NextSibling

		drop := child.Type == html.CommentNode
		if child.Type == html.ElementNode {
			switch child.DataAtom { //nolint:exhaustive // only the elements that are dropped
			case atom.Script, atom.Style, atom.Iframe, atom.Input, atom.Button, atom.Textarea, atom.Select, atom.Img:
				drop = true
			}

			for _, class := range []string{"pagination", "computer-picker", "live-demo", "next-icon", "next-arrow", "feature-icon"} {
				drop = drop || hasClass(child, class)
			}
		}

		if drop {
			n.RemoveChild(child)

			continue
		}

		prune(child)
	}
}

// Sections splits the content at its headings. A heading has the same anchor that the page's table of contents uses.
func (c Content) Sections() []Section {
	var (
		sections = []Section{{Heading: c.Title}}
		b        strings.Builder
		walk     func(n *html.Node, sectionID string)
	)

	flush := func() {
		sections[len(sections)-1].Text = strings.Join(strings.Fields(b.String()), " ")
		b.Reset()
	}

	walk = func(n *html.Node, sectionID string) {
		switch {
		case n.Type == html.TextNode:
			b.WriteString(n.Data)

			return
		case n.DataAtom == atom.H1 && hasClass(n, "page-title"):
			return
		case n.DataAtom == atom.Section:
			sectionID = attr(n, "id")
		case n.DataAtom == atom.H2 || n.DataAtom == atom.H3:
			if anchor := headingAnchor(n, sectionID); anchor != "" {
				flush()
				sections = append(sections, Section{Anchor: anchor, Heading: text(n)})

				return
			}
		}

		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child, sectionID)
		}

		if isBlock(n) {
			b.WriteByte(' ')
		}
	}

	walk(c.Root, "")
	flush()

	return sections
}

// headingAnchor is empty for a heading that isn't a place to jump to. See page.anchorHeadings for the rule.
func headingAnchor(h *html.Node, sectionID string) string {
	for n := h.Parent; n != nil; n = n.Parent {
		if hasClass(n, "feature-card") || hasClass(n, "next-card") || n.DataAtom == atom.Summary {
			return ""
		}
	}

	if id := attr(h, "id"); id != "" {
		return id
	}

	if h.DataAtom == atom.H2 {
		return sectionID
	}

	return ""
}

func isBlock(n *html.Node) bool {
	switch n.DataAtom { //nolint:exhaustive // only the elements that matter here
	case atom.P, atom.Div, atom.Li, atom.Ul, atom.Ol, atom.Section, atom.H1, atom.H2, atom.H3, atom.Tr, atom.Td, atom.Th,
		atom.Dt, atom.Dd, atom.Br, atom.Summary:
		return true
	}

	return false
}

func find(n *html.Node, match func(*html.Node) bool) *html.Node {
	if n.Type == html.ElementNode && match(n) {
		return n
	}

	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if found := find(child, match); found != nil {
			return found
		}
	}

	return nil
}

func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}

	return ""
}

func hasClass(n *html.Node, class string) bool {
	return slices.Contains(strings.Fields(attr(n, "class")), class)
}

// text is all the text inside an element, as it's written.
func text(n *html.Node) string {
	var b strings.Builder

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}

		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(n)

	return strings.TrimSpace(b.String())
}
