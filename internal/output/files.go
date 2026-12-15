package output

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// File holds rendered content and the extension used for its output filename.
type File struct {
	Extension string
	Data      []byte
}

// ResolveTargets validates output paths and checks existing targets without creating files.
func ResolveTargets(
	outputDir string,
	baseName string,
	overwrite bool,
	extensions []string,
) ([]string, error) {
	if len(extensions) == 0 {
		return nil, errors.New("no output files specified")
	}

	if outputDir == "" {
		return nil, errors.New("output directory must not be empty")
	}

	if baseName == "" || baseName == "." || baseName == ".." ||
		filepath.Base(baseName) != baseName {
		return nil, fmt.Errorf("invalid output file name %q", baseName)
	}

	targets := make([]string, 0, len(extensions))
	seenTargets := make(map[string]struct{}, len(extensions))

	for _, ext := range extensions {
		extension := strings.TrimPrefix(ext, ".")

		if extension == "" || filepath.Base(extension) != extension {
			return nil, fmt.Errorf("invalid output file extension %q", ext)
		}

		path := filepath.Join(outputDir, baseName+"."+extension)

		if _, exists := seenTargets[path]; exists {
			return nil, fmt.Errorf("duplicate output file %q", path)
		}
		seenTargets[path] = struct{}{}

		if _, err := outputFileInfo(path, overwrite); err != nil {
			return nil, err
		}

		targets = append(targets, path)
	}

	return targets, nil
}

// outputFileInfo returns nil info when the target can be created.
func outputFileInfo(path string, overwrite bool) (os.FileInfo, error) {
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("check output file %q: %w", path, err)
	case !info.Mode().IsRegular():
		return nil, fmt.Errorf("output path %q must be a regular file", path)
	case !overwrite:
		return nil, fmt.Errorf("output file %q already exists; use --overwrite to replace it", path)
	}
	return info, nil
}

// WriteFiles writes the rendered files, refusing to replace existing files unless overwrite is true.
func WriteFiles(
	outputDir string,
	baseName string,
	overwrite bool,
	outputs []File,
) error {
	if len(outputs) == 0 {
		return errors.New("no output files to write")
	}

	extensions := make([]string, len(outputs))
	for index, output := range outputs {
		extensions[index] = output.Extension
	}

	// Check every destination before creating directories or writing any files.
	// targets[i] belongs to outputs[i].
	targets, err := ResolveTargets(outputDir, baseName, overwrite, extensions)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output directory %q: %w", outputDir, err)
	}
	if overwrite {
		return replaceOutputFiles(outputDir, targets, outputs)
	}

	// Exclusive creation lets us remove files created by this call if a later write fails.
	for index, output := range outputs {
		if err := writeNewOutputFile(targets[index], output.Data); err != nil {
			for _, path := range targets[:index] {
				_ = os.Remove(path)
			}
			return err
		}
	}

	return nil
}

func replaceOutputFiles(outputDir string, targets []string, outputs []File) error {
	stagingDir, err := os.MkdirTemp(outputDir, ".pathtick-export-*")
	if err != nil {
		return fmt.Errorf("create temporary export directory in %q: %w", outputDir, err)
	}
	defer os.RemoveAll(stagingDir)

	// Finish writing all formats before replacing any existing export.
	staged := make([]string, len(targets))
	for index, target := range targets {
		staged[index] = filepath.Join(stagingDir, filepath.Base(target))
		if err := writeNewOutputFile(staged[index], outputs[index].Data); err != nil {
			return fmt.Errorf("stage output file %q: %w", target, err)
		}
	}

	// The targets may have changed while the new exports were being written.
	for index, target := range targets {
		info, err := outputFileInfo(target, true)
		if err != nil {
			return err
		}
		if info != nil {
			if err := os.Chmod(staged[index], info.Mode().Perm()); err != nil {
				return fmt.Errorf("set permissions for output file %q: %w", target, err)
			}
		}
	}

	for index, target := range targets {
		if err := os.Rename(staged[index], target); err != nil {
			return fmt.Errorf("replace output file %q: %w", target, err)
		}
	}
	return nil
}

func writeNewOutputFile(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("output file %q already exists; use --overwrite to replace it", path)
		}
		return fmt.Errorf("create output file %q: %w", path, err)
	}

	n, writeErr := file.Write(data)
	if writeErr == nil && n != len(data) {
		writeErr = io.ErrShortWrite
	}
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()

	if writeErr != nil {
		_ = os.Remove(path)
		return fmt.Errorf("write output file %q: %w", path, writeErr)
	}
	if closeErr != nil {
		_ = os.Remove(path)
		return fmt.Errorf("close output file %q: %w", path, closeErr)
	}

	return nil
}
