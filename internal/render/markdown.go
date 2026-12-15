package render

import (
	"errors"
	"strings"

	"github.com/ivankrstev/pathtick/internal/tree"
)

// RenderMarkdown renders the directory tree as a Markdown checklist.
func RenderMarkdown(root *tree.Node, options Options) ([]byte, error) {
	if root == nil {
		return nil, errors.New("cannot render an empty tree")
	}

	var output strings.Builder

	// add title
	output.WriteString("# ")
	output.WriteString(escapeMarkdownText(options.Title))
	output.WriteByte('\n')
	output.WriteByte('\n')

	if options.Flat {
		for _, entry := range options.flatEntries(root) {
			output.WriteString("- [ ] ")
			output.WriteString(escapeMarkdownText(entryLabel(entry.Node, entry.RelativePath)))
			output.WriteString(options.sizeSuffix(entry.Node))
			output.WriteByte('\n')
		}
	} else if !options.OmitEmptyRoot || len(root.Children) > 0 {
		writeMarkdownNode(&output, root, 0, options)
	}

	return []byte(output.String()), nil
}

func writeMarkdownNode(output *strings.Builder, node *tree.Node, depth int, options Options) {
	output.WriteString(strings.Repeat("  ", depth))
	output.WriteString("- [ ] ")
	output.WriteString(escapeMarkdownText(entryLabel(node, node.Name)))
	output.WriteString(options.sizeSuffix(node))
	output.WriteByte('\n')

	for _, child := range node.Children {
		writeMarkdownNode(output, child, depth+1, options)
	}
}

const markdownPunctuation = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"

func escapeMarkdownText(text string) string {
	var escaped strings.Builder

	for _, r := range text {
		switch r {
		case '[':
			escaped.WriteString("&#91;")
		case ']':
			escaped.WriteString("&#93;")
		case '\n':
			escaped.WriteString(`\n`)
		case '\r':
			escaped.WriteString(`\r`)
		case '\t':
			escaped.WriteString(`\t`)
		default:
			if strings.ContainsRune(markdownPunctuation, r) {
				escaped.WriteByte('\\')
			}
			escaped.WriteRune(r)
		}
	}

	return escaped.String()
}
