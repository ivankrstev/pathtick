package app

import (
	"strings"
	"testing"
)

func TestCompilePathGlobs(t *testing.T) {
	tests := []struct {
		pattern string
		match   []string
		miss    []string
	}{
		{"cache", []string{"cache", "src/cache"}, []string{"Cache", "src/cache.tmp"}},
		{"./cache", []string{"cache"}, []string{"src/cache"}},
		{"*.log", []string{"main.log", "src/main.log"}, []string{"main.LOG", "log/main.txt"}},
		{"logs/*.log", []string{"logs/main.log"}, []string{"logs/deep/main.log", "src/logs/main.log"}},
		{"docs/**/draft?.md", []string{"docs/draft1.md", "docs/a/b/draft2.md"}, []string{"docs/draft10.md", "src/docs/draft1.md"}},
		{"{build,dist}", []string{"build", "src/dist"}, []string{"distribution"}},
		{"data[0-9].txt", []string{"src/data1.txt"}, []string{"dataa.txt"}},
		{`report\[draft\].md`, []string{"report[draft].md"}, []string{"reportd.md"}},
	}
	for _, test := range tests {
		t.Run(test.pattern, func(t *testing.T) {
			match, err := compilePathGlobs([]string{test.pattern})
			if err != nil {
				t.Fatalf("compilePathGlobs() error = %v", err)
			}
			for _, relativePath := range test.match {
				if !match(relativePath) {
					t.Errorf("pattern did not match %q", relativePath)
				}
			}
			for _, relativePath := range test.miss {
				if match(relativePath) {
					t.Errorf("pattern unexpectedly matched %q", relativePath)
				}
			}
		})
	}
}

func TestCompilePathGlobsRejectsInvalidPatterns(t *testing.T) {
	for _, pattern := range []string{"", "./", "[oops", "{a,b", `trailing\`} {
		t.Run(pattern, func(t *testing.T) {
			match, err := compilePathGlobs([]string{"valid", pattern})
			if err == nil || !strings.Contains(err.Error(), "glob") {
				t.Fatalf("compilePathGlobs() error = %v, want a glob error", err)
			}
			if match != nil {
				t.Error("compilePathGlobs() returned a matcher for an invalid pattern list")
			}
		})
	}
}
