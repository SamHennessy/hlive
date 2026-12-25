package hlivetest

import (
	"testing"

	"github.com/go-test/deep"
	"github.com/playwright-community/playwright-go"
)

func FatalOnErr(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

func Click(t *testing.T, pwpage playwright.Page, selector string) {
	t.Helper()

	FatalOnErr(t, pwpage.Locator(selector).First().Click())
}

func ClickAndWait(t *testing.T, pwpage playwright.Page, selector string) {
	t.Helper()

	done := AckWatcher(t, pwpage, selector)

	Click(t, pwpage, selector)

	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TextContent(t *testing.T, pwpage playwright.Page, selector string) string {
	t.Helper()

	text, err := pwpage.Locator(selector).First().TextContent()

	FatalOnErr(t, err)

	return text
}

func GetAttribute(t *testing.T, pwpage playwright.Page, selector string, attribute string) string {
	t.Helper()

	el := pwpage.Locator(selector).First()

	// It would wait for one to be added
	count, err := el.Count()
	FatalOnErr(t, err)

	if count == 0 {
		t.Fatalf("element not found for selector: %s", selector)
	}

	val, err := el.GetAttribute(attribute)
	FatalOnErr(t, err)

	return val
}

func GetID(t *testing.T, pwpage playwright.Page, selector string) string {
	t.Helper()

	return GetAttribute(t, pwpage, selector, "id")
}

func Diff(t *testing.T, want any, got any) {
	t.Helper()

	if diff := deep.Equal(want, got); diff != nil {
		t.Error(diff)
	}
}

func DiffFatal(t *testing.T, want any, got any) {
	t.Helper()

	if diff := deep.Equal(want, got); diff != nil {
		t.Fatal(diff)
	}
}

func Title(t *testing.T, pwpage playwright.Page) string {
	t.Helper()

	title, err := pwpage.Title()
	FatalOnErr(t, err)

	return title
}
