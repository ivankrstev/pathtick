// Run from the repository root with go run ./scripts/generate-examples.go.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ivankrstev/pathtick/internal/app"
)

func main() {
	if err := generateExamples(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "Examples generated successfully.")
	fmt.Fprintln(os.Stderr, "Before staging examples/pathtick.html, remove any whitespace-only lines.")
}

func generateExamples() error {
	tempDir, err := os.MkdirTemp("", "pathtick-examples-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tempDir)

	projectDir := filepath.Join(tempDir, "project")
	for _, name := range []string{
		"README.md",
		"docs/guide.md",
		"src/config.go",
		"src/main.go",
	} {
		path := filepath.Join(projectDir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			return err
		}
	}

	options := app.DefaultOptions()
	options.TargetDir = projectDir
	options.Display.Sort = app.SortAscending
	options.Output.Format = app.FormatBoth
	options.Output.Dir = "examples"
	options.Output.BaseName = "pathtick"
	options.Output.Overwrite = true
	return app.Run(options, os.Stdout, os.Stderr)
}
