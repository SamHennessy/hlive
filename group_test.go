package hlive_test

import (
	"context"
	"strings"
	"testing"

	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hhtml"
)

// Groups have to work the same way wherever they're added. The hhtml builders make a component if there's an event binding.
func TestGroup(t *testing.T) {
	t.Parallel()

	binding := func() *l.EventBinding { return l.On("click", func(context.Context, l.Event) {}) }

	for name, build := range map[string]func(elements ...any) any{
		"tag":             func(elements ...any) any { return l.T("p", elements...) },
		"component":       func(elements ...any) any { return l.C("p", elements...) },
		"hhtml":           func(elements ...any) any { return hhtml.P(elements...) },
		"hhtml component": func(elements ...any) any { return hhtml.P(append(elements, binding())...) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			check := func(what string, node any, attr, text string) {
				t.Helper()

				got := renderKid(t, node)
				if !strings.Contains(got, attr) || !strings.HasSuffix(got, ">"+text+"</p>") {
					t.Errorf("%s: want %s and %s, got %s", what, attr, text, got)
				}
			}

			for what, wrap := range map[string]func(node any) any{
				"none":           func(node any) any { return node },
				"slice":          func(node any) any { return []any{node} },
				"nodes":          func(node any) any { return l.G(node) },
				"elements":       func(node any) any { return l.E(node) },
				"nested":         func(node any) any { return l.E(l.G(l.G(node))) },
				"nested element": func(node any) any { return l.E(l.E(node)) },
			} {
				box := l.Box("old")
				node := build("a", wrap(box), "b")

				box.Set("new")
				check(what, node, "", "anewb")
			}

			nodes := l.G("a")
			node := build(nodes, "c")

			nodes.Add("b")
			check("added later", node, "", "abc")

			node = build(l.E(l.E(l.Attrs{"id": "x"}), l.Class("y"), "a"))
			check("attribute", node, ` id="x"`, "a")
			check("class", node, ` class="y"`, "a")

			var (
				noNodes    *l.NodeGroup
				noElements *l.ElementGroup
			)

			check("nil", build(noNodes, noElements, "a"), "", "a")
		})
	}
}

func TestGroup_EventBindings(t *testing.T) {
	t.Parallel()

	binding := l.On("click", func(context.Context, l.Event) {})

	for name, comp := range map[string]any{
		"component": l.C("p", l.E(l.E(binding))),
		"hhtml":     hhtml.P(l.E(l.E(binding))),
	} {
		c, ok := comp.(*l.Component)
		if !ok {
			t.Fatalf("%s: not a component: %T", name, comp)
		}

		if got := c.GetEventBindings(); len(got) != 1 || got[0] != binding {
			t.Errorf("%s: want the event binding, got %v", name, got)
		}
	}
}
