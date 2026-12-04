package main

// Tests for `purr fetch`: local registry index resolution, checksum-verified
// cache population, cache verification/repair, and install from the cache.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runPurrFetch(t *testing.T, executable, project, registry, source string, arguments []string) programResult {
	t.Helper()
	return runExternal(t, executable, append([]string{"fetch"}, arguments...), project,
		[]string{"PERCY_REGISTRY=" + registry, "PERCY_PACKAGE_SOURCE=" + source})
}

func writeFetchProject(t *testing.T, project string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(project, "src"), 0o755); err != nil {
		t.Fatalf("creating src: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "purr.toml"),
		[]byte("[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\na = \"^1.0.0\"\nb = \"~2.1.0\"\n"), 0o644); err != nil {
		t.Fatalf("writing manifest: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "src", "main.pcy"),
		[]byte("import \"pkg/a\";\nfn main() {\n    print(a_value());\n}\n"), 0o644); err != nil {
		t.Fatalf("writing main: %v", err)
	}
}

func writeFetchRegistry(t *testing.T, registry string) {
	t.Helper()
	writeVersionedSourcePackage(t, registry, "a", "1.0.0", "c = \"^0.5.0\"\n",
		map[string]string{"src/lib.pcy": "public fn a_value() -> int { return 1; }\n"})
	writeVersionedSourcePackage(t, registry, "a", "1.5.0", "c = \"^0.5.0\"\n",
		map[string]string{"src/lib.pcy": "import \"pkg/c\";\npublic fn a_value() -> int { return c_value() + 5; }\n"})
	writeVersionedSourcePackage(t, registry, "a", "2.0.0", "",
		map[string]string{"src/lib.pcy": "public fn a_value() -> int { return 20; }\n"})
	writeVersionedSourcePackage(t, registry, "b", "2.1.0", "",
		map[string]string{"src/lib.pcy": "public fn b_value() -> int { return 1; }\n"})
	writeVersionedSourcePackage(t, registry, "b", "2.1.5", "",
		map[string]string{"src/lib.pcy": "public fn b_value() -> int { return 2; }\n"})
	writeVersionedSourcePackage(t, registry, "b", "2.2.0", "",
		map[string]string{"src/lib.pcy": "public fn b_value() -> int { return 3; }\n"})
	writeVersionedSourcePackage(t, registry, "c", "0.5.0", "",
		map[string]string{"src/lib.pcy": "public fn c_value() -> int { return 40; }\n"})
	writeVersionedSourcePackage(t, registry, "c", "0.5.3", "",
		map[string]string{"src/lib.pcy": "public fn c_value() -> int { return 41; }\n"})
	writeVersionedSourcePackage(t, registry, "c", "0.6.0", "",
		map[string]string{"src/lib.pcy": "public fn c_value() -> int { return 42; }\n"})
}

func TestPurrPcyFetchCommand(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			project := t.TempDir()
			registry := t.TempDir()
			source := filepath.Join(project, "packages")
			writeFetchProject(t, project)
			writeFetchRegistry(t, registry)

			fetched := runPurrFetch(t, executable, project, registry, source, nil)
			if fetched.status != 0 || fetched.stdout != "fetched 3 packages\n" || fetched.stderr != "" {
				t.Fatalf("fetch: status %d, stdout %q, stderr %q", fetched.status, fetched.stdout, fetched.stderr)
			}
			for _, relative := range []string{
				"packages/a/1.5.0/purr.toml",
				"packages/a/1.5.0/CHECKSUM",
				"packages/b/2.1.5/purr.toml",
				"packages/c/0.5.3/purr.toml",
			} {
				if _, err := os.Stat(filepath.Join(project, relative)); err != nil {
					t.Errorf("missing cached path %s: %v", relative, err)
				}
			}
			if _, err := os.Stat(filepath.Join(project, "vendor")); err == nil {
				t.Errorf("fetch created vendor/")
			}

			again := runPurrFetch(t, executable, project, registry, source, nil)
			if again.status != 0 || again.stdout != "up to date\n" || again.stderr != "" {
				t.Fatalf("second fetch: status %d, stdout %q, stderr %q", again.status, again.stdout, again.stderr)
			}
			check := runPurrFetch(t, executable, project, registry, source, []string{"--check"})
			if check.status != 0 || check.stdout != "" || check.stderr != "" {
				t.Fatalf("fetch --check: status %d, stdout %q, stderr %q", check.status, check.stdout, check.stderr)
			}

			cached := filepath.Join(project, "packages", "a", "1.5.0", "src", "lib.pcy")
			if err := os.WriteFile(cached, []byte("public fn a_value() -> int { return 99; }\n"), 0o644); err != nil {
				t.Fatalf("tampering cache: %v", err)
			}
			tampered := runPurrFetch(t, executable, project, registry, source, []string{"--check"})
			if tampered.status != 1 || !strings.Contains(tampered.stderr, "different contents") {
				t.Fatalf("tampered --check: status %d, stdout %q, stderr %q", tampered.status, tampered.stdout, tampered.stderr)
			}
			repaired := runPurrFetch(t, executable, project, registry, source, nil)
			if repaired.status != 0 || repaired.stdout != "fetched 1 packages\n" || repaired.stderr != "" {
				t.Fatalf("repair fetch: status %d, stdout %q, stderr %q", repaired.status, repaired.stdout, repaired.stderr)
			}
			repairedCheck := runPurrFetch(t, executable, project, registry, source, []string{"--check"})
			if repairedCheck.status != 0 || repairedCheck.stderr != "" {
				t.Fatalf("repaired --check: status %d, stdout %q, stderr %q", repairedCheck.status, repairedCheck.stdout, repairedCheck.stderr)
			}

			installed := runPurrInstall(t, executable, project, source, nil)
			if installed.status != 0 || installed.stdout != "installed 3 packages\n" || installed.stderr != "" {
				t.Fatalf("install from cache: status %d, stdout %q, stderr %q", installed.status, installed.stdout, installed.stderr)
			}
			run := runExternal(t, executable, []string{"run"}, project, nil)
			if run.status != 0 || run.stdout != "46\n" || run.stderr != "" {
				t.Fatalf("run fetched dependency: status %d, stdout %q, stderr %q", run.status, run.stdout, run.stderr)
			}

			help := runPurrFetch(t, executable, project, registry, source, []string{"--help"})
			if help.status != 0 || !strings.Contains(help.stdout, "Percy registry fetch") {
				t.Errorf("fetch help: status %d, stdout %q, stderr %q", help.status, help.stdout, help.stderr)
			}
			usage := runPurrFetch(t, executable, project, registry, source, []string{"--bogus"})
			if usage.status != 2 || !strings.Contains(usage.stderr, "usage: purr fetch") {
				t.Errorf("fetch usage: status %d, stdout %q, stderr %q", usage.status, usage.stdout, usage.stderr)
			}

			missing := runPurrFetch(t, executable, project, filepath.Join(t.TempDir(), "absent"), source, nil)
			if missing.status != 1 || !strings.Contains(missing.stderr, "does not exist") {
				t.Errorf("missing registry: status %d, stdout %q, stderr %q", missing.status, missing.stdout, missing.stderr)
			}
		})
	}
}
