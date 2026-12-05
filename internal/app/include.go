package app

import (
	"slices"

	"github.com/ivankrstev/pathtick/internal/tree"
)

// applyInclude keeps the root, matching entries, and any ancestors they need.
func applyInclude(root *tree.Node, match func(string) bool) {
	root.Children = slices.DeleteFunc(root.Children, func(child *tree.Node) bool {
		applyInclude(child, match)
		return len(child.Children) == 0 && !match(child.RelativePath)
	})
}
