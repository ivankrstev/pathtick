package scanner_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ivankrstev/pathtick/internal/scanner"
)

func TestCollectFileSizesSkipsSymlinks(t *testing.T) {
	targetDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(targetDir, "file"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("file", filepath.Join(targetDir, "link")); err != nil {
		t.Skipf("cannot create symlink: %v", err)
	}

	scan, err := scanner.PrepareScan(targetDir, scanner.Options{MaxDepth: -1})
	if err != nil {
		t.Fatal(err)
	}
	root, err := scan.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(root.Children) != 2 {
		t.Fatalf("got %d entries, want file and link", len(root.Children))
	}

	if err := scan.CollectFileSizes(root); err != nil {
		t.Fatal(err)
	}
	for _, child := range root.Children {
		switch child.Name {
		case "file":
			if child.SizeBytes == nil || *child.SizeBytes != 5 {
				t.Error("file size should be 5 bytes")
			}
		case "link":
			if child.SizeBytes != nil {
				t.Errorf("symlink unexpectedly has a size of %d bytes", *child.SizeBytes)
			}
		default:
			t.Errorf("unexpected entry %q", child.Name)
		}
	}
}
