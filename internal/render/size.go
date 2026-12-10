package render

import (
	"fmt"

	"github.com/ivankrstev/pathtick/internal/tree"
)

func sizeSuffix(node *tree.Node) string {
	if node.SizeBytes == nil {
		return ""
	}
	return fmt.Sprintf(" (%d B)", *node.SizeBytes)
}
