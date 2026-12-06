package main

// Cross-check for the checked-in loader corpus. tools/verify.sh loads the same
// trees with the Percy-written loader and no Go; this test loads every tree
// with the Go reference and compares the rendered module set (or diagnostic)
// with the checked-in expectation.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoaderCorpusMatchesReference(t *testing.T) {
	t.Parallel()

	corpusRoot := repoPath(t, "..", "..", "tests", "loader")
	directories, err := filepath.Glob(filepath.Join(corpusRoot, "*"))
	if err != nil {
		t.Fatalf("globbing the loader corpus: %v", err)
	}
	trees := 0
	diagnostics := 0
	for _, directory := range directories {
		info, err := os.Stat(directory)
		if err != nil || !info.IsDir() {
			continue
		}
		trees++
		name := filepath.Base(directory)
		t.Run(name, func(t *testing.T) {
			err := filepath.Walk(directory, func(path string, info os.FileInfo, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if info.IsDir() || filepath.Ext(path) != ".pcy" {
					return nil
				}
				source, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				for _, content := range source {
					if content >= 0x80 {
						t.Fatalf("the checked-in loader corpus is ASCII-only; found a byte >= 0x80 in %s", path)
					}
				}
				return nil
			})
			if err != nil {
				t.Fatalf("walking the tree: %v", err)
			}
			expectedPath := filepath.Join(corpusRoot, name+".expected")
			expected, err := os.ReadFile(expectedPath)
			if err != nil {
				t.Fatalf("reading the expectation: %v", err)
			}
			rendered := renderGoLoad(t, filepath.Join(directory, "main.pcy"))
			rendered = strings.ReplaceAll(rendered, corpusRoot, "%LOADER%")
			if rendered != string(expected) {
				t.Fatalf("the reference loader differs from the checked-in expectation:\n--- reference ---\n%s--- expected ---\n%s", rendered, expected)
			}
			if strings.HasPrefix(string(expected), "error ") {
				diagnostics++
			}
		})
	}
	if trees < 10 {
		t.Fatalf("the loader corpus is unexpectedly small: %d trees", trees)
	}
	if diagnostics < 4 {
		t.Fatalf("the loader corpus has only %d diagnostic trees, want at least 4", diagnostics)
	}
}
