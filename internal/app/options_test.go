package app_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ivankrstev/pathtick/internal/app"
)

func TestDefaultOptions(t *testing.T) {
	want := app.Options{
		TargetDir: ".",
		Scan: app.ScanOptions{
			Depth: -1,
		},
		Filter: app.FilterOptions{
			Only: app.EntryAll,
		},
		Output: app.OutputOptions{
			BaseName:  "pathtick",
			Format:    app.FormatMarkdown,
			Stdout:    false,
			Overwrite: false,
		},
		Display: app.DisplayOptions{
			Sort:  app.SortNone,
			Title: "",
		},
	}

	got := app.DefaultOptions()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DefaultOptions() = %+v, want %+v", got, want)
	}
}

func TestOptionsValidate(t *testing.T) {
	validDefaults := app.DefaultOptions()
	validDepthZero := validDefaults
	validDepthZero.Scan.Depth = 0
	validStdout := validDefaults
	validStdout.Output.Stdout = true
	validOverwrite := validDefaults
	validOverwrite.Output.Overwrite = true
	validHTML := validDefaults
	validHTML.Output.Format = app.FormatHTML
	validBoth := validDefaults
	validBoth.Output.Format = app.FormatBoth
	validSortAscending := validDefaults
	validSortAscending.Display.Sort = app.SortAscending
	validSortDescending := validDefaults
	validSortDescending.Display.Sort = app.SortDescending

	emptyTarget := validDefaults
	emptyTarget.TargetDir = ""
	unsupportedUnknown := validDefaults
	unsupportedUnknown.Output.Format = "json"
	unsupportedSort := validDefaults
	unsupportedSort.Display.Sort = "random"
	unsupportedOnly := validDefaults
	unsupportedOnly.Filter.Only = "symlinks"
	invalidDepth := validDefaults
	invalidDepth.Scan.Depth = -2
	stdoutAndOverwrite := validDefaults
	stdoutAndOverwrite.Output.Stdout = true
	stdoutAndOverwrite.Output.Overwrite = true

	tests := []struct {
		name    string
		options app.Options
		wantErr string
	}{
		{
			name:    "default markdown options are valid",
			options: validDefaults,
		},
		{
			name:    "depth zero is valid",
			options: validDepthZero,
		},
		{
			name:    "markdown to stdout is valid",
			options: validStdout,
		},
		{
			name:    "markdown overwrite is valid",
			options: validOverwrite,
		},
		{
			name:    "empty target directory",
			options: emptyTarget,
			wantErr: "target directory cannot be empty",
		},
		{
			name:    "HTML format",
			options: validHTML,
		},
		{
			name:    "both formats",
			options: validBoth,
		},
		{
			name:    "ascending sort",
			options: validSortAscending,
		},
		{
			name:    "descending sort",
			options: validSortDescending,
		},
		{
			name:    "unknown format",
			options: unsupportedUnknown,
			wantErr: "unsupported --format",
		},
		{
			name:    "unknown sort order",
			options: unsupportedSort,
			wantErr: "unsupported --sort",
		},
		{
			name:    "unknown entry filter",
			options: unsupportedOnly,
			wantErr: "unsupported --only",
		},
		{
			name:    "depth below unlimited",
			options: invalidDepth,
			wantErr: "--depth must be -1 or greater",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.options.Validate()
			if test.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() error = %v, want nil", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("Validate() error = nil, want an error containing %q", test.wantErr)
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Errorf("Validate() error = %q, want it to contain %q", err, test.wantErr)
			}
		})
	}
}
