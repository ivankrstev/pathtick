package render

import (
	"slices"

	"github.com/ivankrstev/pathtick/internal/tree"
)

type flatEntry struct {
	Node         *tree.Node
	RelativePath string
}

// flatEntries collects descendants with paths relative to the scanned root.
func (options Options) flatEntries(root *tree.Node) []flatEntry {
	entries := make([]flatEntry, 0)
	rootPath := relativePathFor(root, "")

	var visit func(*tree.Node, string)
	visit = func(parent *tree.Node, parentPath string) {
		for _, child := range parent.Children {
			relativePath := relativePathFor(child, parentPath)

			if !options.FlatFilesOnly || child.Kind == tree.KindFile {
				entries = append(entries, flatEntry{
					Node:         child,
					RelativePath: relativePath,
				})
			}
			visit(child, relativePath)
		}
	}

	visit(root, rootPath)
	if compare := options.CompareFlatEntries; compare != nil {
		slices.SortStableFunc(entries, func(left, right flatEntry) int {
			return compare(left.Node, right.Node)
		})
	}
	return entries
}
