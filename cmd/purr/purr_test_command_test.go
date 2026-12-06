package main

// Tests for the Percy-written `purr test` command.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestProject(t *testing.T, directory, name, source string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(directory, "src"), 0o755); err != nil {
		t.Fatalf("creating src: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(directory, "tests"), 0o755); err != nil {
		t.Fatalf("creating tests: %v", err)
	}
	manifest := "[package]\nname = \"" + name + "\"\nversion = \"0.1.0\"\n"
	if err := os.WriteFile(filepath.Join(directory, "purr.toml"), []byte(manifest), 0o644); err != nil {
		t.Fatalf("writing manifest: %v", err)
	}
	if err := os.WriteFile(filepath.Join(directory, "src", "main.pcy"), []byte(source), 0o644); err != nil {
		t.Fatalf("writing main: %v", err)
	}
}

func writeTestProgram(t *testing.T, project, name, source string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(project, "tests", name), []byte(source), 0o644); err != nil {
		t.Fatalf("writing test %s: %v", name, err)
	}
}

func runPurrTest(t *testing.T, executable, directory string, arguments []string) programResult {
	t.Helper()
	return runExternal(t, executable, append([]string{"test"}, arguments...), directory,
		[]string{"PERCY_STD_ROOT=" + repoPath(t, "..", "..", "std")})
}

// TestPurrPcyTestCommand runs the test command through both Percy toolchain
// builds: passing and failing tests, help, an empty project, and bad usage.
func TestPurrPcyTestCommand(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			project := t.TempDir()
			writeTestProject(t, project, "demo", "fn main() {\n}\n")
			writeTestProgram(t, project, "pass.pcy",
				"import \"std/test.pcy\";\nfn main() {\n    assert(1 + 1 == 2, \"arithmetic\");\n    print(\"hidden on success\");\n}\n")
			writeTestProgram(t, project, "fail.pcy",
				"import \"std/test.pcy\";\nfn main() {\n    print(\"before failure\");\n    assert_equal_int(1, 2, \"int equality\");\n}\n")
			writeTestProgram(t, project, "broken.pcy",
				"fn main() {\n    int value = ;\n}\n")

			failed := runPurrTest(t, executable, project, nil)
			if failed.status != 1 {
				t.Fatalf("mixed tests: status %d, stdout %q, stderr %q", failed.status, failed.stdout, failed.stderr)
			}
			if !strings.Contains(failed.stdout, "ok    pass.pcy") {
				t.Errorf("mixed tests: stdout %q does not report the passing test", failed.stdout)
			}
			if !strings.Contains(failed.stdout, "3 tests: 1 passed, 2 failed") {
				t.Errorf("mixed tests: stdout %q does not contain the summary", failed.stdout)
			}
			if !strings.Contains(failed.stdout, "FAIL  fail.pcy (status 1)") {
				t.Errorf("mixed tests: stdout %q does not report the failed test", failed.stdout)
			}
			if !strings.Contains(failed.stdout, "FAIL  broken.pcy (build)") {
				t.Errorf("mixed tests: stdout %q does not report the compile failure", failed.stdout)
			}
			if !strings.Contains(failed.stdout, "stdout:") ||
				!strings.Contains(failed.stdout, "before failure") {
				t.Errorf("mixed tests: stdout %q does not contain the captured output", failed.stdout)
			}
			if !strings.Contains(failed.stdout, "stderr:") ||
				!strings.Contains(failed.stdout, "assertion failed: int equality") {
				t.Errorf("mixed tests: stdout %q does not contain the captured error", failed.stdout)
			}
			if !strings.HasSuffix(failed.stdout, "FAILED\n") {
				t.Errorf("mixed tests: stdout %q does not end in the FAILED verdict", failed.stdout)
			}
			if strings.Contains(failed.stdout, "hidden on success") {
				t.Errorf("mixed tests: passing test output leaked to stdout: %q", failed.stdout)
			}

			listed := runPurrTest(t, executable, project, []string{"--list"})
			if listed.status != 0 || listed.stderr != "" ||
				listed.stdout != "broken.pcy\nfail.pcy\npass.pcy\n" {
				t.Fatalf("list tests: status %d, stdout %q, stderr %q",
					listed.status, listed.stdout, listed.stderr)
			}
			filtered := runPurrTest(t, executable, project, []string{"--list", "pass"})
			if filtered.status != 0 || filtered.stderr != "" || filtered.stdout != "pass.pcy\n" {
				t.Fatalf("filtered list: status %d, stdout %q, stderr %q",
					filtered.status, filtered.stdout, filtered.stderr)
			}
			selected := runPurrTest(t, executable, project, []string{"pass"})
			if selected.status != 0 || selected.stderr != "" ||
				selected.stdout != "ok    pass.pcy\n1 test: 1 passed, 0 failed, 0 skipped\nok\n" {
				t.Fatalf("filtered run: status %d, stdout %q, stderr %q",
					selected.status, selected.stdout, selected.stderr)
			}

			if err := os.Remove(filepath.Join(project, "tests", "fail.pcy")); err != nil {
				t.Fatalf("removing failing test: %v", err)
			}
			if err := os.Remove(filepath.Join(project, "tests", "broken.pcy")); err != nil {
				t.Fatalf("removing broken test: %v", err)
			}
			passed := runPurrTest(t, executable, project, nil)
			if passed.status != 0 || passed.stderr != "" {
				t.Fatalf("passing tests: status %d, stdout %q, stderr %q", passed.status, passed.stdout, passed.stderr)
			}
			if !strings.Contains(passed.stdout, "1 test: 1 passed, 0 failed") {
				t.Errorf("passing tests: stdout %q does not contain the summary", passed.stdout)
			}
			if !strings.HasSuffix(passed.stdout, "ok\n") {
				t.Errorf("passing tests: stdout %q does not end in the ok verdict", passed.stdout)
			}

			help := runPurrTest(t, executable, project, []string{"--help"})
			if help.status != 0 || !strings.Contains(help.stdout, "Percy test runner") {
				t.Errorf("test help: status %d, stdout %q, stderr %q", help.status, help.stdout, help.stderr)
			}

			bad := runPurrTest(t, executable, project, []string{"--bogus"})
			if bad.status != 2 || !strings.Contains(bad.stderr, "usage: purr test") {
				t.Errorf("bad option: status %d, stdout %q, stderr %q", bad.status, bad.stdout, bad.stderr)
			}

			empty := t.TempDir()
			writeTestProject(t, empty, "empty", "fn main() {\n}\n")
			if err := os.RemoveAll(filepath.Join(empty, "tests")); err != nil {
				t.Fatalf("removing tests directory: %v", err)
			}
			none := runPurrTest(t, executable, empty, nil)
			if none.status != 0 || none.stdout != "no tests found\n" {
				t.Errorf("no tests: status %d, stdout %q, stderr %q", none.status, none.stdout, none.stderr)
			}
		})
	}
}

// TestPurrPcyTestCommandLibraryProject checks that a library project can have
// and run tests even though it has no executable main of its own.
func TestPurrPcyTestCommandLibraryProject(t *testing.T) {
	requireToolchain(t)
	executable := nativeSeedToolchain(t)

	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, "src"), 0o755); err != nil {
		t.Fatalf("creating src: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(project, "tests"), 0o755); err != nil {
		t.Fatalf("creating tests: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "purr.toml"),
		[]byte("[package]\nname = \"libdemo\"\nversion = \"0.1.0\"\n"), 0o644); err != nil {
		t.Fatalf("writing manifest: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "src", "lib.pcy"),
		[]byte("public fn answer() -> int {\n    return 42;\n}\n"), 0o644); err != nil {
		t.Fatalf("writing library: %v", err)
	}
	writeTestProgram(t, project, "lib.pcy",
		"import \"std/test.pcy\";\nfn main() {\n    assert_equal_int(6 * 7, 42, \"answer\");\n}\n")

	result := runPurrTest(t, executable, project, nil)
	if result.status != 0 || result.stderr != "" {
		t.Fatalf("library tests: status %d, stdout %q, stderr %q", result.status, result.stdout, result.stderr)
	}
	if !strings.Contains(result.stdout, "1 test: 1 passed, 0 failed") {
		t.Errorf("library tests: stdout %q does not contain the summary", result.stdout)
	}
}

// TestPurrPcyTestSelection covers glob patterns, exclusions, and skip markers
// through both toolchain builds.
func TestPurrPcyTestSelection(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			project := t.TempDir()
			writeTestProject(t, project, "demo", "fn main() {\n}\n")
			for _, name := range []string{"alpha.pcy", "array.pcy", "beta.pcy"} {
				writeTestProgram(t, project, name, "fn main() {\n}\n")
			}
			writeTestProgram(t, project, "arrayfail.pcy",
				"import \"std/test.pcy\";\nfn main() {\n    assert_equal_int(1, 2, \"array failure\");\n}\n")
			writeTestProgram(t, project, "skipped.pcy",
				"// purr:skip waiting on runtime\ninclude \"nothing\";\nfn main() {\n    fail(\"should not run\");\n}\n")
			writeTestProgram(t, project, "skipbare.pcy",
				"// purr:skip\nfn main() {\n    exit(7);\n}\n")

			listed := runPurrTest(t, executable, project, []string{"--list"})
			wantList := "alpha.pcy\narray.pcy\narrayfail.pcy\nbeta.pcy\n" +
				"skipbare.pcy (skip)\nskipped.pcy (skip: waiting on runtime)\n"
			if listed.status != 0 || listed.stderr != "" || listed.stdout != wantList {
				t.Fatalf("list all: status %d, stdout %q, stderr %q",
					listed.status, listed.stdout, listed.stderr)
			}

			globbed := runPurrTest(t, executable, project, []string{"--list", "array*"})
			if globbed.status != 0 || globbed.stderr != "" ||
				globbed.stdout != "array.pcy\narrayfail.pcy\n" {
				t.Fatalf("glob list: status %d, stdout %q, stderr %q",
					globbed.status, globbed.stdout, globbed.stderr)
			}
			excluded := runPurrTest(t, executable, project, []string{"--list", "array*", "!arrayfail"})
			if excluded.status != 0 || excluded.stderr != "" || excluded.stdout != "array.pcy\n" {
				t.Fatalf("excluded list: status %d, stdout %q, stderr %q",
					excluded.status, excluded.stdout, excluded.stderr)
			}
			question := runPurrTest(t, executable, project, []string{"--list", "alph?.pcy"})
			if question.status != 0 || question.stderr != "" || question.stdout != "alpha.pcy\n" {
				t.Fatalf("question list: status %d, stdout %q, stderr %q",
					question.status, question.stdout, question.stderr)
			}

			selected := runPurrTest(t, executable, project, []string{"array*", "!arrayfail"})
			if selected.status != 0 || selected.stderr != "" ||
				selected.stdout != "ok    array.pcy\n1 test: 1 passed, 0 failed, 0 skipped\nok\n" {
				t.Fatalf("selected run: status %d, stdout %q, stderr %q",
					selected.status, selected.stdout, selected.stderr)
			}

			skipped := runPurrTest(t, executable, project, []string{"skipped"})
			if skipped.status != 0 || skipped.stderr != "" ||
				skipped.stdout != "skip  skipped.pcy (waiting on runtime)\n"+
					"1 test: 0 passed, 0 failed, 1 skipped\nok\n" {
				t.Fatalf("skipped run: status %d, stdout %q, stderr %q",
					skipped.status, skipped.stdout, skipped.stderr)
			}
			bothSkipped := runPurrTest(t, executable, project, []string{"skip*"})
			if bothSkipped.status != 0 || bothSkipped.stderr != "" ||
				bothSkipped.stdout != "skip  skipbare.pcy\n"+
					"skip  skipped.pcy (waiting on runtime)\n"+
					"2 tests: 0 passed, 0 failed, 2 skipped\nok\n" {
				t.Fatalf("both skipped: status %d, stdout %q, stderr %q",
					bothSkipped.status, bothSkipped.stdout, bothSkipped.stderr)
			}

			failing := runPurrTest(t, executable, project, []string{"*fail*"})
			if failing.status != 1 || !strings.Contains(failing.stdout, "FAIL  arrayfail.pcy (status 1)") ||
				!strings.Contains(failing.stdout, "array failure") ||
				!strings.Contains(failing.stdout, "1 test: 0 passed, 1 failed, 0 skipped") ||
				!strings.HasSuffix(failing.stdout, "FAILED\n") {
				t.Fatalf("failing selection: status %d, stdout %q, stderr %q",
					failing.status, failing.stdout, failing.stderr)
			}

			excludedAll := runPurrTest(t, executable, project, []string{"!*"})
			if excludedAll.status != 0 || excludedAll.stderr != "" ||
				excludedAll.stdout != "no tests found\n" {
				t.Fatalf("exclude all: status %d, stdout %q, stderr %q",
					excludedAll.status, excludedAll.stdout, excludedAll.stderr)
			}

			emptyExclude := runPurrTest(t, executable, project, []string{"!"})
			if emptyExclude.status != 2 || !strings.Contains(emptyExclude.stderr, "usage: purr test") {
				t.Fatalf("empty exclusion: status %d, stdout %q, stderr %q",
					emptyExclude.status, emptyExclude.stdout, emptyExclude.stderr)
			}
		})
	}
}
