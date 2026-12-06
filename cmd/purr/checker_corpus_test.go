package main

// Cross-check for the checked-in checker corpus. tools/verify.sh runs the same
// cases through the Percy-written checker with no Go; this test checks every
// case with the Go reference and compares the rendered result with the
// checked-in expectation.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckerCorpusMatchesReference(t *testing.T) {
	t.Parallel()

	sources, err := filepath.Glob(repoPath(t, "..", "..", "tests", "checker", "*.pcy"))
	if err != nil {
		t.Fatalf("globbing the checker corpus: %v", err)
	}
	cases := 0
	diagnostics := 0
	for _, sourcePath := range sources {
		if strings.HasSuffix(sourcePath, ".import.pcy") {
			continue
		}
		cases++
		name := strings.TrimSuffix(filepath.Base(sourcePath), ".pcy")
		t.Run(name, func(t *testing.T) {
			root, err := os.ReadFile(sourcePath)
			if err != nil {
				t.Fatalf("reading the case: %v", err)
			}
			base := strings.TrimSuffix(sourcePath, ".pcy")
			imported := []byte{}
			if data, err := os.ReadFile(base + ".import.pcy"); err == nil {
				imported = data
			} else if !os.IsNotExist(err) {
				t.Fatalf("reading the imported module: %v", err)
			}
			expected, err := os.ReadFile(base + ".expected")
			if err != nil {
				t.Fatalf("reading the expectation: %v", err)
			}
			for _, content := range append(append([]byte{}, root...), imported...) {
				if content >= 0x80 {
					t.Fatalf("the checked-in checker corpus is ASCII-only; found a byte >= 0x80")
				}
			}
			rendered, err := renderReferenceCheck(string(root), string(imported))
			if err != nil {
				t.Fatalf("the reference checker failed: %v", err)
			}
			if rendered != string(expected) {
				t.Fatalf("the reference render differs from the checked-in expectation:\n--- reference ---\n%s--- expected ---\n%s", rendered, expected)
			}
			if strings.HasPrefix(string(expected), "error ") {
				diagnostics++
			}
		})
	}
	if cases < 25 {
		t.Fatalf("the checker corpus is unexpectedly small: %d cases", cases)
	}
	if diagnostics < 15 {
		t.Fatalf("the checker corpus has only %d diagnostic cases, want at least 15", diagnostics)
	}
}
