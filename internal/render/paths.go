package render

import (
	"path/filepath"
	"strings"

	"github.com/ivankrstev/pathtick/internal/tree"
)

// entryLabel marks directories with a trailing slash in either layout.
func entryLabel(node *tree.Node, label string) string {
	if node.Kind != tree.KindDirectory {
		return label
	}
	return strings.TrimSuffix(filepath.ToSlash(label), "/") + "/"
}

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
