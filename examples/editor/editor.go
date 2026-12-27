package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hlivekit"
	"github.com/rs/zerolog"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
)

func home() (func(context.Context) *hlive.Page, func(path string)) {
	logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stderr, NoColor: true, TimeFormat: "15:04:05"})
	logger = logger.With().Timestamp().Logger().Level(zerolog.DebugLevel)

	editor := newEditorComp()
	return func(_ context.Context) *hlive.Page {
		editor.initTree(code)

		page := hlive.NewPage()
		page.SetLogger(logger)

		page.DOM().Head().Add(hlive.T("link", hlive.Attrs{"rel": "stylesheet", "href": "/assets/app.css"}))
		page.DOM().Body().Add(editor.editor)
		// TODO: create a text area to capture focuse and better control render
		page.DOM().Body().(*hlive.Component).AutoRender = false
		editor.keyboardHandler(page.DOM().Body())
		page.DOM().Body().Add(hlive.PreventDefault())

		return page
	}, editor.onFileOpen
}

// TODO: find longest line and keep editor that wide
type editorComp struct {
	editor *hlive.ComponentMountable
	code   []byte
	ctx    context.Context

	parser      *sitter.Parser
	tree        *sitter.Tree
	lineIdx     uint
	fileByteIdx uint32 // the next byte to read
	lines       *Lines
	line        *Line
	cols        *Columns
	gutterStyle hlive.StyleLockBox

	lineCaret *hlive.LockBox[int]
	colCaret  *hlive.LockBox[int]
	// currentCaret *Column
	// currentLine  *Line
}

func newEditorComp() *editorComp {
	div := hlive.CM("div", hlive.Class("editor"))
	c := &editorComp{
		editor:      div,
		lineCaret:   hlive.NewLockBox(0),
		colCaret:    hlive.NewLockBox(0),
		gutterStyle: hlive.StyleLockBox{"min-width": hlive.NewLockBox("2ch")},
	}

	c.lines = NewLines()
	c.editor.Add(c.lines.List)

	div.SetMount(func(ctx context.Context) {
		c.ctx = ctx
		c.render()
		go c.renderCarot()
	})

	return c
}

// TODO: not thread safe
type Lines struct {
	List  *hlivekit.ComponentListSimple
	Lines []*Line
}

func NewLines() *Lines {
	return &Lines{
		List: hlivekit.NewComponentListSimple("div"),
	}
}

// TODO: not thread safe
type Line struct {
	Number *hlive.LockBox[uint]
	Cols   []*Columns
	// Columns    []*Column
	List       *hlivekit.ComponentListSimple
	Div        *hlive.Component // Added to lists
	overlayDiv *hlive.NodeBox[*hlive.Component]
	innerDiv   *hlive.NodeBox[*hlive.Component] // dynamic content

	StartByte uint32
	EndByte   uint32
}

func (c *editorComp) initTree(code string) {
	c.code = []byte(code)
	c.parser = sitter.NewParser()
	c.parser.SetLanguage(golang.GetLanguage())
	var err error
	timer := time.Now()
	c.tree, err = c.parser.ParseCtx(context.Background(), nil, c.code)

	log.Println("Tree Parse: ", time.Since(timer))

	if err != nil {
		log.Fatal(err)
	}
}

func (c *editorComp) newLine() *Line {
	l := &Line{
		Number:     hlive.NewLockBox[uint](0),
		Div:        hlive.C("div", hlive.Class("font-mono")),
		innerDiv:   hlive.Box(hlive.C("div")),
		overlayDiv: hlive.Box(hlive.C("div")),
		List:       hlivekit.NewComponentListSimple("div", hlive.Class("flex")),
		StartByte:  c.fileByteIdx,
	}

	gutter := hlive.C("div", c.gutterStyle, hlive.Class("select-none mx-2 text-right"), l.Number)

	// emptyLine := hlive.C("div", hlive.Class("flex"), gutter)
	codeLine := hlive.C("div", hlive.Class("flex"), gutter,
		hlive.T("div", hlive.Class("relative"), l.List, l.overlayDiv))

	l.innerDiv.Set(codeLine)

	overlayEmpty := l.overlayDiv.Get()
	overlayContent := hlive.Box(hlive.T("div"))
	overlay := hlive.C("div", hlive.Class("h-full w-full absolute top-0 flex"), overlayContent)

	l.Div.AutoRender = false
	l.Div.Add(
		l.innerDiv,
		// hlivekit.OnElementVisible(func(ctx context.Context, e hlive.Event) {
		// 	if e.Extra["isIntersecting"] == "true" {
		// 		l.innerDiv.Set(codeLine)
		// 	} else {
		// 		l.innerDiv.Set(emptyLine)
		// 	}
		// 	hlive.RenderComponent(ctx, e.Binding.Component)
		// }),
		hlive.On("mouseEnter", func(ctx context.Context, e hlive.Event) {
			// TODO only update on change
			clicks := hlive.T("div", hlive.Class("flex"))

			code := string(c.code[l.StartByte:l.EndByte])

			for _, r := range code {
				clicks.Add(
					hlive.T("div", hlive.Class("relative whitespace-pre"),
						string(r),
						hlive.T("div", hlive.Class("h-full w-full absolute top-0 flex"),

							hlive.C("div", hlive.Class("grow bg-sky-500/50")),
							hlive.C("div", hlive.Class("grow bg-indigo-500/50")),
						),
					),
				)
			}

			clicks.Add(hlive.C("div", hlive.Class("grow bg-indigo-500"), "END"))

			overlayContent.Set(clicks)

			l.overlayDiv.Set(overlay)

			hlive.RenderComponent(ctx, e.Binding.Component)
		}),
		hlive.On("mouseLeave", func(ctx context.Context, e hlive.Event) {
			l.overlayDiv.Set(overlayEmpty)

			hlive.RenderComponent(ctx, e.Binding.Component)
		}),
	)

	return l
}

type Columns struct {
	// Columns []*Column
	Div *hlive.Component
	// StartByte  uint32
	// EndByte    uint32
	// StartPoint uint32
	// EndPoint   uint32
	// Content  *hlivekit.ComponentListSimple
	ChildDiv *hlivekit.ComponentListSimple
	Child    []*Columns

	SitterNode *sitter.Node
	Parent     *Columns
	TSNodeType string
}

func NewCols() *Columns {
	c := &Columns{
		// The col will be either Div or ChildDiv but not both is seems
		Div:      hlive.NewComponent("div", hlive.Class("whitespace-break-spaces break-all")), // where the code goes
		ChildDiv: hlivekit.NewComponentListSimple("div", hlive.Class("flex flex-wrap")),       // Can we avoid avoid empty divs?
	}

	c.Div.Add(c.ChildDiv)

	return c
}

func (c *editorComp) render() {
	timer := time.Now()
	c.gutterStyle["min-width"].Set(fmt.Sprintf("%dch", len(strconv.Itoa(bytes.Count(c.code, []byte("\n"))+1))))

	root := c.tree.RootNode()

	c.lineIdx = 0
	c.line = c.newLine()
	c.line.Number.Set(c.lineIdx + 1)

	c.lines.Lines = append(c.lines.Lines, c.line)
	c.lines.List.AddItems(c.line.Div)

	c.processChild(nil, root, c.cols)

	log.Println("Render:", time.Since(timer))
}

func (c *editorComp) processChild(parent, child *sitter.Node, parentCols *Columns) (newLine bool) {
	// log.Println("processChild", child.Type())

	// already read past this, must have been a new line
	if child.EndByte() < c.fileByteIdx {
		return false
	}

	// leading whitespace
	if child.StartByte() > c.fileByteIdx {
		if c.nextCols(child.StartByte(), child, parentCols) {
			panic("leading text new line")
			return true
		}
	}

	if child.ChildCount() == 0 {
		// fmt.Printf("no child: %#v\n", child.Content(c.code))
		if c.nextCols(child.EndByte(), child, parentCols) {
			return true
		}
	} else {
		var newParentCols *Columns

		for j := 0; j < int(child.ChildCount()); j++ {
			innerChild := child.Child(j)

			if newParentCols == nil {
				// add child as empty node
				if c.nextCols(child.StartByte(), child, parentCols) {
					panic("child node new line")
					return true
				}

				newParentCols = c.cols
			}

			// pre text
			if c.fileByteIdx < innerChild.StartByte() {
				if c.nextCols(innerChild.StartByte(), child, newParentCols) {
					// nil parnet means we are just inside the source file
					if parent == nil {
						// fmt.Println("Newline: pre text")
						c.lineIdx++
						c.line = c.newLine()
						// c.line.Number.Set(fmt.Sprintf(c.lineNumTemplate, c.lineIdx+1))
						c.line.Number.Set(c.lineIdx + 1)
						c.lines.Lines = append(c.lines.Lines, c.line)
						c.lines.List.AddItems(c.line.Div)

						newParentCols = nil
					} else {
						return true
					}
				}
			}

			if newParentCols == nil {
				// add child as empty node
				if c.nextCols(child.StartByte(), child, parentCols) {
					panic("child node new line")
					return true
				}

				newParentCols = c.cols
			}

			if c.processChild(child, innerChild, newParentCols) {

				// nil parnet means we are just inside the source file
				if parent == nil {
					// fmt.Println("Newline: processChild")

					c.lineIdx++
					c.line = c.newLine()
					c.line.Number.Set(c.lineIdx + 1)
					c.lines.Lines = append(c.lines.Lines, c.line)
					c.lines.List.AddItems(c.line.Div)

					j--
					newParentCols = nil
				} else {
					return true
				}
			}
		}
	}

	// trailing whitespace
	if c.fileByteIdx < child.EndByte() {
		// fmt.Println("trail")
		if c.nextCols(child.EndByte(), child, parentCols) {
			panic("tail new line")
			return true
		}
	}

	return false
}

func (c *editorComp) nextCols(end uint32, node *sitter.Node, parentCols *Columns) (newLine bool) {

	c.cols = NewCols()
	c.line.Cols = append(c.line.Cols, c.cols)

	if parentCols != nil {
		parentCols.Child = append(parentCols.Child, c.cols)
		parentCols.ChildDiv.AddItems(c.cols.Div)
	} else {
		c.line.Cols = append(c.line.Cols, c.cols)
		c.line.List.AddItems(c.cols.Div)
	}

	if node.Type() != "" {
		switch node.Type() {
		case " ":
			// noop
		case "\n":
			c.cols.Div.Add(hlive.Class("ts_newline"))
		case "\t":
			c.cols.Div.Add(hlive.Class("ts_tab"))
		case "=":
			c.cols.Div.Add(hlive.Class("ts_eq"))
		case "[", "]", "{", "}", "(", ")":
			c.cols.Div.Add(hlive.Class("ts_bracket"))
		case "\"":
			c.cols.Div.Add(hlive.Class("ts_quote"))
		case ".":
			c.cols.Div.Add(hlive.Class("ts_dot"))
		default:
			c.cols.Div.Add(hlive.Class("ts_" + node.Type()))
		}
	}

	c.cols.SitterNode = node

	code, newLine := c.readCode(end)

	c.cols.Div.Add(code)

	// for _, r := range code {
	// 	col := &Column{
	// 		Left:  hlive.C("div", hlive.Class("grow")),
	// 		Right: hlive.C("div", hlive.Class("grow")),
	// 		List:  hlivekit.NewComponentListSimple("div", hlive.Class("h-full w-full absolute top-0 flex")),
	// 	}

	// 	// col.List.AddItems(
	// 	// 	col.Left,
	// 	// 	col.Right,
	// 	// )

	// 	col.Content = hlive.C("div",
	// 		hlive.Class("relative"),
	// 		string(r),
	// 		col.List,
	// 	)

	// 	c.cols.Columns = append(c.cols.Columns, col)
	// 	c.line.Columns = append(c.line.Columns, col)
	// 	c.cols.Content.AddItems(col.Content)
	// }

	return newLine
}

func (c *editorComp) readCode(end uint32) (code string, newLine bool) {
	if end < c.fileByteIdx {
		return "", false
	}

	c.line.EndByte = end

	code = string(c.code[c.fileByteIdx:end])

	newLineIndex := strings.Index(code, "\n") // TODO: windows
	if newLineIndex != -1 {
		newLine = true
		code = code[:newLineIndex]
		c.fileByteIdx += uint32(newLineIndex + 1)
	} else {
		c.fileByteIdx = end
	}

	// code = strings.ReplaceAll(code, "\t", "....")

	return code, newLine
}

func (c *editorComp) keyboardHandler(node hlive.Adder) {
	// TODO: add a channel to make thread safe
	node.Add(hlive.On("keydown", func(ctx context.Context, e hlive.Event) {
		log.Println("Key:", e.Key)

		switch e.Key {
		case "ArrowDown":
			c.lineCaret.Lock(func(val int) int {
				if len(c.lines.Lines)-1 <= val {
					return val
				}

				return val + 1
			})

			go c.renderCarot()

		case "ArrowUp":
			c.lineCaret.Lock(func(val int) int {
				if val == 0 {
					return 0
				}

				return val - 1
			})

			go c.renderCarot()
		case "ArrowRight":
			// if c.lineCaret.Get() >= len(c.lines.Lines) {
			// 	fmt.Println("ArrowRight: get line")

			// 	return
			// }

			// line := c.lines.Lines[c.lineCaret.Get()]
			// c.colCaret.Lock(func(val int) int {
			// 	if val+1 < len(line.Columns) {
			// 		return val + 1
			// 	}

			// 	return val
			// })
			// go c.renderCarot()
		case "ArrowLeft":
			// if c.lineCaret.Get() >= len(c.lines.Lines) {
			// 	fmt.Println("ArrowRight: get line")

			// 	return
			// }

			// line := c.lines.Lines[c.lineCaret.Get()]

			// c.colCaret.Lock(func(val int) int {
			// 	if val == 0 {
			// 		return 0
			// 	}

			// 	if val > len(line.Columns)-1 {
			// 		return len(line.Columns) - 1
			// 	}

			// 	return val - 1
			// })

			// go c.renderCarot()

		// case "Backspace":
		// 	line := c.lineCaret.Get()
		// 	col := c.colCaret.Get()

		// 	if col == 0 && line == 0 {
		// 		return
		// 	}

		// 	var (
		// 		lineEnd int
		// 	)

		// 	// c.code.Lock(func(val string) string {
		// 	// 	lines := strings.Split(strings.ReplaceAll(val, "\r\n", "\n"), "\n")

		// 	// 	// delete line
		// 	// 	if col == 0 {
		// 	// 		// end anything from this line to end of the previous line
		// 	// 		lineEnd = len([]rune(lines[line-1]))
		// 	// 		lines[line-1] = lines[line-1] + lines[line]
		// 	// 		// remove the line
		// 	// 		lines = append(lines[:line], lines[line+1:]...)
		// 	// 	} else {

		// 	// 		if line > len(lines)-1 {
		// 	// 			line = len(lines) - 1
		// 	// 		}

		// 	// 		runes := []rune(lines[line])
		// 	// 		if col > len(runes) {
		// 	// 			col = len(runes)
		// 	// 		}

		// 	// 		lines[line] = string(runes[:col-1]) + string(runes[col:])
		// 	// 	}

		// 	// 	// currentLine = lines[line-1]

		// 	// 	return strings.Join(lines, "\n")
		// 	// })

		// 	// delete line
		// 	if col == 0 {
		// 		c.lineCaret.Lock(func(val int) int {
		// 			return val - 1
		// 		})
		// 		// set to end of line
		// 		c.colCaret.Lock(func(val int) int {
		// 			return lineEnd
		// 		})
		// 	} else {
		// 		c.colCaret.Lock(func(val int) int {
		// 			return val - 1
		// 		})
		// 	}
		default:
			chars := []rune(e.Key)
			if e.Key == "Enter" {
				chars = []rune("\n")
			}

			if e.Key == "Enter" || len(chars) == 1 && unicode.IsGraphic(chars[0]) {
				log.Println("Key:", e.Key)

				c.tree.Edit(sitter.EditInput{})

				// 		// line := c.lineCaret.Get()
				// 		// col := c.colCaret.Get()
				// 		// c.code.Lock(func(val string) string {
				// 		// 	lines := strings.Split(strings.ReplaceAll(val, "\r\n", "\n"), "\n")
				// 		// 	if line > len(lines)-1 {
				// 		// 		line = len(lines) - 1
				// 		// 	}

				// 		// 	runes := []rune(lines[line])
				// 		// 	if col > len(runes) {
				// 		// 		col = len(runes)
				// 		// 	}

				// 		// 	lines[line] = string(runes[:col]) + string(chars) + string(runes[col:])

				// 		// 	return strings.Join(lines, "\n")
				// 		// })

				// 		if e.Key == "Enter" {
				// 			c.colCaret.Set(0)
				// 			c.lineCaret.Lock(func(val int) int {
				// 				return val + 1
				// 			})
				// 		} else {
				// 			c.colCaret.Lock(func(val int) int {
				// 				return val + 1
				// 			})
				// 		}
			}
		}
	}))
}

func (c *editorComp) onFileOpen(filePath string) {
	fmt.Println("Open:", filePath)

	file, err := os.Open(filePath)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	// Read all the contents
	// contents, err := io.ReadAll(file)
	// if err != nil {
	// 	fmt.Println("Error reading file:", err)
	// 	return
	// }

	// c.code.Set(string(contents))

}

func (c *editorComp) renderCarot() {
	// classes := []string{"border-l", "border-red-500"}

	lineIdx := c.lineCaret.Get()
	// colIdx := c.colCaret.Get()

	// clear old line
	// if c.currentLine != nil && c.currentLine.Number.Get() != c.lineIdx+1 {
	// 	for i := 0; i < len(c.currentLine.Columns); i++ {
	// 		c.currentLine.Columns[i].List.RemoveAllItems()
	// 	}
	// }

	// clear old border
	// if c.currentCaret != nil {
	// 	c.currentCaret.Left.Add(hlive.ClassListOff(classes))

	// 	hlive.RenderComponent(c.ctx, c.currentCaret.Left)
	// }

	if len(c.lines.Lines) <= lineIdx {
		return
	}

	if len(c.lines.Lines) <= lineIdx {
		fmt.Println("lines out of range")

		lineIdx = len(c.lines.Lines) - 1
	}

	// TODO: Not thread safe
	// line := c.lines.Lines[lineIdx]

	// add the left and right
	// if c.currentLine == nil || c.currentLine.Number.Get() != c.lineIdx+1 {
	// 	for i := 0; i < len(line.Columns); i++ {
	// 		line.Columns[i].List.AddItems(line.Columns[i].Left, line.Columns[i].Right)

	// 		if c.currentLine != nil {
	// 			hlive.RenderComponent(c.ctx, c.currentLine.List)
	// 		}
	// 	}
	// }

	// var column *Column

	// TODO: What to do about this?
	// if len(line.Columns) == 0 {
	// 	fmt.Println("lines out of range")

	// 	return
	// }

	// if len(line.Columns)-1 <= colIdx {
	// 	column = line.Columns[len(line.Columns)-1]
	// } else {
	// 	column = line.Columns[colIdx]
	// }

	// c.currentCaret = column
	// c.currentLine = line
	// left := column.Left
	// left.Add(hlive.ClassList(classes))
	// hlivekit.ScrollIntoView(false),
	// 	hlivekit.OnDiffApply(
	// 		func(ctx context.Context, e hlive.Event) {
	// 			hlivekit.ScrollIntoViewRemove(left)
	// 			left.RemoveEventBinding(e.Binding.ID)
	// 		},
	// ),

	// hlive.RenderComponent(c.ctx, column.Left)
	// hlive.RenderComponent(c.ctx, c.currentLine.List)
}
