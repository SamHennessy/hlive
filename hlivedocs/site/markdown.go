package site

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// siteURL is where the site is published, for links to what isn't in the reference docs.
const siteURL = "https://hlive.thefam.uk"

const generated = "<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->"

// mdPage is one exported page as Markdown.
type mdPage struct {
	Content

	// Group is the heading the page is listed under
	Group string
	// Body is the page's Markdown, starting with its title
	Body string
}

// mdPages is every exported page as Markdown. The link from one page to another is base, then the other page's name.
func mdPages(base string) ([]mdPage, error) {
	var contents []Content

	exported := map[string]string{}

	for _, p := range Pages() {
		if !p.Export {
			continue
		}

		c, err := Read(p)
		if err != nil {
			return nil, err
		}

		contents = append(contents, c)
		exported[p.Path] = p.Name()
	}

	list := make([]mdPage, 0, len(contents))

	for _, c := range contents {
		m := markdown{exported: exported, base: base, root: c.Root}

		d := mdPage{Content: c, Group: "Guides"}

		switch {
		case strings.HasPrefix(c.Page.Path, "/hlivekit"):
			d.Group = "HLiveKit"
		case strings.HasPrefix(c.Page.Path, "/examples"):
			d.Group = "Examples"
		}

		d.Body = strings.TrimRight(fmt.Sprintf("# %s\n\n%s\n\n", c.Title, c.Description)+m.blocks(c.Root), "\n") + "\n"
		list = append(list, d)
	}

	return list, nil
}

// docGroups is the order that the groups of pages are listed in.
var docGroups = []string{"Guides", "HLiveKit", "Examples"}

// Reference makes the Claude plugin's hlive-docs skill from the site's pages. The keys are file paths inside the skill's
// folder.
func Reference() (map[string]string, error) {
	list, err := mdPages("")
	if err != nil {
		return nil, err
	}

	files := map[string]string{}
	index := map[string][]string{}

	for _, d := range list {
		file := "references/" + d.Page.Name() + ".md"
		files[file] = generated + "\n\n" + d.Body

		index[d.Group] = append(index[d.Group], fmt.Sprintf("- [%s](%s): %s", d.Title, file, d.Description))
	}

	var b strings.Builder

	b.WriteString(`---
name: hlive-docs
description: >-
  The full HLive documentation: concepts, quick starts for web and apps, guides,
  every HLiveKit feature, and examples with source. Use when another HLive skill
  doesn't answer a question about how HLive works or how to do something with it.
---

` + generated + `

# HLive documentation

A copy of the pages at ` + siteURL + `. Read only the pages that the task needs.
To find which page mentions something, search the ` + "`references`" + ` folder next to
this file.
`)

	for _, group := range docGroups {
		fmt.Fprintf(&b, "\n## %s\n\n%s\n", group, strings.Join(index[group], "\n"))
	}

	files["SKILL.md"] = b.String()

	return files, nil
}

// LLMsPath is where the list of the docs for coding agents is served.
const LLMsPath = "/llms.txt"

// LLMs makes the docs that the site serves for coding agents, as llmstxt.org describes: a list of the pages, each page
// as Markdown, and all of them in one file. The keys are URL paths.
func LLMs() (map[string]string, error) {
	const (
		dir      = "/llms/"
		fullPath = "/llms-full.txt"
	)

	list, err := mdPages(siteURL + dir)
	if err != nil {
		return nil, err
	}

	files := map[string]string{}
	index := map[string][]string{}

	var full strings.Builder

	for _, d := range list {
		file := dir + d.Page.Name() + ".md"
		files[file] = d.Body

		index[d.Group] = append(index[d.Group], fmt.Sprintf("- [%s](%s): %s", d.Title, siteURL+file, d.Description))

		full.WriteString(d.Body + "\n")
	}

	var b strings.Builder

	b.WriteString(`# HLive

> HLive is a Go library for making web, desktop, and mobile apps with no JavaScript. Pages are plain Go code. HLive
> renders them as HTML on the server, keeps a WebSocket open to the browser, and sends only the parts of the page that
> changed.

The module is ` + "`github.com/SamHennessy/hlive`" + `. Each link below is a page of the documentation as Markdown.
[All of the pages in one file](` + siteURL + fullPath + `).
`)

	for _, group := range docGroups {
		fmt.Fprintf(&b, "\n## %s\n\n%s\n", group, strings.Join(index[group], "\n"))
	}

	files[LLMsPath] = b.String()
	files[fullPath] = strings.TrimRight(full.String(), "\n") + "\n"

	return files, nil
}

// markdown turns one page's content into Markdown.
type markdown struct {
	// exported has the file name of each page in the reference docs, by its path
	exported map[string]string
	// base goes before a file name, in a link to another page
	base string
	root *html.Node
}

// blocks is a node's children as Markdown blocks, each followed by an empty line.
func (m markdown) blocks(n *html.Node) string {
	var b, inline strings.Builder

	flush := func() {
		if s := strings.TrimSpace(inline.String()); s != "" {
			b.WriteString(s + "\n\n")
		}

		inline.Reset()
	}

	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if !isMarkdownBlock(child) {
			m.inline(&inline, child)

			continue
		}

		flush()
		b.WriteString(m.block(child))
	}

	flush()

	return b.String()
}

func isMarkdownBlock(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}

	switch n.DataAtom { //nolint:exhaustive // only the elements that matter here
	case atom.A:
		// A card that's a link
		return find(n, func(c *html.Node) bool { return c.DataAtom == atom.H3 }) != nil
	case atom.Div, atom.Section, atom.P, atom.Ul, atom.Ol, atom.Dl, atom.Dt, atom.Dd, atom.Table, atom.Details,
		atom.Summary, atom.Figure, atom.Figcaption, atom.Header, atom.Aside, atom.Blockquote, atom.Pre, atom.Hr, atom.H1,
		atom.H2, atom.H3, atom.H4:
		return true
	}

	return false
}

func (m markdown) block(n *html.Node) string {
	switch {
	case hasClass(n, "page-header"):
		// The title and description are written from Content
		return ""
	case hasClass(n, "code-block"):
		return "```" + attr(n, "data-lang") + "\n" + strings.Trim(rawText(n), "\n") + "\n```\n\n"
	case hasClass(n, "note-box"), hasClass(n, "warning-box"):
		return quote(m.blocks(n))
	case hasClass(n, "computer-label"):
		return "**" + strings.TrimSpace(rawText(n)) + ":**\n\n"
	}

	switch n.DataAtom { //nolint:exhaustive // only the elements that matter here
	case atom.H1, atom.H2:
		return "## " + m.line(n) + "\n\n"
	case atom.H3:
		return "### " + m.line(n) + "\n\n"
	case atom.H4:
		return "#### " + m.line(n) + "\n\n"
	case atom.Hr:
		return ""
	case atom.Ul, atom.Ol:
		return m.list(n)
	case atom.Table:
		return m.table(n)
	case atom.Dt:
		return "**" + m.line(n) + "**\n\n"
	case atom.Summary:
		// Its heading says the same thing
		return m.blocks(n)
	case atom.Blockquote:
		return quote(m.blocks(n))
	case atom.Pre:
		return "```\n" + strings.Trim(rawText(n), "\n") + "\n```\n\n"
	case atom.A:
		// The card says what its link does, which makes better link text than the whole card
		label := "Read more"
		if action := find(n, func(c *html.Node) bool { return hasClass(c, "next-action") }); action != nil {
			label = text(action)
			action.Parent.RemoveChild(action)
		}

		return m.blocks(n) + "[" + label + "](" + m.href(attr(n, "href")) + ")\n\n"
	}

	return m.blocks(n)
}

func (m markdown) list(n *html.Node) string {
	var b strings.Builder

	number := 0

	for item := n.FirstChild; item != nil; item = item.NextSibling {
		if item.DataAtom != atom.Li {
			continue
		}

		number++

		marker := "- "
		if n.DataAtom == atom.Ol {
			marker = fmt.Sprintf("%d. ", number)
		}

		body := strings.TrimRight(m.blocks(item), "\n")
		// Keep what's in an item together, unless it has code, which needs space around it
		if !strings.Contains(body, "```") {
			body = strings.ReplaceAll(body, "\n\n", "\n")
		}

		indent := strings.Repeat(" ", len(marker))
		b.WriteString(marker + strings.ReplaceAll(body, "\n", "\n"+indent) + "\n")
	}

	return trailingSpace.ReplaceAllString(b.String(), "\n") + "\n"
}

var trailingSpace = regexp.MustCompile(`[ \t]+\n`)

func (m markdown) table(n *html.Node) string {
	var (
		rows [][]string
		walk func(*html.Node)
	)

	walk = func(n *html.Node) {
		if n.DataAtom == atom.Tr {
			var row []string

			for cell := n.FirstChild; cell != nil; cell = cell.NextSibling {
				if cell.DataAtom == atom.Td || cell.DataAtom == atom.Th {
					row = append(row, strings.ReplaceAll(m.line(cell), "|", "\\|"))
				}
			}

			rows = append(rows, row)

			return
		}

		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(n)

	var b strings.Builder

	for i, row := range rows {
		b.WriteString("| " + strings.Join(row, " | ") + " |\n")

		if i == 0 {
			b.WriteString(strings.Repeat("| --- ", len(row)) + "|\n")
		}
	}

	return b.String() + "\n"
}

// line is a node's children as one line of Markdown.
func (m markdown) line(n *html.Node) string {
	var b strings.Builder

	for child := n.FirstChild; child != nil; child = child.NextSibling {
		m.inline(&b, child)
	}

	return strings.TrimSpace(b.String())
}

var spaces = regexp.MustCompile(`\s+`)

func (m markdown) inline(b *strings.Builder, n *html.Node) {
	switch {
	case n.Type == html.TextNode:
		s := spaces.ReplaceAllString(n.Data, " ")
		if strings.HasSuffix(b.String(), " ") || b.Len() == 0 {
			s = strings.TrimPrefix(s, " ")
		}

		b.WriteString(s)

		return
	case n.Type != html.ElementNode:
		return
	}

	switch n.DataAtom { //nolint:exhaustive // only the elements that matter here
	case atom.Code:
		code := rawText(n)

		fence := "`"
		if strings.Contains(code, "`") {
			fence = "``"
			code = " " + code + " "
		}

		b.WriteString(fence + code + fence)
	case atom.Strong, atom.B:
		m.wrap(b, "**", n)
	case atom.Em, atom.I:
		m.wrap(b, "*", n)
	case atom.A:
		label, href := m.line(n), m.href(attr(n, "href"))
		if href == "" {
			b.WriteString(label)
		} else {
			b.WriteString("[" + label + "](" + href + ")")
		}
	case atom.Br:
		b.WriteString("\n")
	default:
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			m.inline(b, child)
		}
	}
}

// wrap puts a mark around a node's text. The spaces at its ends go outside the marks, where Markdown needs them.
func (m markdown) wrap(b *strings.Builder, mark string, n *html.Node) {
	line := m.line(n)
	if line == "" {
		return
	}

	raw := rawText(n)
	if raw != strings.TrimLeftFunc(raw, unicode.IsSpace) && b.Len() != 0 && !strings.HasSuffix(b.String(), " ") {
		b.WriteByte(' ')
	}

	b.WriteString(mark + line + mark)

	if raw != strings.TrimRightFunc(raw, unicode.IsSpace) {
		b.WriteByte(' ')
	}
}

// href points a link from the site at the same thing from a reference file. It's empty if there's nothing to point at.
func (m markdown) href(href string) string {
	if anchor, ok := strings.CutPrefix(href, "#"); ok {
		target := find(m.root, func(n *html.Node) bool { return attr(n, "id") == anchor })
		if target != nil && target.DataAtom == atom.Section {
			target = find(target, func(n *html.Node) bool { return n.DataAtom == atom.H2 })
		}

		if target == nil {
			return ""
		}

		return "#" + headingSlug(text(target))
	}

	if !strings.HasPrefix(href, "/") {
		return href
	}

	path, _, _ := strings.Cut(href, "#")
	if name, ok := m.exported[path]; ok {
		return m.base + name + ".md"
	}

	return siteURL + href
}

// headingSlug is the anchor that Markdown viewers give a heading.
func headingSlug(heading string) string {
	var b strings.Builder

	for _, r := range strings.ToLower(heading) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}

	return b.String()
}

// rawText is text with its spacing kept.
func rawText(n *html.Node) string {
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

	return b.String()
}

func quote(s string) string {
	return trailingSpace.ReplaceAllString("> "+strings.ReplaceAll(strings.TrimRight(s, "\n"), "\n", "\n> "), "\n") + "\n\n"
}
