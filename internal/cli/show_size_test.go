package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivankrstev/pathtick/internal/cli"
)

func TestRootCmdShowSize(t *testing.T) {
	projectDir := createProject(t)
	docsDir := filepath.Join(projectDir, "docs")
	if err := os.Mkdir(docsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docsDir, "empty"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		flags []string
		want  []string
	}{
		{
			name: "off by default",
			want: []string{
				"- [ ] project\\/\n",
				"  - [ ] README\\.md\n",
				"    - [ ] empty\n",
			},
		},
		{
			name:  "nested Markdown",
			flags: []string{"--show-size"},
			want: []string{
				"- [ ] project\\/\n",
				"  - [ ] README\\.md (6 B)\n",
				"  - [ ] docs\\/\n",
				"    - [ ] empty (0 B)\n",
			},
		},
		{
			name:  "flat Markdown",
			flags: []string{"--show-size", "--flat"},
			want:  []string{"\n- [ ] docs\\/empty (0 B)\n"},
		},
		{
			name:  "nested HTML",
			flags: []string{"--show-size", "--format", "html"},
			want: []string{
				`data-relative-path="README.md"><input type="checkbox"> README.md (6 B)</label>`,
				`data-relative-path="docs"><input type="checkbox"> docs/</label>`,
				`data-relative-path="docs/empty"><input type="checkbox"> empty (0 B)</label>`,
			},
		},
		{
			name:  "flat HTML",
			flags: []string{"--show-size", "--flat", "--format", "html"},
			want:  []string{`data-relative-path="docs/empty"><input type="checkbox"> docs/empty (0 B)</label>`},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			command := cli.NewRootCmd()
			var stdout strings.Builder
			command.SetOut(&stdout)
			command.SetArgs(append([]string{"--stdout", projectDir}, test.flags...))
			if err := command.Execute(); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			for _, want := range test.want {
				if !strings.Contains(stdout.String(), want) {
					t.Errorf("stdout missing %q", want)
				}
			}
		})
	}
}

func TestRootCmdSortBySize(t *testing.T) {
	projectDir := createProject(t)
	if err := os.Mkdir(filepath.Join(projectDir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, contents := range map[string]string{
		"empty": "", "alpha": "abcdef", "z": "1234567890",
		"docs/a": "1234567890", "docs/z": "1",
	} {
		if err := os.WriteFile(filepath.Join(projectDir, filepath.FromSlash(path)), []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		order string
		want  string
	}{
		{
			order: "size-asc",
			want: "# project\n\n- [ ] project\\/\n" +
				"  - [ ] empty\n  - [ ] alpha\n  - [ ] README\\.md\n  - [ ] z\n" +
				"  - [ ] docs\\/\n    - [ ] z\n    - [ ] a\n",
		},
		{
			order: "size-desc",
			want: "# project\n\n- [ ] project\\/\n" +
				"  - [ ] z\n  - [ ] alpha\n  - [ ] README\\.md\n  - [ ] empty\n" +
				"  - [ ] docs\\/\n    - [ ] a\n    - [ ] z\n",
		},
	}
	for _, test := range tests {
		t.Run(test.order, func(t *testing.T) {
			command := cli.NewRootCmd()
			var stdout strings.Builder
			command.SetOut(&stdout)
			command.SetArgs([]string{"--stdout", "--sort", test.order, projectDir})
			if err := command.Execute(); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if got := stdout.String(); got != test.want {
				t.Errorf("stdout = %q, want %q", got, test.want)
			}
		})
	}
}

func TestRootCmdFlatSortBySize(t *testing.T) {
	projectDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(projectDir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, size := range map[string]int{"empty": 0, "visible": 1499, "docs/nested": 1500} {
		if err := os.WriteFile(filepath.Join(projectDir, filepath.FromSlash(path)), []byte(strings.Repeat("x", size)), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		order string
		paths []string
	}{
		{order: "size-asc", paths: []string{"empty", "visible", "docs/nested", "docs"}},
		{order: "size-desc", paths: []string{"docs/nested", "visible", "empty", "docs"}},
	}
	sizes := map[string]string{"empty": " (0 B)", "visible": " (1.5 KB)", "docs/nested": " (1.5 KB)"}
	for _, test := range tests {
		t.Run(test.order, func(t *testing.T) {
			outputDir := t.TempDir()
			command := cli.NewRootCmd()
			command.SetArgs([]string{
				"--flat", "--sort", test.order, "--show-size", "--format=both",
				"--output-dir", outputDir, "--output-name", "checklist", "--title", "Checklist", projectDir,
			})
			if err := command.Execute(); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}

			wantMarkdown := "# Checklist\n\n"
			var wantHTML strings.Builder
			for _, path := range test.paths {
				label := path + sizes[path]
				if path == "docs" {
					label = "docs/"
				}
				wantMarkdown += "- [ ] " + strings.ReplaceAll(label, "/", `\/`) + "\n"
				wantHTML.WriteString(`      <li><label data-relative-path="` + path +
					`"><input type="checkbox"> ` + label + "</label></li>\n")
			}

			markdown, err := os.ReadFile(filepath.Join(outputDir, "checklist.md"))
			if err != nil {
				t.Fatal(err)
			}
			if string(markdown) != wantMarkdown {
				t.Errorf("Markdown output = %q, want %q", markdown, wantMarkdown)
			}

			html, err := os.ReadFile(filepath.Join(outputDir, "checklist.html"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(html), wantHTML.String()) {
				t.Errorf("HTML output missing checklist rows in order:\n%s", wantHTML.String())
			}
		})
	}
}
