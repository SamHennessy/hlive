package hlive

import (
	"fmt"
	"html"
	"io"
	"log/slog"
	"strconv"
)

func NewRenderer() *Renderer {
	return &Renderer{
		log: slog.New(slog.DiscardHandler),
	}
}

type Renderer struct {
	log *slog.Logger
}

func (r *Renderer) SetLogger(logger *slog.Logger) {
	r.log = logger
}

// HTML renders items that can be render to valid HTML nodes
func (r *Renderer) HTML(w io.Writer, el any) error {
	switch v := el.(type) {
	case nil:
		return nil
	case *string:
		if v == nil {
			return nil
		}

		return r.text(*v, w)
	case string:
		return r.text(v, w)
	case *HTML:
		if v == nil {
			return nil
		}

		if _, err := w.Write([]byte(*v)); err != nil {
			return fmt.Errorf("html write: %w", err)
		}
	case HTML:
		if _, err := w.Write([]byte(v)); err != nil {
			return fmt.Errorf("html write: %w", err)
		}
	case Tagger:
		return r.tag(v, w)
	// I don't think this is possible anymore
	case []any:
		return r.HTML(w, G(v...))
	case *NodeGroup:
		g := v.Get()
		for i := 0; i < len(g); i++ {
			if err := r.HTML(w, g[i]); err != nil {
				return err
			}
		}
	default:
		text, ok := numberText(el)
		if !ok {
			return ErrRenderElement
		}

		// A nil pointer
		if text == "" {
			return nil
		}

		if _, err := w.Write([]byte(text)); err != nil {
			return fmt.Errorf("html write: %w", err)
		}
	}

	return nil
}

// numberText returns false if el isn't a number, or a pointer to one. It's empty for a nil pointer.
func numberText(el any) (string, bool) {
	switch v := el.(type) {
	case int:
		return strconv.Itoa(v), true
	case int8:
		return strconv.Itoa(int(v)), true
	case int16:
		return strconv.Itoa(int(v)), true
	case int32:
		return strconv.Itoa(int(v)), true
	case int64:
		return strconv.FormatInt(v, base10), true
	case uint:
		return strconv.FormatUint(uint64(v), base10), true
	case uint8:
		return strconv.FormatUint(uint64(v), base10), true
	case uint16:
		return strconv.FormatUint(uint64(v), base10), true
	case uint32:
		return strconv.FormatUint(uint64(v), base10), true
	case uint64:
		return strconv.FormatUint(v, base10), true
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, bit32), true
	case float64:
		return strconv.FormatFloat(v, 'f', -1, bit64), true
	case *int:
		return pointerText(v)
	case *int8:
		return pointerText(v)
	case *int16:
		return pointerText(v)
	case *int32:
		return pointerText(v)
	case *int64:
		return pointerText(v)
	case *uint:
		return pointerText(v)
	case *uint8:
		return pointerText(v)
	case *uint16:
		return pointerText(v)
	case *uint32:
		return pointerText(v)
	case *uint64:
		return pointerText(v)
	case *float32:
		return pointerText(v)
	case *float64:
		return pointerText(v)
	}

	return "", false
}

func pointerText[T any](v *T) (string, bool) {
	if v == nil {
		return "", true
	}

	return numberText(*v)
}

// Attribute renders an Attribute to it's HTML string representation
// While it's possible to have HTML attributes without values it simplifies things if we always have a value
func (r *Renderer) Attribute(attrs []Attributer, w io.Writer) error {
	for i := 0; i < len(attrs); i++ {
		attr := attrs[i]
		if attr.IsNoEscapeString() {
			if _, err := fmt.Fprintf(w, ` %s="%s"`, attr.GetName(), attr.GetValue()); err != nil {
				return fmt.Errorf("write: %w", err)
			}
		} else {
			if _, err := fmt.Fprintf(w, ` %s="%s"`, attr.GetName(), html.EscapeString(attr.GetValue())); err != nil {
				return fmt.Errorf("write: %w", err)
			}
		}
	}

	return nil
}

func (r *Renderer) text(text string, w io.Writer) error {
	if text == "" {
		return nil
	}

	if _, err := w.Write([]byte(html.EscapeString(text))); err != nil {
		return fmt.Errorf("write to writer: %w", err)
	}

	return nil
}

func (r *Renderer) tag(tag Tagger, w io.Writer) error {
	if _, err := w.Write([]byte("<" + tag.GetName())); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	if err := r.Attribute(tag.GetAttributes(), w); err != nil {
		return fmt.Errorf("render attributes: %w", err)
	}

	if _, err := w.Write([]byte(">")); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	if tag.IsVoid() {
		return nil
	}

	if err := r.HTML(w, tag.GetNodes()); err != nil {
		return fmt.Errorf("render nodes for: %s: %w", tag.GetName(), err)
	}

	if _, err := w.Write([]byte("</" + tag.GetName() + ">")); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	return nil
}
