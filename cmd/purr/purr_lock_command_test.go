package main

// Tests for the Percy-written `purr lock` command and local vendor resolution.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runPurrLock(t *testing.T, executable, directory string, arguments []string) programResult {
	t.Helper()
	return runExternal(t, executable, append([]string{"lock"}, arguments...), directory, nil)
}

func writeLockProject(t *testing.T, directory, manifest string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, "purr.toml"), []byte(manifest), 0o644); err != nil {
		t.Fatalf("writing manifest: %v", err)
	}
}

func writeVendorPackage(t *testing.T, project, name, version, dependencies string) {
	t.Helper()
	directory := filepath.Join(project, "vendor", name)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatalf("creating vendor/%s: %v", name, err)
	}
	manifest := "[package]\nname = \"" + name + "\"\nversion = \"" + version + "\"\n"
	if dependencies != "" {
		manifest += "[dependencies]\n" + dependencies
	}
	if err := os.WriteFile(filepath.Join(directory, "purr.toml"), []byte(manifest), 0o644); err != nil {
		t.Fatalf("writing vendor/%s manifest: %v", name, err)
	}
}

func TestPurrPcyLockCommand(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			directory := t.TempDir()
			writeLockProject(t, directory,
				"[package]\nname = \"demo\"\nversion = \"1.0.0\"\n\n[dependencies]\nzeta = \"9.9.9\"\nalpha = \"0.1.0\"\n")
			writeVendorPackage(t, directory, "alpha", "0.1.0", "")
			writeVendorPackage(t, directory, "zeta", "9.9.9", "")

			checkMissing := runPurrLock(t, executable, directory, []string{"--check"})
			if checkMissing.status != 1 || !strings.Contains(checkMissing.stderr, "out of date") {
				t.Fatalf("missing lock --check: status %d, stdout %q, stderr %q",
					checkMissing.status, checkMissing.stdout, checkMissing.stderr)
			}
			if _, err := os.Stat(filepath.Join(directory, "purr.lock")); err == nil {
				t.Fatalf("--check created purr.lock")
			}

			locked := runPurrLock(t, executable, directory, nil)
			if locked.status != 0 || locked.stdout != "locked 2 packages\n" || locked.stderr != "" {
				t.Fatalf("lock: status %d, stdout %q, stderr %q", locked.status, locked.stdout, locked.stderr)
			}
			content, err := os.ReadFile(filepath.Join(directory, "purr.lock"))
			if err != nil {
				t.Fatalf("reading purr.lock: %v", err)
			}
			want := "lock_version = 2\n\n[package]\nname = \"demo\"\nversion = \"1.0.0\"\n\n[[package]]\nname = \"alpha\"\nversion = \"0.1.0\"\n\n[[package]]\nname = \"zeta\"\nversion = \"9.9.9\"\n"
			if string(content) != want {
				t.Fatalf("purr.lock:\n%s\nwant:\n%s", content, want)
			}

			clean := runPurrLock(t, executable, directory, []string{"--check"})
			if clean.status != 0 || clean.stdout != "" || clean.stderr != "" {
				t.Fatalf("clean --check: status %d, stdout %q, stderr %q", clean.status, clean.stdout, clean.stderr)
			}

			writeLockProject(t, directory,
				"[package]\nname = \"demo\"\nversion = \"1.0.0\"\n\n[dependencies]\nzeta = \"9.9.9\"\nalpha = \"0.1.0\"\nbeta = \"2.0.0\"\n")
			writeVendorPackage(t, directory, "beta", "2.0.0", "")
			stale := runPurrLock(t, executable, directory, []string{"--check"})
			if stale.status != 1 || !strings.Contains(stale.stderr, "out of date") {
				t.Fatalf("stale --check: status %d, stdout %q, stderr %q", stale.status, stale.stdout, stale.stderr)
			}

			updated := runPurrLock(t, executable, directory, nil)
			if updated.status != 0 || updated.stdout != "locked 3 packages\n" || updated.stderr != "" {
				t.Fatalf("update lock: status %d, stdout %q, stderr %q", updated.status, updated.stdout, updated.stderr)
			}
			content, err = os.ReadFile(filepath.Join(directory, "purr.lock"))
			if err != nil {
				t.Fatalf("reading updated purr.lock: %v", err)
			}
			want = "lock_version = 2\n\n[package]\nname = \"demo\"\nversion = \"1.0.0\"\n\n[[package]]\nname = \"alpha\"\nversion = \"0.1.0\"\n\n[[package]]\nname = \"beta\"\nversion = \"2.0.0\"\n\n[[package]]\nname = \"zeta\"\nversion = \"9.9.9\"\n"
			if string(content) != want {
				t.Fatalf("updated purr.lock:\n%s\nwant:\n%s", content, want)
			}

			empty := t.TempDir()
			writeLockProject(t, empty, "[package]\nname = \"empty\"\nversion = \"0.1.0\"\n")
			emptyLock := runPurrLock(t, executable, empty, nil)
			if emptyLock.status != 0 || emptyLock.stdout != "locked 0 packages\n" || emptyLock.stderr != "" {
				t.Fatalf("empty lock: status %d, stdout %q, stderr %q", emptyLock.status, emptyLock.stdout, emptyLock.stderr)
			}
			emptyContent, err := os.ReadFile(filepath.Join(empty, "purr.lock"))
			if err != nil {
				t.Fatalf("reading empty purr.lock: %v", err)
			}
			emptyWant := "lock_version = 2\n\n[package]\nname = \"empty\"\nversion = \"0.1.0\"\n"
			if string(emptyContent) != emptyWant {
				t.Fatalf("empty purr.lock:\n%s\nwant:\n%s", emptyContent, emptyWant)
			}

			help := runPurrLock(t, executable, directory, []string{"--help"})
			if help.status != 0 || !strings.Contains(help.stdout, "Percy lockfile") {
				t.Errorf("lock help: status %d, stdout %q, stderr %q", help.status, help.stdout, help.stderr)
			}
			usage := runPurrLock(t, executable, directory, []string{"--bogus"})
			if usage.status != 2 || !strings.Contains(usage.stderr, "usage: purr lock") {
				t.Errorf("lock usage: status %d, stdout %q, stderr %q", usage.status, usage.stdout, usage.stderr)
			}

			broken := t.TempDir()
			writeLockProject(t, broken, "[package]\nname = \"demo\"\nversion = \"1.0\"\n")
			failed := runPurrLock(t, executable, broken, nil)
			if failed.status != 1 || !strings.Contains(failed.stderr, "purr lock: purr.toml:") {
				t.Errorf("broken manifest: status %d, stdout %q, stderr %q", failed.status, failed.stdout, failed.stderr)
			}

			missing := t.TempDir()
			absent := runPurrLock(t, executable, missing, nil)
			if absent.status != 1 || !strings.Contains(absent.stderr, "purr lock:") {
				t.Errorf("missing manifest: status %d, stdout %q, stderr %q", absent.status, absent.stdout, absent.stderr)
			}
		})
	}
}

// TestPurrPcyLockTransitive covers recursive resolution, diamond de-duplication,
// sorting, conflicts, cycles, missing vendored packages, and version/name
// mismatches through both toolchain builds.
func TestPurrPcyLockTransitive(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			project := t.TempDir()
			writeLockProject(t, project,
				"[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nb = \"2.0.0\"\na = \"1.0.0\"\n")
			writeVendorPackage(t, project, "a", "1.0.0", "c = \"3.0.0\"\n")
			writeVendorPackage(t, project, "b", "2.0.0", "c = \"3.0.0\"\n")
			writeVendorPackage(t, project, "c", "3.0.0", "")

			result := runPurrLock(t, executable, project, nil)
			if result.status != 0 || result.stdout != "locked 3 packages\n" || result.stderr != "" {
				t.Fatalf("transitive lock: status %d, stdout %q, stderr %q", result.status, result.stdout, result.stderr)
			}
			content, err := os.ReadFile(filepath.Join(project, "purr.lock"))
			if err != nil {
				t.Fatalf("reading purr.lock: %v", err)
			}
			want := "lock_version = 2\n\n[package]\nname = \"demo\"\nversion = \"1.0.0\"\n\n[[package]]\nname = \"a\"\nversion = \"1.0.0\"\n\n[[package]]\nname = \"b\"\nversion = \"2.0.0\"\n\n[[package]]\nname = \"c\"\nversion = \"3.0.0\"\n"
			if string(content) != want {
				t.Fatalf("transitive purr.lock:\n%s\nwant:\n%s", content, want)
			}
			clean := runPurrLock(t, executable, project, []string{"--check"})
			if clean.status != 0 || clean.stdout != "" || clean.stderr != "" {
				t.Fatalf("transitive --check: status %d, stdout %q, stderr %q", clean.status, clean.stdout, clean.stderr)
			}

			conflict := t.TempDir()
			writeLockProject(t, conflict,
				"[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\na = \"1.0.0\"\nb = \"1.0.0\"\n")
			writeVendorPackage(t, conflict, "a", "1.0.0", "c = \"1.0.0\"\n")
			writeVendorPackage(t, conflict, "b", "1.0.0", "c = \"2.0.0\"\n")
			writeVendorPackage(t, conflict, "c", "1.0.0", "")
			conflictResult := runPurrLock(t, executable, conflict, nil)
			if conflictResult.status != 1 || !strings.Contains(conflictResult.stderr, "no version of c satisfies the requested ranges") {
				t.Fatalf("conflict: status %d, stdout %q, stderr %q", conflictResult.status, conflictResult.stdout, conflictResult.stderr)
			}

			cycle := t.TempDir()
			writeLockProject(t, cycle,
				"[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\na = \"1.0.0\"\n")
			writeVendorPackage(t, cycle, "a", "1.0.0", "b = \"1.0.0\"\n")
			writeVendorPackage(t, cycle, "b", "1.0.0", "a = \"1.0.0\"\n")
			cycleResult := runPurrLock(t, executable, cycle, nil)
			if cycleResult.status != 1 || !strings.Contains(cycleResult.stderr, "dependency cycle: a -> b -> a") {
				t.Fatalf("cycle: status %d, stdout %q, stderr %q", cycleResult.status, cycleResult.stdout, cycleResult.stderr)
			}

			missing := t.TempDir()
			writeLockProject(t, missing,
				"[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\na = \"1.0.0\"\n")
			missingResult := runPurrLock(t, executable, missing, nil)
			if missingResult.status != 1 || !strings.Contains(missingResult.stderr, "dependency a is not available at vendor/a") {
				t.Fatalf("missing vendor: status %d, stdout %q, stderr %q", missingResult.status, missingResult.stdout, missingResult.stderr)
			}

			mismatch := t.TempDir()
			writeLockProject(t, mismatch,
				"[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\na = \"1.0.0\"\n")
			writeVendorPackage(t, mismatch, "a", "9.9.9", "")
			mismatchResult := runPurrLock(t, executable, mismatch, nil)
			if mismatchResult.status != 1 || !strings.Contains(mismatchResult.stderr, "no version of a satisfies the requested ranges") {
				t.Fatalf("version mismatch: status %d, stdout %q, stderr %q", mismatchResult.status, mismatchResult.stdout, mismatchResult.stderr)
			}

			wrongName := t.TempDir()
			writeLockProject(t, wrongName,
				"[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\na = \"1.0.0\"\n")
			if err := os.MkdirAll(filepath.Join(wrongName, "vendor", "a"), 0o755); err != nil {
				t.Fatalf("creating wrong-name vendor: %v", err)
			}
			if err := os.WriteFile(filepath.Join(wrongName, "vendor", "a", "purr.toml"),
				[]byte("[package]\nname = \"other\"\nversion = \"1.0.0\"\n"), 0o644); err != nil {
				t.Fatalf("writing wrong-name vendor: %v", err)
			}
			wrongNameResult := runPurrLock(t, executable, wrongName, nil)
			if wrongNameResult.status != 1 || !strings.Contains(wrongNameResult.stderr, "declares package other") {
				t.Fatalf("name mismatch: status %d, stdout %q, stderr %q", wrongNameResult.status, wrongNameResult.stdout, wrongNameResult.stderr)
			}
		})
	}
}
