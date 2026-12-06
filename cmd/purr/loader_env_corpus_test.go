package main

// Cross-check for the checked-in standard-library discovery corpus. The Go-free
// verifier runs the same cases through selfhost/load.pcy; this serial test
// copies each case outside the repository, applies its environment, and loads
// it with the reference loader.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoaderEnvironmentCorpusMatchesReference(t *testing.T) {
	corpusRoot := repoPath(t, "..", "..", "tests", "loader-env")
	directories, err := filepath.Glob(filepath.Join(corpusRoot, "*"))
	if err != nil {
		t.Fatalf("globbing the loader-environment corpus: %v", err)
	}
	cases := 0
	for _, directory := range directories {
		info, err := os.Stat(directory)
		if err != nil || !info.IsDir() {
			continue
		}
		cases++
		name := filepath.Base(directory)
		t.Run(name, func(t *testing.T) {
			copyPath := filepath.Join(t.TempDir(), name)
			copyCheckoutEntry(t, directory, copyPath)
			envPath := filepath.Join(directory, "env")
			envData, err := os.ReadFile(envPath)
			if err != nil {
				t.Fatalf("reading env: %v", err)
			}
			for _, line := range strings.Split(string(envData), "\n") {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				parts := strings.SplitN(line, "=", 2)
				if len(parts) != 2 {
					t.Fatalf("malformed env line %q", line)
				}
				value := strings.ReplaceAll(parts[1], "%ROOT%", copyPath)
				t.Setenv(strings.TrimSpace(parts[0]), value)
			}
			expected, err := os.ReadFile(filepath.Join(corpusRoot, name+".expected"))
			if err != nil {
				t.Fatalf("reading the expectation: %v", err)
			}
			want := strings.ReplaceAll(string(expected), "%ROOT%", copyPath)
			rendered := renderGoLoad(t, filepath.Join(copyPath, "main.pcy"))
			if rendered != want {
				t.Fatalf("the reference loader differs from the checked-in expectation:\n--- reference ---\n%s--- expected ---\n%s", rendered, want)
			}
		})
	}
	if cases < 4 {
		t.Fatalf("the loader-environment corpus is unexpectedly small: %d cases", cases)
	}
}
