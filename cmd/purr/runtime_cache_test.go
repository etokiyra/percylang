package main

import (
	"os"
	"path/filepath"
	"testing"

	"percy/runtime"
)

// TestRuntimeObjectCache checks the content-addressed runtime cache: a repeat
// lookup is a hit, different flags miss, and PURR_RUNTIME_CACHE=off falls back
// to the inline runtime.c path.
func TestRuntimeObjectCache(t *testing.T) {
	requireToolchain(t)

	compiler, err := discoverCompiler()
	if err != nil {
		t.Fatalf("discovering the C compiler: %v", err)
	}
	compileFlags, _ := gcBuildFlags()

	cacheDirectory := t.TempDir()
	buildDirectory := t.TempDir()
	t.Setenv("PURR_RUNTIME_CACHE", cacheDirectory)

	first, cleanupFirst, err := runtimeObjectFor(compiler, compileFlags, buildDirectory)
	if err != nil {
		t.Fatalf("caching the runtime object: %v", err)
	}
	defer cleanupFirst()
	if filepath.Dir(first.path) != cacheDirectory {
		t.Fatalf("runtime object path %q is not in the cache %q", first.path, cacheDirectory)
	}
	if information, err := os.Stat(first.path); err != nil || information.Size() == 0 {
		t.Fatalf("cached runtime object %q is missing or empty: %v", first.path, err)
	}

	second, cleanupSecond, err := runtimeObjectFor(compiler, compileFlags, buildDirectory)
	if err != nil {
		t.Fatalf("reading the cached runtime object: %v", err)
	}
	defer cleanupSecond()
	if second.path != first.path {
		t.Fatalf("second lookup returned %q, want the cached %q", second.path, first.path)
	}

	differentFlags := append(append([]string{}, compileFlags...), "-fno-omit-frame-pointer")
	third, cleanupThird, err := runtimeObjectFor(compiler, differentFlags, buildDirectory)
	if err != nil {
		t.Fatalf("caching a runtime object with different flags: %v", err)
	}
	defer cleanupThird()
	if third.path == first.path {
		t.Fatalf("different compile flags reused the same runtime object %q", first.path)
	}

	t.Setenv("PURR_RUNTIME_CACHE", "off")
	inline, cleanupInline, err := runtimeObjectFor(compiler, compileFlags, buildDirectory)
	if err != nil {
		t.Fatalf("building the runtime inline: %v", err)
	}
	defer cleanupInline()
	want := filepath.Join(buildDirectory, runtime.SourceFileName)
	if inline.path != want {
		t.Fatalf("disabled cache returned %q, want %q", inline.path, want)
	}
}
