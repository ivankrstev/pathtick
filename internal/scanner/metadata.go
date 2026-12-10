package scanner

import (
	"os"
	"path/filepath"

	"github.com/ivankrstev/pathtick/internal/tree"
)

// CollectFileSizes records byte sizes for regular files in the filtered tree.
func (scan *PreparedScan) CollectFileSizes(node *tree.Node) error {
	if node.Kind == tree.KindFile {
		path := filepath.Join(scan.rootPath, filepath.FromSlash(node.RelativePath))
		info, err := os.Lstat(path)
		if err != nil {
			return newScanError("cannot read file metadata", path, err)
		}
		if info.Mode().IsRegular() {
			size := info.Size()
			node.SizeBytes = &size
		}
	}

	for _, child := range node.Children {
		if err := scan.CollectFileSizes(child); err != nil {
			return err
		}
	}
	return nil
}
