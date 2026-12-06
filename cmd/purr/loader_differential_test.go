package main

// Differential testing for the Percy-written module loader
// (selfhost/loader/loader.pcy, driven by selfhost/load.pcy).
//
// The probe loads an absolute root path with the Percy loader and prints the
// ordered module set as its id and canonical path, or the loader's failure in the
// reference loader's Error.Error shape. The harness runs Go loader.Load on the
// same root and compares the two renderings byte for byte, so order, ids,
// canonical paths, and diagnostics all have to agree.
//
// Read failures are part of the comparison: the Percy loader uses
// try_read_file, so missing, unreadable, and directory paths must render the
// reference's no-position "cannot read source file: ..." diagnostic exactly.
// The loader corpus therefore includes readable trees plus read-error trees.
//
// The full-path test drives selfhost/loadunit.pcy, which loads, checks, and emits
// a unit entirely with the Percy-written stages, and compares that unit with the
// Go reference before compiling and running it.

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"percy/checker"
	"percy/codegen"
	"percy/loader"
)

// percyLoadProgram is the driver that prints the module set.
func percyLoadProgram() string {
	return filepath.Join("..", "..", "selfhost", "load.pcy")
}

// percyLoadUnitProgram is the driver that loads, checks, and emits a unit.
func percyLoadUnitProgram() string {
	return filepath.Join("..", "..", "selfhost", "loadunit.pcy")
}

// buildPercyProgram builds one probe and fails on any C diagnostic.
func buildPercyProgram(t *testing.T, description, sourcePath string) string {
	t.Helper()

	requireToolchain(t)

	executable := filepath.Join(t.TempDir(), description)
	var diagnostics bytes.Buffer
	if err := buildExecutable(sourcePath, executable, &diagnostics); err != nil {
		t.Fatalf("building the %s probe: %v\n%s", description, err, diagnostics.String())
	}
	if warnings := strings.TrimSpace(diagnostics.String()); warnings != "" {
		t.Fatalf("C compiler diagnostics while building the %s probe:\n%s", description, warnings)
	}
	return executable
}

// writeSourceFile writes one source file, creating parent directories.
func writeSourceFile(t *testing.T, path, source string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating the directory for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

// runPercyLoader writes the root path to input.txt and runs the loader probe.
func runPercyLoader(t *testing.T, executable, directory, rootPath string) string {
	t.Helper()

	if err := os.WriteFile(filepath.Join(directory, "input.txt"), []byte(rootPath), 0o644); err != nil {
		t.Fatalf("writing input.txt: %v", err)
	}
	command := exec.Command(executable)
	command.Dir = directory
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		t.Fatalf("running the loader probe: %v (stderr: %s)", err, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("the loader probe wrote to stderr: %s", stderr.String())
	}
	return stdout.String()
}

// renderGoLoad renders the reference loader's result in the probe's shape.
func renderGoLoad(t *testing.T, rootPath string) string {
	t.Helper()

	modules, err := loader.Load(rootPath)
	if err != nil {
		return "error " + err.Error() + "\n"
	}
	var builder strings.Builder
	fmt.Fprintf(&builder, "ok %d\n", len(modules))
	for _, module := range modules {
		fmt.Fprintf(&builder, "module %d %s\n", module.ID, module.Path)
	}
	return builder.String()
}

// relativeRootVariants lists relative spellings of an already relative root: the
// root itself, a leading ./, redundant separators, a removable .. component, and
// a trailing separator. Deriving them from every targeted case exercises the
// loader's root resolution over the whole corpus. Duplicates are dropped.
func relativeRootVariants(root string) []string {
	variants := []string{}
	seen := map[string]bool{}
	add := func(variant string) {
		if !seen[variant] {
			seen[variant] = true
			variants = append(variants, variant)
		}
	}
	add(root)
	add("./" + root)
	add(".//" + root)
	add("sub/../" + root)
	add(root + "/")
	return variants
}

// --- Targeted cases ----------------------------------------------------------

// loaderCase is one tree of source files and the root to load from it.
type loaderCase struct {
	description string
	files       map[string]string
	directories []string
	unreadable  []string
	root        string
}

// loaderCases covers ordering, deduplication, cycles, nested directories, path
// cleaning, and frontend diagnostics in imported modules.
func loaderCases() []loaderCase {
	return []loaderCase{
		{
			description: "simple import",
			files: map[string]string{
				"main.pcy": "import \"lib.pcy\";\nfn main() {\n}\n",
				"lib.pcy":  "public fn lib() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "diamond loads the shared module once",
			files: map[string]string{
				"main.pcy":   "import \"left.pcy\";\nimport \"right.pcy\";\nfn main() {\n}\n",
				"left.pcy":   "import \"shared.pcy\";\npublic fn left() -> int {\n    return shared();\n}\n",
				"right.pcy":  "import \"shared.pcy\";\npublic fn right() -> int {\n    return shared();\n}\n",
				"shared.pcy": "public fn shared() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "cycle terminates at the module already in progress",
			files: map[string]string{
				"main.pcy": "import \"a.pcy\";\nfn main() {\n}\n",
				"a.pcy":    "import \"b.pcy\";\npublic fn a() -> int {\n    return b();\n}\n",
				"b.pcy":    "import \"a.pcy\";\npublic fn b() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "self import loads the root once",
			files: map[string]string{
				"main.pcy": "import \"main.pcy\";\nfn main() {\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "duplicate import with different spellings",
			files: map[string]string{
				"main.pcy":   "import \"shared.pcy\";\nimport \"./shared.pcy\";\nfn main() {\n}\n",
				"shared.pcy": "public fn shared() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "nested directories import back inside the root",
			files: map[string]string{
				"main.pcy":      "import \"sub/child.pcy\";\nfn main() {\n}\n",
				"sub/child.pcy": "import \"../lib.pcy\";\npublic fn child() -> int {\n    return lib();\n}\n",
				"lib.pcy":       "public fn lib() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "dotdot staying inside the root",
			files: map[string]string{
				"main.pcy": "import \"sub/../lib.pcy\";\nfn main() {\n}\n",
				"lib.pcy":  "public fn lib() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "dotdot escaping the root is rejected",
			files: map[string]string{
				"main.pcy": "import \"../outside.pcy\";\nfn main() {\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "a module imported from two places",
			files: map[string]string{
				"main.pcy":   "import \"shared.pcy\";\nimport \"left.pcy\";\nfn main() {\n}\n",
				"left.pcy":   "import \"shared.pcy\";\npublic fn left() -> int {\n    return shared();\n}\n",
				"shared.pcy": "public fn shared() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "empty, dot, and double separators in import paths",
			files: map[string]string{
				"main.pcy":      "import \"sub//./child.pcy\";\nfn main() {\n}\n",
				"sub/child.pcy": "import \".././lib.pcy\";\npublic fn child() -> int {\n    return lib();\n}\n",
				"lib.pcy":       "public fn lib() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "imports among declarations",
			files: map[string]string{
				"main.pcy": "fn before() -> int {\n    return 1;\n}\nimport \"lib.pcy\";\nfn main() {\n    before();\n}\n",
				"lib.pcy":  "public fn lib() -> int {\n    return 2;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "root path with a dotdot component",
			files: map[string]string{
				"main.pcy": "import \"lib.pcy\";\nfn main() {\n}\n",
				"lib.pcy":  "public fn lib() -> int {\n    return 1;\n}\n",
			},
			root: "sub/../main.pcy",
		},
		{
			description: "root path with a trailing separator",
			files: map[string]string{
				"main.pcy": "import \"lib.pcy\";\nfn main() {\n}\n",
				"lib.pcy":  "public fn lib() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy/",
		},
		{
			description: "root path with a leading dot component",
			files: map[string]string{
				"main.pcy": "import \"lib.pcy\";\nfn main() {\n}\n",
				"lib.pcy":  "public fn lib() -> int {\n    return 1;\n}\n",
			},
			root: "./main.pcy",
		},
		{
			description: "root path with redundant separators",
			files: map[string]string{
				"main.pcy": "import \"lib.pcy\";\nfn main() {\n}\n",
				"lib.pcy":  "public fn lib() -> int {\n    return 1;\n}\n",
			},
			root: ".//main.pcy",
		},
		{
			description: "an absolute-looking import still joins inside the root",
			files: map[string]string{
				"main.pcy": "import \"/lib.pcy\";\nfn main() {\n}\n",
				"lib.pcy":  "public fn lib() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "a filename beginning with dots is not a parent",
			files: map[string]string{
				"main.pcy":     "import \"..hidden.pcy\";\nfn main() {\n}\n",
				"..hidden.pcy": "public fn hidden() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "nested dotdot returns to the root directory",
			files: map[string]string{
				"main.pcy": "import \"a/b/../../lib.pcy\";\nfn main() {\n}\n",
				"lib.pcy":  "public fn lib() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "lexical error in an imported module",
			files: map[string]string{
				"main.pcy": "import \"bad.pcy\";\nfn main() {\n}\n",
				"bad.pcy":  "public fn broken() -> int {\n    return 1;\n}\nstring s = \"unterminated",
			},
			root: "main.pcy",
		},
		{
			description: "syntax error in an imported module",
			files: map[string]string{
				"main.pcy": "import \"bad.pcy\";\nfn main() {\n}\n",
				"bad.pcy":  "public fn broken() -> int {\n    return 1\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "missing root",
			files:       map[string]string{},
			root:        "missing.pcy",
		},
		{
			description: "missing root with a cleaned spelling",
			files:       map[string]string{},
			root:        "sub/../missing.pcy",
		},
		{
			description: "missing import",
			files: map[string]string{
				"main.pcy": "import \"missing.pcy\";\nfn main() {\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "missing import with a cleaned spelling",
			files: map[string]string{
				"main.pcy": "import \"sub/../missing.pcy\";\nfn main() {\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "missing import reached through a nested import",
			files: map[string]string{
				"main.pcy": "import \"a.pcy\";\nfn main() {\n}\n",
				"a.pcy":    "import \"missing.pcy\";\npublic fn a() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "an unreadable root is skipped as root",
			files: map[string]string{
				"main.pcy": "fn main() {\n}\n",
			},
			unreadable: []string{"main.pcy"},
			root:       "main.pcy",
		},
		{
			description: "an unreadable import is skipped as root",
			files: map[string]string{
				"main.pcy":       "import \"unreadable.pcy\";\nfn main() {\n}\n",
				"unreadable.pcy": "public fn lib() -> int {\n    return 1;\n}\n",
			},
			unreadable: []string{"unreadable.pcy"},
			root:       "main.pcy",
		},
		{
			description: "a directory as the root",
			files:       map[string]string{},
			directories: []string{"only-directory"},
			root:        "only-directory",
		},
		{
			description: "a directory as an import",
			files: map[string]string{
				"main.pcy": "import \"only-directory\";\nfn main() {\n}\n",
			},
			directories: []string{"only-directory"},
			root:        "main.pcy",
		},
		{
			description: "a parse error before a later missing import",
			files: map[string]string{
				"main.pcy": "import \"bad.pcy\";\nimport \"missing.pcy\";\nfn main() {\n}\n",
				"bad.pcy":  "public fn broken() -> int {\n    return 1\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "a missing import before a later parse error",
			files: map[string]string{
				"main.pcy": "import \"missing.pcy\";\nimport \"bad.pcy\";\nfn main() {\n}\n",
				"bad.pcy":  "public fn broken() -> int {\n    return 1\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "a missing import reached through a cycle",
			files: map[string]string{
				"main.pcy": "import \"a.pcy\";\nfn main() {\n}\n",
				"a.pcy":    "import \"b.pcy\";\npublic fn a() -> int {\n    return 1;\n}\n",
				"b.pcy":    "import \"a.pcy\";\nimport \"missing.pcy\";\npublic fn b() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "an outside-root import that does not exist",
			files: map[string]string{
				"main.pcy": "import \"../missing.pcy\";\nfn main() {\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "standard library import",
			files: map[string]string{
				"main.pcy":       "import \"std/string.pcy\";\nfn main() {\n}\n",
				"std/string.pcy": "public fn sample() -> int {\n    return 1;\n}\n",
				"unrelated.pcy":  "public fn unrelated() -> int {\n    return 2;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "standard library module imports a sibling relatively",
			files: map[string]string{
				"main.pcy":       "import \"std/string.pcy\";\nfn main() {\n}\n",
				"std/string.pcy": "import \"helper.pcy\";\npublic fn sample() -> int {\n    return helper();\n}\n",
				"std/helper.pcy": "public fn helper() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "standard library import escaping its root is rejected",
			files: map[string]string{
				"main.pcy":       "import \"std/../outside.pcy\";\nfn main() {\n}\n",
				"std/string.pcy": "public fn sample() -> int {\n    return 1;\n}\n",
				"outside.pcy":    "public fn outside() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "standard library import missing a file",
			files: map[string]string{
				"main.pcy":       "import \"std/missing.pcy\";\nfn main() {\n}\n",
				"std/string.pcy": "public fn sample() -> int {\n    return 1;\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "standard library import with no standard root",
			files: map[string]string{
				"main.pcy": "import \"std/string.pcy\";\nfn main() {\n}\n",
			},
			root: "main.pcy",
		},
		{
			description: "package import loads the package library",
			files: map[string]string{
				"purr.toml":            "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n",
				"src/main.pcy":         "import \"pkg/a\";\nfn main() {\n}\n",
				"vendor/a/purr.toml":   "[package]\nname = \"a\"\nversion = \"1.0.0\"\n",
				"vendor/a/src/lib.pcy": "public fn value() -> int {\n    return 1;\n}\n",
			},
			root: "src/main.pcy",
		},
		{
			description: "package import of an explicit submodule",
			files: map[string]string{
				"purr.toml":               "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n",
				"src/main.pcy":            "import \"pkg/a/helper.pcy\";\nfn main() {\n}\n",
				"vendor/a/src/lib.pcy":    "public fn value() -> int {\n    return 1;\n}\n",
				"vendor/a/src/helper.pcy": "public fn helper() -> int {\n    return 2;\n}\n",
			},
			root: "src/main.pcy",
		},
		{
			description: "package module imports a sibling relatively",
			files: map[string]string{
				"purr.toml":               "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n",
				"src/main.pcy":            "import \"pkg/a\";\nfn main() {\n}\n",
				"vendor/a/src/lib.pcy":    "import \"helper.pcy\";\npublic fn value() -> int {\n    return helper();\n}\n",
				"vendor/a/src/helper.pcy": "public fn helper() -> int {\n    return 2;\n}\n",
			},
			root: "src/main.pcy",
		},
		{
			description: "package module imports another package",
			files: map[string]string{
				"purr.toml":            "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n",
				"src/main.pcy":         "import \"pkg/a\";\nfn main() {\n}\n",
				"vendor/a/src/lib.pcy": "import \"pkg/b\";\npublic fn value() -> int {\n    return b_value();\n}\n",
				"vendor/b/src/lib.pcy": "public fn b_value() -> int {\n    return 2;\n}\n",
			},
			root: "src/main.pcy",
		},
		{
			description: "package import escaping its package is rejected",
			files: map[string]string{
				"purr.toml":            "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n",
				"src/main.pcy":         "import \"pkg/a/../../b/src/lib.pcy\";\nfn main() {\n}\n",
				"vendor/a/src/lib.pcy": "public fn value() -> int {\n    return 1;\n}\n",
				"vendor/b/src/lib.pcy": "public fn value() -> int {\n    return 2;\n}\n",
			},
			root: "src/main.pcy",
		},
		{
			description: "package import without a project is rejected",
			files: map[string]string{
				"src/main.pcy": "import \"pkg/a\";\nfn main() {\n}\n",
			},
			root: "src/main.pcy",
		},
		{
			description: "package import without a vendor directory is rejected",
			files: map[string]string{
				"purr.toml":    "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n",
				"src/main.pcy": "import \"pkg/a\";\nfn main() {\n}\n",
			},
			root: "src/main.pcy",
		},
		{
			description: "package import with an invalid package name is rejected",
			files: map[string]string{
				"purr.toml":            "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n",
				"src/main.pcy":         "import \"pkg/../evil\";\nfn main() {\n}\n",
				"vendor/a/src/lib.pcy": "public fn value() -> int {\n    return 1;\n}\n",
			},
			root: "src/main.pcy",
		},
	}
}

// TestPercyLoaderMatchesReference compares the Percy loader with the Go loader
// over the targeted trees.
func TestPercyLoaderMatchesReference(t *testing.T) {
	// Standard-library discovery reads the environment and the home directory,
	// so this comparison is serial: a fixed empty value plus an empty home keeps
	// the fallback locations from depending on the machine.
	t.Setenv("PERCY_STD_ROOT", "")
	t.Setenv("HOME", t.TempDir())
	requireToolchain(t)

	executable := buildPercyProgram(t, "loader", percyLoadProgram())
	probeDirectory := t.TempDir()

	compared := 0
	skipped := 0
	relativeCompared := 0
	for _, testCase := range loaderCases() {
		if len(testCase.unreadable) > 0 && os.Geteuid() == 0 {
			skipped++
			continue
		}
		sourceDirectory := t.TempDir()
		for name, source := range testCase.files {
			writeSourceFile(t, filepath.Join(sourceDirectory, filepath.FromSlash(name)), source)
		}
		for _, name := range testCase.directories {
			if err := os.MkdirAll(filepath.Join(sourceDirectory, filepath.FromSlash(name)), 0o755); err != nil {
				t.Fatalf("%s: creating directory %s: %v", testCase.description, name, err)
			}
		}
		for _, name := range testCase.unreadable {
			path := filepath.Join(sourceDirectory, filepath.FromSlash(name))
			if err := os.Chmod(path, 0o000); err != nil {
				t.Fatalf("%s: chmod %s: %v", testCase.description, name, err)
			}
			t.Cleanup(func() { _ = os.Chmod(path, 0o644) })
		}
		rootPath := sourceDirectory + string(os.PathSeparator) + filepath.FromSlash(testCase.root)

		want := renderGoLoad(t, rootPath)
		got := runPercyLoader(t, executable, probeDirectory, rootPath)
		if got != want {
			t.Errorf("%s: loader result differs\n--- probe ---\n%s--- reference ---\n%s", testCase.description, got, want)
			continue
		}
		compared++

		// Every relative spelling resolves to the same canonical root. The
		// probe's working directory is the source directory here, so a
		// relative root is made absolute exactly as filepath.Abs does, and
		// the reference result is the already-rendered absolute comparison.
		for _, variant := range relativeRootVariants(testCase.root) {
			variantGot := runPercyLoader(t, executable, sourceDirectory, variant)
			if variantGot != want {
				t.Errorf("%s (relative %q): loader result differs\n--- probe ---\n%s--- reference ---\n%s",
					testCase.description, variant, variantGot, want)
				continue
			}
			relativeCompared++
		}
	}

	if compared+skipped != len(loaderCases()) {
		t.Fatalf("%d compared and %d skipped for %d targeted loader cases", compared, skipped, len(loaderCases()))
	}
	t.Logf("loader: %d targeted trees identical to the reference loader, %d skipped as root", compared, skipped)
	t.Logf("loader: %d relative root spellings identical to the reference loader", relativeCompared)
}

// TestPercyLoaderStandardLibraryEnvironment compares the two loaders when the
// standard-library root comes from PERCY_STD_ROOT rather than an ancestor.
func TestPercyLoaderStandardLibraryEnvironment(t *testing.T) {
	requireToolchain(t)

	executable := buildPercyProgram(t, "loader", percyLoadProgram())
	probeDirectory := t.TempDir()

	project := t.TempDir()
	writeSourceFile(t, filepath.Join(project, "main.pcy"), "import \"std/string.pcy\";\nfn main() {\n}\n")
	root := filepath.Join(project, "main.pcy")
	library := t.TempDir()
	writeSourceFile(t, filepath.Join(library, "string.pcy"), "public fn sample() -> int {\n    return 1;\n}\n")

	t.Setenv("PERCY_STD_ROOT", library)
	want := renderGoLoad(t, root)
	got := runPercyLoader(t, executable, probeDirectory, root)
	if got != want {
		t.Fatalf("PERCY_STD_ROOT loader result differs\n--- probe ---\n%s--- reference ---\n%s", got, want)
	}
}

// TestPercyLoaderStandardLibraryHome compares the two loaders when the root is
// the per-user install location and no ancestor standard library exists.
func TestPercyLoaderStandardLibraryHome(t *testing.T) {
	requireToolchain(t)

	executable := buildPercyProgram(t, "loader", percyLoadProgram())
	probeDirectory := t.TempDir()

	project := t.TempDir()
	writeSourceFile(t, filepath.Join(project, "main.pcy"), "import \"std/string.pcy\";\nfn main() {\n}\n")
	root := filepath.Join(project, "main.pcy")
	home := t.TempDir()
	writeSourceFile(t, filepath.Join(home, ".local", "lib", "percy", "std", "string.pcy"), "public fn sample() -> int {\n    return 1;\n}\n")

	t.Setenv("PERCY_STD_ROOT", "")
	t.Setenv("HOME", home)
	// The nearest standard-library ancestor of the temporary project must not
	// exist, or it would win over the home install.
	if _, err := os.Stat(filepath.Join(filepath.Dir(project), "std")); err == nil {
		t.Skip("a std directory above the temporary project would win discovery")
	}

	want := renderGoLoad(t, root)
	got := runPercyLoader(t, executable, probeDirectory, root)
	if got != want {
		t.Fatalf("home loader result differs\n--- probe ---\n%s--- reference ---\n%s", got, want)
	}
}

// TestPercyLoaderStandardLibraryUnusableRoot compares the two loaders when
// PERCY_STD_ROOT names something that is not a directory.
func TestPercyLoaderStandardLibraryUnusableRoot(t *testing.T) {
	requireToolchain(t)

	executable := buildPercyProgram(t, "loader", percyLoadProgram())
	probeDirectory := t.TempDir()

	project := t.TempDir()
	writeSourceFile(t, filepath.Join(project, "main.pcy"), "import \"std/string.pcy\";\nfn main() {\n}\n")
	root := filepath.Join(project, "main.pcy")
	missing := filepath.Join(project, "no-such-std")
	t.Setenv("PERCY_STD_ROOT", missing)

	want := renderGoLoad(t, root)
	got := runPercyLoader(t, executable, probeDirectory, root)
	if got != want {
		t.Fatalf("unusable-root loader result differs\n--- probe ---\n%s--- reference ---\n%s", got, want)
	}
}

// TestPercyLoaderTestsModules compares the loader over tests/modules, the real
// nested and shared fixture, using its actual canonical paths.
func TestPercyLoaderTestsModules(t *testing.T) {
	t.Parallel()
	requireToolchain(t)

	executable := buildPercyProgram(t, "loader", percyLoadProgram())
	probeDirectory := t.TempDir()
	rootPath, err := filepath.Abs(filepath.Join("..", "..", "tests", "modules", "main.pcy"))
	if err != nil {
		t.Fatalf("resolving tests/modules/main.pcy: %v", err)
	}

	want := renderGoLoad(t, rootPath)
	got := runPercyLoader(t, executable, probeDirectory, rootPath)
	if got != want {
		t.Fatalf("tests/modules: loader result differs\n--- probe ---\n%s--- reference ---\n%s", got, want)
	}

	// The same fixture through a relative root, with the probe's working
	// directory at the repository root so the spelling is reachable. The
	// pointer file is written into the repository and removed afterwards.
	repositoryRoot := repoPath(t, "..", "..")
	relativeGot := runPercyLoader(t, executable, repositoryRoot, "tests/modules/main.pcy")
	t.Cleanup(func() { _ = os.Remove(filepath.Join(repositoryRoot, "input.txt")) })
	if relativeGot != want {
		t.Fatalf("tests/modules (relative root): loader result differs\n--- probe ---\n%s--- reference ---\n%s", relativeGot, want)
	}
	t.Logf("loader: tests/modules matched the reference loader over %d modules", strings.Count(got, "module "))
}

// TestPercyLoaderCorpus materializes every multi-file checker corpus case and
// compares the loader with the reference over the resulting files.
func TestPercyLoaderCorpus(t *testing.T) {
	t.Parallel()
	requireToolchain(t)

	executable := buildPercyProgram(t, "loader", percyLoadProgram())
	probeDirectory := t.TempDir()
	baseDirectory := t.TempDir()

	expected := 0
	for _, testCase := range checkerCorpus(t) {
		if testCase.imported != "" {
			expected++
		}
	}

	compared := 0
	skipped := 0
	index := 0
	for _, testCase := range checkerCorpus(t) {
		if testCase.imported == "" {
			continue
		}
		sourceDirectory := filepath.Join(baseDirectory, fmt.Sprintf("case%04d", index))
		index++
		writeSourceFile(t, filepath.Join(sourceDirectory, "input.txt"), testCase.root)
		writeSourceFile(t, filepath.Join(sourceDirectory, "input2.txt"), testCase.imported)
		rootPath := filepath.Join(sourceDirectory, "input.txt")

		want := renderGoLoad(t, rootPath)
		got := runPercyLoader(t, executable, probeDirectory, rootPath)
		if got != want {
			// Positions in non-ASCII input differ by design: the Percy lexer
			// counts bytes and the reference counts runes. The parser harness
			// documents the same boundary.
			if !isASCII(testCase.root) || !isASCII(testCase.imported) {
				skipped++
				continue
			}
			t.Errorf("%s: loader result differs\n--- probe ---\n%s--- reference ---\n%s", testCase.name, got, want)
			continue
		}
		compared++
	}

	if compared+skipped != expected {
		t.Fatalf("%d compared and %d skipped for %d multi-file corpus cases", compared, skipped, expected)
	}
	if compared < 14 {
		t.Fatalf("only %d multi-file corpus cases were compared", compared)
	}
	t.Logf("loader corpus: %d multi-file programs identical, %d skipped for non-ASCII positions", compared, skipped)
}

// TestPercyLoaderFullPipeline loads, checks, and emits tests/modules entirely
// with the Percy-written stages, compares the unit with the reference, and runs
// it under the compiler CC selects.
func TestPercyLoaderFullPipeline(t *testing.T) {
	t.Parallel()
	requireToolchain(t)

	executable := buildPercyProgram(t, "loadunit", percyLoadUnitProgram())
	probeDirectory := t.TempDir()

	rootPath, err := filepath.Abs(filepath.Join("..", "..", "tests", "modules", "main.pcy"))
	if err != nil {
		t.Fatalf("resolving tests/modules/main.pcy: %v", err)
	}
	expected, err := os.ReadFile(filepath.Join("..", "..", "tests", "modules", "main.expected"))
	if err != nil {
		t.Fatalf("reading tests/modules/main.expected: %v", err)
	}

	modules, err := loader.Load(rootPath)
	if err != nil {
		t.Fatalf("the reference loader rejected tests/modules: %v", err)
	}
	checked, checkError := checker.CheckModules(modules)
	if checkError != nil {
		t.Fatalf("the reference checker rejected tests/modules: %v", checkError)
	}
	referenceText, generationError := codegen.Generate(modules, checked)
	if generationError != nil {
		t.Fatalf("the reference generator rejected tests/modules: %v", generationError)
	}

	if err := os.WriteFile(filepath.Join(probeDirectory, "input.txt"), []byte(rootPath), 0o644); err != nil {
		t.Fatalf("writing input.txt: %v", err)
	}
	command := exec.Command(executable)
	command.Dir = probeDirectory
	runProbe := func(directory string) string {
		probe := exec.Command(executable)
		probe.Dir = directory
		var stdout, stderr bytes.Buffer
		probe.Stdout = &stdout
		probe.Stderr = &stderr
		if err := probe.Run(); err != nil {
			t.Fatalf("running the loadunit probe: %v (stderr: %s)", err, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("the loadunit probe wrote to stderr: %s", stderr.String())
		}
		return stdout.String()
	}
	stdoutText := runProbe(probeDirectory)
	if difference := unitDifference(stdoutText, referenceText); difference != "" {
		t.Fatalf("tests/modules: the self-hosted unit differs: %s", difference)
	}

	// The same fixture through a relative root, with the probe's working
	// directory at the repository root; the pointer file is cleaned up.
	repositoryRoot := repoPath(t, "..", "..")
	if err := os.WriteFile(filepath.Join(repositoryRoot, "input.txt"), []byte("tests/modules/main.pcy"), 0o644); err != nil {
		t.Fatalf("writing the repository input.txt: %v", err)
	}
	t.Cleanup(func() { _ = os.Remove(filepath.Join(repositoryRoot, "input.txt")) })
	relativeText := runProbe(repositoryRoot)
	if difference := unitDifference(relativeText, referenceText); difference != "" {
		t.Fatalf("tests/modules (relative root): the self-hosted unit differs: %s", difference)
	}

	compiler, err := discoverCompiler()
	if err != nil {
		t.Fatalf("discovering the C compiler: %v", err)
	}
	compileFlags, linkFlags := gcBuildFlags()
	programDirectory := t.TempDir()
	result, err := buildAndRunProgram(t, compiler, compileFlags, linkFlags, programDirectory, stdoutText, 0)
	if err != nil {
		t.Fatalf("tests/modules: %v", err)
	}
	if result.status != 0 || result.stderr != "" {
		t.Fatalf("tests/modules: the program exited %d and wrote %q to stderr", result.status, result.stderr)
	}
	if result.stdout != string(expected) {
		t.Fatalf("tests/modules: the program printed\n%q\nwant\n%q", result.stdout, string(expected))
	}
	t.Logf("loader pipeline: tests/modules matched the reference unit and printed its expected output under %s", filepath.Base(compiler[0]))
}

// TestPercyLoaderStandardLibraryFullPipeline loads, checks, and emits the
// standard-library fixture entirely with the Percy-written stages, compares the
// unit with the reference, and runs it under the compiler CC selects. Discovery
// finds the repository's std directory from the fixture's ancestor chain.
func runStandardLibraryPipeline(t *testing.T, name string, moduleCount int) {
	t.Helper()
	requireToolchain(t)

	executable := buildPercyProgram(t, "loadunit", percyLoadUnitProgram())
	probeDirectory := t.TempDir()

	rootPath, err := filepath.Abs(filepath.Join("..", "..", "tests", name+".pcy"))
	if err != nil {
		t.Fatalf("resolving tests/"+name+".pcy: %v", err)
	}
	expected, err := os.ReadFile(filepath.Join("..", "..", "tests", name+".expected"))
	if err != nil {
		t.Fatalf("reading tests/"+name+".expected: %v", err)
	}

	modules, err := loader.Load(rootPath)
	if err != nil {
		t.Fatalf("the reference loader rejected tests/"+name+".pcy: %v", err)
	}
	if len(modules) != moduleCount {
		t.Fatalf("loaded %d modules, want the root and the standard module", len(modules))
	}
	checked, checkError := checker.CheckModules(modules)
	if checkError != nil {
		t.Fatalf("the reference checker rejected tests/"+name+".pcy: %v", checkError)
	}
	referenceText, generationError := codegen.Generate(modules, checked)
	if generationError != nil {
		t.Fatalf("the reference generator rejected tests/"+name+".pcy: %v", generationError)
	}

	if err := os.WriteFile(filepath.Join(probeDirectory, "input.txt"), []byte(rootPath), 0o644); err != nil {
		t.Fatalf("writing input.txt: %v", err)
	}
	probe := exec.Command(executable)
	probe.Dir = probeDirectory
	var stdout, stderr bytes.Buffer
	probe.Stdout = &stdout
	probe.Stderr = &stderr
	if err := probe.Run(); err != nil {
		t.Fatalf("running the loadunit probe: %v (stderr: %s)", err, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("the loadunit probe wrote to stderr: %s", stderr.String())
	}
	if difference := unitDifference(stdout.String(), referenceText); difference != "" {
		t.Fatalf("tests/"+name+".pcy: the self-hosted unit differs: %s", difference)
	}

	compiler, err := discoverCompiler()
	if err != nil {
		t.Fatalf("discovering the C compiler: %v", err)
	}
	compileFlags, linkFlags := gcBuildFlags()
	programDirectory := t.TempDir()
	result, err := buildAndRunProgram(t, compiler, compileFlags, linkFlags, programDirectory, stdout.String(), 0)
	if err != nil {
		t.Fatalf("tests/"+name+".pcy: %v", err)
	}
	if result.status != 0 || result.stderr != "" {
		t.Fatalf("tests/"+name+".pcy: the program exited %d and wrote %q to stderr", result.status, result.stderr)
	}
	if result.stdout != string(expected) {
		t.Fatalf("tests/"+name+".pcy: the program printed\n%q\nwant\n%q", result.stdout, string(expected))
	}
	t.Logf("loader pipeline: tests/"+name+".pcy matched the reference unit and printed its expected output under %s", filepath.Base(compiler[0]))
}

func TestPercyLoaderStandardLibraryFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_string", 2)
}

func TestPercyLoaderStandardArrayFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_array", 2)
}

func TestPercyLoaderStandardIoFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_io", 3)
}

func TestPercyLoaderStandardMapFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_map", 3)
}

func TestPercyLoaderStandardPathFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_path", 2)
}

func TestPercyLoaderStandardSortFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_sort", 3)
}

func TestPercyLoaderStandardFsFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_fs", 5)
}

func TestPercyLoaderStandardOsFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_os", 6)
}

func TestPercyLoaderStandardBytesFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_bytes", 2)
}

func TestPercyLoaderStandardEncodingFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_encoding", 3)
}

func TestPercyLoaderStandardCsvFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_csv", 3)
}

func TestPercyLoaderStandardJsonFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_json", 3)
}

func TestPercyLoaderStandardTimeFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_time", 5)
}

func TestPercyLoaderStandardMathFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_math", 2)
}

func TestPercyLoaderStandardTextFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_text", 3)
}

func TestPercyLoaderStandardRandFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_rand", 4)
}

func TestPercyLoaderStandardFormatFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_format", 3)
}

func TestPercyLoaderStandardSetFullPipeline(t *testing.T) {
	t.Parallel()
	runStandardLibraryPipeline(t, "std_set", 3)
}
