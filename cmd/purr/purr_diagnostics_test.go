package main

// Tests for the Percy-written diagnostic renderer: position header, source
// excerpt, caret, kind-level note, and kind-level help through both toolchain
// builds.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPurrPcyDiagnostics(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}

	writeSource := func(t *testing.T, directory, name, text string) string {
		t.Helper()
		path := filepath.Join(directory, name)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
		return path
	}

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			directory := t.TempDir()
			checker := writeSource(t, directory, "checker.pcy",
				"fn main() {\n    int value = missing;\n    print(value);\n}\n")
			mismatch := writeSource(t, directory, "mismatch.pcy",
				"fn main() {\n    int value = \"text\";\n    print(value);\n}\n")
			parserError := writeSource(t, directory, "parser.pcy",
				"fn main() {\n    int value = ;\n}\n")
			lexerError := writeSource(t, directory, "lexer.pcy",
				"fn main() {\n    string text = \"unterminated;\n}\n")
			noEntry := writeSource(t, directory, "nomain.pcy",
				"fn helper() {\n    print(\"hi\");\n}\n")
			suggest := writeSource(t, directory, "suggest.pcy",
				"fn main() {\n    int value = 42;\n    print(valeu);\n}\n")
			duplicate := writeSource(t, directory, "duplicate.pcy",
				"fn helper() {\n}\n\nfn helper() {\n}\n\nfn main() {\n}\n")
			undefinedCall := writeSource(t, directory, "undefcall.pcy",
				"fn compute() -> int {\n    return 1;\n}\n\nfn main() {\n    print(compue());\n}\n")

			build := func(t *testing.T, source string) programResult {
				t.Helper()
				return runExternal(t, executable,
					[]string{"build", source, "-o", filepath.Join(directory, "out")},
					directory, nil)
			}

			undefined := build(t, checker)
			if undefined.status != 1 {
				t.Fatalf("undefined name status %d, stdout %q, stderr %q",
					undefined.status, undefined.stdout, undefined.stderr)
			}
			for _, want := range []string{
				":2:17: undefined name \"missing\"",
				"  |\n2 |     int value = missing;\n  |                 ^^^^^^^\n",
				"= note: the name is not visible at this point",
				"= help: declare it before use, or mark the other module's declaration public",
			} {
				if !strings.Contains(undefined.stderr, want) {
					t.Fatalf("undefined name diagnostic %q does not contain %q", undefined.stderr, want)
				}
			}
			if header := strings.Index(undefined.stderr, "undefined name"); header < 0 || header > strings.Index(undefined.stderr, "2 |     int value = missing;") {
				t.Fatalf("header does not precede the excerpt:\n%s", undefined.stderr)
			}
			if strings.Index(undefined.stderr, "= note:") > strings.Index(undefined.stderr, "= help:") {
				t.Fatalf("note does not precede help:\n%s", undefined.stderr)
			}

			typeError := build(t, mismatch)
			if typeError.status != 1 ||
				!strings.Contains(typeError.stderr, "2 |     int value = \"text\";") ||
				!strings.Contains(typeError.stderr, "= note: the value's type differs from the required type") ||
				!strings.Contains(typeError.stderr, "= help: use the required type, or convert the value explicitly") {
				t.Fatalf("type mismatch diagnostic: status %d, stderr %q", typeError.status, typeError.stderr)
			}

			syntax := build(t, parserError)
			if syntax.status != 1 ||
				!strings.Contains(syntax.stderr, ":2:17: expected an expression") ||
				!strings.Contains(syntax.stderr, "2 |     int value = ;") ||
				!strings.Contains(syntax.stderr, "|                 ^") {
				t.Fatalf("parser diagnostic: status %d, stderr %q", syntax.status, syntax.stderr)
			}
			if strings.Contains(syntax.stderr, "= note:") || strings.Contains(syntax.stderr, "= help:") {
				t.Fatalf("parser diagnostic invented semantic advice:\n%s", syntax.stderr)
			}

			lexical := build(t, lexerError)
			if lexical.status != 1 ||
				!strings.Contains(lexical.stderr, "newline in string literal") ||
				!strings.Contains(lexical.stderr, "2 |     string text = \"unterminated;") {
				t.Fatalf("lexer diagnostic: status %d, stderr %q", lexical.status, lexical.stderr)
			}

			lowering := build(t, noEntry)
			if lowering.status != 1 ||
				!strings.Contains(lowering.stderr, ":1:1: program has no entry point") ||
				!strings.Contains(lowering.stderr, "1 | fn helper() {") ||
				!strings.Contains(lowering.stderr, "| ^") ||
				!strings.Contains(lowering.stderr, "= note: the root module must define an entry point") ||
				!strings.Contains(lowering.stderr, "= help: add a zero-parameter fn main() to the root module") {
				t.Fatalf("lowering diagnostic: status %d, stderr %q", lowering.status, lowering.stderr)
			}

			suggestion := build(t, suggest)
			if suggestion.status != 1 ||
				!strings.Contains(suggestion.stderr, ":3:11: undefined name \"valeu\"") ||
				!strings.Contains(suggestion.stderr, "3 |     print(valeu);") ||
				!strings.Contains(suggestion.stderr, "|           ^^^^^") ||
				!strings.Contains(suggestion.stderr, "= help: replace the highlighted span with \"value\"") {
				t.Fatalf("name suggestion diagnostic: status %d, stderr %q", suggestion.status, suggestion.stderr)
			}

			duplicated := build(t, duplicate)
			if duplicated.status != 1 ||
				!strings.Contains(duplicated.stderr, ":4:1: duplicate declaration of \"helper\"") ||
				!strings.Contains(duplicated.stderr, "4 | fn helper() {") ||
				!strings.Contains(duplicated.stderr, "| ^^^^^^") ||
				!strings.Contains(duplicated.stderr, "1 | fn helper() {") ||
				!strings.Contains(duplicated.stderr, "= note: previous declaration of \"helper\"") {
				t.Fatalf("related span diagnostic: status %d, stderr %q", duplicated.status, duplicated.stderr)
			}

			arity := writeSource(t, directory, "arity.pcy",
				"fn greet(string name) {\n    print(name);\n}\n\nfn main() {\n    greet();\n}\n")
			arityError := build(t, arity)
			if arityError.status != 1 ||
				!strings.Contains(arityError.stderr, ":6:10: function \"greet\" expects 1 argument(s), got 0") ||
				!strings.Contains(arityError.stderr, "6 |     greet();") ||
				!strings.Contains(arityError.stderr, "1 | fn greet(string name) {") ||
				!strings.Contains(arityError.stderr, "= note: function \"greet\" is declared here") {
				t.Fatalf("arity diagnostic: status %d, stderr %q", arityError.status, arityError.stderr)
			}

			call := build(t, undefinedCall)
			if call.status != 1 ||
				!strings.Contains(call.stderr, "undefined function \"compue\"") ||
				!strings.Contains(call.stderr, "= help: replace the highlighted span with \"compute\"") {
				t.Fatalf("function suggestion diagnostic: status %d, stderr %q", call.status, call.stderr)
			}

			run := runExternal(t, executable, []string{"run", checker}, directory, nil)
			if run.status != 1 || !strings.Contains(run.stderr, "= help: declare it before use") ||
				!strings.Contains(run.stderr, "2 |     int value = missing;") {
				t.Fatalf("run diagnostic: status %d, stdout %q, stderr %q",
					run.status, run.stdout, run.stderr)
			}
		})
	}
}
