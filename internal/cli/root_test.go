package cli_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivankrstev/pathtick/internal/cli"
)

func TestRootCmdStdout(t *testing.T) {
	projectDir := createProject(t)
	command := cli.NewRootCmd()
	var stdout strings.Builder
	command.SetOut(&stdout)
	command.SetArgs([]string{"--stdout", "-t", "CLI title", "-f", "md", projectDir})

	if err := command.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	want := "# CLI title\n\n" +
		"- [ ] project\\/\n" +
		"  - [ ] README\\.md\n"
	if got := stdout.String(); got != want {
		t.Errorf("command stdout:\ngot:\n%q\nwant:\n%q", got, want)
	}
}

func TestRootCmdDepthLimitsStdout(t *testing.T) {
	projectDir := createProject(t)
	nestedDir := filepath.Join(projectDir, "nested")
	nestedChildDir := filepath.Join(nestedDir, "child")
	if err := os.MkdirAll(nestedChildDir, 0o755); err != nil {
		t.Fatalf("create nested directories: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nestedDir, "inside.txt"), []byte("inside"), 0o644); err != nil {
		t.Fatalf("create nested file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nestedChildDir, "deep.txt"), []byte("deep"), 0o644); err != nil {
		t.Fatalf("create deep file: %v", err)
	}

	command := cli.NewRootCmd()
	var stdout strings.Builder
	command.SetOut(&stdout)
	command.SetArgs([]string{"--stdout", "--depth", "1", projectDir})

	if err := command.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	for _, want := range []string{
		"- [ ] project\\/",
		"README\\.md",
		"nested",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("command output does not contain %q:\n%s", want, stdout.String())
		}
	}

	for _, excluded := range []string{"inside.txt", "child", "deep.txt"} {
		if strings.Contains(stdout.String(), excluded) {
			t.Errorf("command output unexpectedly contains %q:\n%s", excluded, stdout.String())
		}
	}
}

func TestRootCmdTraversalFilters(t *testing.T) {
	projectDir := filepath.Join(t.TempDir(), ".project")
	for _, dir := range []string{".cache", "nested"} {
		if err := os.MkdirAll(filepath.Join(projectDir, dir), 0o755); err != nil {
			t.Fatalf("create directory %q: %v", dir, err)
		}
	}
	for _, path := range []string{"README.md", ".cache/inside.txt", "nested/.settings"} {
		if err := os.WriteFile(filepath.Join(projectDir, path), nil, 0o644); err != nil {
			t.Fatalf("create file %q: %v", path, err)
		}
	}
	for path, target := range map[string]string{
		"file-link":          "README.md",
		"directory-link":     "nested",
		"nested/broken-link": "missing",
	} {
		if err := os.Symlink(filepath.Join(projectDir, target), filepath.Join(projectDir, path)); err != nil {
			t.Skipf("cannot create symlink %q in this environment: %v", path, err)
		}
	}

	tests := []struct {
		name         string
		flags        []string
		wantHidden   bool
		wantSymlinks bool
	}{
		{name: "defaults", wantHidden: true, wantSymlinks: true},
		{name: "skip hidden", flags: []string{"--skip-hidden"}, wantSymlinks: true},
		{name: "skip symlinks", flags: []string{"--skip-symlinks"}, wantHidden: true},
		{name: "skip both", flags: []string{"--skip-hidden", "--skip-symlinks"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			command := cli.NewRootCmd()
			var stdout strings.Builder
			command.SetOut(&stdout)
			args := append([]string{"--stdout", "--format", "html", projectDir}, test.flags...)
			command.SetArgs(args)

			if err := command.Execute(); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}

			got := stdout.String()
			for path, want := range map[string]bool{
				".":                  true,
				"README.md":          true,
				"nested":             true,
				".cache":             test.wantHidden,
				".cache/inside.txt":  test.wantHidden,
				"nested/.settings":   test.wantHidden,
				"file-link":          test.wantSymlinks,
				"directory-link":     test.wantSymlinks,
				"nested/broken-link": test.wantSymlinks,
			} {
				if found := strings.Contains(got, `data-relative-path="`+path+`"`); found != want {
					t.Errorf("output contains path %q = %t, want %t", path, found, want)
				}
			}
		})
	}
}

func TestRootCmdIgnore(t *testing.T) {
	projectDir := createProject(t)
	// The files "one" and "two.txt" catch accidental splitting of the glob
	// "one,two.txt".
	for _, path := range []string{"build/inside.txt", "src/build/keep.txt", "src/run.log", "one,two.txt", "one", "two.txt"} {
		fullPath := filepath.Join(projectDir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatalf("create parent directory for %q: %v", path, err)
		}
		if err := os.WriteFile(fullPath, nil, 0o644); err != nil {
			t.Fatalf("create file %q: %v", path, err)
		}
	}

	command := cli.NewRootCmd()
	var stdout strings.Builder
	command.SetOut(&stdout)
	command.SetArgs([]string{
		"--stdout", "--format", "html", "--ignore", "./build", "-i", "*.log",
		"--ignore=one,two.txt", projectDir,
	})

	if err := command.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	got := stdout.String()
	for _, path := range []string{".", "README.md", "src/build/keep.txt", "one", "two.txt"} {
		if !strings.Contains(got, `data-relative-path="`+path+`"`) {
			t.Errorf("output is missing %q", path)
		}
	}
	for _, path := range []string{"build", "build/inside.txt", "src/run.log", "one,two.txt"} {
		if strings.Contains(got, `data-relative-path="`+path+`"`) {
			t.Errorf("output contains ignored path %q", path)
		}
	}
}

func TestRootCmdInclude(t *testing.T) {
	projectDir := createProject(t)
	for _, path := range []string{
		"LICENSE", "docs/nested/guide.md", "docs/nested/notes.txt",
		"assets/image.png", "vendor/guide.md", "draft.md",
	} {
		fullPath := filepath.Join(projectDir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatalf("create parent directory for %q: %v", path, err)
		}
		if err := os.WriteFile(fullPath, nil, 0o644); err != nil {
			t.Fatalf("create file %q: %v", path, err)
		}
	}

	command := cli.NewRootCmd()
	var stdout strings.Builder
	command.SetOut(&stdout)
	command.SetArgs([]string{
		"--stdout", "--sort", "asc", "--include", "*.md", "--include=./LICENSE",
		"--include", "./assets", "--ignore", "vendor", "--ignore", "draft.md", projectDir,
	})
	if err := command.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	want := "# project\n\n" +
		"- [ ] project\\/\n" +
		"  - [ ] assets\\/\n" +
		"  - [ ] docs\\/\n" +
		"    - [ ] nested\\/\n" +
		"      - [ ] guide\\.md\n" +
		"  - [ ] LICENSE\n" +
		"  - [ ] README\\.md\n"
	if got := stdout.String(); got != want {
		t.Errorf("command stdout:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestRootCmdIncludeWithoutMatches(t *testing.T) {
	command := cli.NewRootCmd()
	var stdout strings.Builder
	command.SetOut(&stdout)
	command.SetArgs([]string{"--stdout", "--include", "*.png", createProject(t)})

	if err := command.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got, want := stdout.String(), "# project\n\n- [ ] project\\/\n"; got != want {
		t.Errorf("command stdout = %q, want %q", got, want)
	}
}

func TestRootCmdRejectsInvalidFilterGlobs(t *testing.T) {
	projectDir := createProject(t)
	for _, flag := range []string{"--ignore", "--include"} {
		t.Run(flag, func(t *testing.T) {
			command := cli.NewRootCmd()
			var stdout strings.Builder
			command.SetOut(&stdout)
			command.SetArgs([]string{"--stdout", "--depth", "0", flag, "[oops", projectDir})

			err := command.Execute()
			if _, ok := errors.AsType[*cli.UsageError](err); !ok {
				t.Fatalf("Execute() error = %v, want a usage error", err)
			}
			if want := flag + `: invalid glob "[oops"`; !strings.Contains(err.Error(), want) {
				t.Errorf("Execute() error = %q, want it to contain %q", err, want)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want no output", stdout.String())
			}
		})
	}
}

func TestRootCmdSortFlag(t *testing.T) {
	projectDir := createProject(t)
	for name, contents := range map[string]string{
		"a":           "a",
		"PathTick.md": "PathTick",
		"zeta.txt":    "zeta",
	} {
		if err := os.WriteFile(filepath.Join(projectDir, name), []byte(contents), 0o644); err != nil {
			t.Fatalf("create file %q: %v", name, err)
		}
	}

	command := cli.NewRootCmd()
	var stdout strings.Builder
	command.SetOut(&stdout)
	command.SetArgs([]string{"--stdout", "--sort", "desc", projectDir})

	if err := command.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	got := stdout.String()
	orderedLines := []string{
		"  - [ ] zeta\\.txt\n",
		"  - [ ] README\\.md\n",
		"  - [ ] PathTick\\.md\n",
		"  - [ ] a\n",
	}
	previousIndex := -1
	for _, line := range orderedLines {
		index := strings.Index(got, line)
		if index == -1 {
			t.Fatalf("command output does not contain %q:\n%s", line, got)
		}
		if index <= previousIndex {
			t.Errorf("command output does not order entries as %v:\n%s", orderedLines, got)
			break
		}
		previousIndex = index
	}
}

func TestRootCmdHTMLToStdout(t *testing.T) {
	projectDir := createProject(t)
	command := cli.NewRootCmd()
	var stdout strings.Builder
	command.SetOut(&stdout)
	command.SetArgs([]string{"--stdout", "--format", "html", projectDir})

	if err := command.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	for _, want := range []string{
		"<!doctype html>",
		"<title>project</title>",
		"<input type=\"checkbox\"> README.md",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("command stdout does not contain %q:\n%s", want, stdout.String())
		}
	}
}

func TestRootCmdHTMLFormat(t *testing.T) {
	projectDir := createProject(t)
	outputDir := t.TempDir()
	command := cli.NewRootCmd()
	command.SetArgs([]string{
		"--format", "html",
		"--output-dir", outputDir,
		"--output-name", "checklist",
		projectDir,
	})

	if err := command.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	outputPath := filepath.Join(outputDir, "checklist.html")
	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read HTML output: %v", err)
	}

	for _, want := range []string{
		"<!doctype html>",
		"<title>project</title>",
		"<input type=\"checkbox\"> README.md",
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("HTML output does not contain %q:\n%s", want, got)
		}
	}
}

func TestRootCmdBothFormat(t *testing.T) {
	projectDir := createProject(t)
	outputDir := t.TempDir()
	command := cli.NewRootCmd()
	command.SetArgs([]string{
		"--format", "both",
		"--output-dir", outputDir,
		"--output-name", "checklist",
		projectDir,
	})

	if err := command.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	markdownPath := filepath.Join(outputDir, "checklist.md")
	markdown, err := os.ReadFile(markdownPath)
	if err != nil {
		t.Fatalf("read Markdown output: %v", err)
	}
	if !strings.Contains(string(markdown), "# project\n") {
		t.Errorf("Markdown output does not contain the project title:\n%s", markdown)
	}

	htmlPath := filepath.Join(outputDir, "checklist.html")
	html, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatalf("read HTML output: %v", err)
	}
	if !strings.Contains(string(html), "<title>project</title>") {
		t.Errorf("HTML output does not contain the project title:\n%s", html)
	}
}

func TestRootCmdDefaultsOutputToTargetDirectory(t *testing.T) {
	projectDir := createProject(t)
	workingDir := filepath.Dir(projectDir)
	t.Chdir(workingDir)

	// Create both exports on the first run so the overwrite run can verify
	// that the checklist omits them.
	for _, flags := range [][]string{nil, {"--overwrite"}} {
		command := cli.NewRootCmd()
		command.SetArgs(append([]string{"./project", "--format", "both"}, flags...))
		if err := command.Execute(); err != nil {
			t.Fatalf("Execute() with %v error = %v", flags, err)
		}
	}

	for _, name := range []string{"pathtick.md", "pathtick.html"} {
		data, err := os.ReadFile(filepath.Join(projectDir, name))
		if err != nil {
			t.Fatalf("read %s from the target directory: %v", name, err)
		}
		if !strings.Contains(string(data), "README") ||
			strings.Contains(string(data), `- [ ] pathtick\.`) ||
			strings.Contains(string(data), `data-relative-path="pathtick.`) {
			t.Errorf("%s should list README.md and omit the generated exports", name)
		}
		if _, err := os.Stat(filepath.Join(workingDir, name)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("stat %s in the working directory = %v, want os.ErrNotExist", name, err)
		}
	}
}

func TestRootCmdOutputDirCanSelectWorkingDirectory(t *testing.T) {
	projectDir := createProject(t)
	workingDir := filepath.Dir(projectDir)
	t.Chdir(workingDir)

	command := cli.NewRootCmd()
	command.SetArgs([]string{"./project", "--output-dir", "."})
	if err := command.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(workingDir, "pathtick.md")); err != nil {
		t.Fatalf("stat output in the working directory: %v", err)
	}
	if _, err := os.Stat(filepath.Join(projectDir, "pathtick.md")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("stat output in the target directory = %v, want os.ErrNotExist", err)
	}
}

func TestRootCmdFlatBothFormats(t *testing.T) {
	projectDir := filepath.Join(t.TempDir(), "project")
	for _, dir := range []string{"alpha", "zeta"} {
		dirPath := filepath.Join(projectDir, dir)
		if err := os.MkdirAll(dirPath, 0o755); err != nil {
			t.Fatalf("create directory %q: %v", dirPath, err)
		}
		filePath := filepath.Join(dirPath, "report.txt")
		if err := os.WriteFile(filePath, nil, 0o644); err != nil {
			t.Fatalf("create file %q: %v", filePath, err)
		}
	}

	outputDir := t.TempDir()
	command := cli.NewRootCmd()
	command.SetArgs([]string{
		"--flat",
		"--format=both",
		"--sort=desc",
		"--output-dir", outputDir,
		"--output-name", "checklist",
		projectDir,
	})
	if err := command.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	markdown, err := os.ReadFile(filepath.Join(outputDir, "checklist.md"))
	if err != nil {
		t.Fatalf("read Markdown output: %v", err)
	}
	wantMarkdown := "# project\n\n" +
		"- [ ] zeta\\/\n" +
		"- [ ] zeta\\/report\\.txt\n" +
		"- [ ] alpha\\/\n" +
		"- [ ] alpha\\/report\\.txt\n"
	if string(markdown) != wantMarkdown {
		t.Errorf("Markdown output:\ngot:\n%s\nwant:\n%s", markdown, wantMarkdown)
	}

	html, err := os.ReadFile(filepath.Join(outputDir, "checklist.html"))
	if err != nil {
		t.Fatalf("read HTML output: %v", err)
	}
	wantChecklist := `    <h1>project</h1>
    <ul>
      <li><label data-relative-path="zeta"><input type="checkbox"> zeta/</label></li>
      <li><label data-relative-path="zeta/report.txt"><input type="checkbox"> zeta/report.txt</label></li>
      <li><label data-relative-path="alpha"><input type="checkbox"> alpha/</label></li>
      <li><label data-relative-path="alpha/report.txt"><input type="checkbox"> alpha/report.txt</label></li>
    </ul>
`
	if !strings.Contains(string(html), wantChecklist) {
		t.Errorf("HTML output does not contain the expected flat checklist:\n%s", html)
	}
}

func TestRootCmdOptionErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "output directory",
			args:    []string{"--stdout", "--output-dir", t.TempDir()},
			wantErr: "--stdout and --output-dir cannot be used together",
		},
		{
			name:    "output name",
			args:    []string{"--stdout", "--output-name", "custom"},
			wantErr: "--stdout and --output-name cannot be used together",
		},
		{
			name:    "overwrite",
			args:    []string{"--stdout", "--overwrite"},
			wantErr: "--stdout and --overwrite cannot be used together",
		},
		{
			name:    "multiple formats with stdout",
			args:    []string{"--stdout", "--format", "both", missing},
			wantErr: "--stdout and --format=both cannot be used together",
		},
		{
			name:    "depth below unlimited",
			args:    []string{"--depth", "-2", missing},
			wantErr: "--depth must be -1 or greater",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			command := cli.NewRootCmd()
			command.SetArgs(test.args)

			err := command.Execute()
			if _, ok := errors.AsType[*cli.UsageError](err); !ok {
				t.Fatalf("Execute() error = %v, want a usage error", err)
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Errorf("Execute() error = %q, want it to contain %q", err, test.wantErr)
			}
		})
	}
}

func TestRootCmdParseErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"unknown flag", []string{"--unknown"}, "unknown flag"},
		{"invalid integer", []string{"--depth", "nope"}, "must be an integer"},
		{"invalid format", []string{"--format", "json", "--format", "md"}, `unsupported --format "json"`},
		{"invalid sort", []string{"--sort", "bad", "--sort", "asc"}, `unsupported --sort "bad"`},
		{"extra positional argument", []string{"first", "second"}, "accepts at most 1 arg"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			command := cli.NewRootCmd()
			command.SetArgs(test.args)

			err := command.Execute()
			if _, ok := errors.AsType[*cli.UsageError](err); !ok {
				t.Fatalf("Execute() error = %v, want a usage error", err)
			}
			if !strings.Contains(err.Error(), test.want) {
				t.Errorf("Execute() error = %q, want it to contain %q", err, test.want)
			}
		})
	}
}

func TestRootCmdHelpListsFlagGroups(t *testing.T) {
	command := cli.NewRootCmd()
	var stdout strings.Builder
	command.SetOut(&stdout)
	command.SetArgs([]string{"--help"})

	if err := command.Execute(); err != nil {
		t.Fatalf("Execute() with --help error = %v", err)
	}

	for _, want := range []string{
		"Arguments:",
		"Output:",
		"--stdout",
		"Scan:",
		"--skip-symlinks",
		"--skip-hidden",
		"Filter:",
		"--ignore",
		"--include",
		"--respect-gitignore",
		"--only dirs|files|all",
		"depth",
		"Display:",
		"--sort",
		"title",
		"Help:",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("help output does not contain %q:\n%s", want, stdout.String())
		}
	}
}

func createProject(t *testing.T) string {
	t.Helper()

	projectDir := filepath.Join(t.TempDir(), "project")
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatalf("create project directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(projectDir, "README.md"), []byte("readme"), 0o644); err != nil {
		t.Fatalf("create project file: %v", err)
	}

	return projectDir
}
