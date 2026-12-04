package main

// Tests for `purr self build` and `purr self install`: staged rebuilds,
// deterministic native output, installed layout, standard library, and the
// installed binary rebuilding the toolchain.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPurrPcySelfCommand(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}
	repository := repoPath(t, "..", "..")

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			first := filepath.Join(t.TempDir(), "purr-stage1")
			built := runExternal(t, executable, []string{"self", "build", "--output", first}, repository, nil)
			if built.status != 0 || built.stderr != "" || built.stdout != "built "+first+"\n" {
				t.Fatalf("self build: status %d, stdout %q, stderr %q", built.status, built.stdout, built.stderr)
			}
			info, err := os.Stat(first)
			if err != nil {
				t.Fatalf("stat self build: %v", err)
			}
			if info.Mode()&0o111 == 0 {
				t.Fatalf("self build output has no execute bits")
			}
			help := runExternal(t, first, []string{"--help"}, repository, []string{"PATH=/nonexistent"})
			if help.status != 0 || !strings.Contains(help.stdout, "Percy compiler") {
				t.Fatalf("built binary --help: status %d, stdout %q, stderr %q", help.status, help.stdout, help.stderr)
			}

			second := filepath.Join(t.TempDir(), "purr-stage2")
			again := runExternal(t, first, []string{"self", "build", "--output", second}, repository, []string{"PATH=/nonexistent"})
			if again.status != 0 || again.stderr != "" {
				t.Fatalf("second self build: status %d, stdout %q, stderr %q", again.status, again.stdout, again.stderr)
			}
			firstBytes, err := os.ReadFile(first)
			if err != nil {
				t.Fatalf("reading first self build: %v", err)
			}
			secondBytes, err := os.ReadFile(second)
			if err != nil {
				t.Fatalf("reading second self build: %v", err)
			}
			if string(firstBytes) != string(secondBytes) {
				t.Fatalf("self build is not deterministic: %d and %d bytes", len(firstBytes), len(secondBytes))
			}

			prefix := t.TempDir()
			installed := runExternal(t, executable, []string{"self", "install", "--prefix", prefix}, repository, nil)
			if installed.status != 0 || installed.stderr != "" {
				t.Fatalf("self install: status %d, stdout %q, stderr %q", installed.status, installed.stdout, installed.stderr)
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
			installedHelp := runExternal(t, binary, []string{"--help"}, repository, []string{"PATH=/nonexistent"})
			if installedHelp.status != 0 || !strings.Contains(installedHelp.stdout, "Percy compiler") {
				t.Fatalf("installed binary --help: status %d, stdout %q, stderr %q",
					installedHelp.status, installedHelp.stdout, installedHelp.stderr)
			}

			usage := runExternal(t, executable, []string{"self"}, repository, nil)
			if usage.status != 2 || !strings.Contains(usage.stderr, "usage: purr self") {
				t.Errorf("self usage: status %d, stdout %q, stderr %q", usage.status, usage.stdout, usage.stderr)
			}
			helpText := runExternal(t, executable, []string{"self", "--help"}, repository, nil)
			if helpText.status != 0 || !strings.Contains(helpText.stdout, "Percy self-hosting") {
				t.Errorf("self help: status %d, stdout %q, stderr %q", helpText.status, helpText.stdout, helpText.stderr)
			}
		})
	}
}
