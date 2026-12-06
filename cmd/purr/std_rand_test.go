package main

// Differential test for std/rand.pcy against an independent SplitMix64
// implementation. The probe is built through the C pipeline and the native
// backend, and both must reproduce the Go oracle byte for byte over fixed edge
// cases and generated seeds, bounds, and ranges.

import (
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const splitmixGamma = uint64(0x9E3779B97F4A7C15)

type splitmix64 struct {
	state uint64
}

func (generator *splitmix64) next() int64 {
	generator.state += splitmixGamma
	value := generator.state
	value = (value ^ (value >> 30)) * 0xBF58476D1CE4E5B9
	value = (value ^ (value >> 27)) * 0x94D049BB133111EB
	return int64(value ^ (value >> 31))
}

func (generator *splitmix64) offset(bound int64) int64 {
	threshold := (uint64(math.MaxInt64)%uint64(bound) + 1) % uint64(bound)
	for {
		candidate := uint64(generator.next()) >> 1
		if threshold == 0 || candidate < uint64(math.MaxInt64)-threshold+1 {
			return int64(candidate % uint64(bound))
		}
	}
}

type randCase struct {
	seed  int64
	draws int
	bound int64
	low   int64
	high  int64
}

func randCases() []randCase {
	cases := []randCase{
		{seed: 0, draws: 4, bound: 1, low: 0, high: 0},
		{seed: 0, draws: 3, bound: math.MaxInt64, low: -1, high: 1},
		{seed: -1, draws: 3, bound: 2, low: -1000, high: 1000},
		{seed: math.MinInt64, draws: 2, bound: 1000, low: -1000, high: 1000},
		{seed: math.MaxInt64, draws: 2, bound: 7, low: -5, high: 5},
	}
	random := rand.New(rand.NewSource(0x5a17f00d))
	for index := 0; index < 60; index++ {
		seed := int64(random.Uint64())
		bound := int64(random.Int63n(1000000)) + 1
		low := int64(random.Int63n(2000001)) - 1000000
		span := int64(random.Int63n(1000000))
		cases = append(cases, randCase{
			seed:  seed,
			draws: random.Intn(4) + 1,
			bound: bound,
			low:   low,
			high:  low + span,
		})
	}
	return cases
}

func TestStdRandMatchesSplitMix64(t *testing.T) {
	t.Parallel()
	requireToolchain(t)

	cases := randCases()
	var input strings.Builder
	var expected strings.Builder
	for _, testCase := range cases {
		input.WriteString(strconv.FormatInt(testCase.seed, 10) + " " +
			strconv.Itoa(testCase.draws) + " " +
			strconv.FormatInt(testCase.bound, 10) + " " +
			strconv.FormatInt(testCase.low, 10) + " " +
			strconv.FormatInt(testCase.high, 10) + "\n")
		expected.WriteString("case " +
			strconv.FormatInt(testCase.seed, 10) + " " +
			strconv.Itoa(testCase.draws) + " " +
			strconv.FormatInt(testCase.bound, 10) + " " +
			strconv.FormatInt(testCase.low, 10) + " " +
			strconv.FormatInt(testCase.high, 10) + "\n")

		generator := &splitmix64{state: uint64(testCase.seed)}
		for draw := 0; draw < testCase.draws; draw++ {
			expected.WriteString("next " + strconv.FormatInt(generator.next(), 10) + "\n")
		}
		for draw := 0; draw < testCase.draws; draw++ {
			expected.WriteString("below " + strconv.FormatInt(generator.offset(testCase.bound), 10) + "\n")
		}
		width := testCase.high - testCase.low + 1
		for draw := 0; draw < testCase.draws; draw++ {
			expected.WriteString("between " + strconv.FormatInt(testCase.low+generator.offset(width), 10) + "\n")
		}
	}

	directory := t.TempDir()
	inputPath := filepath.Join(directory, "cases.txt")
	if err := os.WriteFile(inputPath, []byte(input.String()), 0o644); err != nil {
		t.Fatalf("writing the rand cases: %v", err)
	}

	sourcePath := repoPath(t, "..", "..", "purr", "rand_probe.pcy")
	cProbe := buildPercyProgram(t, "rand-probe", sourcePath)
	nativeProbe := buildNativeProbe(t)
	nativeExecutable := filepath.Join(directory, "rand-probe-native")
	written := runExternal(t, nativeProbe, []string{"lower", sourcePath, nativeExecutable}, directory, nil)
	if written.status != 0 || written.stderr != "" {
		t.Fatalf("lowering the native probe: status %d, stderr %q", written.status, written.stderr)
	}
	if err := os.Chmod(nativeExecutable, 0o755); err != nil {
		t.Fatalf("chmod the native probe: %v", err)
	}

	want := expected.String()
	expectedLines := 0
	for _, testCase := range cases {
		expectedLines += 1 + 3*testCase.draws
	}
	if got := strings.Count(want, "\n"); got != expectedLines {
		t.Fatalf("the oracle produced %d lines, want %d", got, expectedLines)
	}
	cResult := runExternal(t, cProbe, []string{inputPath}, directory, nil)
	if cResult.status != 0 || cResult.stderr != "" {
		t.Fatalf("C probe: status %d, stderr %q", cResult.status, cResult.stderr)
	}
	if cResult.stdout != want {
		t.Fatalf("the C pipeline differs from the SplitMix64 oracle:\n%s", firstDifference(cResult.stdout, want))
	}
	nativeResult := runExternal(t, nativeExecutable, []string{inputPath}, directory, []string{"PATH=/nonexistent"})
	if nativeResult.status != 0 || nativeResult.stderr != "" {
		t.Fatalf("native probe: status %d, stderr %q", nativeResult.status, nativeResult.stderr)
	}
	if nativeResult.stdout != want {
		t.Fatalf("the native backend differs from the SplitMix64 oracle:\n%s", firstDifference(nativeResult.stdout, want))
	}
}
