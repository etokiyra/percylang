package main

// Cross-checks for the checked-in semantic-model and declaration corpora.
// tools/verify.sh renders the same cases through the Percy drivers with no Go;
// these tests render them with the reference implementation and require
// byte-identical output.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// corpusCase reads one corpus case's root and optional imported module.
func corpusCase(t *testing.T, sourcePath string) (string, string) {
	t.Helper()
	root, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("reading the case: %v", err)
	}
	imported := []byte{}
	if data, err := os.ReadFile(strings.TrimSuffix(sourcePath, ".pcy") + ".import.pcy"); err == nil {
		imported = data
	} else if !os.IsNotExist(err) {
		t.Fatalf("reading the imported module: %v", err)
	}
	for _, content := range append(append([]byte{}, root...), imported...) {
		if content >= 0x80 {
			t.Fatalf("the checked-in corpus is ASCII-only; found a byte >= 0x80")
		}
	}
	return string(root), string(imported)
}

func TestSemanticsCorpusMatchesReference(t *testing.T) {
	t.Parallel()

	sources, err := filepath.Glob(repoPath(t, "..", "..", "tests", "semantics", "*.pcy"))
	if err != nil {
		t.Fatalf("globbing the semantics corpus: %v", err)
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
			rendered, err := referenceModel(root, imported)
			if err != nil {
				t.Fatalf("the reference model failed: %v", err)
			}
			if rendered != string(expected) {
				t.Fatalf("the reference model differs from the checked-in expectation:\n--- reference ---\n%s--- expected ---\n%s", rendered, expected)
			}
		})
	}
	if cases < 4 {
		t.Fatalf("the semantics corpus is unexpectedly small: %d cases", cases)
	}
}

func TestDeclarationsCorpusMatchesReference(t *testing.T) {
	t.Parallel()

	sources, err := filepath.Glob(repoPath(t, "..", "..", "tests", "declarations", "*.pcy"))
	if err != nil {
		t.Fatalf("globbing the declarations corpus: %v", err)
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
			rendered := referenceDeclarations(t, root, imported)
			if rendered != string(expected) {
				t.Fatalf("the reference declarations differ from the checked-in expectation:\n--- reference ---\n%s--- expected ---\n%s", rendered, expected)
			}
		})
	}
	if cases < 4 {
		t.Fatalf("the declarations corpus is unexpectedly small: %d cases", cases)
	}
}
