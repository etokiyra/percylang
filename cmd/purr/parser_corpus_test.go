package main

// Cross-check for the checked-in parser corpus. tools/verify.sh runs the same
// corpus through the Percy-written parser with no Go; this test parses every
// case with the Go reference and compares the canonical rendering with the
// checked-in expectation, so the expectations stay tied to the reference.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParserCorpusMatchesReference(t *testing.T) {
	t.Parallel()

	sources, err := filepath.Glob(repoPath(t, "..", "..", "tests", "parser", "*.pcy"))
	if err != nil {
		t.Fatalf("globbing the parser corpus: %v", err)
	}
	if len(sources) < 20 {
		t.Fatalf("the parser corpus is unexpectedly small: %d cases", len(sources))
	}
	diagnostics := 0
	for _, sourcePath := range sources {
		name := strings.TrimSuffix(filepath.Base(sourcePath), ".pcy")
		t.Run(name, func(t *testing.T) {
			source, err := os.ReadFile(sourcePath)
			if err != nil {
				t.Fatalf("reading the case: %v", err)
			}
			for _, content := range source {
				if content >= 0x80 {
					t.Fatalf("the checked-in parser corpus is ASCII-only; found a byte >= 0x80")
				}
			}
			expected, err := os.ReadFile(strings.TrimSuffix(sourcePath, ".pcy") + ".expected")
			if err != nil {
				t.Fatalf("reading the expectation: %v", err)
			}
			rendered, err := renderReference(string(source))
			if err != nil {
				t.Fatalf("the reference parser failed: %v", err)
			}
			if rendered != string(expected) {
				t.Fatalf("the reference render differs from the checked-in expectation:\n--- reference ---\n%s--- expected ---\n%s", rendered, expected)
			}
			if strings.HasPrefix(string(expected), "error ") {
				diagnostics++
			}
		})
	}
	if diagnostics < 10 {
		t.Fatalf("the parser corpus has only %d diagnostic cases, want at least 10", diagnostics)
	}
}
