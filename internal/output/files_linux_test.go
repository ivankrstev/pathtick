package output_test

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"github.com/ivankrstev/pathtick/internal/output"
)

func TestOverwritePreservesExportsOnWriteFailure(t *testing.T) {
	const directoryEnv = "PATHTICK_TEST_LIMITED_OUTPUT_DIR"
	const original = "previous export"

	if dir := os.Getenv(directoryEnv); dir != "" {
		// Limit file size in the subprocess only, and get an error from Write.
		signal.Ignore(syscall.SIGXFSZ)
		limit := syscall.Rlimit{Cur: 512, Max: 512}
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
			t.Fatal(err)
		}
		err := output.WriteFiles(dir, "pathtick", true, []output.File{
			{Extension: "md", Data: []byte("new Markdown")},
			{Extension: "html", Data: make([]byte, 4096)},
		})
		if !errors.Is(err, syscall.EFBIG) {
			t.Fatalf("WriteFiles() error = %v, want EFBIG", err)
		}
		return
	}

	dir := t.TempDir()
	wantNames := []string{"pathtick.html", "pathtick.md"}
	for _, name := range wantNames {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(original), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	command := exec.Command(os.Args[0], "-test.run=^TestOverwritePreservesExportsOnWriteFailure$")
	command.Env = append(os.Environ(), directoryEnv+"="+dir)
	if report, err := command.CombinedOutput(); err != nil {
		t.Fatalf("size-limited subprocess failed: %v\n%s", err, report)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if !slices.Equal(names, wantNames) {
		t.Errorf("output directory entries = %v, want %v", names, wantNames)
	}
	for _, name := range wantNames {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != original {
			t.Errorf("%s differs from the previous export (%d bytes on disk)", name, len(data))
		}
	}
}
