package cli

import (
	"errors"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/ivankrstev/pathtick/internal/app"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// UsageError reports invalid flags, positional arguments, or option combinations.
type UsageError struct {
	err error
}

func (e *UsageError) Error() string { return e.err.Error() }
func (e *UsageError) Unwrap() error { return e.err }

func NewRootCmd() *cobra.Command {
	flagOptions := app.DefaultOptions()

	validateArgs := cobra.MaximumNArgs(1)
	cmd := &cobra.Command{
		Use:           "pathtick [target-directory]",
		Short:         "Export a directory tree as a checklist",
		SilenceErrors: true,
		SilenceUsage:  true,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := validateArgs(cmd, args); err != nil {
				return &UsageError{err: err}
			}
			return nil
		},

		RunE: func(cmd *cobra.Command, args []string) error {
			targetDir := app.DefaultTargetDir
			if len(args) == 1 {
				targetDir = args[0]
			}

			options, depthSource, err := resolveOptions(targetDir, cmd.Flags())
			if err != nil {
				return err
			}
			// Reject explicit file-output options when stdout mode is enabled.
			if options.Output.Stdout {
				for _, name := range []string{"output-dir", "output-name", "overwrite"} {
					if cmd.Flags().Changed(name) {
						return &UsageError{err: fmt.Errorf("--stdout and --%s cannot be used together", name)}
					}
				}
			}
			if cmd.Flags().Changed("output-dir") && options.Output.Dir == "" {
				return errors.New("output directory must not be empty")
			}

			err = app.Run(options, cmd.OutOrStdout(), cmd.ErrOrStderr())
			if _, ok := errors.AsType[*app.InvalidOptionsError](err); ok {
				if depthErr, ok := errors.AsType[*app.DepthRangeError](err); ok && depthSource != "" {
					err = &configDiagnostic{message: depthErr.Message(depthSource), cause: err}
				}
				return &UsageError{err: err}
			}
			return err
		},
	}

	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &UsageError{err: err}
	})

	bindOptionFlags(cmd.Flags(), &flagOptions)

	cmd.SetHelpFunc(func(cmd *cobra.Command, _ []string) {
		out := cmd.OutOrStdout()
		helpFlags := cmd.Flags()

		fmt.Fprintf(out, "%s\n\nUsage:\n  %s\n\n", cmd.Short, cmd.UseLine())

		fmt.Fprintln(out, "Arguments:")
		fmt.Fprintln(out, "  target-directory  Directory to scan (default: current directory)")
		fmt.Fprintln(out)

		printFlagGroup(
			out,
			"Scan",
			helpFlags,
			"depth",
			"skip-symlinks",
			"skip-hidden",
		)

		printFlagGroup(
			out,
			"Filter",
			helpFlags,
			"ignore",
			"include",
			"respect-gitignore",
			"only",
		)

		printFlagGroup(
			out,
			"Display",
			helpFlags,
			"title",
			"sort",
			"flat",
			"show-size",
		)

		printFlagGroup(
			out,
			"Output",
			helpFlags,
			"format",
			"output-dir",
			"output-name",
			"stdout",
			"overwrite",
		)

		printFlagGroup(
			out,
			"Help",
			helpFlags,
			"help",
			"version",
		)
	})

	return cmd
}

func bindOptionFlags(flags *pflag.FlagSet, options *app.Options) {
	// Enum flags use VarP: the enum types implement pflag.Value, so they bind
	// directly to the option fields. Bad values are rejected while parsing,
	// and the help text shows the allowed values via Type().

	// Scan
	flags.IntVarP(&options.Scan.Depth, "depth", "d", options.Scan.Depth, "Maximum directory traversal depth; -1 means unlimited")
	flags.BoolVar(&options.Scan.SkipSymlinks, "skip-symlinks", options.Scan.SkipSymlinks, "Exclude symbolic link entries")
	flags.BoolVar(&options.Scan.SkipHidden, "skip-hidden", options.Scan.SkipHidden, "Exclude entries whose names start with a dot")

	// Filter
	flags.StringArrayVarP(&options.Filter.Ignore, "ignore", "i", options.Filter.Ignore, "Exclude entries matching a `glob` (repeatable)")
	flags.StringArrayVar(&options.Filter.Include, "include", options.Filter.Include, "Keep entries matching a `glob` and their ancestors (repeatable)")
	flags.BoolVar(&options.Filter.RespectGitIgnore, "respect-gitignore", options.Filter.RespectGitIgnore, "Apply .gitignore rules and skip .git directories")
	flags.Var(&options.Filter.Only, "only", "Keep directories or files after applying the other filters (all disables this filter)")

	// Display
	flags.StringVarP(&options.Display.Title, "title", "t", options.Display.Title, "Title shown in the exported document (default: derived from the target directory)")
	flags.VarP(&options.Display.Sort, "sort", "s", "Sort siblings by name (asc, desc) or by file size (size-asc, size-desc). Size sorting is global with --flat")
	flags.BoolVar(&options.Display.ShowSize, "show-size", options.Display.ShowSize, "Show regular file sizes in human-readable units (B, KB, MB, GB, and up)")
	flags.BoolVar(&options.Display.Flat, "flat", options.Display.Flat, "List entries at one level using paths relative to the target directory")

	// Output
	flags.VarP(&options.Output.Format, "format", "f", "Output format")
	flags.StringVarP(&options.Output.Dir, "output-dir", "o", options.Output.Dir, "Directory to write the output files (defaults to the target directory)")
	flags.StringVarP(&options.Output.BaseName, "output-name", "n", options.Output.BaseName, "Base name for the output files (without extension)")
	flags.BoolVar(&options.Output.Stdout, "stdout", options.Output.Stdout, "Write output to stdout instead of files")
	flags.BoolVar(&options.Output.Overwrite, "overwrite", options.Output.Overwrite, "Overwrite existing output files")
}

// printFlagGroup writes a help section containing the named flags.
// Flags are printed in the order listed, and unknown names are skipped.
func printFlagGroup(
	out io.Writer,
	title string,
	flags *pflag.FlagSet,
	names ...string,
) {
	fmt.Fprintf(out, "%s:\n", title)
	w := tabwriter.NewWriter(out, 0, 0, 4, ' ', 0)

	for _, name := range names {
		flag := flags.Lookup(name)
		if flag == nil {
			continue
		}

		shorthand := "    "
		if flag.Shorthand != "" {
			shorthand = "-" + flag.Shorthand + ", "
		}

		// The value name is the `backquoted` word in the usage text if there
		// is one, otherwise the flag's type ("int", "md|html|both", ...).
		valueName, usage := pflag.UnquoteUsage(flag)
		if valueName != "" {
			valueName = " " + valueName
		}

		defaultValue := ""
		if flag.DefValue != "" && flag.DefValue != "false" && flag.DefValue != "[]" {
			defaultValue = " (default " + flag.DefValue + ")"
		}

		fmt.Fprintf(w, "  %s--%s%s\t%s%s\n",
			shorthand, flag.Name, valueName, usage, defaultValue)
	}

	_ = w.Flush()
	fmt.Fprintln(out)
}
