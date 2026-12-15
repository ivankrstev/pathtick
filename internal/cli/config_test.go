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
	globalConfigDir := createGlobalConfigDir(t)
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
		name     string
		config   string
		env      string
		location string
		want     string
	}{
		{name: "unknown key", config: "[scan]\nskip-hiddden = true", location: ":2:1:", want: `unknown setting "scan.skip-hiddden"`},
		{name: "unknown inline key", config: "scan = { typo = true }", location: ":1:10:", want: `unknown setting "scan.typo"`},
		{name: "unknown table", config: "[scann]", location: ":1:2:", want: `unknown setting "scann"`},
		{name: "wrong boolean type", config: "[scan]\nskip-hidden=2", location: ":2:13:", want: "scan.skip-hidden must be true or false (got 2)"},
		{name: "wrong integer type", config: `scan.depth = "2"`, location: ":1:14:", want: `scan.depth must be an integer (got "2")`},
		{name: "wrong inline type", config: "scan = { skip-hidden = 2 }", location: ":1:24:", want: "scan.skip-hidden must be true or false (got 2)"},
		{name: "wrong string type", config: "display.title = true", location: ":1:17:", want: "display.title must be a quoted string (got true)"},
		{name: "wrong list type", config: `filter.ignore = "build"`, location: ":1:17:", want: `filter.ignore must be an array of strings (got "build")`},
		{name: "wrong list element type", config: "filter.ignore = ['a', 2, 'b']", location: ":1:23:", want: "filter.ignore must contain only strings (got 2)"},
		{name: "wrong table type", config: "scan = true", location: ":1:8:", want: "scan must be a table (got true)"},
		{name: "invalid sort", config: `display = { sort = "reverse" }`, location: ":1:20:", want: `display.sort must be one of none, asc, desc, size-asc, size-desc (got "reverse")`},
		{name: "invalid kind filter", config: `filter.only = "links"`, location: ":1:15:", want: `filter.only must be one of dirs, files, all (got "links")`},
		{name: "invalid format", config: `output.format = "json"`, location: ":1:17:", want: `output.format must be one of md, html, both (got "json")`},
		{name: "invalid syntax", config: "scan.skip-hidden = tru", location: ":1:20:", want: `toml: expected keyword "true"`},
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
			if test.location != "" {
				wantLocation := filepath.Join(projectDir, "pathtick.toml") + test.location
				if !strings.HasPrefix(err.Error(), wantLocation) {
					t.Errorf("Execute() error = %q, want location %q", err, wantLocation)
				}
			}
		})
	}
}

func TestRootCmdGlobalConfigError(t *testing.T) {
	configDir := createGlobalConfigDir(t)
	writeConfigTestFile(t, configDir, "config.toml", "scan.skip-hidden = 2")
	command := cli.NewRootCmd()
	command.SetArgs([]string{createProject(t), "--skip-hidden=true"})
	err := command.Execute()
	want := filepath.Join(configDir, "config.toml") + ":1:20: scan.skip-hidden must be true or false (got 2)"
	if _, ok := errors.AsType[*cli.UsageError](err); !ok || err.Error() != want {
		t.Fatalf("Execute() error = %v, want a usage error %q", err, want)
	}
}

func TestRootCmdDepthRangeErrorReportsSource(t *testing.T) {
	configDir := createGlobalConfigDir(t)
	writeConfigTestFile(t, configDir, "config.toml", "[scan]\ndepth = -10")
	globalSource := filepath.Join(configDir, "config.toml") + ":2:9: scan.depth"

	tests := []struct {
		name        string
		project     string
		env         string
		flag        string
		wantMessage string
	}{
		{name: "global", wantMessage: globalSource + " must be -1 or greater, got -10"},
		{name: "global inherited", project: "scan.skip-hidden = true", wantMessage: globalSource + " must be -1 or greater, got -10"},
		{name: "project repeats global value", project: "scan = { depth = -10 }", wantMessage: "pathtick.toml:1:18: scan.depth must be -1 or greater, got -10"},
		{name: "environment", project: "scan.depth = -20", env: "-30", wantMessage: "PATHTICK_DEPTH must be -1 or greater, got -30"},
		{name: "flag", project: "scan.depth = -20", env: "-30", flag: "--depth=-40", wantMessage: "--depth must be -1 or greater, got -40"},
		{name: "valid project override", project: "scan.depth = 0"},
		{name: "valid environment override", env: "0"},
		{name: "valid flag override", flag: "--depth=0"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			projectDir := createProject(t)
			if test.project != "" {
				writeConfigTestFile(t, projectDir, "pathtick.toml", test.project)
			}
			if test.env != "" {
				t.Setenv("PATHTICK_DEPTH", test.env)
			}
			args := []string{projectDir, "--stdout"}
			if test.flag != "" {
				args = append(args, test.flag)
			}
			command := cli.NewRootCmd()
			command.SetArgs(args)
			var stdout strings.Builder
			command.SetOut(&stdout)
			err := command.Execute()
			if test.wantMessage == "" {
				if err != nil {
					t.Fatalf("Execute() error = %v, want a successful override", err)
				}
				return
			}
			if _, ok := errors.AsType[*cli.UsageError](err); !ok || !strings.HasSuffix(err.Error(), test.wantMessage) {
				t.Fatalf("Execute() error = %v, want a usage error ending in %q", err, test.wantMessage)
			}
		})
	}
}

func TestRootCmdOutputDirExpandsHome(t *testing.T) {
	tests := []struct {
		name        string
		project     string
		env         string
		flag        string
		wantDir     string
		relativeDir bool
	}{
		{name: "global config", wantDir: "global-checklists"},
		{name: "native separator in project config", project: "output.dir = '" + filepath.FromSlash("~/native-checklists") + "'", wantDir: "native-checklists"},
		{name: "literal tilde in project config", project: `output.dir = "./~/checklists"`, wantDir: "~/checklists", relativeDir: true},
		{name: "environment override", project: `output.dir = "project-checklists"`, env: "~/env-checklists", wantDir: "env-checklists"},
		{name: "flag override", env: "~/env-checklists", flag: "--output-dir=~/cli-checklists", wantDir: "cli-checklists"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			configDir := createGlobalConfigDir(t)
			writeConfigTestFile(t, configDir, "config.toml", `output.dir = "~/global-checklists"`)
			home, err := os.UserHomeDir()
			if err != nil {
				t.Fatal(err)
			}
			workingDir := t.TempDir()
			t.Chdir(workingDir)
			projectDir := createProject(t)
			if test.project != "" {
				writeConfigTestFile(t, projectDir, "pathtick.toml", test.project)
			}
			if test.env != "" {
				t.Setenv("PATHTICK_OUTPUT_DIR", test.env)
			}

			command := cli.NewRootCmd()
			args := []string{projectDir}
			if test.flag != "" {
				args = append(args, test.flag)
			}
			command.SetArgs(args)
			if err := command.Execute(); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}

			base := home
			if test.relativeDir {
				base = workingDir
			}
			report := filepath.Join(base, filepath.FromSlash(test.wantDir), "pathtick.md")
			if _, err := os.Stat(report); err != nil {
				t.Fatalf("look up export: %v", err)
			}
		})
	}
}

func createGlobalConfigDir(t *testing.T) string {
	t.Helper()
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("AppData", configHome)
	t.Setenv("HOME", configHome)
	t.Setenv("USERPROFILE", configHome)
	t.Setenv("home", configHome)
	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	configDir = filepath.Join(configDir, "pathtick")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	return configDir
}

func writeConfigTestFile(t *testing.T, dir, name, contents string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}
