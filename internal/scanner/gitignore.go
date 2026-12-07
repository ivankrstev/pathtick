package scanner

import (
	"os"
	"path/filepath"

	"github.com/git-pkgs/gitignore"
)

// loadGitIgnore adds the current directory's rules after its ancestors' rules.
// The matcher scopes them to descendants of this directory.
func loadGitIgnore(rules *gitignore.Matcher, directoryPath, relativePath string, entries []os.DirEntry) error {
	for _, entry := range entries {
		if entry.Name() != ".gitignore" || !entry.Type().IsRegular() {
			continue
		}

		ignorePath := filepath.Join(directoryPath, entry.Name())
		data, err := os.ReadFile(ignorePath)
		if err != nil {
			return newScanError("cannot read ignore file", ignorePath, err)
		}

		scope := filepath.ToSlash(relativePath)
		if scope == "." {
			scope = ""
		}
		rules.AddPatterns(data, scope)
		break
	}
	return nil
}
