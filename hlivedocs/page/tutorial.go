package page

import (
	l "github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hhtml"
)

func Tutorial() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Quick Start Tutorial", "Quick Start Tutorial", "/tutorial",
		hhtml.Div(hhtml.Class("page-header"),
			hhtml.H1(hhtml.Class("page-title"), "Quick Start Tutorial"),
			hhtml.P(hhtml.Class("page-subtitle"), "Build your first HLive page in two steps: a static page, then an interactive one."),
		),

		hhtml.Section(hhtml.Class("content-section"), hhtml.Id("step-1-static-page"),
			hhtml.H2("Step 1: Static Page"),
			hhtml.P(
				"Before you start, make sure you've installed HLive in your module. See the ",
				hhtml.A(hhtml.Href("/#installation"), "Installation"),
				" section if you haven't yet.",
			),
			hhtml.P("Import HLive using the optional alias ", hhtml.Code(hhtml.Class("inline-code"), "l"), ":"),
			highlightBlock("go", "package main\n\nimport l \"github.com/SamHennessy/hlive\""),
			hhtml.P("Let's create our first page:"),
			highlightBlock("go", "func home() *l.Page {\n\tpage := l.NewPage()\n\tpage.DOM().Body().Add(\"Hello, world.\")\n\n\treturn page\n}"),
			hhtml.P("Next we use a ", hhtml.Code(hhtml.Class("inline-code"), "PageServer"), " to add it to an HTTP router:"),
			highlightBlock("go", "func main() {\n\thttp.Handle(\"/\", l.NewPageServer(home))\n\n\tlog.Println(\"Listing on :3000\")\n\n\tif err := http.ListenAndServe(\":3000\", nil); err != nil {\n\t\tlog.Println(\"Error: http listen and serve:\", err)\n\t}\n}"),
			hhtml.P("Your editor should add the extra imports ", hhtml.Code(hhtml.Class("inline-code"), "net/http"), " and ", hhtml.Code(hhtml.Class("inline-code"), "log"), " for you."),
			hhtml.P("Save the file as ", hhtml.Code(hhtml.Class("inline-code"), "main.go"), " and run it:"),
			highlightBlock("shell", "go run main.go"),
			hhtml.P("In a browser, go to ", hhtml.A(hhtml.Href("http://localhost:3000"), "http://localhost:3000"), " and you should see this:"),
			hhtml.Img(hhtml.Src("/assets/img/tutorial/step1.png"), hhtml.Alt("Browser window showing the page rendering the text \"Hello, world.\"")),
		),

		hhtml.Section(hhtml.Class("content-section"), hhtml.Id("step-2-interactive-page"),
			hhtml.H2("Step 2: Interactive Page"),
			hhtml.P("HLive is all about interactive content. Now we're going to add a text input field to let us type our own hello message."),
			hhtml.P("We need to replace our existing ", hhtml.Code(hhtml.Class("inline-code"), "home"), " function. We need a place to hold our message. We'll use ", hhtml.Code(hhtml.Class("inline-code"), "l.Box"), ", which wraps a value so HLive can track changes to it and know when to re-render:"),
			highlightBlock("go", "func home() *l.Page {\n\tmessage := l.Box(\"\")"),
			hhtml.P(
				"We're going to build our tags using ", hhtml.Code(hhtml.Class("inline-code"), "hhtml"),
				", a companion package with a typed, autocompleting Go function for every HTML tag and attribute — ",
				hhtml.Code(hhtml.Class("inline-code"), "Input"), ", ", hhtml.Code(hhtml.Class("inline-code"), "Div"), ", ",
				hhtml.Code(hhtml.Class("inline-code"), "Type"), " and friends — instead of tag names as plain strings. Add it as a dot import so those names are available unqualified:",
			),
			highlightBlock("go", "import (\n\tl \"github.com/SamHennessy/hlive\"\n\t. \"github.com/SamHennessy/hlive/hhtml\"\n)"),
			hhtml.P("Now we're going to create a ", hhtml.Code(hhtml.Class("inline-code"), "Component"), ". ",
				hhtml.Code(hhtml.Class("inline-code"), "Component"), "s are HTML tags that can react to browser events. "+
					"We are going to base our ", hhtml.Code(hhtml.Class("inline-code"), "Component"), " on ",
				hhtml.Code(hhtml.Class("inline-code"), "Input"), ", giving it a text type:",
			),
			highlightBlock("go", "\tinput := Input(Type(\"text\"))"),
			hhtml.P("Here we add an ", hhtml.Code(hhtml.Class("inline-code"), "EventBinding"), " to listen to \"keyup\" JavaScript events. When triggered, the handler function will be called. Our handler will update ",
				hhtml.Code(hhtml.Class("inline-code"), "message"), " by using the data passed in the ", hhtml.Code(hhtml.Class("inline-code"), "Event"), " parameter. It needs to be there from the start, since that's how ",
				hhtml.Code(hhtml.Class("inline-code"), "Input"), " knows to build a live ", hhtml.Code(hhtml.Class("inline-code"), "Component"), " instead of a static tag:",
			),
			highlightBlock("go", "\tinput := Input(\n\t\tType(\"text\"),\n\t\tl.On(\"keyup\", func(ctx context.Context, e l.Event) {\n\t\t\tmessage.Set(e.Value)\n\t\t}),\n\t)"),
			hhtml.P("We create a new ", hhtml.Code(hhtml.Class("inline-code"), "Page"), " like before:"),
			highlightBlock("go", "\tpage := l.NewPage()"),
			hhtml.P("Here we add our ", hhtml.Code(hhtml.Class("inline-code"), "input"), " to the body, but first we wrap it in a ", hhtml.Code(hhtml.Class("inline-code"), "Div"), "."),
			highlightBlock("go", "\tpage.DOM().Body().Add(Div(input))"),
			hhtml.P(
				"Next, we will display our message. Notice that we're passing ", hhtml.Code(hhtml.Class("inline-code"), "message"),
				" itself, not its current value. That's key for making this example work: HLive re-reads it on every render, so the page always shows the latest value. We'll also add an ", hhtml.Code(hhtml.Class("inline-code"), "Hr"),
				" to stop it being squashed together.",
			),
			highlightBlock("go", "\tpage.DOM().Body().Add(Hr())\n\tpage.DOM().Body().Add(\"Hello, \", message)"),
			hhtml.P("Finally, we return the ", hhtml.Code(hhtml.Class("inline-code"), "Page"), " we created."),
			highlightBlock("go", "\treturn page\n}"),
			hhtml.P("Let's see that all together, but this time using some shortcuts. Can you spot the differences?"),
			highlightBlock("go", "func home() *l.Page {\n\tmessage := l.Box(\"\")\n\n\tinput := Input(\n\t\tType(\"text\"),\n\t\tl.On(\"keyup\", func(ctx context.Context, e l.Event) {\n\t\t\tmessage.Set(e.Value)\n\t\t}),\n\t)\n\n\tpage := l.NewPage()\n\tpage.DOM().Body().Add(\n\t\tDiv(input),\n\t\tHr(),\n\t\t\"Hello, \", message,\n\t)\n\n\treturn page\n}"),
			hhtml.P("Run it and type something into the input. The page should update to display what you typed."),
			hhtml.Img(hhtml.Src("/assets/img/tutorial/step2.gif"), hhtml.Alt("Browser window where typing into a text input live-updates a \"Hello, \" message on the page")),
		),

		hhtml.Div(hhtml.Class("pagination"),
			hhtml.A(hhtml.Href("/claude-code-plugin"), "← Claude Code Plugin"),
			hhtml.A(hhtml.Href("/examples"), "Examples →"),
		),
	)

	return page
}
