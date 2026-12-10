package render

import (
	"fmt"

	"github.com/ivankrstev/pathtick/internal/tree"
)

func (options Options) sizeSuffix(node *tree.Node) string {
	if !options.ShowSize || node.SizeBytes == nil {
		return ""
	}
	return fmt.Sprintf(" (%d B)", *node.SizeBytes)
}
