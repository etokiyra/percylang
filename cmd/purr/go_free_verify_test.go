package main

// A clean-checkout, Go-free and C-free verification run: the native seed
// installs the toolchain, builds and runs every fixture, and reproduces itself.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// copyCheckoutEntry copies one file, directory tree, or symbolic link.
func copyCheckoutEntry(t *testing.T, source, destination string) {
	t.Helper()
	info, err := os.Lstat(source)
	if err != nil {
		t.Fatalf("reading %s: %v", source, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(source)
		if err != nil {
			t.Fatalf("reading the link %s: %v", source, err)
		}
		if err := os.Symlink(target, destination); err != nil {
			t.Fatalf("copying the link %s: %v", source, err)
		}
		return
	}
	if info.IsDir() {
		if err := os.MkdirAll(destination, info.Mode().Perm()); err != nil {
			t.Fatalf("creating %s: %v", destination, err)
		}
		entries, err := os.ReadDir(source)
		if err != nil {
			t.Fatalf("reading the directory %s: %v", source, err)
		}
		for _, entry := range entries {
			copyCheckoutEntry(t, filepath.Join(source, entry.Name()), filepath.Join(destination, entry.Name()))
		}
		return
	}
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatalf("reading %s: %v", source, err)
	}
	if err := os.WriteFile(destination, data, info.Mode().Perm()); err != nil {
		t.Fatalf("writing %s: %v", destination, err)
	}
}

// restrictedUtilities links the shell tools that the installer and verifier
// use, and nothing else: no Go and no C compiler can be reached through this
// PATH.
func restrictedUtilities(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()
	for _, name := range []string{
		"sh", "uname", "sed", "sha256sum", "cut", "cp", "chmod", "dirname",
		"mkdir", "rm", "cmp", "cat",
	} {
		target, err := exec.LookPath(name)
		if err != nil {
			t.Fatalf("finding %s for the restricted PATH: %v", name, err)
		}
		if err := os.Symlink(target, filepath.Join(directory, name)); err != nil {
			t.Fatalf("linking %s: %v", name, err)
		}
	}
	for _, forbidden := range []string{"go", "cc", "gcc", "clang"} {
		if _, err := os.Lstat(filepath.Join(directory, forbidden)); err == nil {
			t.Fatalf("the restricted PATH must not contain %s", forbidden)
		}
	}
	return directory
}

// TestGoFreeVerificationInCleanCopy copies only the shipped compiler, standard
// library, seeds, tools, and fixtures into a clean directory, then runs
// tools/verify.sh with a PATH that contains no Go and no C compiler.
func TestGoFreeVerificationInCleanCopy(t *testing.T) {
	root := repoPath(t, "..", "..")
	checkout := t.TempDir()
	for _, entry := range []string{
		"purr.pcy", "purr", "selfhost", "std", "runtime", "bootstrap", "tools", "tests",
	} {
		copyCheckoutEntry(t, filepath.Join(root, entry), filepath.Join(checkout, entry))
	}
	for _, absent := range []string{"cmd", "checker", "parser", "go.mod"} {
		if _, err := os.Lstat(filepath.Join(checkout, absent)); err == nil {
			t.Fatalf("the clean checkout must not contain %s", absent)
		}
	}

	utilities := restrictedUtilities(t)
	environment := []string{
		"PATH=" + utilities,
		"CC=/nonexistent",
		"PURR_BOOTSTRAP=/nonexistent-bootstrap",
		"TMPDIR=" + t.TempDir(),
	}
	result := runExternal(t, "/bin/sh", []string{"tools/verify.sh"}, checkout, environment)
	if result.status != 0 {
		t.Fatalf("Go-free verification: status %d, stdout %q, stderr %q",
			result.status, result.stdout, result.stderr)
	}
	for _, expected := range []string{
		"ok hello\n", "ok modules\n", "ok checker corpus", "ok parser corpus", "ok semantics corpus", "ok declarations corpus", "ok expressions corpus", "ok functions corpus", "ok loader corpus", "ok loader environment", "ok codegen corpus", "ok codegen directives", "ok unit error corpus", "ok native bad corpus", "ok native/arith\n", "ok native/stdos\n",
		"ok cli/help\n", "ok cli/new\n", "ok cli/test\n", "ok cli/doc\n",
		"ok cli/fmt\n", "ok fixpoint\n", "checker cases", "parser cases", "semantics cases", "declaration cases", "expression cases", "function cases", "loader trees", "loader environment cases", "codegen units", "directive files", "unit-error cases", "native bad diagnostics", "native corpus programs",
	} {
		if !strings.Contains(result.stdout, expected) {
			t.Fatalf("Go-free verification output lacks %q:\n%s", expected, result.stdout)
		}
	}
	if !strings.Contains(result.stderr, "using the native seed") {
		t.Fatalf("verification did not use the native seed: %q", result.stderr)
	}
	if strings.Contains(result.stderr, "building the C seed") {
		t.Fatalf("verification fell back to the C seed: %q", result.stderr)
	}
}

// TestNativeSeedReleaseFlow runs the release flow from a clean copy with no Go
// and no C compiler: the native seed installs the toolchain, the installed
// compiler scaffolds and runs a project, runs its tests, and rebuilds itself
// byte-for-byte.
func TestNativeSeedReleaseFlow(t *testing.T) {
	root := repoPath(t, "..", "..")
	checkout := t.TempDir()
	for _, entry := range []string{
		"purr.pcy", "purr", "selfhost", "std", "runtime", "bootstrap", "tools", "tests",
	} {
		copyCheckoutEntry(t, filepath.Join(root, entry), filepath.Join(checkout, entry))
	}
	utilities := restrictedUtilities(t)
	prefix := filepath.Join(t.TempDir(), "prefix")
	environment := []string{
		"PATH=" + utilities,
		"CC=/nonexistent",
		"PURR_BOOTSTRAP=/nonexistent-bootstrap",
		"TMPDIR=" + t.TempDir(),
	}
	installed := runExternal(t, "/bin/sh", []string{"tools/install.sh", "--prefix", prefix}, checkout, environment)
	if installed.status != 0 || !strings.Contains(installed.stderr, "using the native seed") {
		t.Fatalf("release install: status %d, stdout %q, stderr %q",
			installed.status, installed.stdout, installed.stderr)
	}
	purr := filepath.Join(prefix, "bin", "purr")

	work := t.TempDir()
	created := runExternal(t, purr, []string{"new", "release"}, work, environment)
	if created.status != 0 {
		t.Fatalf("release new: status %d, stdout %q, stderr %q", created.status, created.stdout, created.stderr)
	}
	project := filepath.Join(work, "release")
	for _, relative := range []string{"purr.toml", "src/main.pcy"} {
		if _, err := os.Stat(filepath.Join(project, relative)); err != nil {
			t.Fatalf("release project missing %s: %v", relative, err)
		}
	}
	expectedRun, err := os.ReadFile(filepath.Join(root, "tests", "cli", "new_run.expected"))
	if err != nil {
		t.Fatalf("reading the expected project output: %v", err)
	}
	run := runExternal(t, purr, []string{"run"}, project, environment)
	if run.status != 0 || run.stderr != "" || run.stdout != string(expectedRun) {
		t.Fatalf("release run: status %d, stdout %q, stderr %q", run.status, run.stdout, run.stderr)
	}

	if err := os.MkdirAll(filepath.Join(project, "tests"), 0o755); err != nil {
		t.Fatalf("creating the test directory: %v", err)
	}
	testSource, err := os.ReadFile(filepath.Join(root, "tests", "cli", "project_test.pcy"))
	if err != nil {
		t.Fatalf("reading the test source: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "tests", "project_test.pcy"), testSource, 0o644); err != nil {
		t.Fatalf("writing the test source: %v", err)
	}
	expectedTest, err := os.ReadFile(filepath.Join(root, "tests", "cli", "test.expected"))
	if err != nil {
		t.Fatalf("reading the expected test report: %v", err)
	}
	tested := runExternal(t, purr, []string{"test"}, project, environment)
	if tested.status != 0 || tested.stderr != "" || tested.stdout != string(expectedTest) {
		t.Fatalf("release test: status %d, stdout %q, stderr %q", tested.status, tested.stdout, tested.stderr)
	}

	rebuilt := filepath.Join(work, "purr-rebuilt")
	build := runExternal(t, purr, []string{"self", "build", "--output", rebuilt}, checkout, environment)
	if build.status != 0 || build.stderr != "" {
		t.Fatalf("release self build: status %d, stdout %q, stderr %q", build.status, build.stdout, build.stderr)
	}
	installedBytes, err := os.ReadFile(purr)
	if err != nil {
		t.Fatalf("reading the installed compiler: %v", err)
	}
	rebuiltBytes, err := os.ReadFile(rebuilt)
	if err != nil {
		t.Fatalf("reading the rebuilt compiler: %v", err)
	}
	if string(installedBytes) != string(rebuiltBytes) {
		t.Fatalf("release rebuild differs: installed %d bytes, rebuilt %d bytes", len(installedBytes), len(rebuiltBytes))
	}
}
