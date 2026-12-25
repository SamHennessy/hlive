package hlive

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/vmihailenco/msgpack/v5"
)

var errTagStyles = errors.New("invalid tag styles")

// GetTagger is for a value that isn't a Tagger but can give you one.
type GetTagger interface {
	GetTagger() Tagger
}

// Tagger represents a static HTML tag.
type Tagger interface {
	// GetName returns a tag's name. For example <hr>'s name is hr.
	GetName() string
	// GetAttributes returns all attributes for this tag.
	GetAttributes() []Attributer
	// GetNodes returns this tags children nodes, to be rendered inside this tag.
	GetNodes() *NodeGroup
	// IsVoid indicates if this has a closing tag or not. Void tags don't have a closing tag.
	IsVoid() bool
	// IsNil returns true if pointer is nil.
	//
	// It's easy to create something like `var t *Tag` but forget to give it a value.
	// This allows us to not have panics in that case.
	IsNil() bool
}

// UniqueTagger is a Tagger that can be uniquely identified in a DOM Tree.
type UniqueTagger interface {
	Tagger
	// GetID will return a unique id
	GetID() string
	// SetID Components will be assigned a unique id
	SetID(id string)
}

// Adder interface for inputting elements to Tagger type values.
type Adder interface {
	// Add elements to a Tagger
	Add(elements ...any)
}

// UniqueAdder is an Adder that can be uniquely identified in a DOM Tree.
type UniqueAdder interface {
	Adder
	// GetID will return a unique id
	GetID() string
}

// Tag is the default HTML tag implementation.
//
// Use T or NewTag to create a value.
type Tag struct {
	name        string
	void        bool
	attributes  []Attributer
	nodes       *NodeGroup
	cssExists   map[string]bool
	cssOrder    []string
	styleValues map[string]*LockBox[string]
	styleOrder  []string
	mu          sync.RWMutex
}

func (t *Tag) MarshalMsgpack() ([]byte, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	attrs := make([]*Attribute, len(t.attributes))
	for i := range t.attributes {
		attrs[i], _ = t.attributes[i].(*Attribute)
	}

	// In the same order as styleOrder
	styleValues := make([]string, len(t.styleOrder))
	for i := range t.styleOrder {
		if value := t.styleValues[t.styleOrder[i]]; value != nil {
			styleValues[i] = value.Get()
		}
	}

	return msgpack.Marshal([8]any{ //nolint:wrapcheck
		t.name,
		t.void,
		attrs,
		t.nodes,
		nil, // Was cssExists, that comes from cssOrder. Keep the position, there could be older values in a cache.
		t.cssOrder,
		styleValues,
		t.styleOrder,
	})
}

func (t *Tag) UnmarshalMsgpack(b []byte) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	var values [8]any
	err := msgpack.Unmarshal(b, &values)
	if err != nil {
		return fmt.Errorf("msgpack.Unmarshal: %w", err)
	}

	t.name, _ = values[0].(string)
	t.void, _ = values[1].(bool)

	attributes, _ := values[2].([]any)
	for _, val := range attributes {
		attribute, _ := val.(Attributer)
		t.attributes = append(t.attributes, attribute)
	}

	t.nodes, _ = values[3].(*NodeGroup)

	if t.cssExists == nil {
		t.cssExists = map[string]bool{}
	}

	if t.styleValues == nil {
		t.styleValues = map[string]*LockBox[string]{}
	}

	t.cssOrder = anyToStrings(values[5])
	for i := range t.cssOrder {
		t.cssExists[t.cssOrder[i]] = true
	}

	styles := anyToStrings(values[6])
	t.styleOrder = anyToStrings(values[7])

	if len(styles) != len(t.styleOrder) {
		return fmt.Errorf("%w: %d style names, and %d values", errTagStyles, len(t.styleOrder), len(styles))
	}

	for i := range styles {
		t.styleValues[t.styleOrder[i]] = NewLockBox(styles[i])
	}

	return nil
}

// anyToStrings is for a decoded list, msgpack doesn't know that it only had strings.
func anyToStrings(value any) []string {
	list, _ := value.([]any)
	if len(list) == 0 {
		return nil
	}

	values := make([]string, len(list))
	for i := range list {
		values[i], _ = list[i].(string)
	}

	return values
}

// T is a shortcut for NewTag.
//
// NewTag creates a new Tag value.
func T(name string, elements ...any) *Tag {
	return NewTag(name, elements...)
}

// NewTag creates a new Tag value.
func NewTag(name string, elements ...any) *Tag {
	name = strings.ToLower(name)

	t := &Tag{
		name:  name,
		void:  isVoidName(name),
		nodes: &NodeGroup{},
	}

	addElementToTag(t, elements)

	return t
}

func isVoidName(name string) bool {
	switch name {
	case "area", "base", "br", "col", "command", "embed", "hr", "img", "input", "keygen", "link", "meta", "param",
		"source", "track", "wbr":
		return true
	}

	return false
}

// IsNil returns true if pointer is nil
func (t *Tag) IsNil() bool {
	return t == nil
}

// SetName sets the tag name, e.g. for a `<div>` it's the `div` part.
func (t *Tag) SetName(name string) {
	t.mu.Lock()
	t.name = name
	t.mu.Unlock()
}

// GetName get the tag name.
func (t *Tag) GetName() string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.name
}

// IsVoid indicates if this is a void type tag, e.g. `<hr>`.
func (t *Tag) IsVoid() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.void
}

// SetVoid sets the tag to be a void type tag e.g. `<hr>`.
func (t *Tag) SetVoid(void bool) {
	t.mu.Lock()
	t.void = void
	t.mu.Unlock()
}

// GetAttributes returns a list of Attributer values that this tag has.
//
// Any Class, Style values are returned here as Attribute values.
func (t *Tag) GetAttributes() []Attributer {
	t.mu.RLock()
	defer t.mu.RUnlock()

	// Copy the slice
	attrs := append([]Attributer{}, t.attributes...)

	if len(t.cssOrder) != 0 {
		val := strings.Join(t.cssOrder, " ")
		attrs = append(attrs, NewAttribute("class", val))
	}

	if len(t.styleOrder) != 0 {
		// Enough for most, "background-color:white;" for example
		const sizeGuess = 24

		var value strings.Builder

		value.Grow(len(t.styleOrder) * sizeGuess)

		for i := range t.styleOrder {
			name := t.styleOrder[i]
			if t.styleValues[name] == nil {
				continue
			}

			value.WriteString(name)
			value.WriteByte(':')
			value.WriteString(t.styleValues[name].Get())
			value.WriteByte(';')
		}

		attrs = append(attrs, NewAttribute("style", value.String()))
	}

	return attrs
}

// GetAttribute returns an Attributer value by its name.
//
// This includes attribute values related to Class, and Style. If an Attributer of the passed name has not been set `nil`
// it's returned.
func (t *Tag) GetAttribute(name string) Attributer {
	attrs := t.GetAttributes()
	for i := range attrs {
		if attrs[i].GetName() == name {
			return attrs[i]
		}
	}

	return nil
}

// GetAttributeValue returns a value for a given Attributer name.
//
// If an attribute has not yet been set, then an empty string is returned.
func (t *Tag) GetAttributeValue(name string) string {
	a := t.GetAttribute(name)
	if a == nil {
		return ""
	}

	return a.GetValue()
}

// Add zero or more elements to this Tag.
func (t *Tag) Add(element ...any) {
	if t.IsNil() {
		return
	}

	t.mu.Lock()
	addElementToTag(t, element)
	t.mu.Unlock()
}

// GetNodes returns a NodeGroup with any child Nodes that have been added to this Node.
func (t *Tag) GetNodes() *NodeGroup {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return &NodeGroup{group: t.nodes.Get()}
}

// AddAttributes will add zero or more attributes types (Attributer, Attribute, Attrs, Style, ClassBool).
//
// Adding an attribute with the same name will override an existing attribute.
func (t *Tag) AddAttributes(attrs ...any) {
	if t.IsNil() {
		return
	}

	t.mu.Lock()
	t.addAttributes(attrs...)
	t.mu.Unlock()
}

func (t *Tag) addAttributes(attrs ...any) {
	newAttributes := anyToAttributes(attrs...)
	for i := range newAttributes {
		hit := false
		// Replace existing attribute?
		for j := 0; j < len(t.attributes); j++ {
			if t.attributes[j].GetName() == newAttributes[i].GetName() {
				hit = true

				t.attributes[j] = newAttributes[i]
			}
		}

		if !hit {
			t.attributes = append(t.attributes, newAttributes[i])
		}
	}
}

func (t *Tag) RemoveAttributes(names ...string) {
	if t.IsNil() {
		return
	}

	t.mu.Lock()
	t.removeAttributes(names...)
	t.mu.Unlock()
}

// RemoveAttributes remove zero or more Attributer value by their name.
func (t *Tag) removeAttributes(names ...string) {
	var newAttrs []Attributer

	for j := range t.attributes {
		attr := t.attributes[j]
		hit := false

		for i := range names {
			if strings.ToLower(names[i]) == attr.GetName() {
				hit = true

				break
			}
		}

		if !hit {
			newAttrs = append(newAttrs, attr)
		}
	}

	t.attributes = newAttrs
}

func addNodes[T any](group *NodeGroup, nodes []T) {
	group.mu.Lock()
	defer group.mu.Unlock()

	for i := range nodes {
		group.group = append(group.group, nodes[i])
	}
}

// addClasses turns each class in the list on or off.
func addClasses(t *Tag, list string, enable bool) {
	classes := strings.Split(list, " ")
	for i := range classes {
		if classes[i] == "" {
			continue
		}

		addCSS(t, ClassBool{classes[i]: enable})
	}
}

func addElementToTag(t *Tag, v any) {
	switch v := v.(type) {
	// Common error
	case *EventBinding:
		LoggerDev.Error(
			"You've added an event binding to a Tag. You can only add these to a Component. "+
				"You can fix this by replacing l.T(\"div\"...) with l.C(\"div\"...)."+
				"You can also turn any Tag into a Component by using the Wrap function.",
			"callers", CallerStackStr())

		return
	// Groups
	case []any:
		for i := range v {
			addElementToTag(t, v[i])
		}
	case []*Component:
		addNodes(t.nodes, v)
	case []*Tag:
		addNodes(t.nodes, v)
	case []Componenter:
		addNodes(t.nodes, v)
	case []Tagger:
		addNodes(t.nodes, v)
	case []UniqueTagger:
		addNodes(t.nodes, v)
	case *NodeGroup:
		t.nodes.Add(v)
	case *ElementGroup:
		list := v.elements()
		for i := range list {
			addElementToTag(t, list[i])
		}
	// Attributes
	case AttrsOff:
		t.removeAttributes(v...)
	case Attrs, AttrsLockBox, *Attribute, Attributer, []Attributer, []*Attribute:
		t.addAttributes(v)
	// Singles
	case nil:
		return
	case Class:
		addClasses(t, string(v), true)
	case ClassOff:
		addClasses(t, string(v), false)
	case ClassList:
		for i := range v {
			addCSS(t, ClassBool{v[i]: true})
		}
	case ClassListOff:
		for i := range v {
			addCSS(t, ClassBool{v[i]: false})
		}
	case ClassBool:
		addCSS(t, v)
	case Style:
		addStyle(t, v)
	case StyleLockBox:
		addStyleLockBox(t, v)
	case StyleOff:
		removeStyle(t, v)
	case GetTagger:
		t.nodes.Add(v.GetTagger())
	default:
		t.nodes.Add(v)
	}
}

func addStyle(t *Tag, styleMap Style) {
	if t.styleValues == nil {
		t.styleValues = map[string]*LockBox[string]{}
	}

	for name, value := range styleMap {
		if lockBox, exists := t.styleValues[name]; exists {
			lockBox.Set(value)
		} else {
			t.styleValues[name] = NewLockBox(value)
			t.styleOrder = append(t.styleOrder, name)
		}
	}
}

func addStyleLockBox(t *Tag, styleMap StyleLockBox) {
	if t.styleValues == nil {
		t.styleValues = map[string]*LockBox[string]{}
	}

	for name, value := range styleMap {
		if _, exists := t.styleValues[name]; exists {
			t.styleValues[name] = value
		} else {
			t.styleValues[name] = value
			t.styleOrder = append(t.styleOrder, name)
		}
	}
}

func removeStyle(t *Tag, offList StyleOff) {
	for i := range offList {
		delete(t.styleValues, offList[i])
	}

	var newOrder []string
	for i := range t.styleOrder {
		if _, exist := t.styleValues[t.styleOrder[i]]; exist {
			newOrder = append(newOrder, t.styleOrder[i])
		}
	}

	t.styleOrder = newOrder
}

// This does allow duplicates in the same hlive.ClassBool element.
func addCSS(t *Tag, v ClassBool) {
	if t.cssExists == nil {
		t.cssExists = map[string]bool{}
	}

	// Update the map
	for class, enable := range v {
		if enable {
			if !t.cssExists[class] {
				t.cssExists[class] = true
				t.cssOrder = append(t.cssOrder, class)
			}
		} else {
			delete(t.cssExists, class)
		}
	}

	// Update the order
	// Loop over order and remove all that no longer exists
	var newOrder []string

	for i := range t.cssOrder {
		if t.cssExists[t.cssOrder[i]] {
			newOrder = append(newOrder, t.cssOrder[i])
		}
	}

	t.cssOrder = newOrder
}
