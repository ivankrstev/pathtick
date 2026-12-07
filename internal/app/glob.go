package app

import (
	"fmt"
	"path"
	"strings"

	"github.com/gobwas/glob"
)

type pathGlob struct {
	pattern  *glob.Pattern
	nameOnly bool
}

// compilePathGlobs builds a predicate that matches any of the supplied patterns.
func compilePathGlobs(patterns []string) (func(string) bool, error) {
	if len(patterns) == 0 {
		return nil, nil
	}

	compiler := glob.Compiler{Separators: []rune{'/'}, Globstar: true}
	compiled := make([]pathGlob, 0, len(patterns))
	for _, pattern := range patterns {
		expression := strings.TrimPrefix(pattern, "./")
		if expression == "" {
			return nil, fmt.Errorf("glob %q is empty", pattern)
		}
		matcher, err := compiler.Compile(expression)
		if err != nil {
			return nil, fmt.Errorf("invalid glob %q: %w", pattern, err)
		}
		// Check the original pattern for a slash to preserve root anchoring.
		// "cache" matches at any depth, while "./cache" matches only at the root.
		compiled = append(compiled, pathGlob{
			pattern:  matcher,
			nameOnly: !strings.Contains(pattern, "/"),
		})
	}

	return func(relativePath string) bool {
		name := path.Base(relativePath)
		for _, matcher := range compiled {
			candidate := relativePath
			if matcher.nameOnly {
				candidate = name
			}
			if matcher.pattern.Match(candidate) {
				return true
			}
		}
		return false
	}, nil
}
