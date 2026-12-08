package cli_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivankrstev/pathtick/internal/cli"
)

func TestMain(m *testing.M) {
	// Keep CLI tests independent of the developer's personal settings.
	for _, name := range []string{"XDG_CONFIG_HOME", "AppData", "HOME", "home"} {
		_ = os.Unsetenv(name)
	}
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(strings.ToUpper(name), "PATHTICK_") {
			_ = os.Unsetenv(name)
		}
	}
	os.Exit(m.Run())
}

func TestRootCmdConfigPrecedence(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("AppData", configHome)
	t.Setenv("HOME", configHome)
	t.Setenv("home", configHome)
	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	globalConfigDir := filepath.Join(configDir, "pathtick")
	if err := os.MkdirAll(globalConfigDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeConfigTestFile(t, globalConfigDir, "config.toml", `
[scan]
depth = 1
skip-hidden = true
[filter]
ignore = ["README.md"]
[display]
title = "Global title"
[output]
format = "HTML"
stdout = true
name = "export"
`)

	projectDir := createProject(t)
	t.Chdir(filepath.Dir(projectDir))
	writeConfigTestFile(t, ".", "pathtick.toml", `display.title = "Working directory title"`)
	writeConfigTestFile(t, projectDir, ".hidden", "")
	writeConfigTestFile(t, projectDir, "one,two.txt", "")
	writeConfigTestFile(t, projectDir, "other.txt", "")
	if err := os.Mkdir(filepath.Join(projectDir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeConfigTestFile(t, projectDir, "docs/nested.txt", "")
	writeConfigTestFile(t, projectDir, "pathtick.toml", `
[scan]
skip-hidden = false
[filter]
ignore = []
[display]
title = "Project title"
`)

	tests := []struct {
		name    string
		env     map[string]string
		flags   []string
		want    []string
		exclude []string
	}{
		{
			name:    "project inherits global format and depth",
			want:    []string{"<title>Project title</title>", "README.md", ".hidden"},
			exclude: []string{"nested.txt"},
		},
		{
			name:    "environment overrides both files",
			env:     map[string]string{"PATHTICK_DEPTH": "2", "PATHTICK_TITLE": "Environment title", "PATHTICK_IGNORE": `["one,two.txt"]`},
			want:    []string{"<title>Environment title</title>", "README.md", "docs/nested.txt"},
			exclude: []string{"one,two.txt"},
		},
		{
			name:    "explicit flags replace environment values",
			env:     map[string]string{"PATHTICK_TITLE": "Environment title", "PATHTICK_IGNORE": `["other.txt"]`, "PATHTICK_SKIP_HIDDEN": "true"},
			flags:   []string{"--title=CLI title", "--skip-hidden=false", "--ignore=one,two.txt", "-i", "README.md"},
			want:    []string{"<title>CLI title</title>", ".hidden", "other.txt"},
			exclude: []string{"one,two.txt", "README.md"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for key, value := range test.env {
				t.Setenv(key, value)
			}
			command := cli.NewRootCmd()
			command.SetArgs(append([]string{"./project"}, test.flags...))
			var stdout strings.Builder
			command.SetOut(&stdout)
			if err := command.Execute(); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			for _, text := range test.want {
				if !strings.Contains(stdout.String(), text) {
					t.Errorf("output does not contain %q", text)
				}
			}
			for _, text := range test.exclude {
				if strings.Contains(stdout.String(), text) {
					t.Errorf("output unexpectedly contains %q", text)
				}
			}
		})
	}
}

func TestRootCmdConfigErrors(t *testing.T) {
	tests := []struct {
		name   string
		config string
		env    string
		want   string
	}{
		{name: "unknown key", config: "scan.skip-hiddden = true", want: "unknown field"},
		{name: "wrong type", config: `scan.depth = "2"`, want: "config"},
		{name: "invalid enum", config: `output.format = "json"`, want: `unsupported --format "json"`},
		{name: "invalid combination", config: "output.stdout = true\noutput.format = 'both'", want: "--stdout and --format=both"},
		{name: "invalid environment list", env: "build,dist", want: "PATHTICK_IGNORE"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			projectDir := createProject(t)
			writeConfigTestFile(t, projectDir, "pathtick.toml", test.config)
			if test.env != "" {
				t.Setenv("PATHTICK_IGNORE", test.env)
			}
			command := cli.NewRootCmd()
			command.SetArgs([]string{projectDir})
			err := command.Execute()
			if _, ok := errors.AsType[*cli.UsageError](err); !ok || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Execute() error = %v, want a usage error containing %q", err, test.want)
			}
		})
	}
}

func writeConfigTestFile(t *testing.T, dir, name, contents string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}
