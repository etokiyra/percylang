package main

// Differential tests for std/bigint modular exponentiation against math/big.

import (
	"encoding/hex"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type modexpCase struct {
	base     []byte
	exponent []byte
	modulus  []byte
	size     int
}

func oracleModexp(testCase modexpCase) []byte {
	base := new(big.Int).SetBytes(testCase.base)
	exponent := new(big.Int).SetBytes(testCase.exponent)
	modulus := new(big.Int).SetBytes(testCase.modulus)
	result := new(big.Int).Exp(base, exponent, modulus)
	output := make([]byte, testCase.size)
	bytes := result.Bytes()
	for index := 0; index < len(bytes); index++ {
		position := testCase.size - len(bytes) + index
		if position >= 0 {
			output[position] = bytes[index]
		}
	}
	return output
}

func buildModexpCases() []modexpCase {
	random := rand.New(rand.NewSource(20261206))
	randomBytes := func(size int) []byte {
		value := make([]byte, size)
		for index := range value {
			value[index] = byte(random.Intn(256))
		}
		return value
	}
	positive := func(size int) []byte {
		value := randomBytes(size)
		value[0] |= 0x80
		return value
	}
	odd := func(size int) []byte {
		value := positive(size)
		value[size-1] |= 1
		return value
	}

	cases := []modexpCase{
		{[]byte{2}, []byte{10}, []byte{231}, 1},
		{[]byte{3}, []byte{0}, []byte{7}, 1},
		{[]byte{0}, []byte{5}, []byte{11}, 1},
	}
	for _, size := range []int{1, 2, 3, 4, 8, 16, 32, 64, 128, 256} {
		modulus := odd(size)
		base := randomBytes(size)
		base[0] &= 0x7f
		if len(modulus) > 0 && len(base) > 0 && big.NewInt(0).SetBytes(base).Cmp(big.NewInt(0).SetBytes(modulus)) >= 0 {
			base[0] = 0
		}
		exponent := []byte{1, 0, 1} // 65537
		cases = append(cases, modexpCase{base, exponent, modulus, size})
		cases = append(cases, modexpCase{randomBytes(size / 2), positive(3), modulus, size})
	}
	return cases
}

func TestPercyBigIntBothPipelines(t *testing.T) {
	requireToolchain(t)
	t.Setenv("PERCY_STD_ROOT", repoPath(t, "..", "..", "std"))

	cases := buildModexpCases()
	program := "import \"std/bigint.pcy\";\nimport \"std/crypto.pcy\";\n\nfn main() {\n"
	expected := make([]string, 0, len(cases))
	for _, testCase := range cases {
		program += "    print(crypto_hex(big_modexp_bytes(crypto_from_hex(\"" +
			hex.EncodeToString(testCase.base) + "\"), crypto_from_hex(\"" +
			hex.EncodeToString(testCase.exponent) + "\"), crypto_from_hex(\"" +
			hex.EncodeToString(testCase.modulus) + "\"), " + decimalInt(testCase.size) + ")));\n"
		expected = append(expected, hex.EncodeToString(oracleModexp(testCase)))
	}
	program += "}\n"

	want := strings.Join(expected, "\n") + "\n"
	directory := t.TempDir()
	sourcePath := filepath.Join(directory, "bigint.pcy")
	if err := os.WriteFile(sourcePath, []byte(program), 0o644); err != nil {
		t.Fatalf("writing bigint probe: %v", err)
	}

	cExecutable := filepath.Join(directory, "bigint-c")
	if err := buildExecutable(sourcePath, cExecutable, os.Stderr); err != nil {
		t.Fatalf("C pipeline build: %v", err)
	}
	cRun := runExternal(t, cExecutable, nil, directory, nil)
	if cRun.status != 0 || cRun.stderr != "" || cRun.stdout != want {
		t.Fatalf("C pipeline: status %d, stderr %q\nstdout:\n%s\nexpected:\n%s",
			cRun.status, cRun.stderr, cRun.stdout, want)
	}

	native := nativeSeedToolchain(t)
	nativeExecutable := filepath.Join(directory, "bigint-native")
	built := runExternal(t, native, []string{"build", "--native", sourcePath, "-o", nativeExecutable}, directory, nil)
	if built.status != 0 || built.stderr != "" {
		t.Fatalf("native build: status %d, stdout %q, stderr %q", built.status, built.stdout, built.stderr)
	}
	nativeRun := runExternal(t, nativeExecutable, nil, directory, nil)
	if nativeRun.status != 0 || nativeRun.stderr != "" || nativeRun.stdout != want {
		t.Fatalf("native pipeline: status %d, stderr %q\nstdout:\n%s\nexpected:\n%s",
			nativeRun.status, nativeRun.stderr, nativeRun.stdout, want)
	}
}

func decimalInt(value int) string {
	if value == 0 {
		return "0"
	}
	digits := "0123456789"
	result := ""
	for value > 0 {
		result = string(digits[value%10]) + result
		value /= 10
	}
	return result
}
