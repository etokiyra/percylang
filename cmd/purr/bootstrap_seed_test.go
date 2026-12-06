package main

// Tests for the checked-in Go-free C bootstrap seed and installer fallback.

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"percy/checker"
	"percy/codegen"
	"percy/loader"
)

func seedManifestValues(t *testing.T, text string) map[string]string {
	t.Helper()
	values := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			t.Fatalf("malformed seed.toml line %q", line)
		}
		values[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
	}
	return values
}

func TestBootstrapSeedManifest(t *testing.T) {
	t.Parallel()
	root := repoPath(t, "..", "..")
	seed, err := os.ReadFile(filepath.Join(root, "bootstrap", "purr_seed.c"))
	if err != nil {
		t.Fatalf("reading seed: %v", err)
	}
	manifest, err := os.ReadFile(filepath.Join(root, "bootstrap", "seed.toml"))
	if err != nil {
		t.Fatalf("reading seed manifest: %v", err)
	}
	values := seedManifestValues(t, string(manifest))
	if values["seed_version"] != "1" {
		t.Errorf("seed_version = %q, want 1", values["seed_version"])
	}
	if values["file"] != "purr_seed.c" {
		t.Errorf("file = %q, want purr_seed.c", values["file"])
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(seed))
	if values["sha256"] != digest {
		t.Errorf("sha256 = %q, want %q", values["sha256"], digest)
	}
}

func TestBootstrapSeedMatchesSource(t *testing.T) {
	t.Parallel()
	root := repoPath(t, "..", "..")
	sourcePath := filepath.Join(root, "purr.pcy")
	modules, err := loader.Load(sourcePath)
	if err != nil {
		t.Fatalf("loading purr.pcy: %v", err)
	}
	checked, checkError := checker.CheckModules(modules)
	if checkError != nil {
		t.Fatalf("checking purr.pcy: %v", checkError)
	}
	generated, generationError := codegen.Generate(modules, checked)
	if generationError != nil {
		t.Fatalf("generating purr.pcy: %v", generationError)
	}
	seed, err := os.ReadFile(filepath.Join(root, "bootstrap", "purr_seed.c"))
	if err != nil {
		t.Fatalf("reading bootstrap seed: %v", err)
	}
	if string(seed) != generated {
		t.Fatalf("bootstrap/purr_seed.c is stale: seed is %d bytes, generated is %d bytes; regenerate it with tools/build_seed.sh",
			len(seed), len(generated))
	}
}

func TestBootstrapSeedBuildsToolchain(t *testing.T) {
	requireToolchain(t)
	root := repoPath(t, "..", "..")

	seed := filepath.Join(t.TempDir(), "purr-seed")
	built := runExternal(t, "/bin/sh", []string{"tools/build_seed.sh", seed}, root, nil)
	if built.status != 0 || built.stderr != "" || built.stdout != seed+"\n" {
		t.Fatalf("build seed: status %d, stdout %q, stderr %q", built.status, built.stdout, built.stderr)
	}
	help := runExternal(t, seed, []string{"--help"}, root, []string{"PATH=/nonexistent"})
	if help.status != 0 || !strings.Contains(help.stdout, "Percy compiler") {
		t.Fatalf("seed --help: status %d, stdout %q, stderr %q", help.status, help.stdout, help.stderr)
	}

	hello := filepath.Join(t.TempDir(), "hello")
	builtHello := runExternal(t, seed, []string{"build", filepath.Join(root, "tests", "hello.pcy"), "-o", hello}, root, []string{"PATH=/nonexistent"})
	if builtHello.status != 0 || builtHello.stderr != "" {
		t.Fatalf("seed build hello: status %d, stdout %q, stderr %q", builtHello.status, builtHello.stdout, builtHello.stderr)
	}
	run := runExternal(t, hello, nil, root, []string{"PATH=/nonexistent"})
	if run.status != 0 || run.stdout != "hello, percy\n" || run.stderr != "" {
		t.Fatalf("seed-built hello: status %d, stdout %q, stderr %q", run.status, run.stdout, run.stderr)
	}

	stage := filepath.Join(t.TempDir(), "purr-stage")
	rebuilt := runExternal(t, seed, []string{"build", filepath.Join(root, "purr.pcy"), "-o", stage}, root, []string{"PATH=/nonexistent"})
	if rebuilt.status != 0 || rebuilt.stderr != "" {
		t.Fatalf("seed rebuild purr: status %d, stdout %q, stderr %q", rebuilt.status, rebuilt.stdout, rebuilt.stderr)
	}
	stageHelp := runExternal(t, stage, []string{"--help"}, root, []string{"PATH=/nonexistent"})
	if stageHelp.status != 0 || !strings.Contains(stageHelp.stdout, "Percy compiler") {
		t.Fatalf("seed-built purr --help: status %d, stdout %q, stderr %q", stageHelp.status, stageHelp.stdout, stageHelp.stderr)
	}
}

func TestInstallerFallsBackToSeed(t *testing.T) {
	requireToolchain(t)
	root := repoPath(t, "..", "..")
	prefix := t.TempDir()

	installed := runExternal(t, "/bin/sh", []string{"tools/install.sh", "--prefix", prefix}, root,
		[]string{"PURR_BOOTSTRAP=/nonexistent-bootstrap", "PERCY_NATIVE_SEED_DIR=/nonexistent-seed-dir"})
	if installed.status != 0 || !strings.Contains(installed.stderr, "building the C seed") {
		t.Fatalf("installer fallback: status %d, stdout %q, stderr %q", installed.status, installed.stdout, installed.stderr)
	}
	binary := filepath.Join(prefix, "bin", "purr")
	if _, err := os.Stat(binary); err != nil {
		t.Fatalf("installed binary: %v", err)
	}
	for _, relative := range []string{"lib/percy/std/string.pcy", "lib/percy/std/test.pcy"} {
		if _, err := os.Stat(filepath.Join(prefix, relative)); err != nil {
			t.Errorf("installed standard library missing %s: %v", relative, err)
		}
	}
	help := runExternal(t, binary, []string{"--help"}, root, []string{"PATH=/nonexistent"})
	if help.status != 0 || !strings.Contains(help.stdout, "Percy compiler") {
		t.Fatalf("installed binary --help: status %d, stdout %q, stderr %q", help.status, help.stdout, help.stderr)
	}
}

func TestPurrPcySelfUpdate(t *testing.T) {
	requireToolchain(t)
	root := repoPath(t, "..", "..")
	index := filepath.Join(root, "bootstrap")
	executable := nativeSeedToolchain(t)

	checkout := t.TempDir()
	updated := runExternal(t, executable, []string{"self", "update", "--index", index}, checkout, nil)
	if updated.status != 0 || updated.stderr != "" || !strings.Contains(updated.stdout, "updated bootstrap/purr_seed.c") {
		t.Fatalf("self update: status %d, stdout %q, stderr %q", updated.status, updated.stdout, updated.stderr)
	}
	for _, relative := range []string{"bootstrap/purr_seed.c", "bootstrap/seed.toml"} {
		if _, err := os.Stat(filepath.Join(checkout, relative)); err != nil {
			t.Fatalf("self update did not write %s: %v", relative, err)
		}
	}
	again := runExternal(t, executable, []string{"self", "update", "--index", index}, checkout, nil)
	if again.status != 0 || again.stderr != "" || again.stdout != "seed up to date\n" {
		t.Fatalf("second self update: status %d, stdout %q, stderr %q", again.status, again.stdout, again.stderr)
	}

	badIndex := t.TempDir()
	seed, err := os.ReadFile(filepath.Join(index, "purr_seed.c"))
	if err != nil {
		t.Fatalf("reading seed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(badIndex, "purr_seed.c"), seed, 0o644); err != nil {
		t.Fatalf("writing bad index seed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(badIndex, "seed.toml"),
		[]byte("seed_version=1\nfile=purr_seed.c\nsha256="+strings.Repeat("0", 64)+"\n"), 0o644); err != nil {
		t.Fatalf("writing bad seed manifest: %v", err)
	}
	bad := runExternal(t, executable, []string{"self", "update", "--index", badIndex}, checkout, nil)
	if bad.status != 1 || !strings.Contains(bad.stderr, "seed checksum mismatch") {
		t.Fatalf("bad seed update: status %d, stdout %q, stderr %q", bad.status, bad.stdout, bad.stderr)
	}
	server := httptest.NewServer(http.FileServer(http.Dir(index)))
	defer server.Close()
	remoteCheckout := t.TempDir()
	remote := runExternal(t, executable, []string{"self", "update", "--index", server.URL}, remoteCheckout, nil)
	if remote.status != 0 || remote.stderr != "" || !strings.Contains(remote.stdout, "updated bootstrap/purr_seed.c") {
		t.Fatalf("network seed update: status %d, stdout %q, stderr %q", remote.status, remote.stdout, remote.stderr)
	}
	remoteSeed, err := os.ReadFile(filepath.Join(remoteCheckout, "bootstrap", "purr_seed.c"))
	if err != nil {
		t.Fatalf("reading network seed: %v", err)
	}
	if string(remoteSeed) != string(seed) {
		t.Fatalf("network seed differs from the local seed")
	}
	network := runExternal(t, executable, []string{"self", "update", "--index", "https://example.invalid/seed"}, checkout, nil)
	if network.status != 1 || !strings.Contains(network.stderr, "HTTPS seed transport is not implemented") {
		t.Fatalf("network seed update: status %d, stdout %q, stderr %q", network.status, network.stdout, network.stderr)
	}
}

func TestUpdateSeedScript(t *testing.T) {
	t.Parallel()
	root := repoPath(t, "..", "..")
	index := filepath.Join(root, "bootstrap")
	destination := t.TempDir()

	updated := runExternal(t, "/bin/sh", []string{"tools/update_seed.sh", index, destination}, root, nil)
	if updated.status != 0 || updated.stderr != "" || !strings.Contains(updated.stdout, "updated") {
		t.Fatalf("update seed script: status %d, stdout %q, stderr %q", updated.status, updated.stdout, updated.stderr)
	}
	for _, relative := range []string{"purr_seed.c", "seed.toml"} {
		if _, err := os.Stat(filepath.Join(destination, relative)); err != nil {
			t.Fatalf("update seed script did not write %s: %v", relative, err)
		}
	}
}
