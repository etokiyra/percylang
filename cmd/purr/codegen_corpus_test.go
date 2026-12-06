package main

// Cross-check for the checked-in codegen corpus. tools/verify.sh emits the same
// units through the Percy-written loader, checker, and generator with no Go;
// this test generates every unit with the Go reference and compares byte for
// byte with the checked-in expectation.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"percy/checker"
	"percy/codegen"
	"percy/loader"
)

func TestCodegenCorpusMatchesReference(t *testing.T) {
	t.Parallel()

	sources, err := filepath.Glob(repoPath(t, "..", "..", "tests", "codegen", "*.pcy"))
	if err != nil {
		t.Fatalf("globbing the codegen corpus: %v", err)
	}
	if len(sources) < 5 {
		t.Fatalf("the codegen corpus is unexpectedly small: %d units", len(sources))
	}
	for _, sourcePath := range sources {
		name := strings.TrimSuffix(filepath.Base(sourcePath), ".pcy")
		t.Run(name, func(t *testing.T) {
			source, err := os.ReadFile(sourcePath)
			if err != nil {
				t.Fatalf("reading the source: %v", err)
			}
			for _, content := range source {
				if content >= 0x80 {
					t.Fatalf("the checked-in codegen corpus is ASCII-only; found a byte >= 0x80")
				}
			}
			expected, err := os.ReadFile(strings.TrimSuffix(sourcePath, ".pcy") + ".expected")
			if err != nil {
				t.Fatalf("reading the expectation: %v", err)
			}
			modules, err := loader.Load(sourcePath)
			if err != nil {
				t.Fatalf("the reference loader failed: %v", err)
			}
			checked, checkError := checker.CheckModules(modules)
			if checkError != nil {
				t.Fatalf("the reference checker failed: %v", checkError)
			}
			unit, generationError := codegen.Generate(modules, checked)
			if generationError != nil {
				t.Fatalf("the reference generator failed: %v", generationError)
			}
			if unit != string(expected) {
				t.Fatalf("the reference unit differs from the checked-in expectation:\n--- reference ---\n%s--- expected ---\n%s", unit, expected)
			}
		})
	}
}
