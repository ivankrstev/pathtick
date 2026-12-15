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
func RenderHTML(root *tree.Node, options Options) ([]byte, error) {
	if root == nil {
		return nil, errors.New("cannot render an empty tree")
	}

	entries := make([]htmlTemplateNode, 0)
	if options.Flat {
		for _, entry := range options.flatEntries(root) {
			entries = append(entries, htmlTemplateNode{
				Name:         entryLabel(entry.Node, entry.RelativePath) + options.sizeSuffix(entry.Node),
				RelativePath: entry.RelativePath,
				Depth:        3,
			})
		}
	} else if !options.OmitEmptyRoot || len(root.Children) > 0 {
		entries = append(entries, prepareHTMLNode(root, "", 3, options))
	}
	data := htmlTemplateData{Title: options.Title, Entries: entries}

	var output bytes.Buffer
	if err := checklistTemplate.Execute(&output, data); err != nil {
		return nil, fmt.Errorf("execute HTML template: %w", err)
	}

	return output.Bytes(), nil
}

func prepareHTMLNode(node *tree.Node, parentPath string, depth int, options Options) htmlTemplateNode {
	relativePath := relativePathFor(node, parentPath)

	prepared := htmlTemplateNode{
		Name:         entryLabel(node, node.Name) + options.sizeSuffix(node),
		RelativePath: relativePath,
		Depth:        depth,
		Children:     make([]htmlTemplateNode, 0, len(node.Children)),
	}
	for _, child := range node.Children {
		prepared.Children = append(prepared.Children, prepareHTMLNode(child, relativePath, depth+2, options))
	}
	return prepared
}
