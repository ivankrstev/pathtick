package render

import "github.com/ivankrstev/pathtick/internal/tree"

type flatEntry struct {
	Node         *tree.Node
	RelativePath string
}

// collectFlatEntries returns descendants in tree order with paths relative to
// the scanned root. The root is the scope of the checklist, not an entry.
func collectFlatEntries(root *tree.Node) []flatEntry {
	entries := make([]flatEntry, 0)
	rootPath := relativePathFor(root, "")

	var visit func(*tree.Node, string)
	visit = func(parent *tree.Node, parentPath string) {
		for _, child := range parent.Children {
			relativePath := relativePathFor(child, parentPath)

			entries = append(entries, flatEntry{
				Node:         child,
				RelativePath: relativePath,
			})
			visit(child, relativePath)
		}
	}

	visit(root, rootPath)
	return entries
}
