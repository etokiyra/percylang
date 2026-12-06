package main

// Differential tests for std/sort.pcy against Go's sort package.

import (
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// randomText builds a short string over letters, digits, and separators, or
// the empty string.
func randomText(random *rand.Rand) string {
	alphabet := "abczAZ09_.-"
	size := random.Intn(7)
	if size == 0 {
		return ""
	}
	var text strings.Builder
	for index := 0; index < size; index++ {
		text.WriteByte(alphabet[random.Intn(len(alphabet))])
	}
	return text.String()
}

// TestStdSortMatchesGoSort compares std/sort.pcy with sort.Ints and
// sort.Strings through the C pipeline and the native backend.
func TestStdSortMatchesGoSort(t *testing.T) {
	t.Parallel()
	requireToolchain(t)

	random := rand.New(rand.NewSource(0x50f7a11e))
	intValues := make([]int, 0, 301)
	for index := 0; index < 300; index++ {
		intValues = append(intValues, random.Intn(2001)-1000)
	}
	// The final element is non-empty so dropping the file's trailing newline
	// cannot hide a case.
	intValues = append(intValues, 999999)

	stringValues := make([]string, 0, 301)
	for index := 0; index < 300; index++ {
		if index > 0 && random.Intn(5) == 0 {
			stringValues = append(stringValues, stringValues[random.Intn(len(stringValues))])
			continue
		}
		stringValues = append(stringValues, randomText(random))
	}
	stringValues = append(stringValues, "sentinel")

	directory := t.TempDir()
	intPath := filepath.Join(directory, "ints.txt")
	if err := os.WriteFile(intPath, []byte(joinIntLines(intValues)), 0o644); err != nil {
		t.Fatalf("writing the int cases: %v", err)
	}
	stringPath := filepath.Join(directory, "strings.txt")
	if err := os.WriteFile(stringPath, []byte(strings.Join(stringValues, "\n")+"\n"), 0o644); err != nil {
		t.Fatalf("writing the string cases: %v", err)
	}

	sortedInts := append([]int(nil), intValues...)
	sort.Ints(sortedInts)
	expectedInts := ""
	for _, value := range sortedInts {
		expectedInts += strconv.Itoa(value) + "\n"
	}
	sortedStrings := append([]string(nil), stringValues...)
	sort.Strings(sortedStrings)
	var expectedStrings strings.Builder
	for _, value := range sortedStrings {
		expectedStrings.WriteString("[" + value + "]\n")
	}

	sourcePath := repoPath(t, "..", "..", "purr", "sort_probe.pcy")
	cProbe := buildPercyProgram(t, "sort-probe", sourcePath)
	nativeProbe := buildNativeProbe(t)
	nativeExecutable := filepath.Join(directory, "sort-probe-native")
	written := runExternal(t, nativeProbe, []string{"lower", sourcePath, nativeExecutable}, directory, nil)
	if written.status != 0 || written.stderr != "" {
		t.Fatalf("lowering the native probe: status %d, stderr %q", written.status, written.stderr)
	}
	if err := os.Chmod(nativeExecutable, 0o755); err != nil {
		t.Fatalf("chmod the native probe: %v", err)
	}

	check := func(description, mode, inputPath, expected string) {
		t.Helper()
		cResult := runExternal(t, cProbe, []string{mode, inputPath}, directory, nil)
		if cResult.status != 0 || cResult.stderr != "" {
			t.Fatalf("%s C probe: status %d, stderr %q", description, cResult.status, cResult.stderr)
		}
		if cResult.stdout != expected {
			t.Fatalf("%s C pipeline differs from Go's sort:\n%s", description, firstDifference(cResult.stdout, expected))
		}
		nativeResult := runExternal(t, nativeExecutable, []string{mode, inputPath}, directory, []string{"PATH=/nonexistent"})
		if nativeResult.status != 0 || nativeResult.stderr != "" {
			t.Fatalf("%s native probe: status %d, stderr %q", description, nativeResult.status, nativeResult.stderr)
		}
		if nativeResult.stdout != expected {
			t.Fatalf("%s native backend differs from Go's sort:\n%s", description, firstDifference(nativeResult.stdout, expected))
		}
	}

	check("ints", "ints", intPath, expectedInts)
	check("strings", "strings", stringPath, expectedStrings.String())
}

// joinIntLines renders one decimal per line.
func joinIntLines(values []int) string {
	var text strings.Builder
	for _, value := range values {
		text.WriteString(strconv.Itoa(value))
		text.WriteString("\n")
	}
	return text.String()
}
