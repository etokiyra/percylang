package main

// Tests for the checked-in native bootstrap seed that removes the C compiler
// from the first build on Linux x86-64.

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// nativeSeedManifest reads bootstrap/seeds/linux_amd64/seed.toml.
func nativeSeedManifest(t *testing.T) map[string]string {
	t.Helper()
	root := repoPath(t, "..", "..")
	manifest, err := os.ReadFile(filepath.Join(root, "bootstrap", "seeds", "linux_amd64", "seed.toml"))
	if err != nil {
		t.Fatalf("reading the native seed manifest: %v", err)
	}
	return seedManifestValues(t, string(manifest))
}

// TestNativeBootstrapSeedManifest checks the native seed entry and its digest.
func TestNativeBootstrapSeedManifest(t *testing.T) {
	t.Parallel()
	root := repoPath(t, "..", "..")
	values := nativeSeedManifest(t)
	if values["seed_version"] != "1" {
		t.Errorf("seed_version = %q, want 1", values["seed_version"])
	}
	if values["platform"] != "linux/amd64" {
		t.Errorf("platform = %q, want linux/amd64", values["platform"])
	}
	if values["file"] != "purr_seed" {
		t.Errorf("file = %q, want purr_seed", values["file"])
	}
	seed, err := os.ReadFile(filepath.Join(root, "bootstrap", "seeds", "linux_amd64", values["file"]))
	if err != nil {
		t.Fatalf("reading the native seed: %v", err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(seed))
	if values["sha256"] != digest {
		t.Errorf("sha256 = %q, want %q", values["sha256"], digest)
	}
	if len(seed) < 20 || string(seed[:4]) != "\x7fELF" {
		t.Fatalf("bootstrap/%s is not an ELF executable", values["file"])
	}
	if seed[4] != 2 || seed[5] != 1 {
		t.Fatalf("seed ELF class/data = %d/%d, want ELFCLASS64/little-endian", seed[4], seed[5])
	}
	if machine := int(seed[18]) | int(seed[19])<<8; machine != 62 {
		t.Fatalf("seed e_machine = %d, want 62 (x86-64)", machine)
	}
}

// TestNativeBootstrapSeedMatchesSource regenerates the native toolchain from
// purr.pcy with the native backend and compares it byte for byte with the
// checked-in seed.
func TestNativeBootstrapSeedMatchesSource(t *testing.T) {
	t.Parallel()
	requireToolchain(t)
	root := repoPath(t, "..", "..")
	values := nativeSeedManifest(t)
	seedPath := filepath.Join(root, "bootstrap", "seeds", "linux_amd64", values["file"])
	checked, err := os.ReadFile(seedPath)
	if err != nil {
		t.Fatalf("reading the native seed: %v", err)
	}

	probe := buildNativeProbe(t)
	generated := filepath.Join(t.TempDir(), "purr-seed-native")
	result := runExternal(t, probe, []string{"lower", filepath.Join(root, "purr.pcy"), generated}, root, nil)
	if result.status != 0 || result.stderr != "" {
		t.Fatalf("lowering purr.pcy: status %d, stdout %q, stderr %q", result.status, result.stdout, result.stderr)
	}
	fresh, err := os.ReadFile(generated)
	if err != nil {
		t.Fatalf("reading the regenerated seed: %v", err)
	}
	if string(checked) != string(fresh) {
		t.Fatalf("bootstrap/%s is stale: checked %d bytes, generated %d bytes; regenerate it with the native backend",
			values["file"], len(checked), len(fresh))
	}
}

// TestInstallerUsesNativeSeedWithoutGoOrC installs the toolchain from a clean
// checkout with a PATH that contains only basic shell utilities: no Go, no C
// compiler, and CC points at a missing program.
func TestInstallerUsesNativeSeedWithoutGoOrC(t *testing.T) {
	requireToolchain(t)
	root := repoPath(t, "..", "..")
	prefix := t.TempDir()

	utilities := t.TempDir()
	for _, name := range []string{"sh", "uname", "sed", "sha256sum", "cut", "cp", "chmod", "dirname", "mkdir", "rm"} {
		target, err := exec.LookPath(name)
		if err != nil {
			t.Fatalf("finding %s for the restricted PATH: %v", name, err)
		}
		if err := os.Symlink(target, filepath.Join(utilities, name)); err != nil {
			t.Fatalf("linking %s: %v", name, err)
		}
	}
	for _, forbidden := range []string{"go", "cc", "gcc", "clang"} {
		if _, err := os.Lstat(filepath.Join(utilities, forbidden)); err == nil {
			t.Fatalf("the restricted PATH must not contain %s", forbidden)
		}
	}

	installed := runExternal(t, "/bin/sh", []string{"tools/install.sh", "--prefix", prefix}, root,
		[]string{"PATH=" + utilities, "CC=/nonexistent"})
	if installed.status != 0 {
		t.Fatalf("native-seed install: status %d, stdout %q, stderr %q",
			installed.status, installed.stdout, installed.stderr)
	}
	if !strings.Contains(installed.stderr, "using the native seed") {
		t.Fatalf("installer did not report the native seed: %q", installed.stderr)
	}
	if strings.Contains(installed.stderr, "building the C seed") {
		t.Fatalf("installer fell back to the C seed: %q", installed.stderr)
	}

	binary := filepath.Join(prefix, "bin", "purr")
	executable, err := os.ReadFile(binary)
	if err != nil {
		t.Fatalf("reading the installed binary: %v", err)
	}
	if len(executable) < 4 || string(executable[:4]) != "\x7fELF" {
		t.Fatalf("the installed binary is not an ELF executable")
	}
	for _, relative := range []string{"lib/percy/std/string.pcy", "lib/percy/std/fs.pcy"} {
		if _, err := os.Stat(filepath.Join(prefix, relative)); err != nil {
			t.Fatalf("installed standard library missing %s: %v", relative, err)
		}
	}

	restricted := []string{"PATH=" + utilities, "CC=/nonexistent"}
	help := runExternal(t, binary, []string{"--help"}, root, restricted)
	if help.status != 0 || !strings.Contains(help.stdout, "Percy compiler") {
		t.Fatalf("installed binary --help: status %d, stdout %q, stderr %q", help.status, help.stdout, help.stderr)
	}
	helloBinary := filepath.Join(t.TempDir(), "hello")
	built := runExternal(t, binary, []string{"build", filepath.Join(root, "tests", "hello.pcy"), "-o", helloBinary}, root, restricted)
	if built.status != 0 || built.stderr != "" {
		t.Fatalf("installed binary build: status %d, stdout %q, stderr %q", built.status, built.stdout, built.stderr)
	}
	hello := runExternal(t, helloBinary, nil, root, restricted)
	if hello.status != 0 || hello.stdout != "hello, percy\n" || hello.stderr != "" {
		t.Fatalf("installed binary run: status %d, stdout %q, stderr %q", hello.status, hello.stdout, hello.stderr)
	}
}

// nativeSeedToolchain returns the checked-in native seed as the toolchain under
// test. It verifies the digest first, so a stale or corrupt seed fails instead
// of silently testing the wrong compiler. On platforms without a native seed
// the helper falls back to building the toolchain with the Go pipeline, which
// keeps the tests runnable on development platforms.
func nativeSeedToolchain(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Logf("no native seed for %s/%s; building the toolchain with the Go pipeline", runtime.GOOS, runtime.GOARCH)
		return buildPurrPcyWithGo(t)
	}
	root := repoPath(t, "..", "..")
	values := nativeSeedManifest(t)
	seed, err := os.ReadFile(filepath.Join(root, "bootstrap", "seeds", "linux_amd64", values["file"]))
	if err != nil {
		t.Fatalf("reading the native seed: %v", err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(seed))
	if values["sha256"] != digest {
		t.Fatalf("bootstrap/%s is corrupt: sha256 %s, want %s", values["file"], digest, values["sha256"])
	}
	output := filepath.Join(t.TempDir(), "purr-native-seed")
	if err := os.WriteFile(output, seed, 0o755); err != nil {
		t.Fatalf("installing the native seed: %v", err)
	}
	return output
}
