package main

// End-to-end package imports: install a vendored package, import it with
// `pkg/<name>`, and compile/run the program through the C reference and both
// Percy toolchain builds.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPurrPcyPackageImportEndToEnd(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}

	project := t.TempDir()
	source := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, "src"), 0o755); err != nil {
		t.Fatalf("creating src: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(project, "tests"), 0o755); err != nil {
		t.Fatalf("creating tests: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "purr.toml"),
		[]byte("[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\na = \"1.0.0\"\n"), 0o644); err != nil {
		t.Fatalf("writing manifest: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "src", "main.pcy"),
		[]byte("import \"pkg/a\";\n\nfn main() {\n    print(a_value());\n}\n"), 0o644); err != nil {
		t.Fatalf("writing main: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "tests", "package.pcy"),
		[]byte("import \"pkg/a\";\nimport \"std/test.pcy\";\n\nfn main() {\n    assert_equal_int(a_value(), 42, \"package import\");\n}\n"), 0o644); err != nil {
		t.Fatalf("writing test: %v", err)
	}
	writeSourcePackage(t, source, "a", "1.0.0", "c = \"1.0.0\"\n",
		map[string]string{"src/lib.pcy": "import \"pkg/c\";\n\npublic fn a_value() -> int {\n    return c_value() + 1;\n}\n"})
	writeSourcePackage(t, source, "c", "1.0.0", "",
		map[string]string{"src/lib.pcy": "public fn c_value() -> int {\n    return 41;\n}\n"})

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			installed := runPurrInstall(t, executable, project, source, nil)
			if installed.status != 0 {
				t.Fatalf("install: status %d, stdout %q, stderr %q", installed.status, installed.stdout, installed.stderr)
			}
			run := runExternal(t, executable, []string{"run"}, project, nil)
			if run.status != 0 || run.stderr != "" || run.stdout != "42\n" {
				t.Fatalf("run: status %d, stdout %q, stderr %q", run.status, run.stdout, run.stderr)
			}
			tested := runExternal(t, executable, []string{"test"}, project,
				[]string{"PERCY_STD_ROOT=" + repoPath(t, "..", "..", "std")})
			if tested.status != 0 || !strings.Contains(tested.stdout, "1 test: 1 passed, 0 failed") {
				t.Fatalf("test: status %d, stdout %q, stderr %q", tested.status, tested.stdout, tested.stderr)
			}
		})
	}

	// The Go reference pipeline uses the same package import syntax and loader.
	executable := filepath.Join(t.TempDir(), "program")
	if err := buildExecutable(filepath.Join(project, "src", "main.pcy"), executable, os.Stderr); err != nil {
		t.Fatalf("Go C pipeline build: %v", err)
	}
	run := runExternal(t, executable, nil, project, nil)
	if run.status != 0 || run.stdout != "42\n" || run.stderr != "" {
		t.Fatalf("Go C pipeline run: status %d, stdout %q, stderr %q", run.status, run.stdout, run.stderr)
	}
}
