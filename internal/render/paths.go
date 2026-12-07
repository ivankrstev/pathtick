package render

import "github.com/ivankrstev/pathtick/internal/tree"

// relativePathFor returns a node's root-relative path, constructing one from
// its parent path when the scanner or caller did not provide it.
func relativePathFor(node *tree.Node, parentPath string) string {
	if node.RelativePath != "" {
		return node.RelativePath
	}

	switch parentPath {
	case "":
		return "."
	case ".":
		return node.Name
	default:
		return parentPath + "/" + node.Name
	}
}
