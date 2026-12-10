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
				"- [ ] project\n",
				"  - [ ] README\\.md\n",
				"    - [ ] empty\n",
			},
		},
		{
			name:  "nested Markdown",
			flags: []string{"--show-size"},
			want: []string{
				"- [ ] project\n",
				"  - [ ] README\\.md (6 B)\n",
				"  - [ ] docs\n",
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
				`data-relative-path="docs"><input type="checkbox"> docs</label>`,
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
