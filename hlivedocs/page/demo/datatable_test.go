package demo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	l "github.com/SamHennessy/hlive"
)

func ids(list []*person) []int {
	out := make([]int, len(list))
	for i, p := range list {
		out[i] = p.id
	}

	return out
}

func TestPeople_Filter(t *testing.T) {
	t.Parallel()

	d := newPeople()
	d.setPage(3)
	d.filters["department"] = "Sales"
	d.search = " ADA  example.com "
	d.refresh()

	want := 0
	for _, p := range d.all {
		if p.department == "Sales" && strings.Contains(strings.ToLower(p.name+p.email), "ada") {
			want++
		}
	}

	if len(d.view) != want || want == 0 {
		t.Errorf("want %d, got %d", want, len(d.view))
	}

	if d.page != 0 {
		t.Error("should go back to the first page")
	}

	d.search = "nobody at all"
	d.refresh()

	if len(d.visible()) != 0 || d.pageCount() != 1 {
		t.Errorf("got %d rows and %d pages", len(d.visible()), d.pageCount())
	}
}

func TestPeople_Sort(t *testing.T) {
	t.Parallel()

	d := newPeople()
	original := ids(d.view)

	for _, col := range columns {
		d.sort(col)

		if !slices.IsSortedFunc(d.view, col.compare) {
			t.Error("not ascending:", col.key)
		}

		d.sort(col)

		if !slices.IsSortedFunc(d.view, func(a, b *person) int { return col.compare(b, a) }) {
			t.Error("not descending:", col.key)
		}

		d.sort(col)

		if !slices.Equal(original, ids(d.view)) {
			t.Error("order not restored:", col.key)
		}
	}
}

func TestPeople_Page(t *testing.T) {
	t.Parallel()

	d := newPeople()

	var seen []int
	for page := range d.pageCount() {
		d.setPage(page)
		seen = append(seen, ids(d.visible())...)
	}

	if !slices.Equal(seen, ids(d.all)) {
		t.Error("the pages don't have everyone once")
	}

	d.setPage(1000)

	if d.page != 24 {
		t.Errorf("want the last page, got %d", d.page)
	}

	first := d.visible()[0]
	d.setPageSize(100)

	if !slices.Contains(d.visible(), first) {
		t.Error("lost our place when changing the page size")
	}
}

func TestPeople_RemoveAndUndo(t *testing.T) {
	t.Parallel()

	d := newPeople()
	d.sort(columnByKey("name"))
	d.setPage(24)

	before, view := ids(d.all), ids(d.view)

	remove := map[*person]bool{}
	for _, p := range d.visible() {
		remove[p] = true
	}

	d.remove(remove)

	if len(d.all) != peopleCount-10 || d.page != 23 {
		t.Errorf("got %d people on page %d", len(d.all), d.page)
	}

	d.undoRemove()

	if !slices.Equal(before, ids(d.all)) || !slices.Equal(view, ids(d.view)) {
		t.Error("undo didn't restore everything")
	}

	// The view has changed since, so it has to be made again
	d.remove(remove)
	d.search = "ada"
	d.refresh()
	d.undoRemove()

	if len(d.all) != peopleCount || len(d.view) == peopleCount {
		t.Errorf("got %d people, %d in view", len(d.all), len(d.view))
	}
}

func TestPeople_Add(t *testing.T) {
	t.Parallel()

	d := newPeople()
	d.setPage(5)

	p := &person{name: "New"}
	if err := d.add(p); err != nil {
		t.Fatal(err)
	}

	if d.visible()[0] != p || p.id != peopleCount+1 {
		t.Error("the new person isn't first, or has the wrong ID:", p.id)
	}

	for len(d.all) < maxPeople {
		if err := d.add(&person{}); err != nil {
			t.Fatal(err)
		}
	}

	if d.add(&person{}) == nil {
		t.Error("there's no limit")
	}
}

func TestColumn_Set(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		key, value, want string
		ok               bool
	}{
		{"name", "  Ada  ", "Ada", true},
		{"name", "   ", "", false},
		{"name", strings.Repeat("é", maxValueSize), strings.Repeat("é", maxValueSize), true},
		{"name", strings.Repeat("a", maxValueSize+1), "", false},
		{"email", "ada@example.com", "ada@example.com", true},
		{"email", "Ada <ada@example.com>", "", false},
		{"email", "ada", "", false},
		{"department", "Sales", "Sales", true},
		{"department", "Piracy", "", false},
		{"salary", "$1,234", "1234", true},
		{"salary", "-1", "", false},
		{"salary", "12.5", "", false},
		{"started", "2026-02-28", "2026-02-28", true},
		{"started", "2026-02-30", "", false},
	} {
		p := makePerson(1)
		col := columnByKey(test.key)
		before := *p

		err := col.set(p, test.value)
		if (err == nil) != test.ok {
			t.Errorf("%s %q: %v", test.key, test.value, err)

			continue
		}

		if !test.ok && *p != before {
			t.Errorf("%s %q: changed by an invalid value", test.key, test.value)
		}

		if test.ok && col.get(p) != test.want {
			t.Errorf("%s: want %q, got %q", test.key, test.want, col.get(p))
		}
	}
}

func TestPeople_CSV(t *testing.T) {
	t.Parallel()

	d := &people{view: []*person{{id: 1, name: `=1+1`, email: `a,"b`}}}

	got, err := d.csv(columns[:3])
	if err != nil {
		t.Fatal(err)
	}

	if want := "ID,Name,Email\n1,'=1+1,\"a,\"\"b\"\n"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

// The page is made for the HTML and again for the WebSocket. If they're different then all of it is sent again.
func TestDataTable_SameHTML(t *testing.T) {
	t.Parallel()

	get := func() string {
		w := httptest.NewRecorder()
		DataTable().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/demos/data-table", nil))

		return hashOf(w.Body.String())
	}

	if a, b := get(), get(); a != b || a == "" {
		t.Errorf("the hash changed: %q, %q", a, b)
	}
}

func hashOf(html string) string {
	_, rest, _ := strings.Cut(html, `data-hlive-hash="`)
	hash, _, _ := strings.Cut(rest, `"`)

	return hash
}

// Each visitor has their own data.
func TestDataTable_SessionsAreSeparate(t *testing.T) {
	t.Parallel()

	a, b := newDataTable(), newDataTable()
	a.remove(map[*person]bool{a.people.all[0]: true})

	if len(a.people.all) != peopleCount-1 || len(b.people.all) != peopleCount {
		t.Errorf("got %d and %d people", len(a.people.all), len(b.people.all))
	}
}

func TestDataTable_Connects(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	send := make(chan l.MessageWS, 10)
	done := make(chan error, 1)

	go func() { done <- dataTablePage().ServeWS(ctx, "test", send, make(chan l.MessageWS)) }()

	for {
		select {
		case message := <-send:
			// After v0.5.0 there's nothing to change, as the HTML already has the IDs
			if text := string(message.Message); strings.HasPrefix(text, "d|") || text == "s|ready" {
				return
			}
		case err := <-done:
			t.Fatal("ended before the first render:", err)
		}
	}
}
