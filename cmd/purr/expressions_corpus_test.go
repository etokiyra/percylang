package main

// Cross-check for the checked-in expression corpus. tools/verify.sh runs the
// same programs through selfhost/expressions.pcy with no Go; this test rebuilds
// the expected lines from referenceExpressions and the reference literal pool,
// and checks the checked-in output's line prefixes, compared renderings, and
// pool byte for byte.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"percy/checker"
	"percy/codegen"
)

func TestExpressionsCorpusMatchesReference(t *testing.T) {
	t.Parallel()

	sources, err := filepath.Glob(repoPath(t, "..", "..", "tests", "expressions", "*.pcy"))
	if err != nil {
		t.Fatalf("globbing the expression corpus: %v", err)
	}
	cases := 0
	compared := 0
	lines := 0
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
			expressions, pool := splitProbeOutput(t, string(expected))
			if want := referenceLiteralPool(t, generated); pool != want {
				t.Fatalf("the checked-in literal pool differs from the reference:\n--- checked in ---\n%s--- reference ---\n%s", pool, want)
			}
			expectations := referenceExpressions(t, modules, checked, generated)
			outcome := compareExpressions(t, name, expressions, expectations)
			compared += outcome.compared
			lines += outcome.lines
		})
	}
	if cases < 6 {
		t.Fatalf("the expression corpus is unexpectedly small: %d cases", cases)
	}
	if compared < 20 {
		t.Fatalf("only %d of %d expected expression lines were compared", compared, lines)
	}
}
