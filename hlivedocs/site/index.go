package site

import (
	"fmt"

	"github.com/SamHennessy/hlive/hlivedocs/search"
)

// NewIndex indexes the content of every page, and nothing of the site around it.
func NewIndex() (*search.Index, error) {
	var docs []search.Document

	for _, p := range Pages() {
		c, err := Read(p)
		if err != nil {
			return nil, err
		}

		for i, s := range c.Sections() {
			// All that's under an example's demo is the link to it, which would only be in the way
			if s.Heading == "Live Demo" {
				continue
			}

			// A section that's only a heading still has the heading to find, and the first has the description
			docs = append(docs, search.Document{
				Path: p.Path, Anchor: s.Anchor, Title: c.Title, Heading: s.Heading, Body: s.Text,
			})

			// The first section's heading is the title, which would count twice
			if i == 0 {
				docs[len(docs)-1].Heading = ""
			}
		}
	}

	x, err := search.New(docs)
	if err != nil {
		return nil, fmt.Errorf("search index: %w", err)
	}

	return x, nil
}
