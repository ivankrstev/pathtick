package app

import (
	"errors"
	"fmt"
)

// Defaults. Flag registration should reuse these instead of repeating literals.
const (
	DefaultTargetDir = "."
	DefaultBaseName  = "pathtick"

	// UnlimitedDepth disables the depth limit.
	UnlimitedDepth = -1
)

// Options contains the settings for one scan and export.
type Options struct {
	TargetDir string `toml:"-"` // positional argument; defaults to "."

	Scan    ScanOptions    `toml:"scan"`
	Filter  FilterOptions  `toml:"filter"`
	Display DisplayOptions `toml:"display"`
	Output  OutputOptions  `toml:"output"`
}

// ScanOptions controls the traversal of a target directory's entries.
type ScanOptions struct {
	// Depth is the number of levels below the target to visit.
	// A depth of 1 scans direct children only. A depth of 0 scans no children.
	// At depth 0, nested output includes the root and flat output has no
	// checklist entries.
	// Use UnlimitedDepth (-1) to scan without a depth limit.
	Depth        int  `toml:"depth"`
	SkipSymlinks bool `toml:"skip-symlinks"`
	SkipHidden   bool `toml:"skip-hidden"` // names starting with "."
}

// FilterOptions controls which entries appear in the export.
type FilterOptions struct {
	Ignore           []string    `toml:"ignore"`
	Include          []string    `toml:"include"`
	RespectGitIgnore bool        `toml:"respect-gitignore"`
	Only             EntryFilter `toml:"only"`
}

// DisplayOptions controls the structure of the output document.
type DisplayOptions struct {
	Title    string    `toml:"title"` // empty = derive from the target directory's name
	Sort     SortOrder `toml:"sort"`
	Flat     bool      `toml:"flat"` // flattens the tree into a single list of entries
	ShowSize bool      `toml:"show-size"`
}

// OutputOptions controls the output format and destination.
type OutputOptions struct {
	Format    OutputFormat `toml:"format"`
	Dir       string       `toml:"dir"`  // empty = write to the target directory
	BaseName  string       `toml:"name"` // file name stem; the format supplies the extension
	Stdout    bool         `toml:"stdout"`
	Overwrite bool         `toml:"overwrite"`
}

// InvalidOptionsError reports an invalid set of options passed to Run.
type InvalidOptionsError struct {
	err error
}

func (e *InvalidOptionsError) Error() string { return e.err.Error() }
func (e *InvalidOptionsError) Unwrap() error { return e.err }

// DepthRangeError reports an effective depth below the unlimited sentinel.
type DepthRangeError struct {
	Depth int
}

func (e *DepthRangeError) Error() string { return e.Message("--depth") }

// Message describes the constraint using the setting name from the input.
func (e *DepthRangeError) Message(setting string) string {
	return fmt.Sprintf("%s must be %d or greater, got %d", setting, UnlimitedDepth, e.Depth)
}

// DefaultOptions returns the default settings for a run.
func DefaultOptions() Options {
	return Options{
		TargetDir: DefaultTargetDir,
		Scan: ScanOptions{
			Depth: UnlimitedDepth,
		},
		Filter: FilterOptions{
			Only: EntryAll,
		},
		Display: DisplayOptions{
			Sort: SortNone,
		},
		Output: OutputOptions{
			Format:   FormatMarkdown,
			BaseName: DefaultBaseName,
		},
	}
}

// Validate checks option values and incompatible output modes.
func (options Options) Validate() error {
	if options.TargetDir == "" {
		return errors.New("target directory cannot be empty")
	}
	if options.Scan.Depth < UnlimitedDepth {
		return &DepthRangeError{Depth: options.Scan.Depth}
	}

	if err := options.Output.Format.validate(); err != nil {
		return err
	}

	if err := options.Display.Sort.validate(); err != nil {
		return err
	}
	if options.Filter.Only != "" {
		if err := options.Filter.Only.validate(); err != nil {
			return err
		}
	}

	if options.Output.Stdout && options.Output.Format == FormatBoth {
		return errors.New("--stdout and --format=both cannot be used together; choose either md or html")
	}

	return nil
}
