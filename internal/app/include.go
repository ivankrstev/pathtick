package app

import (
	"slices"

	"github.com/ivankrstev/pathtick/internal/tree"
)

// applyInclude keeps the root, matching entries, and any ancestors they need.
// It visits children first so a surviving descendant keeps its ancestors.
// Each child of a matching directory still needs to match or lead to a match.
func applyInclude(root *tree.Node, match func(string) bool) {
	root.Children = slices.DeleteFunc(root.Children, func(child *tree.Node) bool {
		applyInclude(child, match)
		return len(child.Children) == 0 && !match(child.RelativePath)
	})
}
