package app_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivankrstev/pathtick/internal/app"
)

func TestRunWritesMarkdownFile(t *testing.T) {
	projectDir := createProject(t)
	outputDir := filepath.Join(t.TempDir(), "nested", "output")

	options := app.DefaultOptions()
	options.TargetDir = projectDir
	options.Display.Title = "A custom title"
	options.Output.Dir = outputDir
	options.Output.BaseName = "checklist"

	if err := app.Run(options, &bytes.Buffer{}, io.Discard); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	outputPath := filepath.Join(outputDir, "checklist.md")
	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}

	want := "# A custom title\n\n" +
		"- [ ] project\\/\n" +
		"  - [ ] README\\.md\n"
	if string(got) != want {
		t.Errorf("output file contents:\ngot:\n%q\nwant:\n%q", string(got), want)
	}
}

func TestRunSortsDirectoryEntries(t *testing.T) {
	projectDir := createProject(t)
	middleDir := filepath.Join(projectDir, "Middle")
	if err := os.MkdirAll(middleDir, 0o755); err != nil {
		t.Fatalf("create nested directory: %v", err)
	}

	for path, contents := range map[string]string{
		filepath.Join(projectDir, "a"):           "a",
		filepath.Join(projectDir, "PathTick.md"): "PathTick",
		filepath.Join(projectDir, "zeta.txt"):    "zeta",
		filepath.Join(middleDir, "AInside"):      "AInside",
		filepath.Join(middleDir, "zInside"):      "zInside",
	} {
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			t.Fatalf("create file %q: %v", path, err)
		}
	}

	tests := []struct {
		name     string
		order    app.SortOrder
		wantText string
	}{
		{
			name:  "ascending is case-insensitive and recursive",
			order: app.SortAscending,
			wantText: "# project\n\n" +
				"- [ ] project\\/\n" +
				"  - [ ] a\n" +
				"  - [ ] Middle\\/\n" +
				"    - [ ] AInside\n" +
				"    - [ ] zInside\n" +
				"  - [ ] PathTick\\.md\n" +
				"  - [ ] README\\.md\n" +
				"  - [ ] zeta\\.txt\n",
		},
		{
			name:  "descending is case-insensitive and recursive",
			order: app.SortDescending,
			wantText: "# project\n\n" +
				"- [ ] project\\/\n" +
				"  - [ ] zeta\\.txt\n" +
				"  - [ ] README\\.md\n" +
				"  - [ ] PathTick\\.md\n" +
				"  - [ ] Middle\\/\n" +
				"    - [ ] zInside\n" +
				"    - [ ] AInside\n" +
				"  - [ ] a\n",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			options := app.DefaultOptions()
			options.TargetDir = projectDir
			options.Display.Sort = test.order
			options.Output.Stdout = true

			var stdout bytes.Buffer
			if err := app.Run(options, &stdout, io.Discard); err != nil {
				t.Fatalf("Run() error = %v", err)
			}
			if got := stdout.String(); got != test.wantText {
				t.Errorf("stdout contents:\ngot:\n%q\nwant:\n%q", got, test.wantText)
			}
		})
	}
}

func TestRunWritesHTMLFile(t *testing.T) {
	projectDir := createProject(t)
	outputDir := filepath.Join(t.TempDir(), "nested", "output")

	options := app.DefaultOptions()
	options.TargetDir = projectDir
	options.Display.Title = "A custom title"
	options.Output.Dir = outputDir
	options.Output.BaseName = "checklist"
	options.Output.Format = app.FormatHTML

	if err := app.Run(options, &bytes.Buffer{}, io.Discard); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	outputPath := filepath.Join(outputDir, "checklist.html")
	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read HTML output: %v", err)
	}

	for _, want := range []string{
		"<!doctype html>",
		"<title>A custom title</title>",
		"<h1>A custom title</h1>",
		"<input type=\"checkbox\"> project/</label>",
		"<input type=\"checkbox\"> README.md",
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("HTML output does not contain %q:\n%s", want, got)
		}
	}
}

func TestRunWritesBothFormats(t *testing.T) {
	projectDir := createProject(t)
	outputDir := filepath.Join(t.TempDir(), "nested", "output")

	options := app.DefaultOptions()
	options.TargetDir = projectDir
	options.Display.Title = "A custom title"
	options.Output.Dir = outputDir
	options.Output.BaseName = "checklist"
	options.Output.Format = app.FormatBoth

	if err := app.Run(options, &bytes.Buffer{}, io.Discard); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	markdown, err := os.ReadFile(filepath.Join(outputDir, "checklist.md"))
	if err != nil {
		t.Fatalf("read Markdown output: %v", err)
	}
	if want := "# A custom title\n\n- [ ] project\\/\n  - [ ] README\\.md\n"; string(markdown) != want {
		t.Errorf("Markdown output = %q, want %q", string(markdown), want)
	}

	html, err := os.ReadFile(filepath.Join(outputDir, "checklist.html"))
	if err != nil {
		t.Fatalf("read HTML output: %v", err)
	}
	for _, want := range []string{
		"<!doctype html>",
		"<title>A custom title</title>",
		"<input type=\"checkbox\"> project/</label>",
		"<input type=\"checkbox\"> README.md",
	} {
		if !strings.Contains(string(html), want) {
			t.Errorf("HTML output does not contain %q:\n%s", want, html)
		}
	}
}

func TestRunUsesDirectoryNameAsDefaultTitle(t *testing.T) {
	projectDir := createProject(t)
	outputDir := filepath.Join(t.TempDir(), "should-not-be-created")

	options := app.DefaultOptions()
	options.TargetDir = projectDir
	options.Output.Dir = outputDir
	options.Output.BaseName = "ignored-in-stdout-mode"
	options.Output.Stdout = true

	var stdout bytes.Buffer
	if err := app.Run(options, &stdout, io.Discard); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	want := "# project\n\n" +
		"- [ ] project\\/\n" +
		"  - [ ] README\\.md\n"
	if got := stdout.String(); got != want {
		t.Errorf("stdout contents:\ngot:\n%q\nwant:\n%q", got, want)
	}

	if _, err := os.Stat(outputDir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("output directory stat error = %v, want os.ErrNotExist", err)
	}
}

func TestRunValidatesOptionsBeforeCheckingTarget(t *testing.T) {
	options := app.DefaultOptions()
	options.TargetDir = filepath.Join(t.TempDir(), "missing")
	options.Output.Stdout = true
	options.Output.Format = app.FormatBoth

	err := app.Run(options, &bytes.Buffer{}, io.Discard)
	if _, ok := errors.AsType[*app.InvalidOptionsError](err); !ok {
		t.Fatalf("Run() error = %v, want an invalid options error", err)
	}
	if want := "--stdout and --format=both cannot be used together"; !strings.Contains(err.Error(), want) {
		t.Errorf("Run() error = %q, want it to contain %q", err, want)
	}
}

func TestRunReturnsScanError(t *testing.T) {
	options := app.DefaultOptions()
	options.TargetDir = filepath.Join(t.TempDir(), "missing")

	err := app.Run(options, &bytes.Buffer{}, io.Discard)
	if err == nil {
		t.Fatal("Run() error = nil, want an error for a missing target")
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Run() error = %v, want an error wrapping os.ErrNotExist", err)
	}
}

func TestRunDoesNotOverwriteExistingFileByDefault(t *testing.T) {
	projectDir := createProject(t)
	outputDir := t.TempDir()
	outputPath := filepath.Join(outputDir, "pathtick.md")
	const existingContents = "keep this file"

	if err := os.WriteFile(outputPath, []byte(existingContents), 0o644); err != nil {
		t.Fatalf("create existing output file: %v", err)
	}

	options := app.DefaultOptions()
	options.TargetDir = projectDir
	options.Output.Dir = outputDir

	err := app.Run(options, &bytes.Buffer{}, io.Discard)
	if err == nil {
		t.Fatal("Run() error = nil, want an error when the output already exists")
	}

	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read existing output file: %v", err)
	}
	if string(got) != existingContents {
		t.Errorf("existing output file contents = %q, want %q", string(got), existingContents)
	}
}

func TestRunWrapsStdoutWriteError(t *testing.T) {
	projectDir := createProject(t)
	writeErr := errors.New("writer failed")

	options := app.DefaultOptions()
	options.TargetDir = projectDir
	options.Output.Stdout = true

	err := app.Run(options, failingWriter{err: writeErr}, io.Discard)
	if !errors.Is(err, writeErr) {
		t.Fatalf("Run() error = %v, want it to wrap %v", err, writeErr)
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

type failingWriter struct {
	err error
}

func (writer failingWriter) Write([]byte) (int, error) {
	return 0, writer.err
}
