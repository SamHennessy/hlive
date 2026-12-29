<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# Data Table Source

The code for the Data Table demo.

[Back to the demo](https://hlive.thefam.uk/demos/data-table)

## The Table

```go
package demo

import (
	"context"
	"encoding/base64"
	"fmt"
	"slices"
	"strconv"

	l "github.com/SamHennessy/hlive"
	. "github.com/SamHennessy/hlive/hhtml"
	"github.com/SamHennessy/hlive/hlivekit"
)

// dataTable is the user interface for people. There's one for each page session, and everything in it is only used by event
// handlers. Those never overlap, so nothing needs a lock.
type dataTable struct {
	people   *people
	selected map[*person]bool
	hidden   map[*column]bool
	// The rows that are on the page now. They're kept while they're visible so that only what changes is sent.
	rows map[*person]*tableRow
	// Nil when nothing is being edited
	editing *cellEdit

	// The parts of the page that change
	head       *l.NodeBox[*l.NodeGroup]
	body       *l.NodeBox[*l.NodeGroup]
	pages      *l.NodeBox[*l.NodeGroup]
	form       *l.NodeBox[*l.NodeGroup]
	download   *l.NodeBox[*l.NodeGroup]
	undo       *l.NodeBox[*l.NodeGroup]
	showing    *l.NodeBox[string]
	message    *l.NodeBox[string]
	allChecked *l.LockBox[string]
	sorted     map[*column]*l.LockBox[string]

	search       *l.Component
	filters      map[string]*l.Component
	clearFilters *l.Component
	deleteMany   *l.Component
	deleteLabel  *l.NodeBox[string]
}

type tableRow struct {
	comp    *l.Component
	checked *l.LockBox[string]
	cells   map[*column]*l.NodeBox[*l.NodeGroup]
}

type cellEdit struct {
	person *person
	col    *column
	input  *l.Component
	err    *l.NodeBox[string]
}

func newDataTable() *dataTable {
	t := &dataTable{
		people:      newPeople(),
		selected:    map[*person]bool{},
		hidden:      map[*column]bool{},
		rows:        map[*person]*tableRow{},
		head:        l.Box(l.G()),
		body:        l.Box(l.G()),
		pages:       l.Box(l.G()),
		form:        l.Box(l.G()),
		download:    l.Box(l.G()),
		undo:        l.Box(l.G()),
		showing:     l.Box(""),
		message:     l.Box(""),
		deleteLabel: l.Box(""),
		allChecked:  l.NewLockBox("false"),
		sorted:      map[*column]*l.LockBox[string]{},
		filters:     map[string]*l.Component{},
	}

	for _, col := range columns {
		t.sorted[col] = l.NewLockBox("none")
	}

	t.initToolbar()
	t.updateHead()
	t.update()

	return t
}

func onClick(f func()) *l.EventBinding {
	return l.On("click", func(context.Context, l.Event) { f() })
}

// view is the whole table, it's only called once.
func (t *dataTable) view() l.Adder {
	sizes := Select(l.Attrs{"id": "page-size", "value": strconv.Itoa(t.people.pageSize)},
		l.On("change", func(_ context.Context, e l.Event) {
			if size, err := strconv.Atoi(e.Value); err == nil && slices.Contains([]int{10, 25, 50, 100}, size) {
				t.people.setPageSize(size)
				t.update()
			}
		}),
		Option(Value("10"), "10"), Option(Value("25"), "25"), Option(Value("50"), "50"), Option(Value("100"), "100"),
	)

	return Div(Class("dt"),
		Div(Class("dt-bar"), t.search, t.filters["department"], t.filters["status"], t.clearFilters),
		Div(Class("dt-bar"),
			Button(Id("add"), "Add person", onClick(t.showForm)),
			t.deleteMany,
			t.columnMenu(),
			Button(Id("export"), "Export CSV", onClick(t.export)),
			t.download,
			Button(Id("reset"), "Reset data", onClick(t.reset)),
		),
		t.form,
		// Always here, as a screen reader only reads out changes to something that it already knows about
		Div(Class("dt-message"), l.Attrs{"role": "status"}, Span(Id("message"), t.message), " ", t.undo),
		Div(Class("dt-scroll"),
			Table(
				l.T("caption", Class("dt-hidden"), "People. Choose a column heading to sort, or a cell to edit it."),
				Thead(t.head),
				Tbody(Id("rows"), t.body),
			),
		),
		Div(Class("dt-bar dt-foot"),
			Span(Id("showing"), t.showing),
			Label("Rows ", sizes),
			Nav(l.Attrs{"aria-label": "Table pages"}, t.pages),
		),
	)
}

func (t *dataTable) initToolbar() {
	t.search = l.C("input", Id("search"), Type("search"), Placeholder("Search"), Autocomplete("off"),
		l.Attrs{"aria-label": "Search", "maxlength": strconv.Itoa(maxValueSize)},
		l.On("input", func(_ context.Context, e l.Event) {
			// The browser could have ignored maxlength
			t.people.search = e.Value[:min(len(e.Value), maxValueSize*4)]
			t.people.refresh()
			t.update()
		}),
	)

	for _, key := range []string{"department", "status"} {
		col := columnByKey(key)

		filter := l.C("select", Id("filter-"+key), l.Attrs{"aria-label": "Filter by " + key},
			l.On("change", func(_ context.Context, e l.Event) {
				t.people.filters[key] = e.Value
				t.people.refresh()
				t.update()
			}),
			Option(Value(""), "Any "+key),
		)
		for _, option := range col.options {
			filter.Add(Option(Value(option), option))
		}

		t.filters[key] = filter
	}

	t.clearFilters = l.C("button", Id("clear"), "Clear filters", l.On("click", func(ctx context.Context, _ l.Event) {
		t.setInput(ctx, t.search, t.people.search, "")
		t.people.search = ""

		for key, filter := range t.filters {
			t.setInput(ctx, filter, t.people.filters[key], "")
			t.people.filters[key] = ""
		}

		t.people.refresh()
		t.update()
	}))

	t.deleteMany = l.C("button", Id("delete-selected"), Class("dt-danger"), t.deleteLabel, onClick(func() {
		t.remove(t.selected)
	}))
}

// setInput changes what's in an input. HLive only sends what's different, and it can't see what the user has typed, so first
// tell it what the browser has.
func (t *dataTable) setInput(ctx context.Context, input *l.Component, from, to string) {
	input.Add(Value(from))
	l.Render(ctx)
	input.Add(Value(to))
}

func (t *dataTable) columnMenu() l.Adder {
	list := Div(Class("dt-menu"))

	for _, col := range columns {
		// Without these there would be nothing to show
		if col.key == "id" || col.key == "name" {
			continue
		}

		list.Add(Label(
			Input(Type("checkbox"), Checked(""), l.On("change", func(_ context.Context, e l.Event) {
				t.hidden[col] = !e.Selected
				t.editing = nil
				// The rows have a different number of cells now
				clear(t.rows)
				t.updateHead()
				t.update()
			})),
			" "+col.label,
		))
	}

	return Details(Id("columns"), Summary("Columns"), list)
}

func (t *dataTable) columns() []*column {
	return slices.DeleteFunc(slices.Clone(columns), func(col *column) bool { return t.hidden[col] })
}

// checkbox isn't an input as the browser stops using the checked attribute once a user has clicked on one, and we need to
// change them for "select all".
func checkbox(label string, checked *l.LockBox[string], f func()) *l.Component {
	return l.C("button", Class("dt-check"), l.Attrs{"role": "checkbox", "aria-label": label},
		l.AttrsLockBox{"aria-checked": checked}, onClick(f))
}

func (t *dataTable) updateHead() {
	row := Tr(l.T("th", Scope("col"), checkbox("Select all on this page", t.allChecked, func() {
		visible := t.people.visible()
		all := t.allSelected(visible)

		for _, p := range visible {
			if all {
				delete(t.selected, p)
			} else {
				t.selected[p] = true
			}
		}

		t.update()
	})))

	for _, col := range t.columns() {
		row.Add(Th(Scope("col"), l.ClassBool{"dt-number": col.numeric}, l.AttrsLockBox{"aria-sort": t.sorted[col]},
			Button(Class("dt-sort"), l.Attrs{"data-column": col.key}, col.label, onClick(func() {
				t.people.sort(col)
				t.update()
			})),
		))
	}

	row.Add(Th(Scope("col"), Span(Class("dt-hidden"), "Actions")))
	t.head.Set(l.G(row))
}

func (t *dataTable) allSelected(list []*person) bool {
	return len(list) != 0 && !slices.ContainsFunc(list, func(p *person) bool { return !t.selected[p] })
}

func isTrue(b bool) string { return strconv.FormatBool(b) }

func setDisabled(comp *l.Component, disabled bool) {
	if disabled {
		comp.Add(Disabled(""))
	} else {
		comp.Add(l.AttrsOff{"disabled"})
	}
}

// update makes the page match the data. HLive works out what's different, so it doesn't matter what the change was.
func (t *dataTable) update() {
	visible := t.people.visible()

	// Only keep the rows we can see
	rows := make(map[*person]*tableRow, len(visible))
	group := l.G()

	for _, p := range visible {
		row := t.rows[p]
		if row == nil {
			row = t.newRow(p)
		}

		row.checked.Set(isTrue(t.selected[p]))
		rows[p] = row
		group.Add(row.comp)
	}

	t.rows = rows

	if len(visible) == 0 {
		group.Add(Tr(Td(Class("dt-empty"), Colspan(strconv.Itoa(len(t.columns())+2)), "Nobody matches. Try a different search.")))
	}

	t.body.Set(group)

	if t.editing != nil && rows[t.editing.person] == nil {
		t.editing = nil
	}

	for _, col := range columns {
		switch {
		case t.people.sortBy != col:
			t.sorted[col].Set("none")
		case t.people.descending:
			t.sorted[col].Set("descending")
		default:
			t.sorted[col].Set("ascending")
		}
	}

	t.allChecked.Set(isTrue(t.allSelected(visible)))
	setDisabled(t.clearFilters, !t.people.filtered())
	setDisabled(t.deleteMany, len(t.selected) == 0)
	t.deleteLabel.Set(fmt.Sprintf("Delete selected (%d)", len(t.selected)))

	// It would be out of date
	t.download.Set(l.G())

	if t.people.undo == nil {
		t.undo.Set(l.G())
	}

	t.updatePages(len(visible))
}

func (t *dataTable) updatePages(visible int) {
	first := t.people.page * t.people.pageSize

	showing := fmt.Sprintf("%d–%d of %d", min(first+1, len(t.people.view)), first+visible, len(t.people.view))
	if t.people.filtered() {
		showing += fmt.Sprintf(" (from %d)", len(t.people.all))
	}

	t.showing.Set(showing)

	button := func(label, name string, page int, disabled bool) *l.Component {
		comp := l.C("button", l.Attrs{"aria-label": name}, label, onClick(func() {
			t.people.setPage(page)
			t.update()
		}))
		setDisabled(comp, disabled)

		return comp
	}

	page, last := t.people.page, t.people.pageCount()-1

	group := l.G(
		button("«", "First page", 0, page == 0),
		button("‹", "Previous page", page-1, page == 0),
	)

	// Always the same number of buttons, so that they don't move while the user is clicking on them
	start := max(0, min(page-2, last-4))
	for i := start; i <= min(start+4, last); i++ {
		number := strconv.Itoa(i + 1)

		comp := button(number, "Page "+number, i, false)
		if i == page {
			comp.Add(l.Attrs{"aria-current": "page"})
		}

		group.Add(comp)
	}

	group.Add(
		button("›", "Next page", page+1, page == last),
		button("»", "Last page", last, page == last),
	)

	t.pages.Set(group)
}

func (t *dataTable) newRow(p *person) *tableRow {
	row := &tableRow{
		checked: l.NewLockBox("false"),
		cells:   map[*column]*l.NodeBox[*l.NodeGroup]{},
	}

	row.comp = l.C("tr", l.Attrs{"data-id": strconv.Itoa(p.id)},
		Td(checkbox("Select "+p.name, row.checked, func() {
			if t.selected[p] {
				delete(t.selected, p)
			} else {
				t.selected[p] = true
			}

			t.update()
		})),
	)

	for _, col := range t.columns() {
		cell := l.Box(l.G())
		row.cells[col] = cell
		row.comp.Add(Td(l.ClassBool{"dt-number": col.numeric}, l.Attrs{"data-column": col.key}, cell))
		t.showCell(row, p, col, false)
	}

	row.comp.Add(Td(Button(Class("dt-danger dt-delete"), "✕", TitleAttr("Delete"), l.Attrs{"aria-label": fmt.Sprintf("Delete person %d", p.id)},
		onClick(func() { t.remove(map[*person]bool{p: true}) }))))

	return row
}

// showCell shows the value, the user can click on it to edit it.
func (t *dataTable) showCell(row *tableRow, p *person, col *column, focus bool) {
	if col.set == nil {
		row.cells[col].Set(l.G(col.show(p)))

		return
	}

	value := l.C("button", Class("dt-cell"), TitleAttr("Edit"), Span(col.show(p)), onClick(func() { t.edit(p, col) }))
	if col.key == "status" {
		value.Add(l.Attrs{"data-status": p.status})
	}

	if focus {
		focusOnce(value)
	}

	row.cells[col].Set(l.G(value))
}

// focusOnce gives a component focus when it's added to the page. It would get it again after every change if we didn't remove it.
func focusOnce(comp *l.Component) {
	comp.Add(hlivekit.Focus(), l.OnOnce("focus", func(ctx context.Context, _ l.Event) {
		hlivekit.FocusRemove(comp)
		l.Render(ctx)
	}))
}

func (t *dataTable) edit(p *person, col *column) {
	row := t.rows[p]
	// It could have been removed while the click was on its way to us
	if row == nil || row.cells[col] == nil {
		return
	}

	t.stopEdit(false)

	input := newInput(col, col.get(p))
	// Nothing changes while they're typing
	input.AutoRender = false

	edit := &cellEdit{person: p, col: col, input: input, err: l.Box("")}
	t.editing = edit

	input.Add(
		l.Attrs{"aria-label": col.label},
		l.On("keydown", func(ctx context.Context, e l.Event) {
			switch e.Key {
			case "Enter":
				t.save(ctx, edit, e.Value, true)
			case "Escape":
				if t.editing == edit {
					t.stopEdit(true)
					l.Render(ctx)
				}
			}
		}),
		// Clicking somewhere else, or using tab, also saves
		l.On("blur", func(ctx context.Context, e l.Event) { t.save(ctx, edit, e.Value, false) }),
	)

	if col.options != nil {
		input.Add(l.On("change", func(ctx context.Context, e l.Event) { t.save(ctx, edit, e.Value, true) }))
	}

	focusOnce(input)
	row.cells[col].Set(l.G(Div(Class("dt-edit"), input, Span(Class("dt-error"), l.Attrs{"role": "alert"}, edit.err))))
}

func newInput(col *column, value string) *l.Component {
	if col.options == nil {
		return l.C("input", Type("text"), Value(value), Autocomplete("off"), Maxlength(strconv.Itoa(maxValueSize)))
	}

	input := l.C("select")

	for _, option := range col.options {
		tag := l.T("option", Value(option), option)
		if option == value {
			tag.Add(Selected(""))
		}

		input.Add(tag)
	}

	return input
}

func (t *dataTable) save(ctx context.Context, edit *cellEdit, value string, focus bool) {
	// Pressing enter removes the input, and then we also get a blur event for it
	if t.editing != edit {
		return
	}

	defer l.Render(ctx)

	before := edit.col.show(edit.person)

	if err := edit.col.set(edit.person, value); err != nil {
		edit.err.Set("Please " + err.Error())
		edit.input.Add(l.Attrs{"aria-invalid": "true"})

		return
	}

	t.stopEdit(focus)

	if after := edit.col.show(edit.person); after != before {
		t.message.Set(fmt.Sprintf("%s changed from %s to %s.", edit.col.label, before, after))
		t.download.Set(l.G())
	}
}

// stopEdit shows the value again, without saving.
func (t *dataTable) stopEdit(focus bool) {
	edit := t.editing
	if edit == nil {
		return
	}

	t.editing = nil

	if row := t.rows[edit.person]; row != nil && row.cells[edit.col] != nil {
		t.showCell(row, edit.person, edit.col, focus)
	}
}

func (t *dataTable) remove(remove map[*person]bool) {
	if len(remove) == 0 {
		return
	}

	if len(remove) == 1 {
		for p := range remove {
			t.message.Set("Deleted " + p.name + ".")
		}
	} else {
		t.message.Set(fmt.Sprintf("Deleted %d people.", len(remove)))
	}

	t.people.remove(remove)

	// This could be the same map that we were given, so do it last
	for p := range remove {
		delete(t.selected, p)
	}

	t.undo.Set(l.G(Button(Id("undo"), "Undo", onClick(func() {
		t.people.undoRemove()
		t.message.Set("Put back what was deleted.")
		t.update()
	}))))
	t.update()
}

func (t *dataTable) showForm() {
	values := map[*column]string{}
	formError := l.Box("")
	fields := Div(Class("dt-fields"))
	isFirst := true

	for _, col := range columns {
		if col.set == nil {
			continue
		}

		value := ""
		if col.options != nil {
			value = col.options[0]
		}

		values[col] = value

		input := newInput(col, value)
		// There's nothing to show until the form is submitted
		input.AutoRender = false
		input.Add(l.Attrs{"name": col.key}, l.On("input", func(_ context.Context, e l.Event) { values[col] = e.Value }))

		if isFirst {
			focusOnce(input)

			isFirst = false
		}

		fields.Add(Label(col.label, input))
	}

	t.form.Set(l.G(Form(Id("add-form"), Class("dt-form"), l.PreventDefault(),
		l.On("submit", func(context.Context, l.Event) {
			p := &person{}

			for _, col := range columns {
				if col.set == nil {
					continue
				}

				if err := col.set(p, values[col]); err != nil {
					formError.Set(col.label + ": please " + err.Error())

					return
				}
			}

			if err := t.people.add(p); err != nil {
				formError.Set("Sorry, " + err.Error())

				return
			}

			t.form.Set(l.G())
			t.message.Set("Added " + p.name + ".")
			t.update()
		}),
		fields,
		Div(Class("dt-error"), l.Attrs{"role": "alert"}, formError),
		Div(Class("dt-bar"),
			Button(Type("submit"), Class("dt-primary"), "Save"),
			// Without the type it would submit the form
			Button(Type("button"), "Cancel", onClick(func() { t.form.Set(l.G()) })),
		),
	)))
}

func (t *dataTable) export() {
	data, err := t.people.csv(t.columns())
	if err != nil {
		t.message.Set("Sorry, the export failed.")

		return
	}

	t.download.Set(l.G(A(Id("download"), Download("people.csv"),
		Href("data:text/csv;charset=utf-8;base64,"+base64.StdEncoding.EncodeToString([]byte(data))),
		fmt.Sprintf("Download people.csv (%d rows)", len(t.people.view)),
	)))
}

// reset starts again with the original data, but keeps what the user is looking at.
func (t *dataTable) reset() {
	fresh := newPeople()
	t.people.all, t.people.lastID, t.people.undo = fresh.all, fresh.lastID, nil
	t.people.refresh()

	clear(t.selected)

	t.editing = nil
	t.message.Set("The data has been reset.")
	t.update()
}
```

## The Data

```go
package demo

import (
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	peopleCount = 250
	// This is a public demo, so limit how much memory a visitor can use
	maxPeople    = 500
	maxValueSize = 100
)

type person struct {
	id         int
	name       string
	email      string
	department string
	status     string
	salary     int
	started    string
}

// column is everything that the table needs to know about a property of a person.
type column struct {
	key   string
	label string
	// The only values that can be used, if there's a limited set
	options []string
	numeric bool
	compare func(a, b *person) int
	// The value to edit
	get func(p *person) string
	// Checks the value before setting it, nil if it can't be changed
	set func(p *person, value string) error
}

// show is the value for people to read.
func (c *column) show(p *person) string {
	if c.key == "salary" {
		return "$" + withCommas(p.salary)
	}

	return c.get(p)
}

var (
	departments = []string{"Design", "Engineering", "Finance", "Marketing", "Sales", "Support"}
	statuses    = []string{"Active", "Invited", "Suspended"}
)

var columns = []*column{
	{
		key: "id", label: "ID", numeric: true,
		compare: func(a, b *person) int { return cmp.Compare(a.id, b.id) },
		get:     func(p *person) string { return strconv.Itoa(p.id) },
	},
	textColumn("name", "Name", nil, func(p *person) *string { return &p.name }, func(value string) error {
		if value == "" {
			return errors.New("enter a name")
		}

		return nil
	}),
	textColumn("email", "Email", nil, func(p *person) *string { return &p.email }, func(value string) error {
		if address, err := mail.ParseAddress(value); err != nil || address.Address != value {
			return errors.New("enter an email address, like ada@example.com")
		}

		return nil
	}),
	textColumn("department", "Department", departments, func(p *person) *string { return &p.department }, nil),
	textColumn("status", "Status", statuses, func(p *person) *string { return &p.status }, nil),
	{
		key: "salary", label: "Salary", numeric: true,
		compare: func(a, b *person) int { return cmp.Compare(a.salary, b.salary) },
		get:     func(p *person) string { return strconv.Itoa(p.salary) },
		set: func(p *person, value string) error {
			salary, err := strconv.Atoi(strings.NewReplacer(",", "", "$", "", " ", "").Replace(value))
			if err != nil || salary < 0 || salary > 10_000_000 {
				return errors.New("enter a whole number from 0 to 10,000,000")
			}

			p.salary = salary

			return nil
		},
	},
	textColumn("started", "Started", nil, func(p *person) *string { return &p.started }, func(value string) error {
		if _, err := time.Parse(time.DateOnly, value); err != nil {
			return errors.New("enter a date, like 2026-01-31")
		}

		return nil
	}),
}

func textColumn(
	key, label string, options []string, field func(p *person) *string, check func(value string) error,
) *column {
	return &column{
		key: key, label: label, options: options,
		compare: func(a, b *person) int {
			return cmp.Compare(strings.ToLower(*field(a)), strings.ToLower(*field(b)))
		},
		get: func(p *person) string { return *field(p) },
		set: func(p *person, value string) error {
			value = strings.TrimSpace(value)

			// Never trust the browser, someone can send anything
			if utf8.RuneCountInString(value) > maxValueSize {
				return fmt.Errorf("enter no more than %d characters", maxValueSize)
			}

			if options != nil && !slices.Contains(options, value) {
				return errors.New("choose one from the list")
			}

			if check != nil {
				if err := check(value); err != nil {
					return err
				}
			}

			*field(p) = value

			return nil
		},
	}
}

func columnByKey(key string) *column {
	return columns[slices.IndexFunc(columns, func(c *column) bool { return c.key == key })]
}

// people is the data, and what part of it the user wants to see. Each visitor has their own.
type people struct {
	all []*person
	// What's left after searching and filtering, in the order it's shown
	view []*person

	search  string
	filters map[string]string
	// Nil when it's not sorted
	sortBy     *column
	descending bool
	page       int
	pageSize   int

	lastID int
	// What to go back to after a delete
	undo *peopleUndo
}

type peopleUndo struct {
	all, view []*person
}

func newPeople() *people {
	d := &people{filters: map[string]string{}, pageSize: 10}

	for d.lastID < peopleCount {
		d.lastID++
		d.all = append(d.all, makePerson(d.lastID))
	}

	d.refresh()

	return d
}

// refresh searches, filters, and sorts. Only call it when one of those changes. If we also did it after an edit then the row
// could move, or disappear, while the user is working on it.
func (d *people) refresh() {
	d.page = 0
	// Going back to an old view would be wrong
	if d.undo != nil {
		d.undo.view = nil
	}

	words := strings.Fields(strings.ToLower(d.search))
	d.view = nil

	for _, p := range d.all {
		if d.matches(p, words) {
			d.view = append(d.view, p)
		}
	}

	if d.sortBy == nil {
		return
	}

	// Stable, so that rows with the same value stay in the order they were added
	slices.SortStableFunc(d.view, func(a, b *person) int {
		if d.descending {
			return d.sortBy.compare(b, a)
		}

		return d.sortBy.compare(a, b)
	})
}

func (d *people) matches(p *person, words []string) bool {
	for key, value := range d.filters {
		if value != "" && columnByKey(key).get(p) != value {
			return false
		}
	}

	text := strings.ToLower(strings.Join([]string{p.name, p.email, p.department, p.status, p.started}, "\n"))

	for _, word := range words {
		if !strings.Contains(text, word) {
			return false
		}
	}

	return true
}

// sort goes from ascending, to descending, to not sorted.
func (d *people) sort(col *column) {
	switch {
	case d.sortBy != col:
		d.sortBy, d.descending = col, false
	case !d.descending:
		d.descending = true
	default:
		d.sortBy, d.descending = nil, false
	}

	d.refresh()
}

func (d *people) filtered() bool {
	for _, value := range d.filters {
		if value != "" {
			return true
		}
	}

	return d.search != ""
}

func (d *people) pageCount() int {
	return max(1, (len(d.view)+d.pageSize-1)/d.pageSize)
}

func (d *people) setPage(page int) {
	d.page = min(max(page, 0), d.pageCount()-1)
}

// setPageSize keeps the first row on the page.
func (d *people) setPageSize(size int) {
	first := d.page * d.pageSize
	d.pageSize = size
	d.setPage(first / size)
}

func (d *people) visible() []*person {
	start := min(d.page*d.pageSize, len(d.view))

	return d.view[start:min(start+d.pageSize, len(d.view))]
}

// add puts the new person first, even if they don't match the filters, so that the user can see it worked.
func (d *people) add(p *person) error {
	if len(d.all) >= maxPeople {
		return fmt.Errorf("this demo is limited to %d people, delete some first", maxPeople)
	}

	d.lastID++
	p.id = d.lastID
	d.all = append(d.all, p)
	d.view = slices.Insert(slices.Clone(d.view), 0, p)
	d.page = 0
	d.undo = nil

	return nil
}

func (d *people) remove(remove map[*person]bool) {
	removed := func(p *person) bool { return remove[p] }

	d.undo = &peopleUndo{all: d.all, view: d.view}
	d.all = slices.DeleteFunc(slices.Clone(d.all), removed)
	d.view = slices.DeleteFunc(slices.Clone(d.view), removed)
	d.setPage(d.page)
}

func (d *people) undoRemove() {
	if d.undo == nil {
		return
	}

	undo := d.undo
	d.all, d.undo = undo.all, nil

	if undo.view == nil {
		d.refresh()

		return
	}

	d.view = undo.view
}

// csv has everything in the view, not only the page that's showing.
func (d *people) csv(cols []*column) (string, error) {
	var out strings.Builder

	w := csv.NewWriter(&out)

	row := make([]string, len(cols))
	for i, col := range cols {
		row[i] = col.label
	}

	if err := w.Write(row); err != nil {
		return "", err
	}

	for _, p := range d.view {
		for i, col := range cols {
			row[i] = col.get(p)
			// Stop a spreadsheet from running it as a formula
			if row[i] != "" && strings.ContainsRune("=+-@", rune(row[i][0])) {
				row[i] = "'" + row[i]
			}
		}

		if err := w.Write(row); err != nil {
			return "", err
		}
	}

	w.Flush()

	return out.String(), w.Error()
}

// makePerson always makes the same person for an ID. The page is made twice, for the HTML and the WebSocket, and those need to
// match.
func makePerson(id int) *person {
	first := []string{
		"Ada", "Alan", "Barbara", "Claude", "Donald", "Edsger", "Frances", "Grace", "Hedy", "John", "Katherine", "Ken", "Linus",
		"Margaret", "Niklaus", "Radia", "Rob", "Sophie", "Tim",
	}
	last := []string{
		"Allen", "Berners", "Dijkstra", "Hamilton", "Hopper", "Johnson", "Kernighan", "Knuth", "Lamarr", "Liskov", "Lovelace",
		"Perlman", "Pike", "Ritchie", "Shannon", "Thompson", "Turing", "Wilson", "Wirth",
	}

	// Mixes up the numbers, so that there's no pattern to see
	mix := func(salt, size int) int { return (id*7919 + salt*id*id*31 + salt*104729) % 10007 % size }

	p := &person{
		id:         id,
		name:       first[mix(1, len(first))] + " " + last[mix(2, len(last))],
		department: departments[mix(3, len(departments))],
		// Most people are active
		status:  statuses[max(0, mix(4, 8)-5)],
		salary:  40_000 + mix(5, 240)*500,
		started: time.Date(2015, 1, 1+mix(6, 4000), 0, 0, 0, 0, time.UTC).Format(time.DateOnly),
	}
	p.email = strings.ToLower(strings.ReplaceAll(p.name, " ", ".")) + strconv.Itoa(id) + "@example.com"

	return p
}

func withCommas(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}

	return s
}
```
