package main

// Cross-check for the checked-in function-body corpus. tools/verify.sh emits the
// same pool and bodies through the Percy-written function driver with no Go;
// this test renders them with the reference generator and requires byte-identical
// output.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"percy/checker"
	"percy/codegen"
)

func TestFunctionsCorpusMatchesReference(t *testing.T) {
	t.Parallel()

	sources, err := filepath.Glob(repoPath(t, "..", "..", "tests", "functions", "*.pcy"))
	if err != nil {
		t.Fatalf("globbing the function corpus: %v", err)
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
				t.Fatalf("the reference checker failed: %v", checkError)
			}
			generated, generationError := codegen.Generate(modules, checked)
			if generationError != nil {
				t.Fatalf("the reference generator failed: %v", generationError)
			}
			want := functionPoolMarker + "\n" + referenceLiteralPool(t, generated) +
				functionBodyMarker + "\n" + referenceFunctionDefinitions(t, generated)
			if want != string(expected) {
				t.Fatalf("the reference bodies differ from the checked-in expectation:\n--- reference ---\n%s--- expected ---\n%s", want, expected)
			}
		})
	}
	if cases < 5 {
		t.Fatalf("the function corpus is unexpectedly small: %d cases", cases)
	}
}
