package main

// Differential tests for std/os.pcy against the operating system.

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// captureOracle runs one program directly and returns its status and streams,
// mirroring try_run_capture's execution model (no shell, inherited
// environment, /dev/null stdin).
func captureOracle(t *testing.T, program string, arguments []string) (int, string, string) {
	t.Helper()
	command := exec.Command(program, arguments...)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("the capture oracle could not run %s: %v", program, err)
		}
		return exit.ExitCode(), stdout.String(), stderr.String()
	}
	return 0, stdout.String(), stderr.String()
}

// TestStdOsMatchesSystem compares std/os.pcy with the operating system through
// the C pipeline and the native backend.
func TestStdOsMatchesSystem(t *testing.T) {
	t.Parallel()
	requireToolchain(t)

	sourcePath := repoPath(t, "..", "..", "purr", "os_probe.pcy")
	cProbe := buildPercyProgram(t, "os-probe", sourcePath)
	nativeProbe := buildNativeProbe(t)
	nativeExecutable := filepath.Join(t.TempDir(), "os-probe-native")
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

	run := func(t *testing.T, current pipeline, additions []string, arguments ...string) string {
		t.Helper()
		environment := append([]string(nil), current.environment...)
		environment = append(environment, additions...)
		result := runExternal(t, current.executable, arguments, t.TempDir(), environment)
		if result.status != 0 || result.stderr != "" {
			t.Fatalf("%s %v: status %d, stderr %q", current.name, arguments, result.status, result.stderr)
		}
		return result.stdout
	}

	for _, current := range pipelines {
		environmentCases := []struct {
			name      string
			additions []string
			envName   string
			want      string
		}{
			{"set", []string{"PERCY_OS_PROBE=value"}, "PERCY_OS_PROBE", "set:[value]\n"},
			{"empty", []string{"PERCY_OS_EMPTY="}, "PERCY_OS_EMPTY", "set:[]\n"},
			{"unset", nil, "PERCY_OS_PROBE_UNSET", "unset\n"},
			{"empty name", nil, "", "unset\n"},
			{"equals name", nil, "A=B", "unset\n"},
		}
		for _, testCase := range environmentCases {
			if got := run(t, current, testCase.additions, "env", testCase.envName); got != testCase.want {
				t.Fatalf("%s env %q: got %q, want %q", current.name, testCase.name, got, testCase.want)
			}
		}

		runCases := []struct {
			name      string
			arguments []string
			want      string
		}{
			{"zero", []string{"/bin/sh", "-c", "exit 0"}, "status 0\n"},
			{"forty-two", []string{"/bin/sh", "-c", "exit 42"}, "status 42\n"},
			{"max", []string{"/bin/sh", "-c", "exit 255"}, "status 255\n"},
			{"missing", []string{"/percy-os-missing-program"}, "failed\n"},
			{"inherited stream", []string{"/bin/sh", "-c", "printf child; exit 4"}, "childstatus 4\n"},
		}
		for _, testCase := range runCases {
			if got := run(t, current, nil, append([]string{"run"}, testCase.arguments...)...); got != testCase.want {
				t.Fatalf("%s run %s: got %q, want %q", current.name, testCase.name, got, testCase.want)
			}
		}

		captureScripts := []string{
			"printf abc; printf xyz 1>&2; exit 3",
			"printf ''",
			"printf 'a\\nb\\n'",
			"printf '\\303\\251'",
			"printf 'a\\000b'",
		}
		for _, script := range captureScripts {
			arguments := []string{"capture", "/bin/sh", "-c", script}
			if strings.Contains(script, "\\000") {
				if got := run(t, current, nil, arguments...); got != "failed\n" {
					t.Fatalf("%s capture NUL: got %q", current.name, got)
				}
				continue
			}
			status, stdout, stderr := captureOracle(t, "/bin/sh", []string{"-c", script})
			want := fmt.Sprintf("status %d\nstdout:[%s]\nstderr:[%s]\n", status, stdout, stderr)
			if got := run(t, current, nil, arguments...); got != want {
				t.Fatalf("%s capture %q: got %q, want %q", current.name, script, got, want)
			}
		}

		validPrefixes := []string{"percyos", "abc_123", "a.b-c", strings.Repeat("x", 64)}
		random := rand.New(rand.NewSource(0x0f0f0f0f))
		for index := 0; index < 8; index++ {
			alphabet := "abzAZ09._-"
			size := 1 + random.Intn(20)
			var prefix strings.Builder
			for byteIndex := 0; byteIndex < size; byteIndex++ {
				prefix.WriteByte(alphabet[random.Intn(len(alphabet))])
			}
			validPrefixes = append(validPrefixes, prefix.String())
		}
		for _, prefix := range validPrefixes {
			if prefix == ".." {
				continue
			}
			got := run(t, current, nil, "temp", prefix)
			if !strings.HasPrefix(got, "ok:[") || !strings.HasSuffix(got, "]\n") {
				t.Fatalf("%s temp %q: got %q", current.name, prefix, got)
			}
			path := strings.TrimSuffix(strings.TrimPrefix(got, "ok:["), "]\n")
			if !filepath.IsAbs(path) {
				t.Fatalf("%s temp %q: %q is not absolute", current.name, prefix, path)
			}
			if !strings.HasPrefix(filepath.Base(path), prefix) {
				t.Fatalf("%s temp %q: base %q lacks the prefix", current.name, prefix, filepath.Base(path))
			}
			info, err := os.Stat(path)
			if err != nil || !info.IsDir() {
				t.Fatalf("%s temp %q did not create a directory: %v", current.name, prefix, err)
			}
			if err := os.RemoveAll(path); err != nil {
				t.Fatalf("removing %s: %v", path, err)
			}
		}

		invalidPrefixes := []string{"", "..", "bad prefix", "bad/slash", strings.Repeat("x", 65)}
		for _, prefix := range invalidPrefixes {
			if got := run(t, current, nil, "temp", prefix); got != "failed\n" {
				t.Fatalf("%s temp %q: got %q", current.name, prefix, got)
			}
		}
	}
}
