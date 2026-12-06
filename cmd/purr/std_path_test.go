package main

// Differential tests for std/path.pcy against Go's path/filepath.

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pathCaseText renders one case exactly as purr/path_probe.pcy prints it.
func pathCaseText(path string) string {
	return fmt.Sprintf("[%s] [%s] [%s] [%s]",
		filepath.Clean(path), filepath.Base(path), filepath.Dir(path), filepath.Ext(path))
}

// pathOracle renders the filepath results for a case list, one line per case.
func pathOracle(cases []string) string {
	var rendered strings.Builder
	for _, path := range cases {
		rendered.WriteString(pathCaseText(path))
		rendered.WriteString("\n")
	}
	return rendered.String()
}

// randomPathCase builds a path-like string from short components and runs of
// separators, so cleaning exercises empty components, dot components, dot-dot
// climbing, duplicate separators, and trailing separators.
func randomPathCase(random *rand.Rand) string {
	components := []string{"a", "bb", "ccc", "d.e", ".hidden", "x.y.z", ".", "..", "...", ""}
	var path strings.Builder
	if random.Intn(3) == 0 {
		path.WriteString(strings.Repeat("/", 1+random.Intn(3)))
	}
	count := random.Intn(6)
	for index := 0; index < count; index++ {
		if index > 0 {
			path.WriteString(strings.Repeat("/", 1+random.Intn(3)))
		}
		path.WriteString(components[random.Intn(len(components))])
	}
	if random.Intn(3) == 0 {
		path.WriteString(strings.Repeat("/", 1+random.Intn(3)))
	}
	return path.String()
}

// pathCases returns the fixed edge cases plus deterministic random cases.
func pathCases() []string {
	cases := []string{
		"", "/", "//", "///", ".", "..", "...", "./", "../", "/..", "/../..",
		"a", "a/", "/a", "a/b", "a/b/", "a//b", "/a//b//", ".hidden", "a.b",
		"a.", ".a", "..a", "a..b", "a/b.c/", "/a/../b", "a/../../b", "../../a",
	}
	random := rand.New(rand.NewSource(0x5eed5eed))
	for index := 0; index < 400; index++ {
		cases = append(cases, randomPathCase(random))
	}
	return cases
}

// TestStdPathMatchesFilepath compares std/path.pcy with Go's path/filepath
// through the C pipeline and through the native backend.
func TestStdPathMatchesFilepath(t *testing.T) {
	t.Parallel()
	requireToolchain(t)

	cases := pathCases()
	if strings.Contains(strings.Join(cases, ""), "\n") {
		t.Fatal("generated path cases must not contain newlines")
	}
	directory := t.TempDir()
	inputPath := filepath.Join(directory, "cases.txt")
	if err := os.WriteFile(inputPath, []byte(strings.Join(cases, "\n")+"\n"), 0o644); err != nil {
		t.Fatalf("writing the case file: %v", err)
	}
	expected := pathOracle(cases)
	sourcePath := repoPath(t, "..", "..", "purr", "path_probe.pcy")

	cProbe := buildPercyProgram(t, "path-probe", sourcePath)
	cResult := runExternal(t, cProbe, []string{inputPath}, directory, nil)
	if cResult.status != 0 || cResult.stderr != "" {
		t.Fatalf("C probe: status %d, stderr %q", cResult.status, cResult.stderr)
	}
	if cResult.stdout != expected {
		t.Fatalf("C pipeline differs from path/filepath:\n%s", firstDifference(cResult.stdout, expected))
	}

	nativeProbe := buildNativeProbe(t)
	nativeExecutable := filepath.Join(directory, "path-probe-native")
	written := runExternal(t, nativeProbe, []string{"lower", sourcePath, nativeExecutable}, directory, nil)
	if written.status != 0 || written.stderr != "" {
		t.Fatalf("lowering the native probe: status %d, stderr %q", written.status, written.stderr)
	}
	if err := os.Chmod(nativeExecutable, 0o755); err != nil {
		t.Fatalf("chmod the native probe: %v", err)
	}
	nativeResult := runExternal(t, nativeExecutable, []string{inputPath}, directory, []string{"PATH=/nonexistent"})
	if nativeResult.status != 0 || nativeResult.stderr != "" {
		t.Fatalf("native probe: status %d, stderr %q", nativeResult.status, nativeResult.stderr)
	}
	if nativeResult.stdout != expected {
		t.Fatalf("native backend differs from path/filepath:\n%s", firstDifference(nativeResult.stdout, expected))
	}
}

// firstDifference reports the first differing line pair, or the line counts
// when one side simply ends early.
func firstDifference(actual, expected string) string {
	actualLines := strings.Split(actual, "\n")
	expectedLines := strings.Split(expected, "\n")
	for index := 0; index < len(actualLines) && index < len(expectedLines); index++ {
		if actualLines[index] != expectedLines[index] {
			return fmt.Sprintf("line %d: got %q, want %q", index+1, actualLines[index], expectedLines[index])
		}
	}
	return fmt.Sprintf("got %d lines, want %d lines", len(actualLines), len(expectedLines))
}
