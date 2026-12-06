package main

// Differential test for std/format.pcy against strconv and math/big. The probe
// is built through the C pipeline and the native backend, and both must match
// the Go oracle byte for byte.

import (
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func formatPadZeros(text string, width int) string {
	if width <= len(text) {
		return text
	}
	padding := strings.Repeat("0", width-len(text))
	if strings.HasPrefix(text, "-") {
		return "-" + padding + text[1:]
	}
	return padding + text
}

func formatValuesCase(value int64, width int) string {
	return "decimal " + formatPadZeros(strconv.FormatInt(value, 10), width) + "\n" +
		"hex " + formatPadZeros(strconv.FormatUint(uint64(value), 16), width) + "\n" +
		"binary " + formatPadZeros(strconv.FormatUint(uint64(value), 2), width) + "\n"
}

func formatDigits(magnitude *big.Int, base int) string {
	return magnitude.Text(base)
}

func TestStdFormatMatchesGo(t *testing.T) {
	t.Parallel()
	requireToolchain(t)

	random := rand.New(rand.NewSource(0xf0f0a11))
	type valueCase struct {
		value int64
		width int
	}
	valueCases := []valueCase{
		{value: 0, width: 0},
		{value: 0, width: 5},
		{value: 42, width: 0},
		{value: -42, width: 5},
		{value: 9223372036854775807, width: 0},
		{value: -9223372036854775808, width: 0},
		{value: -1, width: 16},
	}
	for index := 0; index < 200; index++ {
		valueCases = append(valueCases, valueCase{
			value: int64(random.Uint64()),
			width: random.Intn(22) - 2,
		})
	}

	type parseCase struct {
		base int
		text string
	}
	parseCases := []parseCase{
		{base: 2, text: "1010"},
		{base: 16, text: "deadbeef"},
		{base: 16, text: "FF"},
		{base: 16, text: "-ff"},
		{base: 36, text: "percy"},
		{base: 10, text: "9223372036854775807"},
		{base: 10, text: "-9223372036854775808"},
	}
	for index := 0; index < 60; index++ {
		base := random.Intn(35) + 2
		value := int64(random.Uint64())
		magnitude := new(big.Int).SetInt64(value)
		negative := magnitude.Sign() < 0
		if negative {
			magnitude.Abs(magnitude)
		}
		text := formatDigits(magnitude, base)
		if negative {
			text = "-" + text
		}
		parseCases = append(parseCases, parseCase{base: base, text: text})
	}

	directory := t.TempDir()
	valuesPath := filepath.Join(directory, "values.txt")
	parsePath := filepath.Join(directory, "parse.txt")
	var valuesInput, valuesExpected, parseInput, parseExpected strings.Builder
	for _, testCase := range valueCases {
		valuesInput.WriteString(strconv.FormatInt(testCase.value, 10) + " " + strconv.Itoa(testCase.width) + "\n")
		valuesExpected.WriteString(formatValuesCase(testCase.value, testCase.width))
	}
	for _, testCase := range parseCases {
		parseInput.WriteString(strconv.Itoa(testCase.base) + " " + testCase.text + "\n")
		parsed, ok := new(big.Int).SetString(testCase.text, testCase.base)
		if !ok {
			t.Fatalf("the oracle cannot parse its own case %q base %d", testCase.text, testCase.base)
		}
		parseExpected.WriteString("ok " + parsed.String() + "\n")
	}
	if err := os.WriteFile(valuesPath, []byte(valuesInput.String()), 0o644); err != nil {
		t.Fatalf("writing the value cases: %v", err)
	}
	if err := os.WriteFile(parsePath, []byte(parseInput.String()), 0o644); err != nil {
		t.Fatalf("writing the parse cases: %v", err)
	}

	sourcePath := repoPath(t, "..", "..", "purr", "format_probe.pcy")
	cProbe := buildPercyProgram(t, "format-probe", sourcePath)
	nativeProbe := buildNativeProbe(t)
	nativeExecutable := filepath.Join(directory, "format-probe-native")
	written := runExternal(t, nativeProbe, []string{"lower", sourcePath, nativeExecutable}, directory, nil)
	if written.status != 0 || written.stderr != "" {
		t.Fatalf("lowering the native probe: status %d, stderr %q", written.status, written.stderr)
	}
	if err := os.Chmod(nativeExecutable, 0o755); err != nil {
		t.Fatalf("chmod the native probe: %v", err)
	}

	check := func(description, mode, inputPath, expected string) {
		t.Helper()
		cResult := runExternal(t, cProbe, []string{mode, inputPath}, directory, nil)
		if cResult.status != 0 || cResult.stderr != "" {
			t.Fatalf("%s C probe: status %d, stderr %q", description, cResult.status, cResult.stderr)
		}
		if cResult.stdout != expected {
			t.Fatalf("%s C pipeline differs from Go:\n%s", description, firstDifference(cResult.stdout, expected))
		}
		nativeResult := runExternal(t, nativeExecutable, []string{mode, inputPath}, directory, []string{"PATH=/nonexistent"})
		if nativeResult.status != 0 || nativeResult.stderr != "" {
			t.Fatalf("%s native probe: status %d, stderr %q", description, nativeResult.status, nativeResult.stderr)
		}
		if nativeResult.stdout != expected {
			t.Fatalf("%s native backend differs from Go:\n%s", description, firstDifference(nativeResult.stdout, expected))
		}
	}

	check("values", "values", valuesPath, valuesExpected.String())
	check("parse", "parse", parsePath, parseExpected.String())
}
