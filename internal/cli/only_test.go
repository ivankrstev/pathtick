package cli_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivankrstev/pathtick/internal/cli"
)

func TestRootCmdOnly(t *testing.T) {
	projectDir := createProject(t)
	for _, dir := range []string{"docs/archive", "empty"} {
		if err := os.MkdirAll(filepath.Join(projectDir, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for path, contents := range map[string]string{
		"docs/archive/guide.md": "guide document",
		"docs/draft.txt":        "draft",
	} {
		if err := os.WriteFile(filepath.Join(projectDir, path), []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("README.md", filepath.Join(projectDir, "readme-link")); err != nil {
		t.Logf("cannot create symlink in this environment: %v", err)
	}

	tests := []struct {
		name  string
		flags []string
		want  string
		warn  string
	}{
		{
			name:  "directories include empty ones",
			flags: []string{"--only=dirs"},
			want:  "- [ ] project\\/\n  - [ ] docs\\/\n    - [ ] archive\\/\n  - [ ] empty\\/\n",
		},
		{
			name:  "nested files retain necessary parents",
			flags: []string{"--only", "FILES", "--include=*.md", "--ignore=README.md"},
			want:  "- [ ] project\\/\n  - [ ] docs\\/\n    - [ ] archive\\/\n      - [ ] guide\\.md\n",
		},
		{
			name:  "flat files retain relative paths and size sorting",
			flags: []string{"--only=files", "--flat", "--sort=size-desc", "--show-size"},
			want:  "- [ ] docs\\/archive\\/guide\\.md (14 B)\n- [ ] README\\.md (6 B)\n- [ ] docs\\/draft\\.txt (5 B)\n",
		},
		{
			name:  "directories retained by include survive kind pruning",
			flags: []string{"--only=dirs", "--flat", "--include=guide.md"},
			want:  "- [ ] docs\\/\n- [ ] docs\\/archive\\/\n",
		},
		{
			name:  "no files survive depth limit",
			flags: []string{"--only=files", "--depth=0"},
			warn:  "Warning: no entries match --only=files\n",
		},
		{
			name:  "no directories survive include",
			flags: []string{"--only=dirs", "--include=README.md"},
			warn:  "Warning: no entries match --only=dirs\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			command := cli.NewRootCmd()
			var stdout, stderr strings.Builder
			command.SetOut(&stdout)
			command.SetErr(&stderr)
			command.SetArgs(append([]string{projectDir, "--stdout", "--sort=asc"}, test.flags...))
			if err := command.Execute(); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if got, want := stdout.String(), "# project\n\n"+test.want; got != want {
				t.Errorf("stdout = %q, want %q", got, want)
			}
			if got := stderr.String(); got != test.warn {
				t.Errorf("stderr = %q, want %q", got, test.warn)
			}
		})
	}
}

func TestRootCmdOnlyConfigPrecedence(t *testing.T) {
	writeConfigTestFile(t, createGlobalConfigDir(t), "config.toml", `filter.only = "dirs"`)
	projectDir := createProject(t)
	if err := os.Mkdir(filepath.Join(projectDir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		conf string
		env  string
		flag string
		want string
	}{
		{name: "global config", want: "- [ ] docs\\/\n"},
		{name: "project overrides global", conf: `filter.only = " FILES "`, want: "- [ ] README\\.md\n"},
		{name: "env overrides project", conf: `filter.only = "files"`, env: "dirs", want: "- [ ] docs\\/\n"},
		{name: "flag clears inherited only", conf: `filter.only = "files"`, env: "dirs", flag: "--only=all", want: "- [ ] docs\\/\n- [ ] README\\.md\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			writeConfigTestFile(t, projectDir, "pathtick.toml", test.conf)
			if test.env != "" {
				t.Setenv("PATHTICK_ONLY", test.env)
			}
			args := []string{projectDir, "--stdout", "--flat", "--sort=asc", "--ignore=./pathtick.toml"}
			if test.flag != "" {
				args = append(args, test.flag)
			}
			command := cli.NewRootCmd()
			var stdout strings.Builder
			command.SetOut(&stdout)
			command.SetArgs(args)
			if err := command.Execute(); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if got, want := stdout.String(), "# project\n\n"+test.want; got != want {
				t.Errorf("stdout = %q, want %q", got, want)
			}
		})
	}
}

func TestRootCmdRejectsInvalidOnly(t *testing.T) {
	for _, source := range []string{"flag", "env"} {
		t.Run(source, func(t *testing.T) {
			args := []string{createProject(t), "--stdout"}
			want := `unsupported --only "links"`
			if source == "env" {
				t.Setenv("PATHTICK_ONLY", "links")
				want = "PATHTICK_ONLY: " + want
			} else {
				args = append(args, "--only=links")
			}
			command := cli.NewRootCmd()
			command.SetArgs(args)
			err := command.Execute()
			if _, ok := errors.AsType[*cli.UsageError](err); !ok || !strings.Contains(err.Error(), want) {
				t.Fatalf("Execute() error = %v, want a usage error containing %q", err, want)
			}
		})
	}
}
