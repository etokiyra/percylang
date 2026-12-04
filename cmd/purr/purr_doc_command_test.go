package main

// Tests for the Percy-written `purr doc` command.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const docCommandSource = `// Sample documentation.
// Second line.
public fn area(Rectangle r) -> int {
    return r.width * r.height;
}

// Looks up a key.
public fn lookup(map[string]int values, string key) -> int {
    return values[key];
}

// Sums values.
public fn total(int[] values) -> int {
    int sum = 0;
    for (int value in values) {
        sum += value;
    }
    return sum;
}

// Does nothing.
public fn reset() {
}

// A rectangle.
public struct Rectangle {
    int width;
    int height;
}

private fn hidden() -> int {
    return 0;
}

// Shapes.
public enum Shape {
    Circle,
    Square
}

// Optional values.
public union Value {
    Number { int amount; }
    Empty
}

// A point.
public struct Point {
    float x;
    float y;
}

fn unmarked() {
}

// Not attached.

public struct Separated {
    int value;
}
`

const docCommandExpected = `# sample.pcy

## Functions

### ` + "`area`" + `

Sample documentation.
Second line.

` + "```percy" + `
public fn area(Rectangle r) -> int
` + "```" + `

### ` + "`lookup`" + `

Looks up a key.

` + "```percy" + `
public fn lookup(map[string]int values, string key) -> int
` + "```" + `

### ` + "`total`" + `

Sums values.

` + "```percy" + `
public fn total(int[] values) -> int
` + "```" + `

### ` + "`reset`" + `

Does nothing.

` + "```percy" + `
public fn reset()
` + "```" + `

## Structs

### ` + "`Rectangle`" + `

A rectangle.

` + "```percy" + `
public struct Rectangle {
    int width;
    int height;
}
` + "```" + `

### ` + "`Point`" + `

A point.

` + "```percy" + `
public struct Point {
    float x;
    float y;
}
` + "```" + `

### ` + "`Separated`" + `

` + "```percy" + `
public struct Separated {
    int value;
}
` + "```" + `

## Enums

### ` + "`Shape`" + `

Shapes.

` + "```percy" + `
public enum Shape {
    Circle,
    Square
}
` + "```" + `

## Unions

### ` + "`Value`" + `

Optional values.

` + "```percy" + `
public union Value {
    Number { int amount; }
    Empty
}
` + "```" + `
`

func runPurrDoc(t *testing.T, executable, directory string, arguments []string) programResult {
	t.Helper()
	return runExternal(t, executable, append([]string{"doc"}, arguments...), directory, nil)
}

// TestPurrPcyDocCommand generates Markdown through both toolchain builds and
// checks signatures, doc comments, visibility filtering, adjacency rules, and
// the command's error and help paths.
func TestPurrPcyDocCommand(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			directory := t.TempDir()
			sourcePath := filepath.Join(directory, "sample.pcy")
			if err := os.WriteFile(sourcePath, []byte(docCommandSource), 0o644); err != nil {
				t.Fatalf("writing source: %v", err)
			}

			generated := runPurrDoc(t, executable, directory, []string{sourcePath})
			if generated.status != 0 || generated.stderr != "" || generated.stdout != docCommandExpected {
				t.Fatalf("doc: status %d, stderr %q\nstdout:\n%s\nexpected:\n%s",
					generated.status, generated.stderr, generated.stdout, docCommandExpected)
			}

			privatePath := filepath.Join(directory, "private.pcy")
			if err := os.WriteFile(privatePath, []byte("private fn hidden() {\n}\n"), 0o644); err != nil {
				t.Fatalf("writing private source: %v", err)
			}
			private := runPurrDoc(t, executable, directory, []string{privatePath})
			if private.status != 0 || private.stderr != "" ||
				private.stdout != "# private.pcy\n\nNo public declarations.\n" {
				t.Fatalf("private doc: status %d, stdout %q, stderr %q",
					private.status, private.stdout, private.stderr)
			}

			brokenPath := filepath.Join(directory, "broken.pcy")
			if err := os.WriteFile(brokenPath, []byte("fn main() { int value = ; }\n"), 0o644); err != nil {
				t.Fatalf("writing broken source: %v", err)
			}
			broken := runPurrDoc(t, executable, directory, []string{brokenPath})
			if broken.status != 1 || !strings.Contains(broken.stderr, "purr doc: ") ||
				!strings.Contains(broken.stderr, "broken.pcy:") {
				t.Fatalf("broken doc: status %d, stdout %q, stderr %q",
					broken.status, broken.stdout, broken.stderr)
			}

			missing := runPurrDoc(t, executable, directory, []string{filepath.Join(directory, "missing.pcy")})
			if missing.status != 1 || !strings.Contains(missing.stderr, "purr doc:") {
				t.Fatalf("missing doc: status %d, stdout %q, stderr %q",
					missing.status, missing.stdout, missing.stderr)
			}

			help := runPurrDoc(t, executable, directory, []string{"--help"})
			if help.status != 0 || !strings.Contains(help.stdout, "Percy documentation") {
				t.Fatalf("doc help: status %d, stdout %q, stderr %q",
					help.status, help.stdout, help.stderr)
			}

			usage := runPurrDoc(t, executable, directory, nil)
			if usage.status != 2 || !strings.Contains(usage.stderr, "usage: purr doc") {
				t.Fatalf("doc usage: status %d, stdout %q, stderr %q",
					usage.status, usage.stdout, usage.stderr)
			}

			tooMany := runPurrDoc(t, executable, directory, []string{sourcePath, privatePath})
			if tooMany.status != 2 || !strings.Contains(tooMany.stderr, "usage: purr doc") {
				t.Fatalf("doc too many: status %d, stdout %q, stderr %q",
					tooMany.status, tooMany.stdout, tooMany.stderr)
			}
		})
	}
}

const docProjectIndex = `# Documentation

- [other.pcy](other.md)
- [src/main.pcy](src/main.md)
- [src/util/text.pcy](src/util/text.md)
`

const docProjectMain = `# src/main.pcy

## Structs

### ` + "`Point`" + `

Main module.

` + "```percy" + `
public struct Point {
    int x;
    int y;
}
` + "```" + `
`

func writeDocProject(t *testing.T, root string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, "src", "util"), 0o755); err != nil {
		t.Fatalf("creating doc project: %v", err)
	}
	files := map[string]string{
		"other.pcy":         "// Other module.\npublic fn other() -> int {\n    return 1;\n}\n",
		"src/main.pcy":      "// Main module.\npublic struct Point {\n    int x;\n    int y;\n}\n\nprivate fn hidden() {\n}\n",
		"src/util/text.pcy": "// Text helpers.\npublic fn upper(string value) -> string {\n    return to_upper(value);\n}\n",
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}
}

func readDocFile(t *testing.T, path string) string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(text)
}

// TestPurrPcyDocProject generates project-wide Markdown through both toolchain
// builds: discovery order, per-module titles, the index, the default docs
// directory, -o/--output, single-file project output, empty input, and errors.
func TestPurrPcyDocProject(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			project := t.TempDir()
			writeDocProject(t, project)

			generated := runPurrDoc(t, executable, project, []string{project})
			if generated.status != 0 || generated.stderr != "" ||
				generated.stdout != "documented 3 modules\n" {
				t.Fatalf("project doc: status %d, stdout %q, stderr %q",
					generated.status, generated.stdout, generated.stderr)
			}
			if got := readDocFile(t, filepath.Join(project, "docs", "index.md")); got != docProjectIndex {
				t.Fatalf("index differs:\n--- got ---\n%s--- want ---\n%s", got, docProjectIndex)
			}
			if got := readDocFile(t, filepath.Join(project, "docs", "src", "main.md")); got != docProjectMain {
				t.Fatalf("main module differs:\n--- got ---\n%s--- want ---\n%s", got, docProjectMain)
			}
			if got := readDocFile(t, filepath.Join(project, "docs", "other.md")); !strings.Contains(got, "# other.pcy") || !strings.Contains(got, "public fn other() -> int") {
				t.Fatalf("other module missing content:\n%s", got)
			}
			if got := readDocFile(t, filepath.Join(project, "docs", "src", "util", "text.md")); !strings.Contains(got, "# src/util/text.pcy") ||
				!strings.Contains(got, "public fn upper(string value) -> string") {
				t.Fatalf("text module missing content:\n%s", got)
			}

			output := filepath.Join(project, "out")
			redirected := runPurrDoc(t, executable, project, []string{project, "-o", output})
			if redirected.status != 0 || redirected.stderr != "" ||
				redirected.stdout != "documented 3 modules\n" {
				t.Fatalf("project -o: status %d, stdout %q, stderr %q",
					redirected.status, redirected.stdout, redirected.stderr)
			}
			if got := readDocFile(t, filepath.Join(output, "index.md")); got != docProjectIndex {
				t.Fatalf("-o index differs:\n--- got ---\n%s--- want ---\n%s", got, docProjectIndex)
			}

			singleOutput := filepath.Join(project, "single")
			single := runPurrDoc(t, executable, project,
				[]string{filepath.Join(project, "other.pcy"), "-o", singleOutput})
			if single.status != 0 || single.stderr != "" || single.stdout != "documented 1 module\n" {
				t.Fatalf("single -o: status %d, stdout %q, stderr %q",
					single.status, single.stdout, single.stderr)
			}
			if got := readDocFile(t, filepath.Join(singleOutput, "index.md")); got !=
				"# Documentation\n\n- [other.pcy](other.md)\n" {
				t.Fatalf("single index differs:\n%s", got)
			}
			if got := readDocFile(t, filepath.Join(singleOutput, "other.md")); !strings.Contains(got, "# other.pcy") {
				t.Fatalf("single module differs:\n%s", got)
			}

			empty := filepath.Join(project, "empty")
			if err := os.MkdirAll(empty, 0o755); err != nil {
				t.Fatalf("creating empty directory: %v", err)
			}
			none := runPurrDoc(t, executable, project, []string{empty})
			if none.status != 0 || none.stderr != "" || none.stdout != "no sources found\n" {
				t.Fatalf("empty project: status %d, stdout %q, stderr %q",
					none.status, none.stdout, none.stderr)
			}
			if _, err := os.Stat(filepath.Join(empty, "docs")); !os.IsNotExist(err) {
				t.Fatalf("empty project created an output directory")
			}

			missing := runPurrDoc(t, executable, project, []string{filepath.Join(project, "missing")})
			if missing.status != 1 || !strings.Contains(missing.stderr, "no such file or directory") {
				t.Fatalf("missing project: status %d, stdout %q, stderr %q",
					missing.status, missing.stdout, missing.stderr)
			}

			missingOutput := runPurrDoc(t, executable, project, []string{project, "-o"})
			if missingOutput.status != 2 || !strings.Contains(missingOutput.stderr, "usage: purr doc") {
				t.Fatalf("missing -o: status %d, stdout %q, stderr %q",
					missingOutput.status, missingOutput.stdout, missingOutput.stderr)
			}

			twoInputs := runPurrDoc(t, executable, project,
				[]string{project, filepath.Join(project, "other.pcy")})
			if twoInputs.status != 2 || !strings.Contains(twoInputs.stderr, "usage: purr doc") {
				t.Fatalf("two inputs: status %d, stdout %q, stderr %q",
					twoInputs.status, twoInputs.stdout, twoInputs.stderr)
			}
		})
	}
}
