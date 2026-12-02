// Compiling the embedded Percy runtime is the most expensive part of a native
// build: it is about 1,600 lines of C, and every generated program links
// against the same object. This file caches that object, keyed by the runtime
// bytes, the C compiler, and the compile flags.
//
// Entries are content-addressed and published with an atomic rename, so
// concurrent test binaries and concurrent compiler invocations can share the
// cache safely. The cache never contains generated code: changing codegen or
// the input program cannot produce a stale hit.
//
// Set PURR_RUNTIME_CACHE=off to disable the cache, or set it to a directory to
// relocate it. When caching is disabled or unavailable, the runtime is written
// next to the generated C and compiled inline, exactly as before.

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"percy/runtime"
)

const runtimeCacheVersion = "v1"

// runtimeObject is the C runtime input for a build: either a compiled object
// from the cache, or runtime.c when caching is disabled. Warnings are persisted
// next to cached objects so diagnostics are identical on cache hits.
type runtimeObject struct {
	path     string
	warnings string
}

// runtimeObjectLocks serializes cache misses for the same key inside one
// process. Cross-process races are handled by the atomic rename.
var runtimeObjectLocks sync.Map

// runtimeObjectFor returns the runtime input for a build. buildDirectory is
// only used for the uncached fallback, where runtime.c is written there so the
// caller can compile it inline with the generated program.
func runtimeObjectFor(compiler, compileFlags []string, buildDirectory string) (runtimeObject, func(), error) {
	inline := func() (runtimeObject, func(), error) {
		path := filepath.Join(buildDirectory, runtime.SourceFileName)
		if err := os.WriteFile(path, []byte(runtime.Source()), 0o644); err != nil {
			return runtimeObject{}, func() {}, err
		}
		return runtimeObject{path: path}, func() {}, nil
	}

	directory := runtimeCacheDirectory()
	if directory == "" {
		return inline()
	}

	key := runtimeObjectKey(compiler, compileFlags)
	lockValue, _ := runtimeObjectLocks.LoadOrStore(key, &sync.Mutex{})
	lock := lockValue.(*sync.Mutex)
	lock.Lock()
	defer lock.Unlock()

	entry := filepath.Join(directory, "runtime-"+key+".o")
	if information, err := os.Stat(entry); err == nil && information.Size() > 0 {
		return runtimeObject{path: entry, warnings: readRuntimeWarnings(entry)}, func() {}, nil
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return inline()
	}

	temporary, err := os.CreateTemp(directory, ".runtime-*.o")
	if err != nil {
		return inline()
	}
	temporaryPath := temporary.Name()
	_ = temporary.Close()

	warnings, err := compileRuntimeObject(compiler, compileFlags, temporaryPath)
	if err != nil {
		_ = os.Remove(temporaryPath)
		return runtimeObject{}, func() {}, err
	}
	if err := os.Chmod(temporaryPath, 0o644); err != nil {
		_ = os.Remove(temporaryPath)
		return inline()
	}
	if err := os.Rename(temporaryPath, entry); err != nil {
		_ = os.Remove(temporaryPath)
		if information, statErr := os.Stat(entry); statErr == nil && information.Size() > 0 {
			return runtimeObject{path: entry, warnings: readRuntimeWarnings(entry)}, func() {}, nil
		}
		return inline()
	}
	writeRuntimeWarnings(entry, warnings)
	return runtimeObject{path: entry, warnings: warnings}, func() {}, nil
}

// compileRuntimeObject writes the embedded runtime to a temporary directory and
// compiles it to destination. It returns any compiler output.
func compileRuntimeObject(compiler, compileFlags []string, destination string) (string, error) {
	directory, err := os.MkdirTemp("", "purr-runtime-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(directory)

	if err := os.WriteFile(filepath.Join(directory, runtime.SourceFileName), []byte(runtime.Source()), 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(directory, runtime.HeaderFileName), []byte(runtime.HeaderSource()), 0o644); err != nil {
		return "", err
	}
	absoluteDestination, err := filepath.Abs(destination)
	if err != nil {
		return "", err
	}

	arguments := append([]string{}, compiler[1:]...)
	arguments = append(arguments, "-std=c11", "-Wall", "-Wextra")
	arguments = append(arguments, compileFlags...)
	arguments = append(arguments, "-c", runtime.SourceFileName, "-o", absoluteDestination)

	command := exec.Command(compiler[0], arguments...)
	command.Dir = directory
	var output strings.Builder
	command.Stdout = &output
	command.Stderr = &output
	if err := command.Run(); err != nil {
		return "", &compileError{
			message: fmt.Sprintf("C compilation of the runtime failed: %v", err),
			output:  output.String(),
		}
	}
	return output.String(), nil
}

// runtimeObjectKey is a content key for the runtime object. It includes the
// compiler identity (path, size, and modification time) so a compiler upgrade
// invalidates old entries.
func runtimeObjectKey(compiler, compileFlags []string) string {
	hasher := sha256.New()
	fmt.Fprintf(hasher, "%s\n", runtimeCacheVersion)
	fmt.Fprintf(hasher, "compiler=%q\n", compiler)
	if information, err := os.Stat(compiler[0]); err == nil {
		fmt.Fprintf(hasher, "compiler-id=%d:%d\n", information.Size(), information.ModTime().UnixNano())
	}
	fmt.Fprintf(hasher, "flags=%q\n", compileFlags)
	hasher.Write([]byte("std=c11 -Wall -Wextra\n"))
	hasher.Write([]byte(runtime.Source()))
	hasher.Write([]byte{0})
	hasher.Write([]byte(runtime.HeaderSource()))
	return hex.EncodeToString(hasher.Sum(nil))
}

// runtimeCacheDirectory returns the cache directory, or "" to disable caching.
func runtimeCacheDirectory() string {
	if configured := strings.TrimSpace(os.Getenv("PURR_RUNTIME_CACHE")); configured != "" {
		if configured == "off" {
			return ""
		}
		// The object path is passed to a compiler whose working directory is
		// the build directory, so the cache path must be absolute.
		absolute, err := filepath.Abs(configured)
		if err != nil {
			return ""
		}
		return absolute
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "percy-runtime")
}

func readRuntimeWarnings(objectPath string) string {
	data, err := os.ReadFile(objectPath + ".warnings")
	if err != nil {
		return ""
	}
	return string(data)
}

func writeRuntimeWarnings(objectPath, warnings string) {
	if strings.TrimSpace(warnings) == "" {
		_ = os.Remove(objectPath + ".warnings")
		return
	}
	_ = os.WriteFile(objectPath+".warnings", []byte(warnings), 0o644)
}

// combineDiagnostics joins two compiler outputs without introducing blank
// separators when one side is empty.
func combineDiagnostics(first, second string) string {
	first = strings.TrimSpace(first)
	second = strings.TrimSpace(second)
	switch {
	case first == "":
		return second
	case second == "":
		return first
	default:
		return first + "\n" + second
	}
}
