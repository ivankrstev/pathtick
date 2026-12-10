package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ivankrstev/pathtick/internal/output"
	"github.com/ivankrstev/pathtick/internal/render"
	"github.com/ivankrstev/pathtick/internal/scanner"
	"github.com/ivankrstev/pathtick/internal/tree"
)

// Run scans the target, renders the requested output, and writes it to stdout or files.
func Run(options Options, stdout io.Writer) error {
	if err := options.Validate(); err != nil {
		return &InvalidOptionsError{err: err}
	}

	scan, err := scanner.PrepareScan(options.TargetDir, scanner.Options{
		MaxDepth:         options.Scan.Depth,
		SkipSymlinks:     options.Scan.SkipSymlinks,
		SkipHidden:       options.Scan.SkipHidden,
		RespectGitIgnore: options.Filter.RespectGitIgnore,
	})
	if err != nil {
		return err
	}

	extensions, err := outputExtensions(options.Output.Format)
	if err != nil {
		return err
	}

	outputDir := options.Output.Dir
	var outputNames map[string]bool
	if !options.Output.Stdout {
		if outputDir == "" {
			outputDir = filepath.Clean(options.TargetDir)
		} else if len(outputDir) >= 2 && outputDir[0] == '~' && os.IsPathSeparator(outputDir[1]) {
			home, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("resolve output directory %q: %w", outputDir, err)
			}
			outputDir = filepath.Join(home, outputDir[2:])
		}
		targets, err := output.ResolveTargets(
			outputDir,
			options.Output.BaseName,
			options.Output.Overwrite,
			extensions,
		)
		if err != nil {
			return err
		}
		// Skip the default destination's export filenames so an overwrite run
		// leaves the previous exports out of the checklist.
		if options.Output.Dir == "" {
			outputNames = make(map[string]bool, len(targets))
			for _, target := range targets {
				outputNames[filepath.Base(target)] = true
			}
		}
	}

	ignore, err := compilePathGlobs(options.Filter.Ignore)
	if err != nil {
		return &InvalidOptionsError{err: fmt.Errorf("--ignore: %w", err)}
	}
	include, err := compilePathGlobs(options.Filter.Include)
	if err != nil {
		return &InvalidOptionsError{err: fmt.Errorf("--include: %w", err)}
	}

	// Scan the target directory and build a tree of its entries.
	root, err := scan.ScanExcluding(func(relativePath string) bool {
		return outputNames[relativePath] || (ignore != nil && ignore(relativePath))
	})
	if err != nil {
		return err
	}
	if include != nil {
		applyInclude(root, include)
	}

	if options.Display.ShowSize {
		if err := scan.CollectFileSizes(root); err != nil {
			return err
		}
	}

	// Sort the tree according to the requested order.
	if err := sortTree(root, options.Display.Sort); err != nil {
		return err
	}

	if options.Display.Title == "" {
		options.Display.Title = root.Name
	}

	outputs, err := renderOutputs(root, options)
	if err != nil {
		return err
	}

	if options.Output.Stdout {
		if len(outputs) != 1 {
			return errors.New("--stdout requires exactly one rendered output")
		}

		rendered := outputs[0].Data
		_, err := stdout.Write(rendered)
		if err != nil {
			return fmt.Errorf("write to stdout: %w", err)
		}
		return nil
	}

	return output.WriteFiles(
		outputDir,
		options.Output.BaseName,
		options.Output.Overwrite,
		outputs,
	)
}

// sortTree orders each directory's children by name and applies the same order recursively.
func sortTree(root *tree.Node, order SortOrder) error {
	var less func(i, j int) bool
	switch order {
	case SortNone:
		return nil
	case SortAscending:
		less = func(i, j int) bool {
			return compareNames(root.Children[i].Name, root.Children[j].Name) < 0
		}
	case SortDescending:
		less = func(i, j int) bool {
			return compareNames(root.Children[i].Name, root.Children[j].Name) > 0
		}
	default:
		return fmt.Errorf(
			"unsupported --sort %q: supported values are %q, %q, and %q",
			order,
			SortNone,
			SortAscending,
			SortDescending,
		)
	}

	sort.SliceStable(root.Children, less)
	for _, child := range root.Children {
		if err := sortTree(child, order); err != nil {
			return err
		}
	}

	return nil
}

// compareNames compares names without regard to case, then uses the original
// spelling to keep names that differ only by case in a consistent order.
func compareNames(left, right string) int {
	if comparison := strings.Compare(strings.ToLower(left), strings.ToLower(right)); comparison != 0 {
		return comparison
	}

	return strings.Compare(left, right)
}

// renderOutputs renders the tree and returns each document with its file extension.
func renderOutputs(root *tree.Node, options Options) ([]output.File, error) {
	renderOptions := render.Options{
		Title: options.Display.Title,
		Flat:  options.Display.Flat,
	}

	switch options.Output.Format {
	case FormatMarkdown:
		markdown, err := renderMarkdown(root, renderOptions)
		if err != nil {
			return nil, err
		}
		return []output.File{markdown}, nil

	case FormatHTML:
		html, err := renderHTML(root, renderOptions)
		if err != nil {
			return nil, err
		}
		return []output.File{html}, nil

	case FormatBoth:
		markdown, err := renderMarkdown(root, renderOptions)
		if err != nil {
			return nil, err
		}
		html, err := renderHTML(root, renderOptions)
		if err != nil {
			return nil, err
		}
		return []output.File{markdown, html}, nil

	default:
		return nil, fmt.Errorf("unsupported output format: %q", options.Output.Format)
	}
}

// outputExtensions returns the file extensions for a given output format.
func outputExtensions(format OutputFormat) ([]string, error) {
	switch format {
	case FormatMarkdown:
		return []string{"md"}, nil
	case FormatHTML:
		return []string{"html"}, nil
	case FormatBoth:
		return []string{"md", "html"}, nil
	default:
		return nil, fmt.Errorf("unsupported output format: %q", format)
	}
}

func renderMarkdown(root *tree.Node, options render.Options) (output.File, error) {
	data, err := render.RenderMarkdown(root, options)
	if err != nil {
		return output.File{}, fmt.Errorf("render markdown: %w", err)
	}
	return output.File{Extension: "md", Data: data}, nil
}

func renderHTML(root *tree.Node, options render.Options) (output.File, error) {
	data, err := render.RenderHTML(root, options)
	if err != nil {
		return output.File{}, fmt.Errorf("render HTML: %w", err)
	}
	return output.File{Extension: "html", Data: data}, nil
}
