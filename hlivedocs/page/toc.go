package page

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	l "github.com/SamHennessy/hlive"
)

// tocEntry is one heading in a page's table of contents.
type tocEntry struct {
	level  int
	anchor string
	text   string
	// dataFor is set for a heading that's only for some computers, see onComputer
	dataFor string
}

// anchorHeadings gives each h2 and h3 in content something to link to, and returns them in page order.
//
// The anchor of a heading is its own id, or that of its section if it has no id. So only a section's first h2 goes
// without one, and every other heading is given an id made from its text. The search index and the plugin's reference
// docs find anchors with the same rule.
func anchorHeadings(content []any) []tocEntry {
	used := map[string]bool{}

	var collectIDs func(node any)
	collectIDs = func(node any) {
		walkNode(node, func(tag l.Tagger) {
			if id := attrValue(tag, "id"); id != "" {
				used[id] = true
			}

			collectIDs(tag.GetNodes())
		})
	}
	collectIDs(content)

	var (
		entries []tocEntry
		walk    func(node any, section *string, dataFor string)
	)

	walk = func(node any, section *string, dataFor string) {
		walkNode(node, func(tag l.Tagger) {
			// Cards are laid out as a grid, and their headings aren't places to jump to
			classes := strings.Fields(attrValue(tag, "class"))
			if slices.Contains(classes, "feature-card") || slices.Contains(classes, "next-card") || tag.GetName() == "summary" {
				return
			}

			tagFor := dataFor
			if v := attrValue(tag, "data-for"); v != "" {
				tagFor = v
			}

			switch name := tag.GetName(); name {
			case "h2", "h3":
				text := nodeText(tag.GetNodes())
				anchor := attrValue(tag, "id")

				switch {
				case anchor != "":
				case name == "h2" && section != nil && *section != "":
					anchor = *section
					// Only the first h2 can use the section's id
					*section = ""
				default:
					anchor = uniqueSlug(text, used)
					if adder, ok := tag.(l.Adder); ok {
						adder.Add(l.Attrs{"id": anchor})
					}
				}

				level := 2
				if name == "h3" {
					level = 3
				}

				entries = append(entries, tocEntry{level: level, anchor: anchor, text: text, dataFor: tagFor})
			case "section":
				id := attrValue(tag, "id")
				walk(tag.GetNodes(), &id, tagFor)
			default:
				walk(tag.GetNodes(), section, tagFor)
			}
		})
	}
	walk(content, nil, "")

	return entries
}

// walkNode calls fn for each tag in node, without going into the tags' children.
func walkNode(node any, fn func(l.Tagger)) {
	switch v := node.(type) {
	case []any:
		for _, n := range v {
			walkNode(n, fn)
		}
	case *l.NodeGroup:
		if v != nil {
			walkNode(v.Get(), fn)
		}
	case l.Tagger:
		if !v.IsNil() {
			fn(v)
		}
	}
}

func attrValue(tag l.Tagger, name string) string {
	for _, a := range tag.GetAttributes() {
		if a.GetName() == name {
			return a.GetValue()
		}
	}

	return ""
}

// nodeText is the text inside a node, without any markup.
func nodeText(node any) string {
	var b strings.Builder

	var walk func(any)
	walk = func(node any) {
		switch v := node.(type) {
		case string:
			b.WriteString(v)
		case []any:
			for _, n := range v {
				walk(n)
			}
		case *l.NodeGroup:
			if v != nil {
				walk(v.Get())
			}
		case l.Tagger:
			if !v.IsNil() {
				walk(v.GetNodes())
			}
		}
	}
	walk(node)

	return strings.TrimSpace(b.String())
}

// uniqueSlug makes an id from a heading's text that isn't in used, and adds it to used.
func uniqueSlug(text string, used map[string]bool) string {
	var b strings.Builder

	dash := false

	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if dash && b.Len() != 0 {
				b.WriteByte('-')
			}

			dash = false

			b.WriteRune(r)

			continue
		}

		dash = true
	}

	base := b.String()
	if base == "" {
		base = "section"
	}

	slug := base
	for i := 2; used[slug]; i++ {
		slug = base + "-" + strconv.Itoa(i)
	}

	used[slug] = true

	return slug
}

// tableOfContents is the "On this page" list. It's nil for a page that has too few headings to need one.
func tableOfContents(entries []tocEntry) *l.Tag {
	if len(entries) < 2 {
		return nil
	}

	list := l.T("ul")

	for _, entry := range entries {
		item := l.T("li", l.Class("toc-h"+strconv.Itoa(entry.level)),
			l.T("a", l.Attrs{"href": "#" + entry.anchor}, entry.text),
		)
		if entry.dataFor != "" {
			item.Add(l.Attrs{"data-for": entry.dataFor})
		}

		list.Add(item)
	}

	return l.T("aside", l.Class("toc"), l.Attrs{"aria-label": "On this page"},
		l.T("p", l.Class("toc-title"), "On this page"),
		list,
	)
}
