package app

import (
	"fmt"
	"strings"
)

// This file holds the allowed values for the enum-like options.
//
// Each enum implements Set, String and Type, which is the interface cobra and
// pflag expect for Var/VarP flags (no import needed here), so bad values are
// rejected at parse time. Input is case-insensitive.

// ---------------------------------------------------------------------------
// OutputFormat
// ---------------------------------------------------------------------------

// OutputFormat identifies the format used for exported content.
type OutputFormat string

const (
	FormatMarkdown OutputFormat = "md"
	FormatHTML     OutputFormat = "html"
	FormatBoth     OutputFormat = "both"
)

// String returns the flag value, e.g. "md".
func (f OutputFormat) String() string { return string(f) }

// Type is the value name shown in --help.
func (f *OutputFormat) Type() string { return "md|html|both" }

// Set parses a --format value.
func (f *OutputFormat) Set(s string) error {
	format := OutputFormat(strings.ToLower(strings.TrimSpace(s)))
	if err := format.validate(); err != nil {
		return err
	}
	*f = format
	return nil
}

func (f OutputFormat) validate() error {
	switch f {
	case FormatMarkdown, FormatHTML, FormatBoth:
		return nil
	default:
		return fmt.Errorf(
			"unsupported --format %q: supported formats are %q, %q, and %q",
			f, FormatMarkdown, FormatHTML, FormatBoth,
		)
	}
}

// Extension returns the file extension of a concrete format, or "" for
// FormatBoth (use Concrete first).
func (f OutputFormat) Extension() string {
	switch f {
	case FormatMarkdown:
		return ".md"
	case FormatHTML:
		return ".html"
	default:
		return ""
	}
}

// Concrete expands FormatBoth into the formats that actually get rendered.
func (f OutputFormat) Concrete() []OutputFormat {
	if f == FormatBoth {
		return []OutputFormat{FormatMarkdown, FormatHTML}
	}
	return []OutputFormat{f}
}

// ---------------------------------------------------------------------------
// SortOrder
// ---------------------------------------------------------------------------

// SortOrder controls the order in which directory entries are exported.
type SortOrder string

const (
	SortNone           SortOrder = "none" // walker order: unspecified, filesystem dependent
	SortAscending      SortOrder = "asc"
	SortDescending     SortOrder = "desc"
	SortSizeAscending  SortOrder = "size-asc"
	SortSizeDescending SortOrder = "size-desc"
)

// String returns the flag value, e.g. "asc".
func (s SortOrder) String() string { return string(s) }

// Type is the value name shown in --help.
func (s *SortOrder) Type() string { return "none|asc|desc|size-asc|size-desc" }

func (s SortOrder) bySize() bool {
	return s == SortSizeAscending || s == SortSizeDescending
}

// Set parses a --sort value.
func (s *SortOrder) Set(in string) error {
	order := SortOrder(strings.ToLower(strings.TrimSpace(in)))
	if err := order.validate(); err != nil {
		return err
	}
	*s = order
	return nil
}

func (s SortOrder) validate() error {
	switch s {
	case SortNone, SortAscending, SortDescending, SortSizeAscending, SortSizeDescending:
		return nil
	default:
		return fmt.Errorf(
			"unsupported --sort %q: supported values are %s",
			s, strings.ReplaceAll(s.Type(), "|", ", "),
		)
	}
}

// ---------------------------------------------------------------------------
// EntryFilter
// ---------------------------------------------------------------------------

// EntryFilter selects which kinds of entries are exported.
type EntryFilter string

const (
	EntryDirs  EntryFilter = "dirs"
	EntryFiles EntryFilter = "files"
	EntryAll   EntryFilter = "all"
)

func (e EntryFilter) String() string { return string(e) }

func (e *EntryFilter) Type() string { return "dirs|files|all" }

func (e *EntryFilter) Set(in string) error {
	filter := EntryFilter(strings.ToLower(strings.TrimSpace(in)))
	if err := filter.validate(); err != nil {
		return err
	}
	*e = filter
	return nil
}

func (e EntryFilter) validate() error {
	switch e {
	case EntryDirs, EntryFiles, EntryAll:
		return nil
	default:
		return fmt.Errorf("unsupported --only %q: supported values are %s", e, strings.ReplaceAll(e.Type(), "|", ", "))
	}
}
