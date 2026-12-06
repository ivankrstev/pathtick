package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivankrstev/pathtick/internal/cli"
)

func TestRootCmdRespectGitIgnore(t *testing.T) {
	projectDir := t.TempDir()
	files := map[string]string{
		".gitignore": "# project rules\n*.log\n!keep.log\n!again.log\nagain.log\n" +
			"/anchored.txt\nblocked/\n!blocked/keep.txt\ncache/\n**/scratch/*.tmp\n" +
			"\\#private\n\\!literal\n[invalid\n!.git/\n",
		".git/HEAD":               "",
		"src/.git/HEAD":           "",
		"other/.git":              "",
		"src/.gitignore":          "!local.log\nkeep.log\n/local-only.txt\n",
		"blocked/.gitignore":      "!keep.txt\n",
		"blocked/keep.txt":        "",
		"root.log":                "",
		"keep.log":                "",
		"again.log":               "",
		"anchored.txt":            "",
		"src/anchored.txt":        "",
		"src/local.log":           "",
		"src/keep.log":            "",
		"src/local-only.txt":      "",
		"src/deep/local-only.txt": "",
		"other/keep.log":          "",
		"other/local.log":         "",
		"other/local-only.txt":    "",
		"cache/item.txt":          "",
		"other/cache":             "",
		"scratch/item.tmp":        "",
		"src/scratch/item.tmp":    "",
		"#private":                "",
		"!literal":                "",
		"[invalid":                "",
	}
	for path, data := range files {
		fullPath := filepath.Join(projectDir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatalf("create parent directory for %q: %v", path, err)
		}
		if err := os.WriteFile(fullPath, []byte(data), 0o644); err != nil {
			t.Fatalf("create file %q: %v", path, err)
		}
	}

	tests := []struct {
		name  string
		flags []string
		keep  []string
		drop  []string
	}{
		{
			name: "off by default",
			keep: []string{"root.log", "blocked/keep.txt", "src/keep.log", ".git/HEAD", "src/.git/HEAD", "other/.git"},
		},
		{
			name:  "skip Git metadata directories",
			flags: []string{"--respect-gitignore"},
			keep:  []string{".gitignore", "src", "other/.git"},
			drop:  []string{".git", ".git/HEAD", "src/.git", "src/.git/HEAD"},
		},
		{
			name:  "scoped rules and negations",
			flags: []string{"--respect-gitignore", "--skip-hidden"},
			keep: []string{
				".", "keep.log", "src/local.log", "src/anchored.txt", "src/deep/local-only.txt",
				"other/keep.log", "other/local-only.txt", "other/cache", "[invalid",
			},
			drop: []string{
				".gitignore", "src/.gitignore", "root.log", "again.log", "anchored.txt",
				"src/keep.log", "src/local-only.txt", "other/local.log", "blocked",
				"blocked/keep.txt", "cache", "scratch/item.tmp", "src/scratch/item.tmp",
				"#private", "!literal",
			},
		},
		{
			name: "combined with CLI globs",
			flags: []string{
				"--respect-gitignore", "--ignore", "./keep.log", "--ignore", "src",
				"--include", "*.log", "--include", "blocked/keep.txt",
			},
			keep: []string{".", "other", "other/keep.log"},
			drop: []string{"keep.log", "root.log", "other/local.log", "src", "src/local.log", "blocked"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			command := cli.NewRootCmd()
			var stdout strings.Builder
			command.SetOut(&stdout)
			command.SetArgs(append([]string{"--stdout", "--format", "html", projectDir}, test.flags...))

			if err := command.Execute(); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			got := stdout.String()
			for _, path := range test.keep {
				if !strings.Contains(got, `data-relative-path="`+path+`"`) {
					t.Errorf("output is missing %q", path)
				}
			}
			for _, path := range test.drop {
				if strings.Contains(got, `data-relative-path="`+path+`"`) {
					t.Errorf("output contains excluded path %q", path)
				}
			}
		})
	}
}
