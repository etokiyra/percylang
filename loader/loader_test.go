package loader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeModule writes a source file, creating parent directories as needed, and
// returns its path.
func writeModule(t *testing.T, directory, name, source string) string {
	t.Helper()

	path := filepath.Join(directory, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating directory for %s: %v", name, err)
	}
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatalf("writing %s: %v", name, err)
	}
	return path
}

// canonical returns the canonical form the loader uses for a path.
func canonical(t *testing.T, path string) string {
	t.Helper()
	absolute, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	return filepath.Clean(absolute)
}

func TestLoadSingleModule(t *testing.T) {
	directory := t.TempDir()
	root := writeModule(t, directory, "main.pcy", "fn main() {\n}\n")

	modules, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(modules) != 1 {
		t.Fatalf("loaded %d modules, want 1", len(modules))
	}
	if modules[0].ID != 0 {
		t.Errorf("root module ID = %d, want 0", modules[0].ID)
	}
	if modules[0].Path != canonical(t, root) {
		t.Errorf("root path = %q, want %q", modules[0].Path, canonical(t, root))
	}
}

func TestLoadImportsInDepthFirstOrder(t *testing.T) {
	directory := t.TempDir()
	writeModule(t, directory, "b.pcy", "public fn b() -> int {\n    return 1;\n}\n")
	writeModule(t, directory, "c.pcy", "public fn c() -> int {\n    return 2;\n}\n")
	root := writeModule(t, directory, "main.pcy", "import \"b.pcy\";\nimport \"sub/child.pcy\";\nfn main() {\n}\n")
	writeModule(t, directory, "sub/child.pcy", "import \"../c.pcy\";\npublic fn child() -> int {\n    return c();\n}\n")

	modules, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(modules) != 4 {
		t.Fatalf("loaded %d modules, want 4", len(modules))
	}

	wantOrder := []string{"main.pcy", "b.pcy", "sub/child.pcy", "c.pcy"}
	for index, name := range wantOrder {
		if modules[index].ID != index {
			t.Errorf("module %d has ID %d, want %d", index, modules[index].ID, index)
		}
		if filepath.Base(modules[index].Path) != filepath.Base(name) || !strings.HasSuffix(modules[index].Path, filepath.FromSlash(name)) {
			t.Errorf("module %d path = %q, want it to end with %q", index, modules[index].Path, name)
		}
	}
}

func TestLoadDiamondLoadsSharedModuleOnce(t *testing.T) {
	directory := t.TempDir()
	writeModule(t, directory, "shared.pcy", "public fn shared() -> int {\n    return 1;\n}\n")
	writeModule(t, directory, "left.pcy", "import \"shared.pcy\";\npublic fn left() -> int {\n    return shared();\n}\n")
	writeModule(t, directory, "right.pcy", "import \"shared.pcy\";\npublic fn right() -> int {\n    return shared();\n}\n")
	root := writeModule(t, directory, "main.pcy", "import \"left.pcy\";\nimport \"right.pcy\";\nfn main() {\n}\n")

	modules, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(modules) != 4 {
		t.Fatalf("loaded %d modules, want 4 (shared loaded once)", len(modules))
	}
}

func TestLoadAllowsImportCycles(t *testing.T) {
	directory := t.TempDir()
	writeModule(t, directory, "a.pcy", "import \"b.pcy\";\npublic fn a() -> int {\n    return b();\n}\n")
	writeModule(t, directory, "b.pcy", "import \"a.pcy\";\npublic fn b() -> int {\n    return 1;\n}\n")
	root := writeModule(t, directory, "main.pcy", "import \"a.pcy\";\nfn main() {\n}\n")

	modules, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error for an import cycle: %v", err)
	}
	if len(modules) != 3 {
		t.Fatalf("loaded %d modules, want 3", len(modules))
	}
}

func TestLoadCanonicalizesDifferentSpellings(t *testing.T) {
	directory := t.TempDir()
	writeModule(t, directory, "shared.pcy", "public fn shared() -> int {\n    return 1;\n}\n")
	root := writeModule(t, directory, "main.pcy", "import \"shared.pcy\";\nimport \"./shared.pcy\";\nfn main() {\n}\n")

	modules, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(modules) != 2 {
		t.Fatalf("loaded %d modules, want 2 (the same file imported twice)", len(modules))
	}
}

func TestLoadIsIndependentOfWorkingDirectory(t *testing.T) {
	directory := t.TempDir()
	writeModule(t, directory, "lib.pcy", "public fn lib() -> int {\n    return 1;\n}\n")
	root := writeModule(t, directory, "main.pcy", "import \"lib.pcy\";\nfn main() {\n}\n")

	t.Chdir(t.TempDir())

	modules, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(modules) != 2 {
		t.Fatalf("loaded %d modules, want 2", len(modules))
	}
}

func TestLoadMissingImport(t *testing.T) {
	directory := t.TempDir()
	root := writeModule(t, directory, "main.pcy", "import \"nope.pcy\";\nfn main() {\n}\n")

	_, err := Load(root)
	if err == nil {
		t.Fatalf("Load succeeded, want an error")
	}
	var loadError *Error
	if !asLoaderError(err, &loadError) {
		t.Fatalf("error is %T (%v), want *loader.Error", err, err)
	}
	if !strings.Contains(loadError.Error(), "nope.pcy") {
		t.Errorf("error %q does not name the missing module", loadError.Error())
	}
}

func TestLoadRejectsPathEscapingRoot(t *testing.T) {
	base := t.TempDir()
	projectDirectory := filepath.Join(base, "project")
	root := writeModule(t, projectDirectory, "main.pcy", "import \"../outside.pcy\";\nfn main() {\n}\n")
	writeModule(t, base, "outside.pcy", "public fn outside() -> int {\n    return 1;\n}\n")

	_, err := Load(root)
	if err == nil {
		t.Fatalf("Load succeeded, want a path-escape error")
	}
	if !strings.Contains(err.Error(), "outside the root directory") {
		t.Errorf("error %q does not mention the root directory", err.Error())
	}
}

func TestLoadReportsErrorsInImportedModules(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		contains string
	}{
		{name: "syntax error", source: "public fn broken() -> int {\n    return 1\n}\n", contains: "';'"},
		{name: "lexical error", source: "public fn broken() -> int {\n    return 1;\n}\nstring s = \"unterminated", contains: "unterminated string literal"},
	}

	for _, testCase := range cases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			directory := t.TempDir()
			writeModule(t, directory, "bad.pcy", testCase.source)
			root := writeModule(t, directory, "main.pcy", "import \"bad.pcy\";\nfn main() {\n}\n")

			_, err := Load(root)
			if err == nil {
				t.Fatalf("Load succeeded, want an error")
			}
			var loadError *Error
			if !asLoaderError(err, &loadError) {
				t.Fatalf("error is %T (%v), want *loader.Error", err, err)
			}
			if !strings.HasSuffix(loadError.Path, "bad.pcy") {
				t.Errorf("error path = %q, want it to name bad.pcy", loadError.Path)
			}
			if loadError.Line == 0 || loadError.Column == 0 {
				t.Errorf("error position = %d:%d, want a position", loadError.Line, loadError.Column)
			}
			if !strings.Contains(loadError.Message, testCase.contains) {
				t.Errorf("message %q does not contain %q", loadError.Message, testCase.contains)
			}
		})
	}
}

func TestLoadMissingRoot(t *testing.T) {
	directory := t.TempDir()
	_, err := Load(filepath.Join(directory, "missing.pcy"))
	if err == nil {
		t.Fatalf("Load succeeded, want an error")
	}
	if !strings.Contains(err.Error(), "cannot read source file") {
		t.Errorf("error %q does not explain the failure", err.Error())
	}
}

// asLoaderError is a small errors.As wrapper that keeps the import list tidy.
func asLoaderError(err error, target **Error) bool {
	loadError, ok := err.(*Error)
	if ok {
		*target = loadError
	}
	return ok
}

func TestLoadStandardLibraryImport(t *testing.T) {
	directory := t.TempDir()
	root := writeModule(t, directory, "main.pcy", "import \"std/string.pcy\";\nfn main() {\n}\n")
	standardPath := writeModule(t, directory, "std/string.pcy", "public fn sample() -> int {\n    return 1;\n}\n")

	t.Setenv("PERCY_STD_ROOT", "")
	t.Setenv("HOME", t.TempDir())

	modules, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(modules) != 2 {
		t.Fatalf("loaded %d modules, want 2", len(modules))
	}
	if modules[1].Path != canonical(t, standardPath) {
		t.Errorf("standard module path = %q, want %q", modules[1].Path, canonical(t, standardPath))
	}
}

func TestLoadStandardLibraryRootFromEnvironment(t *testing.T) {
	project := t.TempDir()
	root := writeModule(t, project, "main.pcy", "import \"std/string.pcy\";\nfn main() {\n}\n")

	library := t.TempDir()
	standardPath := writeModule(t, library, "string.pcy", "public fn sample() -> int {\n    return 1;\n}\n")
	t.Setenv("PERCY_STD_ROOT", library)

	modules, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(modules) != 2 {
		t.Fatalf("loaded %d modules, want 2", len(modules))
	}
	if modules[1].Path != canonical(t, standardPath) {
		t.Errorf("standard module path = %q, want %q", modules[1].Path, canonical(t, standardPath))
	}
}

func TestLoadStandardLibraryRejectsEscape(t *testing.T) {
	directory := t.TempDir()
	root := writeModule(t, directory, "main.pcy", "import \"std/../outside.pcy\";\nfn main() {\n}\n")
	writeModule(t, directory, "std/string.pcy", "public fn sample() -> int {\n    return 1;\n}\n")
	writeModule(t, directory, "outside.pcy", "public fn outside() -> int {\n    return 1;\n}\n")

	t.Setenv("PERCY_STD_ROOT", "")
	t.Setenv("HOME", t.TempDir())

	_, err := Load(root)
	if err == nil {
		t.Fatalf("Load succeeded, want a path-escape error")
	}
	if !strings.Contains(err.Error(), "outside the standard library root") {
		t.Errorf("error %q does not name the standard library root", err.Error())
	}
}

func TestLoadStandardLibraryRejectsMissingEnvironmentRoot(t *testing.T) {
	directory := t.TempDir()
	root := writeModule(t, directory, "main.pcy", "import \"std/string.pcy\";\nfn main() {\n}\n")
	missing := filepath.Join(directory, "no-such-std")
	t.Setenv("PERCY_STD_ROOT", missing)

	_, err := Load(root)
	if err == nil {
		t.Fatalf("Load succeeded, want a missing-root error")
	}
	if !strings.Contains(err.Error(), "standard library root") || !strings.Contains(err.Error(), "is not a directory") {
		t.Errorf("error %q does not explain the unusable standard library root", err.Error())
	}
}

func TestLoadStandardLibraryReportsMissingRoot(t *testing.T) {
	directory := t.TempDir()
	root := writeModule(t, directory, "main.pcy", "import \"std/string.pcy\";\nfn main() {\n}\n")

	t.Setenv("PERCY_STD_ROOT", "")
	t.Setenv("HOME", t.TempDir())

	_, err := Load(root)
	if err == nil {
		t.Fatalf("Load succeeded, want a missing-root error")
	}
	if !strings.Contains(err.Error(), "standard library root not found") {
		t.Errorf("error %q does not explain the missing standard library root", err.Error())
	}
}

func TestLoadStandardLibraryRelativeImportStaysInsideRoot(t *testing.T) {
	directory := t.TempDir()
	root := writeModule(t, directory, "main.pcy", "import \"std/string.pcy\";\nfn main() {\n}\n")
	writeModule(t, directory, "std/string.pcy", "import \"../outside.pcy\";\npublic fn sample() -> int {\n    return 1;\n}\n")
	writeModule(t, directory, "outside.pcy", "public fn outside() -> int {\n    return 1;\n}\n")

	t.Setenv("PERCY_STD_ROOT", "")
	t.Setenv("HOME", t.TempDir())

	_, err := Load(root)
	if err == nil {
		t.Fatalf("Load succeeded, want a path-escape error")
	}
	if !strings.Contains(err.Error(), "outside the standard library root") {
		t.Errorf("error %q does not name the standard library root", err.Error())
	}
}

func writePackageProject(t *testing.T, directory string) string {
	t.Helper()
	writeModule(t, directory, "purr.toml", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\na = \"1.0.0\"\n")
	writeModule(t, directory, "vendor/a/purr.toml", "[package]\nname = \"a\"\nversion = \"1.0.0\"\n")
	return writeModule(t, directory, "src/main.pcy", "import \"pkg/a\";\nfn main() {\n}\n")
}

func TestLoadPackageImport(t *testing.T) {
	project := t.TempDir()
	root := writePackageProject(t, project)
	libraryPath := writeModule(t, project, "vendor/a/src/lib.pcy", "public fn value() -> int {\n    return 1;\n}\n")

	modules, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(modules) != 2 {
		t.Fatalf("loaded %d modules, want 2", len(modules))
	}
	if modules[1].Path != canonical(t, libraryPath) {
		t.Errorf("package module path = %q, want %q", modules[1].Path, canonical(t, libraryPath))
	}
}

func TestLoadPackageSubmoduleAndRelativeImport(t *testing.T) {
	project := t.TempDir()
	root := writePackageProject(t, project)
	writeModule(t, project, "vendor/a/src/lib.pcy", "import \"helper.pcy\";\npublic fn value() -> int {\n    return helper();\n}\n")
	writeModule(t, project, "vendor/a/src/helper.pcy", "public fn helper() -> int {\n    return 2;\n}\n")
	modules, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(modules) != 3 {
		t.Fatalf("loaded %d modules, want 3", len(modules))
	}

	// The explicit submodule spelling resolves to the same canonical file and
	// is therefore already loaded.
	root2 := writeModule(t, project, "src/other.pcy", "import \"pkg/a/lib.pcy\";\nimport \"pkg/a/helper.pcy\";\nfn main() {\n}\n")
	modules, err = Load(root2)
	if err != nil {
		t.Fatalf("Load returned error for submodules: %v", err)
	}
	if len(modules) != 3 {
		t.Fatalf("loaded %d modules, want 3 (root, lib, helper)", len(modules))
	}
}

func TestLoadPackageImportEscapesPackageRoot(t *testing.T) {
	project := t.TempDir()
	writeModule(t, project, "purr.toml", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n")
	writeModule(t, project, "vendor/a/src/lib.pcy", "public fn value() -> int {\n    return 1;\n}\n")
	root := writeModule(t, project, "src/main.pcy", "import \"pkg/a/../../b/src/lib.pcy\";\nfn main() {\n}\n")

	_, err := Load(root)
	if err == nil {
		t.Fatalf("Load succeeded, want a package-root escape error")
	}
	if !strings.Contains(err.Error(), "outside package") && !strings.Contains(err.Error(), "outside the package root") {
		t.Errorf("error %q does not name the package root", err.Error())
	}
}

func TestLoadPackageImportRequiresProject(t *testing.T) {
	directory := t.TempDir()
	root := writeModule(t, directory, "src/main.pcy", "import \"pkg/a\";\nfn main() {\n}\n")
	_, err := Load(root)
	if err == nil {
		t.Fatalf("Load succeeded, want a missing-project error")
	}
	if !strings.Contains(err.Error(), "no purr.toml found above") {
		t.Errorf("error %q does not explain the missing project", err.Error())
	}
}

func TestLoadPackageImportRequiresVendor(t *testing.T) {
	project := t.TempDir()
	writeModule(t, project, "purr.toml", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n")
	root := writeModule(t, project, "src/main.pcy", "import \"pkg/a\";\nfn main() {\n}\n")
	_, err := Load(root)
	if err == nil {
		t.Fatalf("Load succeeded, want a missing-vendor error")
	}
	if !strings.Contains(err.Error(), "package vendor root") {
		t.Errorf("error %q does not name the vendor root", err.Error())
	}
}

func TestLoadPackageImportRejectsInvalidName(t *testing.T) {
	project := t.TempDir()
	writeModule(t, project, "purr.toml", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n")
	writeModule(t, project, "vendor/a/src/lib.pcy", "public fn value() -> int {\n    return 1;\n}\n")
	root := writeModule(t, project, "src/main.pcy", "import \"pkg/../evil\";\nfn main() {\n}\n")
	_, err := Load(root)
	if err == nil {
		t.Fatalf("Load succeeded, want an invalid-package-name error")
	}
	if !strings.Contains(err.Error(), "invalid package name") {
		t.Errorf("error %q does not reject the package name", err.Error())
	}
}
