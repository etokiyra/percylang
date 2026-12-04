package main

// Tests for the additive [dependencies] section of the manifest parser. The
// independent Go oracle is extended in manifest_oracle_test.go; these tests
// compare both toolchain pipelines against it and pin the important shapes.

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func buildManifestDepsProbeWithGo(t *testing.T) string {
	t.Helper()
	output := filepath.Join(t.TempDir(), "manifest_deps_probe_go")
	var diagnostics bytes.Buffer
	if err := buildExecutable(repoPath(t, "..", "..", "purr", "manifest_deps_probe.pcy"), output, &diagnostics); err != nil {
		t.Fatalf("building dependency manifest probe with Go pipeline: %v\n%s", err, diagnostics.String())
	}
	if warnings := strings.TrimSpace(diagnostics.String()); warnings != "" {
		t.Fatalf("C diagnostics while building dependency manifest probe:\n%s", warnings)
	}
	return output
}

func buildManifestDepsProbeWithPercy(t *testing.T, stage1 string) string {
	t.Helper()
	output := filepath.Join(t.TempDir(), "manifest_deps_probe_percy")
	result := runExternal(t, wrapperPath(t), []string{
		"build", repoPath(t, "..", "..", "purr", "manifest_deps_probe.pcy"), "-o", output,
	}, repoPath(t, "..", ".."), wrapperEnvironment(stage1, t))
	if result.status != 0 || result.stderr != "" {
		t.Fatalf("building dependency manifest probe with Percy pipeline: status %d, stderr %q", result.status, result.stderr)
	}
	if _, err := os.Stat(output); err != nil {
		t.Fatalf("Percy-pipeline dependency probe was not produced: %v", err)
	}
	return output
}

func manifestDepsExpected(text string) string {
	name, version, dependencies, message := oracleParseFullManifest([]byte(text))
	if message != "" {
		return "error " + message
	}
	var builder strings.Builder
	fmt.Fprintf(&builder, "ok %s %s %d\n", name, version, len(dependencies))
	for _, dependency := range dependencies {
		fmt.Fprintf(&builder, "dep %s %s\n", dependency.name, dependency.version)
	}
	return builder.String()
}

func renderDepsProbe(result programResult) string {
	if result.status != 0 {
		return "error " + strings.TrimSuffix(result.stderr, "\n")
	}
	return result.stdout
}

func runDepsProbe(t *testing.T, executable, text string) string {
	t.Helper()
	directory := t.TempDir()
	path := filepath.Join(directory, "purr.toml")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatalf("writing dependency manifest: %v", err)
	}
	return renderDepsProbe(runExternal(t, executable, []string{path}, directory, nil))
}

var manifestDependencyCases = []struct {
	name string
	text string
}{
	{"two dependencies", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n\n[dependencies]\nserde = \"1.2.3\"\nutility = \"0.1.0\"\n"},
	{"empty dependencies", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\n"},
	{"ordering", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nzeta = \"9.9.9\"\nalpha = \"1.0.0\"\nmid = \"2.0.0\"\n"},
	{"comments and blanks", "# head\n[package]\nname = \"demo\"\nversion = \"1.0.0\"\n\n[dependencies] # deps\n# a comment\nserde = \"1.2.3\" # trailing\n\nutil = \"0.1.0\"\n"},
	{"crlf", "[package]\r\nname = \"demo\"\r\nversion = \"1.0.0\"\r\n[dependencies]\r\nserde = \"1.2.3\"\r\n"},
	{"no final newline", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde = \"1.2.3\""},
	{"dependencies without package", "[dependencies]\nserde = \"1.2.3\"\n"},
	{"dependencies before package", "[dependencies]\n[package]\nname = \"demo\"\nversion = \"1.0.0\"\n"},
	{"duplicate dependencies table", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\n[dependencies]\n"},
	{"duplicate dependency", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde = \"1.2.3\"\nserde = \"1.2.4\"\n"},
	{"invalid dependency name upper", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nSerde = \"1.2.3\"\n"},
	{"invalid dependency name dot", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nser.de = \"1.2.3\"\n"},
	{"invalid dependency name end hyphen", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde- = \"1.2.3\"\n"},
	{"invalid dependency version", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde = \"1.2\"\n"},
	{"dependency key in package", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\nserde = \"1.2.3\"\n"},
	{"package key in dependencies", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nname = \"1.2.3\"\nversion = \"2.0.0\"\n"},
	{"caret range", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde = \"^1.2.3\"\n"},
	{"tilde range", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde = \"~1.2.3\"\n"},
	{"comparator range", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde = \">=1.2.3 <2.0.0\"\n"},
	{"wildcard range", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde = \"*\"\n"},
	{"equals range", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde = \"=1.2.3\"\n"},
	{"empty range", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde = \"\"\n"},
	{"bare caret", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde = \"^\"\n"},
	{"mixed wildcard", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde = \"* <2.0.0\"\n"},
	{"missing comparator version", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde = \">=\"\n"},
	{"package after dependencies", "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde = \"1.2.3\"\n[package]\n"},
	{"missing version after dependencies", "[package]\nname = \"demo\"\n[dependencies]\nserde = \"1.2.3\"\n"},
}

func TestManifestDependenciesPinned(t *testing.T) {
	t.Parallel()
	requireToolchain(t)
	stage1 := buildStage1(t)
	goProbe := buildManifestDepsProbeWithGo(t)
	percyProbe := buildManifestDepsProbeWithPercy(t, stage1)

	for _, testCase := range manifestDependencyCases {
		expected := manifestDepsExpected(testCase.text)
		if got := runDepsProbe(t, goProbe, testCase.text); got != expected {
			t.Errorf("%s Go: got %q, want %q", testCase.name, got, expected)
		}
		if got := runDepsProbe(t, percyProbe, testCase.text); got != expected {
			t.Errorf("%s Percy: got %q, want %q", testCase.name, got, expected)
		}
	}
}

func randomDependencyName(random *rand.Rand) string {
	name := randomManifestName(random)
	if name == "name" || name == "version" {
		name += "x"
	}
	return name
}

func randomValidDependencyManifest(random *rand.Rand) string {
	var builder strings.Builder
	builder.WriteString(randomValidManifest(random))
	if random.Intn(2) == 0 {
		builder.WriteString("# dependency comment\n")
	}
	builder.WriteString("[dependencies]")
	if random.Intn(2) == 0 {
		builder.WriteString(" # table comment")
	}
	builder.WriteString("\n")
	seen := map[string]bool{}
	count := random.Intn(5)
	for index := 0; index < count; index++ {
		name := randomDependencyName(random)
		if seen[name] {
			continue
		}
		seen[name] = true
		if random.Intn(3) == 0 {
			builder.WriteString("# dependency comment\n")
		}
		builder.WriteString(name)
		builder.WriteString(" = \"")
		builder.WriteString(randomManifestVersion(random))
		builder.WriteByte('"')
		if random.Intn(2) == 0 {
			builder.WriteString(" # value comment")
		}
		builder.WriteByte('\n')
	}
	return builder.String()
}

func TestManifestDependenciesRandomizedBothPipelines(t *testing.T) {
	t.Parallel()
	requireToolchain(t)
	stage1 := buildStage1(t)
	goProbe := buildManifestDepsProbeWithGo(t)
	percyProbe := buildManifestDepsProbeWithPercy(t, stage1)
	directory := t.TempDir()
	path := filepath.Join(directory, "purr.toml")
	random := rand.New(rand.NewSource(20261203))
	for index := 0; index < 3000; index++ {
		source := randomValidDependencyManifest(random)
		mutations := random.Intn(4)
		for mutation := 0; mutation < mutations; mutation++ {
			source = mutateManifest(random, source)
		}
		expected := manifestDepsExpected(source)
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatalf("writing randomized dependency manifest: %v", err)
		}
		for pipeline, executable := range map[string]string{"Go": goProbe, "Percy": percyProbe} {
			result := runExternal(t, executable, []string{path}, directory, nil)
			got := renderDepsProbe(result)
			if got != expected {
				t.Fatalf("random %d %s: input %q\nprobe %q\noracle %q", index, pipeline, source, got, expected)
			}
		}
	}
}

// TestManifestOldProbeAcceptsDependencies verifies that the original
// parse_manifest caller keeps accepting manifests that contain dependencies,
// so build/new do not need to change in this slice.
func TestManifestOldProbeAcceptsDependencies(t *testing.T) {
	t.Parallel()
	requireToolchain(t)
	stage1 := buildStage1(t)
	goProbe := buildManifestProbeWithGo(t)
	percyProbe := buildManifestProbeWithPercy(t, stage1)
	text := "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\nserde = \"1.2.3\"\n"
	for pipeline, executable := range map[string]string{"Go": goProbe, "Percy": percyProbe} {
		stdout, stderr, status := runManifestProbe(t, executable, text)
		if stdout != "ok demo 1.0.0\n" || stderr != "" || status != 0 {
			t.Errorf("%s: got stdout %q, stderr %q, status %d", pipeline, stdout, stderr, status)
		}
	}
}
