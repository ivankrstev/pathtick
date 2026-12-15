package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ivankrstev/pathtick/internal/app"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/pflag"
)

func resolveOptions(targetDir string, cliFlags *pflag.FlagSet) (app.Options, string, error) {
	options := app.DefaultOptions()
	options.TargetDir = targetDir

	var configPaths []string
	if configDir, err := os.UserConfigDir(); err == nil {
		configPaths = append(configPaths, filepath.Join(configDir, "pathtick", "config.toml"))
	}
	if targetDir != "" {
		configPaths = append(configPaths, filepath.Join(targetDir, "pathtick.toml"))
	}

	var depthSource string
	for _, path := range configPaths {
		location, err := loadConfig(path, &options)
		if err != nil {
			return app.Options{}, "", err
		}
		if location != "" {
			depthSource = location + ": scan.depth"
		}
	}

	// Bind the merged options to their flag parsers without changing which
	// flags Cobra recorded as explicitly passed by the caller.
	mergedFlags := pflag.NewFlagSet("settings", pflag.ContinueOnError)
	bindOptionFlags(mergedFlags, &options)

	var mergeErr error
	mergedFlags.VisitAll(func(flag *pflag.Flag) {
		if mergeErr != nil {
			return
		}

		envName := "PATHTICK_" + strings.ToUpper(strings.ReplaceAll(flag.Name, "-", "_"))
		if raw, ok := os.LookupEnv(envName); ok {
			if err := setFromEnv(flag.Value, raw); err != nil {
				mergeErr = &UsageError{err: fmt.Errorf("%s: %w", envName, err)}
				return
			}
			if flag.Name == "depth" {
				depthSource = envName
			}
		}

		cliFlag := cliFlags.Lookup(flag.Name)
		if !cliFlag.Changed {
			return
		}
		if flag.Name == "depth" {
			depthSource = ""
		}
		if list, ok := flag.Value.(pflag.SliceValue); ok {
			mergeErr = list.Replace(cliFlag.Value.(pflag.SliceValue).GetSlice())
		} else {
			mergeErr = flag.Value.Set(cliFlag.Value.String())
		}
	})
	return options, depthSource, mergeErr
}

// loadConfig returns the source location if the file sets a depth that could
// fail range validation after merging.
func loadConfig(path string, options *app.Options) (string, error) {
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, os.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
		return "", nil
	case err != nil:
		return "", fmt.Errorf("check config: %w", err)
	case !info.Mode().IsRegular():
		return "", fmt.Errorf("config %q must be a regular file", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read config: %w", err)
	}
	// The decoder only updates fields present in the file. An explicit
	// false, 0, or empty array overrides the previous layer.
	if err := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields().Decode(options); err != nil {
		return "", &UsageError{err: configDecodeError(path, data, err)}
	}
	if err := parseConfigChoice(path, data, "filter", "only", &options.Filter.Only); err != nil {
		return "", &UsageError{err: err}
	}
	if err := parseConfigChoice(path, data, "display", "sort", &options.Display.Sort); err != nil {
		return "", &UsageError{err: err}
	}
	if err := parseConfigChoice(path, data, "output", "format", &options.Output.Format); err != nil {
		return "", &UsageError{err: err}
	}
	if options.Scan.Depth < app.UnlimitedDepth {
		return configValueLocation(path, data, "scan", "depth"), nil
	}
	return "", nil
}

func setFromEnv(value pflag.Value, raw string) error {
	if list, ok := value.(pflag.SliceValue); ok {
		var array struct {
			Values []string `toml:"values"`
		}
		// Use the same string array syntax as the files so commas inside
		// individual globs are preserved.
		decoder := toml.NewDecoder(strings.NewReader("values = " + raw))
		if err := decoder.DisallowUnknownFields().Decode(&array); err != nil {
			return fmt.Errorf("expected a TOML array of strings: %w", err)
		}
		return list.Replace(array.Values)
	}
	return value.Set(raw)
}
