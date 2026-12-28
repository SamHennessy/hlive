package gild

import (
	gts "github.com/odvcencio/gotreesitter"

	"github.com/SamHennessy/hlive/hhtml"
)

// buildNodes walks source's highlight ranges (sorted, non-overlapping) and
// produces a flat list of hlive nodes: a <span> per captured token, and
// plain (auto-escaped) text strings for any bytes gotreesitter's query
// didn't capture, such as whitespace.
func buildNodes(source string, ranges []gts.HighlightRange, classPrefix string) []any {
	var children []any

	cursor := 0

	for _, r := range ranges {
		start, end := int(r.StartByte), int(r.EndByte)

		// Defensive guard: gotreesitter documents Highlight as returning
		// sorted, non-overlapping ranges, but don't trust a bad slice bound
		// enough to panic on it — skip anything that doesn't fit cleanly
		// after the cursor.
		if start < cursor || end < start || end > len(source) {
			continue
		}

		if start > cursor {
			children = append(children, source[cursor:start])
		}

		children = append(children, hhtml.Span(hhtml.Class(classFor(classPrefix, r.Capture)), source[start:end]))

		cursor = end
	}

	if cursor < len(source) {
		children = append(children, source[cursor:])
	}

	return children
}
