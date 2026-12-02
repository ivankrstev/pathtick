package render

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"strings"

	"github.com/ivankrstev/pathtick/internal/tree"
)

//go:embed templates/checklist.html
var checklistHTML string

var checklistTemplate = template.Must(template.New("checklist.html").Funcs(template.FuncMap{
	"indent": func(depth int) string {
		return strings.Repeat("  ", depth)
	},
}).Parse(checklistHTML))

type htmlTemplateData struct {
	Title   string
	Entries []htmlTemplateNode
}

type htmlTemplateNode struct {
	Name         string
	RelativePath string
	Depth        int
	Children     []htmlTemplateNode
}

// RenderHTML renders the directory tree as a self-contained HTML checklist.
func RenderHTML(root *tree.Node, title string) ([]byte, error) {
	return renderHTML(root, title, false)
}

// RenderHTMLFlat renders every entry below root at the same list level, using
// each entry's full path relative to root.
func RenderHTMLFlat(root *tree.Node, title string) ([]byte, error) {
	return renderHTML(root, title, true)
}

func renderHTML(root *tree.Node, title string, flat bool) ([]byte, error) {
	if root == nil {
		return nil, errors.New("cannot render an empty tree")
	}

	entries := make([]htmlTemplateNode, 0)
	if flat {
		for _, entry := range collectFlatEntries(root) {
			entries = append(entries, htmlTemplateNode{
				Name:         entry.RelativePath,
				RelativePath: entry.RelativePath,
				Depth:        3,
			})
		}
	} else {
		entries = append(entries, prepareHTMLNode(root, "", 3))
	}
	data := htmlTemplateData{Title: title, Entries: entries}

	var output bytes.Buffer
	if err := checklistTemplate.Execute(&output, data); err != nil {
		return nil, fmt.Errorf("execute HTML template: %w", err)
	}

	return output.Bytes(), nil
}

func prepareHTMLNode(node *tree.Node, parentPath string, depth int) htmlTemplateNode {
	relativePath := relativePathFor(node, parentPath)

	prepared := htmlTemplateNode{
		Name:         node.Name,
		RelativePath: relativePath,
		Depth:        depth,
		Children:     make([]htmlTemplateNode, 0, len(node.Children)),
	}
	for _, child := range node.Children {
		prepared.Children = append(prepared.Children, prepareHTMLNode(child, relativePath, depth+2))
	}
	return prepared
}
