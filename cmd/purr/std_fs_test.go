package main

// Differential tests for std/fs.pcy against the operating system's own
// directory walk.

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// makeTree writes a random tree beneath root. Names are unique within a
// directory, and depth controls how far directories nest.
func makeTree(t *testing.T, root string, random *rand.Rand, depth int) {
	t.Helper()
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("creating %s: %v", root, err)
	}
	count := 1 + random.Intn(4)
	for index := 0; index < count; index++ {
		if depth > 0 && random.Intn(2) == 0 {
			makeTree(t, filepath.Join(root, fmt.Sprintf("d%d", index)), random, depth-1)
			continue
		}
		name := filepath.Join(root, fmt.Sprintf("f%d.txt", index))
		content := strings.Repeat("x", random.Intn(5))
		if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}
}

// goWalk returns the descendants of root in sorted depth-first order without
// following symbolic links, mirroring std/fs.pcy's documented walk order.
func goWalk(root string) ([]string, error) {
	var paths []string
	var collect func(directory string) error
	collect = func(directory string) error {
		entries, err := os.ReadDir(directory)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			child := filepath.Join(directory, entry.Name())
			paths = append(paths, child)
			info, err := os.Lstat(child)
			if err != nil {
				return err
			}
			if info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
				if err := collect(child); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := collect(root); err != nil {
		return nil, err
	}
	return paths, nil
}

// goFiles filters a walk result down to regular files.
func goFiles(paths []string) ([]string, error) {
	files := make([]string, 0, len(paths))
	for _, path := range paths {
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if info.Mode().IsRegular() {
			files = append(files, path)
		}
	}
	return files, nil
}

// lines renders one path per line, matching what the probe prints.
func lines(paths []string) string {
	var text strings.Builder
	for _, path := range paths {
		text.WriteString(path)
		text.WriteString("\n")
	}
	return text.String()
}

// TestStdFsMatchesWalk compares std/fs.pcy with an independent operating-system
// walk through the C pipeline and the native backend, and verifies that
// remove_tree deletes a tree without following symbolic links.
func TestStdFsMatchesWalk(t *testing.T) {
	t.Parallel()
	requireToolchain(t)

	sourcePath := repoPath(t, "..", "..", "purr", "fs_probe.pcy")
	cProbe := buildPercyProgram(t, "fs-probe", sourcePath)
	nativeProbe := buildNativeProbe(t)
	nativeExecutable := filepath.Join(t.TempDir(), "fs-probe-native")
	written := runExternal(t, nativeProbe, []string{"lower", sourcePath, nativeExecutable}, t.TempDir(), nil)
	if written.status != 0 || written.stderr != "" {
		t.Fatalf("lowering the native probe: status %d, stderr %q", written.status, written.stderr)
	}
	if err := os.Chmod(nativeExecutable, 0o755); err != nil {
		t.Fatalf("chmod the native probe: %v", err)
	}

	type pipeline struct {
		name        string
		executable  string
		environment []string
	}
	pipelines := []pipeline{
		{name: "C", executable: cProbe},
		{name: "native", executable: nativeExecutable, environment: []string{"PATH=/nonexistent"}},
	}

	run := func(t *testing.T, current pipeline, mode, path string) string {
		t.Helper()
		result := runExternal(t, current.executable, []string{mode, path}, t.TempDir(), current.environment)
		if result.status != 0 || result.stderr != "" {
			t.Fatalf("%s %s: status %d, stderr %q", current.name, mode, result.status, result.stderr)
		}
		return result.stdout
	}

	random := rand.New(rand.NewSource(0x5f5f5f5f))
	for round := 0; round < 3; round++ {
		for _, current := range pipelines {
			root := filepath.Join(t.TempDir(), "tree")
			makeTree(t, root, random, 3)
			expectedWalk, err := goWalk(root)
			if err != nil {
				t.Fatalf("the oracle walk failed: %v", err)
			}
			if got := run(t, current, "walk", root); got != lines(expectedWalk) {
				t.Fatalf("%s round %d walk:\n%s", current.name, round, firstDifference(got, lines(expectedWalk)))
			}
			expectedFiles, err := goFiles(expectedWalk)
			if err != nil {
				t.Fatalf("the oracle file filter failed: %v", err)
			}
			if got := run(t, current, "files", root); got != lines(expectedFiles) {
				t.Fatalf("%s round %d files:\n%s", current.name, round, firstDifference(got, lines(expectedFiles)))
			}

			deep := filepath.Join(root, "gen", "a", "b", "c")
			if got := run(t, current, "ensure", deep); got != "ok\n" {
				t.Fatalf("%s round %d ensure: got %q", current.name, round, got)
			}
			info, err := os.Stat(deep)
			if err != nil || !info.IsDir() {
				t.Fatalf("%s round %d ensure did not create %s: %v", current.name, round, deep, err)
			}
			if got := run(t, current, "ensure", deep); got != "ok\n" {
				t.Fatalf("%s round %d repeated ensure: got %q", current.name, round, got)
			}

			blocker := filepath.Join(root, "blocker.txt")
			if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
				t.Fatalf("writing the blocker: %v", err)
			}
			if got := run(t, current, "ensure", filepath.Join(blocker, "child")); got != "failed\n" {
				t.Fatalf("%s round %d ensure below a file: got %q", current.name, round, got)
			}

			if got := run(t, current, "remove", root); got != "ok\n" {
				t.Fatalf("%s round %d remove: got %q", current.name, round, got)
			}
			if _, err := os.Lstat(root); !os.IsNotExist(err) {
				t.Fatalf("%s round %d: the tree still exists (%v)", current.name, round, err)
			}
		}
	}

	// A symbolic link is listed but never followed, and removing the tree
	// removes the link rather than its target.
	for _, current := range pipelines {
		outside := t.TempDir()
		sentinel := filepath.Join(outside, "sentinel.txt")
		if err := os.WriteFile(sentinel, []byte("keep"), 0o644); err != nil {
			t.Fatalf("writing the sentinel: %v", err)
		}
		root := filepath.Join(t.TempDir(), "tree")
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatalf("creating the tree: %v", err)
		}
		if err := os.WriteFile(filepath.Join(root, "keep.txt"), []byte("k"), 0o644); err != nil {
			t.Fatalf("writing keep.txt: %v", err)
		}
		if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
			t.Fatalf("creating the link: %v", err)
		}
		expectedWalk, err := goWalk(root)
		if err != nil {
			t.Fatalf("the oracle walk failed: %v", err)
		}
		if got := run(t, current, "walk", root); got != lines(expectedWalk) {
			t.Fatalf("%s symlink walk:\n%s", current.name, firstDifference(got, lines(expectedWalk)))
		}
		if got := run(t, current, "files", root); got != lines([]string{filepath.Join(root, "keep.txt")}) {
			t.Fatalf("%s symlink files: got %q", current.name, got)
		}
		if got := run(t, current, "remove", root); got != "ok\n" {
			t.Fatalf("%s symlink remove: got %q", current.name, got)
		}
		if _, err := os.Lstat(root); !os.IsNotExist(err) {
			t.Fatalf("%s: the tree still exists (%v)", current.name, err)
		}
		if _, err := os.Stat(sentinel); err != nil {
			t.Fatalf("%s: remove_tree followed the link and removed its target: %v", current.name, err)
		}
	}
}
