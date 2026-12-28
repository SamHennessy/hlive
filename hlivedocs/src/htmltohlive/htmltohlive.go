package htmltohlive

import (
	"context"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/SamHennessy/hlive"
	"github.com/SamHennessy/hlive/hhtml"
	"github.com/dave/jennifer/jen"
	"golang.org/x/net/html"
)

const pkgHLive = "github.com/SamHennessy/hlive"
const pkgHHTML = "github.com/SamHennessy/hlive/hhtml"

func Run(htmlStr string) (string, error) {
	// Parse HTML and generate Go code
	return generateGoCodeFromHTML(htmlStr)
}

// generateGoCodeFromHTML parses HTML and generates Go code using jennifer
func generateGoCodeFromHTML(htmlString string) (string, error) {
	// Parse the HTML
	doc, err := html.Parse(strings.NewReader(htmlString))
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML: %w", err)
	}

	page := hlive.NewPage()

	// Convert HTML nodes to our struct representation
	parseHTMLNode(page, doc, nil)

	// Generate Go code using jennifer
	f := jen.NewFile("main")

	// Add struct definitions
	addStructDefinitions(f)

	// Generate the parsed HTML structure
	generateHTMLStructure(f, page)

	// Return the generated code as a string
	return fmt.Sprintf("%#v", f), nil
}

// parseHTMLNode recursively parses HTML nodes into our struct representation
func parseHTMLNode(page *hlive.Page, n *html.Node, parent hlive.Adder) hlive.Adder {
	var node hlive.Adder

	switch n.Type {
	case html.ElementNode:
		switch n.Data {
		case "html":
			node = page.DOM().HTML()
		case "head":
			node = page.DOM().Head()
		case "body":
			node = page.DOM().Body()
		default:
			node = hlive.NewTag(n.Data)
			if parent == nil {
				page.DOM().Body().Add(node)
			} else {
				parent.Add(node)
			}
		}

		for _, attr := range n.Attr {
			node.Add(hlive.NewAttribute(attr.Key, attr.Val))
		}
	case html.TextNode:
		parent.Add(n.Data)
	}

	// Recursively parse children
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		parseHTMLNode(page, c, node)
	}

	return node
}

// addStructDefinitions adds the struct definitions to the generated code
func addStructDefinitions(f *jen.File) {

	f.ImportAlias(pkgHLive, "l")
	f.ImportAlias(pkgHHTML, ".")
}

// generateHTMLStructure generates Go code that represents the parsed HTML structure
func generateHTMLStructure(f *jen.File, page *hlive.Page) {

	tree, err := page.RunRenderPipeline(context.Background(), io.Discard)
	if err != nil {
		// TODO return err
		panic(fmt.Errorf("run diff pipeline: %w", err))
	}

	doc := tree.Get()
	html := doc[1].(*hlive.Tag)
	head := html.GetNodes().Get()[0].(*hlive.Tag)
	// TODO: title, meta, script if they are differant from default
	body := html.GetNodes().Get()[1].(*hlive.Tag)

	headCode := generateNodeCode(head)
	bodyCode := generateNodeCode(body)

	f.Func().Id("htmltohlive").Params().Op("*").Qual(pkgHLive, "Page").Block(
		jen.Id("page").Op(":=").Qual(pkgHLive, "NewPage").Call(),
		jen.Line(),
		headCode,
		jen.Line(),
		bodyCode,
		jen.Line(),
		jen.Return(jen.Id("page")),
	)
}

// generateNodeCode recursively generates Go code for HTML nodes
func generateNodeCode(root *hlive.Tag) *jen.Statement {
	var domPart string
	switch root.GetName() {
	case "head":
		domPart = "Head"
	case "body":
		domPart = "Body"
	}

	callCodes := append(genAttrs(root), genKids(root)...)
	callCodes = append(callCodes, jen.Line())
	code := jen.Id("page").Dot("DOM").Call().Dot(domPart).Call().Dot("Add").Call(callCodes...)

	return code
}

// genKids for tags that already exist in the DOM
func genKids(tag *hlive.Tag) []jen.Code {
	nodes := tag.GetNodes().Get()
	if tag.GetName() == "head" {
		nodes = nodes[3:]
	}

	callCodes := []jen.Code{}
	for _, val := range nodes {
		switch kid := val.(type) {
		case *hlive.Tag:
			callCodes = append(callCodes, genTag(kid))
		}
	}

	return callCodes
}

// titleCase capitalizes the first letter of a string
func titleCase(s string) string {
	if len(s) == 0 {
		return s
	}
	return string(unicode.ToUpper(rune(s[0]))) + s[1:]
}

func genTag(tag *hlive.Tag) *jen.Statement {
	var callCodes = []jen.Code{}

	_, exists := hhtml.TagFunctions[tag.GetName()]
	if exists {
		callCodes = append(callCodes, genAttrs(tag)...)
	} else {
		callCodes = append(callCodes, jen.Lit(tag.GetName()))
		callCodes = append(callCodes, genAttrs(tag)...)
	}

	var code *jen.Statement

	for _, val := range tag.GetNodes().Get() {
		switch kid := val.(type) {
		case *hlive.Tag:
			callCodes = append(callCodes, genTag(kid))
		case string:
			if strings.TrimSpace(kid) != "" {
				// TODO: maybe add a rule to leave a leading or trailing space if it's one one space
				// <div>Hello, <em>to</em> the world</div>
				callCodes = append(callCodes, jen.Line().Lit(strings.TrimSpace(kid)))
			}
		}
	}

	if len(callCodes) != 0 {
		callCodes = append(callCodes, jen.Empty().Line())
	}

	if exists {
		code = jen.Line().Qual(pkgHHTML, titleCase(tag.GetName())).Call(callCodes...)
	} else {
		code = jen.Line().Qual(pkgHLive, "T").Call(callCodes...)
	}

	return code
}

func genAttrs(tag *hlive.Tag) []jen.Code {
	var attrCode []jen.Code

	attrs := tag.GetAttributes()
	if len(attrs) != 0 {
		for _, attr := range attrs {
			funcName, exists := hhtml.AttrFunctionNames[attr.GetName()]
			if exists {
				attrCode = append(attrCode, jen.Line().Qual(pkgHHTML, funcName).Call(jen.Lit(attr.GetValue())))
			} else {
				attrCode = append(attrCode, jen.Line().Qual(pkgHLive, "NewAttribute").Call(jen.Lit(attr.GetName()), jen.Lit(attr.GetValue())))
			}
		}
	}

	return attrCode
}
