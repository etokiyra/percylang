package main

// Cross-check for the checked-in codegen directive corpus. tools/verify.sh runs
// the same directives through selfhost/codegen.pcy with no Go; this test
// rebuilds the name and type lines from the reference-verified case tables and
// recomputes every escape line with the reference generator.

import (
	"os"
	"strings"
	"testing"
)

func readCorpusFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, "..", "..", "tests", "codegen-directives", name))
	if err != nil {
		t.Fatalf("reading %s: %v", name, err)
	}
	return string(data)
}

func TestCodegenDirectiveCorpusMatchesReference(t *testing.T) {
	t.Parallel()

	var namesDirectives, namesWant strings.Builder
	for _, testCase := range codegenNameCases() {
		namesDirectives.WriteString(testCase.directives)
		for _, line := range testCase.want {
			namesWant.WriteString(line + "\n")
		}
	}
	if got := readCorpusFile(t, "names.txt"); got != namesDirectives.String() {
		t.Fatalf("names.txt differs from the reference case directives:\n--- file ---\n%s--- reference ---\n%s", got, namesDirectives.String())
	}
	if got := readCorpusFile(t, "names.expected"); got != namesWant.String() {
		t.Fatalf("names.expected differs from the reference-verified names:\n--- file ---\n%s--- reference ---\n%s", got, namesWant.String())
	}

	var typesDirectives, typesWant strings.Builder
	for _, testCase := range codegenTypeCases() {
		typesDirectives.WriteString(testCase.directives)
		for _, line := range testCase.want {
			typesWant.WriteString(line + "\n")
		}
	}
	if got := readCorpusFile(t, "types.txt"); got != typesDirectives.String() {
		t.Fatalf("types.txt differs from the reference case directives")
	}
	if got := readCorpusFile(t, "types.expected"); got != typesWant.String() {
		t.Fatalf("types.expected differs from the reference-verified types")
	}

	var outputDirectives, outputWant strings.Builder
	for _, testCase := range codegenOutputCases() {
		outputDirectives.WriteString(testCase.directives)
		outputWant.WriteString(testCase.want)
	}
	if got := readCorpusFile(t, "output.txt"); got != outputDirectives.String() {
		t.Fatalf("output.txt differs from the reference case directives")
	}
	if got := readCorpusFile(t, "output.expected"); got != outputWant.String() {
		t.Fatalf("output.expected differs from the reference accumulation output")
	}

	directives := probeLines(readCorpusFile(t, "escape.txt"))
	expected := probeLines(readCorpusFile(t, "escape.expected"))
	if len(directives) != len(expected) {
		t.Fatalf("escape.txt has %d directives and escape.expected has %d lines", len(directives), len(expected))
	}
	for index, directive := range directives {
		literal := strings.TrimPrefix(directive, "escape ")
		want := referenceLiteral(t, literal)
		line := "escape " + want.escaped + " " + want.length
		if line != expected[index] {
			t.Errorf("escape line %d: checked-in %q, reference %q", index+1, expected[index], line)
		}
	}
}
