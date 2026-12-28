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
