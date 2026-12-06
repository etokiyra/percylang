package main

// Tests for `purr install`, local package checksums, vendor copying, and the
// project-build lockfile precondition.

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func packageChecksum(t *testing.T, directory string) string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(directory, path)
		if err != nil {
			return err
		}
		if relative == "CHECKSUM" {
			return nil
		}
		files = append(files, filepath.ToSlash(relative))
		return nil
	})
	if err != nil {
		t.Fatalf("walking package %s: %v", directory, err)
	}
	sort.Strings(files)
	hash := uint32(2166136261)
	feed := func(bytes []byte) {
		for _, character := range bytes {
			hash ^= uint32(character)
			hash *= 16777619
		}
	}
	for _, relative := range files {
		content, err := os.ReadFile(filepath.Join(directory, filepath.FromSlash(relative)))
		if err != nil {
			t.Fatalf("reading %s: %v", relative, err)
		}
		feed([]byte(relative))
		feed([]byte{0})
		feed(content)
		feed([]byte{0})
	}
	return fmt.Sprintf("%08x", hash)
}

// writeSourcePackage writes one local source package and its CHECKSUM.
func writeSourcePackage(t *testing.T, source, name, version, dependencies string, files map[string]string) {
	t.Helper()
	directory := filepath.Join(source, name)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatalf("creating source package %s: %v", name, err)
	}
	manifest := "[package]\nname = \"" + name + "\"\nversion = \"" + version + "\"\n"
	if dependencies != "" {
		manifest += "[dependencies]\n" + dependencies
	}
	if err := os.WriteFile(filepath.Join(directory, "purr.toml"), []byte(manifest), 0o644); err != nil {
		t.Fatalf("writing source package %s manifest: %v", name, err)
	}
	for relative, content := range files {
		path := filepath.Join(directory, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("creating %s: %v", relative, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("writing %s: %v", relative, err)
		}
	}
	checksum := packageChecksum(t, directory)
	if err := os.WriteFile(filepath.Join(directory, "CHECKSUM"), []byte(checksum+"\n"), 0o644); err != nil {
		t.Fatalf("writing CHECKSUM for %s: %v", name, err)
	}
}

func runPurrInstall(t *testing.T, executable, directory, source string, arguments []string) programResult {
	t.Helper()
	return runExternal(t, executable, append([]string{"install"}, arguments...), directory,
		[]string{"PERCY_PACKAGE_SOURCE=" + source})
}

func writeInstallProject(t *testing.T, directory string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(directory, "src"), 0o755); err != nil {
		t.Fatalf("creating src: %v", err)
	}
	manifest := "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\na = \"1.0.0\"\nb = \"1.0.0\"\n"
	if err := os.WriteFile(filepath.Join(directory, "purr.toml"), []byte(manifest), 0o644); err != nil {
		t.Fatalf("writing project manifest: %v", err)
	}
	if err := os.WriteFile(filepath.Join(directory, "src", "main.pcy"),
		[]byte("fn main() {\n    print(\"project ok\");\n}\n"), 0o644); err != nil {
		t.Fatalf("writing project main: %v", err)
	}
}

func writeInstallSource(t *testing.T, source string) {
	t.Helper()
	writeSourcePackage(t, source, "a", "1.0.0", "c = \"3.0.0\"\n",
		map[string]string{"src/lib.pcy": "public fn a() -> int { return 1; }\n"})
	writeSourcePackage(t, source, "b", "1.0.0", "c = \"3.0.0\"\n",
		map[string]string{"src/lib.pcy": "public fn b() -> int { return 2; }\n"})
	writeSourcePackage(t, source, "c", "3.0.0", "",
		map[string]string{"src/lib.pcy": "public fn c() -> int { return 3; }\n"})
}

func TestPurrPcyInstallCommand(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			project := t.TempDir()
			source := t.TempDir()
			writeInstallProject(t, project)
			writeInstallSource(t, source)

			installed := runPurrInstall(t, executable, project, source, nil)
			if installed.status != 0 || installed.stdout != "installed 3 packages\n" || installed.stderr != "" {
				t.Fatalf("install: status %d, stdout %q, stderr %q", installed.status, installed.stdout, installed.stderr)
			}
			for _, relative := range []string{
				"vendor/a/purr.toml", "vendor/a/src/lib.pcy",
				"vendor/b/purr.toml", "vendor/b/src/lib.pcy",
				"vendor/c/purr.toml", "vendor/c/src/lib.pcy",
				"purr.lock",
			} {
				if _, err := os.Stat(filepath.Join(project, relative)); err != nil {
					t.Errorf("missing installed path %s: %v", relative, err)
				}
			}
			if _, err := os.Stat(filepath.Join(project, "vendor", "a", "CHECKSUM")); err == nil {
				t.Errorf("install copied the source CHECKSUM into vendor")
			}

			again := runPurrInstall(t, executable, project, source, nil)
			if again.status != 0 || again.stdout != "up to date\n" || again.stderr != "" {
				t.Fatalf("second install: status %d, stdout %q, stderr %q", again.status, again.stdout, again.stderr)
			}

			check := runPurrInstall(t, executable, project, source, []string{"--check"})
			if check.status != 0 || check.stdout != "" || check.stderr != "" {
				t.Fatalf("install --check: status %d, stdout %q, stderr %q", check.status, check.stdout, check.stderr)
			}

			if err := os.WriteFile(filepath.Join(project, "vendor", "a", "src", "lib.pcy"),
				[]byte("public fn a() -> int { return 99; }\n"), 0o644); err != nil {
				t.Fatalf("tampering vendor: %v", err)
			}
			tampered := runPurrInstall(t, executable, project, source, []string{"--check"})
			if tampered.status != 1 || !strings.Contains(tampered.stderr, "different contents") {
				t.Fatalf("tampered --check: status %d, stdout %q, stderr %q", tampered.status, tampered.stdout, tampered.stderr)
			}
			repaired := runPurrInstall(t, executable, project, source, nil)
			if repaired.status != 0 || repaired.stdout != "installed 1 packages\n" || repaired.stderr != "" {
				t.Fatalf("repair install: status %d, stdout %q, stderr %q", repaired.status, repaired.stdout, repaired.stderr)
			}
			repairedCheck := runPurrInstall(t, executable, project, source, []string{"--check"})
			if repairedCheck.status != 0 || repairedCheck.stderr != "" {
				t.Fatalf("repaired --check: status %d, stdout %q, stderr %q", repairedCheck.status, repairedCheck.stdout, repairedCheck.stderr)
			}

			built := runExternal(t, executable, []string{"build"}, project, nil)
			if built.status != 0 || built.stdout != "built target/demo\n" || built.stderr != "" {
				t.Fatalf("project build: status %d, stdout %q, stderr %q", built.status, built.stdout, built.stderr)
			}
			run := runExternal(t, executable, []string{"run"}, project, nil)
			if run.status != 0 || run.stdout != "project ok\n" || run.stderr != "" {
				t.Fatalf("project run: status %d, stdout %q, stderr %q", run.status, run.stdout, run.stderr)
			}

			if err := os.Remove(filepath.Join(project, "purr.lock")); err != nil {
				t.Fatalf("removing lockfile: %v", err)
			}
			noLock := runExternal(t, executable, []string{"build"}, project, nil)
			if noLock.status != 1 || !strings.Contains(noLock.stderr, "purr.lock is missing") {
				t.Fatalf("build without lock: status %d, stdout %q, stderr %q", noLock.status, noLock.stdout, noLock.stderr)
			}

			help := runPurrInstall(t, executable, project, source, []string{"--help"})
			if help.status != 0 || !strings.Contains(help.stdout, "Percy package installer") {
				t.Errorf("install help: status %d, stdout %q, stderr %q", help.status, help.stdout, help.stderr)
			}
			usage := runPurrInstall(t, executable, project, source, []string{"--bogus"})
			if usage.status != 2 || !strings.Contains(usage.stderr, "usage: purr install") {
				t.Errorf("install usage: status %d, stdout %q, stderr %q", usage.status, usage.stdout, usage.stderr)
			}
		})
	}
}

func writeVersionedSourcePackage(t *testing.T, source, name, version, dependencies string, files map[string]string) {
	t.Helper()
	directory := filepath.Join(source, name, version)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatalf("creating source package %s %s: %v", name, version, err)
	}
	manifest := "[package]\nname = \"" + name + "\"\nversion = \"" + version + "\"\n"
	if dependencies != "" {
		manifest += "[dependencies]\n" + dependencies
	}
	if err := os.WriteFile(filepath.Join(directory, "purr.toml"), []byte(manifest), 0o644); err != nil {
		t.Fatalf("writing source package %s %s manifest: %v", name, version, err)
	}
	for relative, content := range files {
		path := filepath.Join(directory, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("creating %s: %v", relative, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("writing %s: %v", relative, err)
		}
	}
	checksum := packageChecksum(t, directory)
	if err := os.WriteFile(filepath.Join(directory, "CHECKSUM"), []byte(checksum+"\n"), 0o644); err != nil {
		t.Fatalf("writing CHECKSUM for %s %s: %v", name, version, err)
	}
}

func TestPurrPcyVersionRanges(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			project := t.TempDir()
			source := t.TempDir()
			if err := os.WriteFile(filepath.Join(project, "purr.toml"),
				[]byte("[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\na = \"^1.0.0\"\nb = \"~2.1.0\"\n"), 0o644); err != nil {
				t.Fatalf("writing manifest: %v", err)
			}
			writeVersionedSourcePackage(t, source, "a", "1.0.0", "c = \"^0.5.0\"\n",
				map[string]string{"src/lib.pcy": "public fn a_value() -> int { return 1; }\n"})
			writeVersionedSourcePackage(t, source, "a", "1.5.0", "c = \"^0.5.0\"\n",
				map[string]string{"src/lib.pcy": "public fn a_value() -> int { return 15; }\n"})
			writeVersionedSourcePackage(t, source, "a", "2.0.0", "",
				map[string]string{"src/lib.pcy": "public fn a_value() -> int { return 20; }\n"})
			writeVersionedSourcePackage(t, source, "b", "2.1.0", "",
				map[string]string{"src/lib.pcy": "public fn b_value() -> int { return 1; }\n"})
			writeVersionedSourcePackage(t, source, "b", "2.1.5", "",
				map[string]string{"src/lib.pcy": "public fn b_value() -> int { return 2; }\n"})
			writeVersionedSourcePackage(t, source, "b", "2.2.0", "",
				map[string]string{"src/lib.pcy": "public fn b_value() -> int { return 3; }\n"})
			writeVersionedSourcePackage(t, source, "c", "0.5.0", "",
				map[string]string{"src/lib.pcy": "public fn c_value() -> int { return 40; }\n"})
			writeVersionedSourcePackage(t, source, "c", "0.5.3", "",
				map[string]string{"src/lib.pcy": "public fn c_value() -> int { return 41; }\n"})
			writeVersionedSourcePackage(t, source, "c", "0.6.0", "",
				map[string]string{"src/lib.pcy": "public fn c_value() -> int { return 42; }\n"})

			installed := runPurrInstall(t, executable, project, source, nil)
			if installed.status != 0 || installed.stdout != "installed 3 packages\n" || installed.stderr != "" {
				t.Fatalf("range install: status %d, stdout %q, stderr %q", installed.status, installed.stdout, installed.stderr)
			}
			content, err := os.ReadFile(filepath.Join(project, "purr.lock"))
			if err != nil {
				t.Fatalf("reading lockfile: %v", err)
			}
			for _, expected := range []string{
				"[[package]]\nname = \"a\"\nversion = \"1.5.0\"",
				"[[package]]\nname = \"b\"\nversion = \"2.1.5\"",
				"[[package]]\nname = \"c\"\nversion = \"0.5.3\"",
			} {
				if !strings.Contains(string(content), expected) {
					t.Fatalf("lockfile does not contain %q:\n%s", expected, content)
				}
			}
			if _, err := os.Stat(filepath.Join(project, "vendor", "a", "src", "lib.pcy")); err != nil {
				t.Fatalf("selected a package was not copied: %v", err)
			}
			check := runPurrInstall(t, executable, project, source, []string{"--check"})
			if check.status != 0 || check.stdout != "" || check.stderr != "" {
				t.Fatalf("range --check: status %d, stdout %q, stderr %q", check.status, check.stdout, check.stderr)
			}

			conflict := t.TempDir()
			conflictSource := t.TempDir()
			if err := os.WriteFile(filepath.Join(conflict, "purr.toml"),
				[]byte("[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\na = \"1.0.0\"\nb = \"1.0.0\"\n"), 0o644); err != nil {
				t.Fatalf("writing conflict manifest: %v", err)
			}
			writeVersionedSourcePackage(t, conflictSource, "a", "1.0.0", "c = \"^0.5.0\"\n",
				map[string]string{"src/lib.pcy": "public fn a() -> int { return 1; }\n"})
			writeVersionedSourcePackage(t, conflictSource, "b", "1.0.0", "c = \"^0.6.0\"\n",
				map[string]string{"src/lib.pcy": "public fn b() -> int { return 2; }\n"})
			writeVersionedSourcePackage(t, conflictSource, "c", "0.5.3", "",
				map[string]string{"src/lib.pcy": "public fn c() -> int { return 3; }\n"})
			writeVersionedSourcePackage(t, conflictSource, "c", "0.6.0", "",
				map[string]string{"src/lib.pcy": "public fn c() -> int { return 4; }\n"})
			conflictResult := runPurrInstall(t, executable, conflict, conflictSource, nil)
			if conflictResult.status != 1 || !strings.Contains(conflictResult.stderr, "no version of c satisfies the requested ranges") {
				t.Fatalf("range conflict: status %d, stdout %q, stderr %q", conflictResult.status, conflictResult.stdout, conflictResult.stderr)
			}
		})
	}
}

func TestPurrPcyInstallFailures(t *testing.T) {
	requireToolchain(t)
	executable := nativeSeedToolchain(t)

	newProject := func(t *testing.T, dependencies string) string {
		project := t.TempDir()
		if err := os.WriteFile(filepath.Join(project, "purr.toml"),
			[]byte("[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\n"+dependencies), 0o644); err != nil {
			t.Fatalf("writing manifest: %v", err)
		}
		return project
	}

	project := newProject(t, "a = \"1.0.0\"\n")
	source := t.TempDir()
	writeSourcePackage(t, source, "a", "1.0.0", "", map[string]string{"src/lib.pcy": "public fn a() -> int { return 1; }\n"})
	checksumPath := filepath.Join(source, "a", "CHECKSUM")
	if err := os.WriteFile(checksumPath, []byte("00000000\n"), 0o644); err != nil {
		t.Fatalf("writing bad checksum: %v", err)
	}
	badChecksum := runPurrInstall(t, executable, project, source, nil)
	if badChecksum.status != 1 || !strings.Contains(badChecksum.stderr, "checksum mismatch") {
		t.Fatalf("bad checksum: status %d, stdout %q, stderr %q", badChecksum.status, badChecksum.stdout, badChecksum.stderr)
	}

	if err := os.Remove(checksumPath); err != nil {
		t.Fatalf("removing checksum: %v", err)
	}
	missingChecksum := runPurrInstall(t, executable, project, source, nil)
	if missingChecksum.status != 1 || !strings.Contains(missingChecksum.stderr, "no readable CHECKSUM") {
		t.Fatalf("missing checksum: status %d, stdout %q, stderr %q", missingChecksum.status, missingChecksum.stdout, missingChecksum.stderr)
	}

	missingSource := runPurrInstall(t, executable, project, filepath.Join(t.TempDir(), "absent"), nil)
	if missingSource.status != 1 || !strings.Contains(missingSource.stderr, "does not exist") {
		t.Fatalf("missing source: status %d, stdout %q, stderr %q", missingSource.status, missingSource.stdout, missingSource.stderr)
	}

	conflictProject := newProject(t, "a = \"1.0.0\"\nb = \"1.0.0\"\n")
	conflictSource := t.TempDir()
	writeSourcePackage(t, conflictSource, "a", "1.0.0", "c = \"1.0.0\"\n", map[string]string{"src/lib.pcy": "public fn a() -> int { return 1; }\n"})
	writeSourcePackage(t, conflictSource, "b", "1.0.0", "c = \"2.0.0\"\n", map[string]string{"src/lib.pcy": "public fn b() -> int { return 2; }\n"})
	writeSourcePackage(t, conflictSource, "c", "1.0.0", "", map[string]string{"src/lib.pcy": "public fn c() -> int { return 3; }\n"})
	conflict := runPurrInstall(t, executable, conflictProject, conflictSource, nil)
	if conflict.status != 1 || !strings.Contains(conflict.stderr, "no version of c satisfies the requested ranges") {
		t.Fatalf("conflict: status %d, stdout %q, stderr %q", conflict.status, conflict.stdout, conflict.stderr)
	}

	cycleProject := newProject(t, "a = \"1.0.0\"\n")
	cycleSource := t.TempDir()
	writeSourcePackage(t, cycleSource, "a", "1.0.0", "b = \"1.0.0\"\n", map[string]string{"src/lib.pcy": "public fn a() -> int { return 1; }\n"})
	writeSourcePackage(t, cycleSource, "b", "1.0.0", "a = \"1.0.0\"\n", map[string]string{"src/lib.pcy": "public fn b() -> int { return 2; }\n"})
	cycle := runPurrInstall(t, executable, cycleProject, cycleSource, nil)
	if cycle.status != 1 || !strings.Contains(cycle.stderr, "dependency cycle: a -> b -> a") {
		t.Fatalf("cycle: status %d, stdout %q, stderr %q", cycle.status, cycle.stdout, cycle.stderr)
	}
}
