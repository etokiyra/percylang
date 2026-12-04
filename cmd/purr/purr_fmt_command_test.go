package main

// Tests for the Percy-written `purr fmt` command.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fmtCommandInput = `// formatter fixture
struct Point{int x;int y;}
enum Shape{Circle,Square,Triangle}
fn describe(Shape s)->string{match(s){Circle{return "circle";}Square{return "square";}Triangle{return "triangle";}}}
fn main(){Point p=Point{x=1,y=2};int[] values=new int[]{1,2,3};int[] tail=values[1..3];int total=0;for(int value in tail){total+=value;}
if(total>4){print("big",total);} else {print("small",total);}
map[string]int counts=new map[string]int;counts["a"]=total;int seen=0;for(string key in counts){seen+=counts[key];}
print(describe(Shape.Circle),p.x,p.y,length(tail),seen);}
`

const fmtCommandExpected = `// formatter fixture
struct Point {
    int x;
    int y;
}
enum Shape {
    Circle,
    Square,
    Triangle
}
fn describe(Shape s) -> string {
    match (s) {
        Circle {
            return "circle";
        }
        Square {
            return "square";
        }
        Triangle {
            return "triangle";
        }
    }
}
fn main() {
    Point p = Point {
        x = 1,
        y = 2
    };
    int[] values = new int[] {
        1,
        2,
        3
    };
    int[] tail = values[1..3];
    int total = 0;
    for (int value in tail) {
        total += value;
    }
    if (total > 4) {
        print("big", total);
    } else {
        print("small", total);
    }
    map[string]int counts = new map[string]int;
    counts["a"] = total;
    int seen = 0;
    for (string key in counts) {
        seen += counts[key];
    }
    print(describe(Shape.Circle), p.x, p.y, length(tail), seen);
}
`

func runPurrFmt(t *testing.T, executable, directory string, arguments []string) programResult {
	t.Helper()
	return runExternal(t, executable, append([]string{"fmt"}, arguments...), directory, nil)
}

// TestPurrPcyFmtCommand formats the same source through both toolchain builds
// and verifies the canonical text, idempotence, --check, execution, help, and
// error paths.
func TestPurrPcyFmtCommand(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			directory := t.TempDir()
			sourcePath := filepath.Join(directory, "main.pcy")
			if err := os.WriteFile(sourcePath, []byte(fmtCommandInput), 0o644); err != nil {
				t.Fatalf("writing source: %v", err)
			}

			check := runPurrFmt(t, executable, directory, []string{"--check", sourcePath})
			if check.status != 1 || check.stderr != "" || check.stdout != sourcePath+"\n" {
				t.Fatalf("dirty --check: status %d, stdout %q, stderr %q", check.status, check.stdout, check.stderr)
			}
			unchanged, err := os.ReadFile(sourcePath)
			if err != nil {
				t.Fatalf("reading source after --check: %v", err)
			}
			if string(unchanged) != fmtCommandInput {
				t.Fatalf("--check modified the source")
			}

			formatted := runPurrFmt(t, executable, directory, []string{sourcePath})
			if formatted.status != 0 || formatted.stderr != "" {
				t.Fatalf("fmt: status %d, stdout %q, stderr %q", formatted.status, formatted.stdout, formatted.stderr)
			}
			text, err := os.ReadFile(sourcePath)
			if err != nil {
				t.Fatalf("reading formatted source: %v", err)
			}
			if string(text) != fmtCommandExpected {
				t.Fatalf("formatted source differs:\n--- got ---\n%s--- want ---\n%s", text, fmtCommandExpected)
			}

			clean := runPurrFmt(t, executable, directory, []string{"--check", sourcePath})
			if clean.status != 0 || clean.stdout != "" || clean.stderr != "" {
				t.Fatalf("clean --check: status %d, stdout %q, stderr %q", clean.status, clean.stdout, clean.stderr)
			}

			again := runPurrFmt(t, executable, directory, []string{sourcePath})
			if again.status != 0 || again.stdout != "" || again.stderr != "" {
				t.Fatalf("second fmt: status %d, stdout %q, stderr %q", again.status, again.stdout, again.stderr)
			}
			second, err := os.ReadFile(sourcePath)
			if err != nil {
				t.Fatalf("reading source after second fmt: %v", err)
			}
			if string(second) != fmtCommandExpected {
				t.Fatalf("formatting is not idempotent")
			}

			run := runExternal(t, executable, []string{"run", sourcePath}, directory, nil)
			if run.status != 0 || run.stderr != "" || run.stdout != "big 5\ncircle 1 2 2 5\n" {
				t.Fatalf("formatted program: status %d, stdout %q, stderr %q", run.status, run.stdout, run.stderr)
			}

			help := runPurrFmt(t, executable, directory, []string{"--help"})
			if help.status != 0 || !strings.Contains(help.stdout, "Percy formatter") {
				t.Errorf("fmt help: status %d, stdout %q, stderr %q", help.status, help.stdout, help.stderr)
			}

			usage := runPurrFmt(t, executable, directory, nil)
			if usage.status != 2 || !strings.Contains(usage.stderr, "usage: purr fmt") {
				t.Errorf("fmt usage: status %d, stdout %q, stderr %q", usage.status, usage.stdout, usage.stderr)
			}

			missing := runPurrFmt(t, executable, directory, []string{filepath.Join(directory, "missing.pcy")})
			if missing.status != 1 || !strings.Contains(missing.stderr, "purr fmt:") {
				t.Errorf("missing file: status %d, stdout %q, stderr %q", missing.status, missing.stdout, missing.stderr)
			}

			brokenPath := filepath.Join(directory, "broken.pcy")
			brokenSource := "fn main() { int value = ; }\n"
			if err := os.WriteFile(brokenPath, []byte(brokenSource), 0o644); err != nil {
				t.Fatalf("writing broken source: %v", err)
			}
			broken := runPurrFmt(t, executable, directory, []string{brokenPath})
			if broken.status != 1 || !strings.Contains(broken.stderr, "purr fmt:") {
				t.Errorf("broken file: status %d, stdout %q, stderr %q", broken.status, broken.stdout, broken.stderr)
			}
			after, err := os.ReadFile(brokenPath)
			if err != nil {
				t.Fatalf("reading broken source: %v", err)
			}
			if string(after) != brokenSource {
				t.Errorf("fmt modified an invalid source")
			}
		})
	}
}

const fmtSmallInput = "// small fixture\nfn add(int a,int b)->int{return a+b;}\n"

const fmtSmallExpected = `// small fixture
fn add(int a, int b) -> int {
    return a + b;
}
`

// TestPurrPcyFmtDirectories formats multiple files and whole directory trees
// through both toolchain builds: sorted depth-first traversal, .pcy filtering,
// ignoring non-sources, --check aggregation, top-level non-.pcy files, empty
// directories, and missing paths.
func TestPurrPcyFmtDirectories(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}

	writeFile := func(t *testing.T, path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("creating %s: %v", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatalf("writing %s: %v", path, err)
		}
	}
	readFile := func(t *testing.T, path string) string {
		t.Helper()
		text, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}
		return string(text)
	}

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			root := t.TempDir()
			sourceDirectory := filepath.Join(root, "src")
			mainPath := filepath.Join(sourceDirectory, "main.pcy")
			utilPath := filepath.Join(sourceDirectory, "util.pcy")
			deepPath := filepath.Join(sourceDirectory, "nested", "deep.pcy")
			notesPath := filepath.Join(sourceDirectory, "notes.txt")
			outsidePath := filepath.Join(root, "other.pcy")
			writeFile(t, mainPath, fmtCommandInput)
			writeFile(t, utilPath, fmtSmallInput)
			writeFile(t, deepPath, fmtSmallInput)
			writeFile(t, notesPath, fmtSmallInput)
			writeFile(t, outsidePath, fmtSmallInput)

			wantOrder := mainPath + "\n" + deepPath + "\n" + utilPath + "\n"
			checked := runPurrFmt(t, executable, root, []string{"--check", sourceDirectory})
			if checked.status != 1 || checked.stderr != "" || checked.stdout != wantOrder {
				t.Fatalf("directory --check: status %d, stdout %q, stderr %q", checked.status, checked.stdout, checked.stderr)
			}
			if readFile(t, mainPath) != fmtCommandInput || readFile(t, utilPath) != fmtSmallInput {
				t.Fatalf("directory --check modified sources")
			}
			if readFile(t, notesPath) != fmtSmallInput || readFile(t, outsidePath) != fmtSmallInput {
				t.Fatalf("directory --check touched files outside its selection")
			}

			formatted := runPurrFmt(t, executable, root, []string{sourceDirectory})
			if formatted.status != 0 || formatted.stdout != "" || formatted.stderr != "" {
				t.Fatalf("directory fmt: status %d, stdout %q, stderr %q", formatted.status, formatted.stdout, formatted.stderr)
			}
			if readFile(t, mainPath) != fmtCommandExpected {
				t.Fatalf("main.pcy was not formatted canonically")
			}
			if readFile(t, utilPath) != fmtSmallExpected || readFile(t, deepPath) != fmtSmallExpected {
				t.Fatalf("a nested .pcy file was not formatted canonically")
			}
			if readFile(t, notesPath) != fmtSmallInput {
				t.Fatalf("a non-.pcy file was formatted")
			}
			if readFile(t, outsidePath) != fmtSmallInput {
				t.Fatalf("a file outside the directory was formatted")
			}

			clean := runPurrFmt(t, executable, root, []string{"--check", sourceDirectory})
			if clean.status != 0 || clean.stdout != "" || clean.stderr != "" {
				t.Fatalf("clean directory --check: status %d, stdout %q, stderr %q", clean.status, clean.stdout, clean.stderr)
			}

			writeFile(t, utilPath, fmtSmallInput)
			writeFile(t, deepPath, fmtSmallInput)
			multi := runPurrFmt(t, executable, root, []string{utilPath, deepPath})
			if multi.status != 0 || multi.stdout != "" || multi.stderr != "" {
				t.Fatalf("multi-file fmt: status %d, stdout %q, stderr %q", multi.status, multi.stdout, multi.stderr)
			}
			if readFile(t, utilPath) != fmtSmallExpected || readFile(t, deepPath) != fmtSmallExpected {
				t.Fatalf("multi-file fmt did not format both files")
			}

			plainPath := filepath.Join(root, "plain.txt")
			writeFile(t, plainPath, fmtSmallInput)
			plain := runPurrFmt(t, executable, root, []string{plainPath})
			if plain.status != 0 || plain.stdout != "" || plain.stderr != "" {
				t.Fatalf("top-level non-.pcy fmt: status %d, stdout %q, stderr %q", plain.status, plain.stdout, plain.stderr)
			}
			if readFile(t, plainPath) != fmtSmallExpected {
				t.Fatalf("a top-level file was not formatted")
			}

			emptyDirectory := filepath.Join(root, "empty")
			if err := os.MkdirAll(emptyDirectory, 0o755); err != nil {
				t.Fatalf("creating empty directory: %v", err)
			}
			empty := runPurrFmt(t, executable, root, []string{emptyDirectory})
			if empty.status != 0 || empty.stdout != "" || empty.stderr != "" {
				t.Fatalf("empty directory: status %d, stdout %q, stderr %q", empty.status, empty.stdout, empty.stderr)
			}

			missing := runPurrFmt(t, executable, root, []string{filepath.Join(root, "missing")})
			if missing.status != 1 || !strings.Contains(missing.stderr, "no such file or directory") {
				t.Fatalf("missing directory: status %d, stdout %q, stderr %q", missing.status, missing.stdout, missing.stderr)
			}

			help := runPurrFmt(t, executable, root, []string{"--help"})
			if help.status != 0 || !strings.Contains(help.stdout, "<path>...") {
				t.Fatalf("fmt help: status %d, stdout %q, stderr %q", help.status, help.stdout, help.stderr)
			}
		})
	}
}
