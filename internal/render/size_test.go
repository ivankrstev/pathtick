package render

import (
	"math"
	"testing"

	"github.com/ivankrstev/pathtick/internal/tree"
)

func TestSizeSuffixUsesDecimalUnits(t *testing.T) {
	tests := []struct {
		size int64
		want string
	}{
		{0, " (0 B)"},
		{999, " (999 B)"},
		{1000, " (1 KB)"},
		{1050, " (1.1 KB)"},
		{1500, " (1.5 KB)"},
		{999_949, " (999.9 KB)"},
		{999_950, " (1 MB)"},
		{2_350_000, " (2.4 MB)"},
		{3_200_000_000, " (3.2 GB)"},
		{math.MaxInt64, " (9.2 EB)"},
	}

	options := Options{ShowSize: true}
	for _, test := range tests {
		node := tree.Node{SizeBytes: &test.size}
		if got := options.sizeSuffix(&node); got != test.want {
			t.Errorf("sizeSuffix(%d) = %q, want %q", test.size, got, test.want)
		}
	}
}
