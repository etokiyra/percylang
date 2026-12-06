package main

// Cross-check for the checked-in unit-error corpus. tools/verify.sh runs the
// same rejections through selfhost/unit.pcy with no Go; this test renders them
// with the reference generator and requires byte-identical error lines.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"percy/checker"
	"percy/codegen"
)

func TestUnitErrorCorpusMatchesReference(t *testing.T) {
	t.Parallel()

	sources, err := filepath.Glob(repoPath(t, "..", "..", "tests", "unit-errors", "*.pcy"))
	if err != nil {
		t.Fatalf("globbing the unit-error corpus: %v", err)
	}
	cases := 0
	for _, sourcePath := range sources {
		if strings.HasSuffix(sourcePath, ".import.pcy") {
			continue
		}
		cases++
		name := strings.TrimSuffix(filepath.Base(sourcePath), ".pcy")
		t.Run(name, func(t *testing.T) {
			root, imported := corpusCase(t, sourcePath)
			expected, err := os.ReadFile(strings.TrimSuffix(sourcePath, ".pcy") + ".expected")
			if err != nil {
				t.Fatalf("reading the expectation: %v", err)
			}
			modules, err := referenceModules(root, imported)
			if err != nil {
				t.Fatalf("the reference loader failed: %v", err)
			}
			checked, checkError := checker.CheckModules(modules)
			if checkError != nil {
				t.Fatalf("the reference checker rejected the program: %v", checkError)
			}
			_, generationError := codegen.Generate(modules, checked)
			if generationError == nil {
				t.Fatalf("the reference generator accepted the program")
			}
			rendered, ok := generateErrorLineWithFile(generationError)
			if !ok {
				t.Fatalf("the reference generator returned %T", generationError)
			}
			if rendered != string(expected) {
				t.Fatalf("the reference error differs from the checked-in expectation:\n--- reference ---\n%s--- expected ---\n%s", rendered, expected)
			}
		})
	}
	if cases < 4 {
		t.Fatalf("the unit-error corpus is unexpectedly small: %d cases", cases)
	}
}
