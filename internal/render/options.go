package render

import "github.com/ivankrstev/pathtick/internal/tree"

// Options controls how a checklist is rendered.
type Options struct {
	Title         string
	ShowSize      bool
	Flat          bool // Lists descendants at one level using paths relative to the root.
	FlatFilesOnly bool // Omits directory ancestors from the flat list.
	OmitEmptyRoot bool // Hides the root checkbox when it has no children.

	// CompareFlatEntries overrides tree order for the flattened list.
	CompareFlatEntries func(left, right *tree.Node) int
}
