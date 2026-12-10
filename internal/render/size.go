package render

import (
	"fmt"

	"github.com/ivankrstev/pathtick/internal/tree"
)

func (options Options) sizeSuffix(node *tree.Node) string {
	if !options.ShowSize || node.SizeBytes == nil {
		return ""
	}
	size := *node.SizeBytes
	if size < 1000 {
		return fmt.Sprintf(" (%d B)", size)
	}

	units := [...]string{"KB", "MB", "GB", "TB", "PB", "EB"}
	unitSize := int64(1000)
	unit := 0
	// Move to the next unit when rounding would display 1000 of this unit.
	for unit < len(units)-1 && size >= 1000*unitSize-unitSize/20 {
		unitSize *= 1000
		unit++
	}

	whole, remainder := size/unitSize, size%unitSize
	tenths := whole*10 + (remainder+unitSize/20)/(unitSize/10)
	if tenths%10 == 0 {
		return fmt.Sprintf(" (%d %s)", tenths/10, units[unit])
	}
	return fmt.Sprintf(" (%d.%d %s)", tenths/10, tenths%10, units[unit])
}
