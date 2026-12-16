package app

import (
	"cmp"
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

// Run scans the target, writes the requested output, and reports warnings to stderr.
func Run(options Options, stdout, stderr io.Writer) error {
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
		pruneTree(root, func(node *tree.Node) bool {
			return include(node.RelativePath)
		})
	}

	order := options.Display.Sort
	if options.Display.ShowSize || order.bySize() {
		if err := scan.CollectFileSizes(root); err != nil {
			return err
		}
	}

	emptyChecklist := applyOnly(root, options.Filter.Only)
	if emptyChecklist {
		fmt.Fprintf(stderr, "Warning: no entries match --only=%s\n", options.Filter.Only)
	}

	if !options.Display.Flat || !order.bySize() {
		sortTree(root, order)
	}

	if options.Display.Title == "" {
		options.Display.Title = root.Name
	}

	outputs, err := renderOutputs(root, options, emptyChecklist)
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

// sortTree applies the selected order to each directory's children.
func sortTree(root *tree.Node, order SortOrder) {
	if order == SortNone {
		return
	}

	sort.SliceStable(root.Children, func(i, j int) bool {
		left, right := root.Children[i], root.Children[j]
		switch order {
		case SortSizeAscending, SortSizeDescending:
			return compareSizes(left, right, order == SortSizeDescending) < 0
		case SortDescending:
			return compareNames(left.Name, right.Name) > 0
		default:
			return compareNames(left.Name, right.Name) < 0
		}
	})
	for _, child := range root.Children {
		sortTree(child, order)
	}
}

// compareSizes puts entries with a known size first and breaks ties by name.
func compareSizes(left, right *tree.Node, descending bool) int {
	switch {
	case left.SizeBytes == nil && right.SizeBytes != nil:
		return 1
	case left.SizeBytes != nil && right.SizeBytes == nil:
		return -1
	case left.SizeBytes != nil && right.SizeBytes != nil:
		comparison := cmp.Compare(*left.SizeBytes, *right.SizeBytes)
		if comparison != 0 {
			if descending {
				return -comparison
			}
			return comparison
		}
	}
	return compareNames(left.Name, right.Name)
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
func renderOutputs(root *tree.Node, options Options, emptyChecklist bool) ([]output.File, error) {
	renderOptions := render.Options{
		Title:         options.Display.Title,
		Flat:          options.Display.Flat,
		ShowSize:      options.Display.ShowSize,
		FlatFilesOnly: options.Filter.Only == EntryFiles,
		OmitEmptyRoot: emptyChecklist,
	}
	if order := options.Display.Sort; options.Display.Flat && order.bySize() {
		renderOptions.CompareFlatEntries = func(left, right *tree.Node) int {
			if comparison := compareSizes(left, right, order == SortSizeDescending); comparison != 0 {
				return comparison
			}
			return compareNames(left.RelativePath, right.RelativePath)
		}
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
