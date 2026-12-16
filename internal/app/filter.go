package app

import (
	"slices"

	"github.com/ivankrstev/pathtick/internal/tree"
)

// pruneTree keeps the root, matching entries, and the ancestors they need.
func pruneTree(root *tree.Node, keep func(*tree.Node) bool) {
	root.Children = slices.DeleteFunc(root.Children, func(child *tree.Node) bool {
		pruneTree(child, keep)
		return len(child.Children) == 0 && !keep(child)
	})
}

// applyOnly prunes by entry kind and reports whether an active filter is empty.
func applyOnly(root *tree.Node, only EntryFilter) bool {
	var kind tree.EntryKind
	switch only {
	case EntryDirs:
		kind = tree.KindDirectory
	case EntryFiles:
		kind = tree.KindFile
	default:
		return false
	}
	pruneTree(root, func(node *tree.Node) bool {
		return node.Kind == kind
	})
	return len(root.Children) == 0
}
