package main

// Differential tests for std/crypto: HMAC-SHA256, HKDF-SHA256, constant-time
// comparison, and hex helpers against a Go oracle, through both pipelines.

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func oracleHMAC(key, message []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(message)
	return mac.Sum(nil)
}

func oracleHKDF(ikm, salt, info []byte, size int) []byte {
	if len(salt) == 0 {
		salt = make([]byte, 32)
	}
	prk := oracleHMAC(salt, ikm)
	output := []byte{}
	previous := []byte{}
	for counter := byte(1); len(output) < size; counter++ {
		input := append(append(append([]byte{}, previous...), info...), counter)
		previous = oracleHMAC(prk, input)
		output = append(output, previous...)
	}
	return output[:size]
}

type cryptoCase struct {
	call     string
	expected string
}

func hmacCase(key, message []byte) cryptoCase {
	return cryptoCase{
		call: fmt.Sprintf("crypto_hex(hmac_sha256(crypto_from_hex(\"%s\"), crypto_from_hex(\"%s\")))",
			hex.EncodeToString(key), hex.EncodeToString(message)),
		expected: hex.EncodeToString(oracleHMAC(key, message)),
	}
}

func hkdfCase(ikm, salt, info []byte, size int) cryptoCase {
	return cryptoCase{
		call: fmt.Sprintf("crypto_hex(hkdf_sha256(crypto_from_hex(\"%s\"), crypto_from_hex(\"%s\"), crypto_from_hex(\"%s\"), %d))",
			hex.EncodeToString(ikm), hex.EncodeToString(salt), hex.EncodeToString(info), size),
		expected: hex.EncodeToString(oracleHKDF(ikm, salt, info, size)),
	}
}

func buildCryptoCases() []cryptoCase {
	random := rand.New(rand.NewSource(20261204))
	randomBytes := func(size int) []byte {
		value := make([]byte, size)
		for index := range value {
			value[index] = byte(random.Intn(256))
		}
		return value
	}

	cases := []cryptoCase{
		hmacCase(bytesOf(0x0b, 20), []byte("Hi There")),
		hmacCase([]byte("Jefe"), []byte("what do ya want for nothing?")),
		hmacCase(bytesOf(0xaa, 131), []byte("Test Using Larger Than Block-Size Key - Hash Key First")),
		hmacCase(bytesOf(0xaa, 131), []byte("This is a test using a larger than block-size key and a larger than block-size data. The key needs to be hashed before being used by the HMAC algorithm.")),
		hmacCase([]byte{}, []byte{}),
	}
	for index := 0; index < 4; index++ {
		cases = append(cases, hmacCase(randomBytes(1+random.Intn(120)), randomBytes(random.Intn(200))))
	}

	// RFC 5869 test vectors.
	rfcIkm := bytesOf(0x0b, 22)
	rfcSalt, _ := hex.DecodeString("000102030405060708090a0b0c")
	rfcInfo, _ := hex.DecodeString("f0f1f2f3f4f5f6f7f8f9")
	cases = append(cases, hkdfCase(rfcIkm, rfcSalt, rfcInfo, 42))

	longIkm := make([]byte, 80)
	for index := range longIkm {
		longIkm[index] = byte(index)
	}
	longSalt := make([]byte, 80)
	for index := range longSalt {
		longSalt[index] = byte(0x60 + index)
	}
	longInfo := make([]byte, 80)
	for index := range longInfo {
		longInfo[index] = byte(0xb0 + index)
	}
	cases = append(cases, hkdfCase(longIkm, longSalt, longInfo, 82))
	cases = append(cases, hkdfCase(rfcIkm, nil, nil, 42))

	for _, size := range []int{1, 31, 32, 33, 64, 100} {
		cases = append(cases, hkdfCase(randomBytes(16+random.Intn(64)), randomBytes(random.Intn(40)),
			randomBytes(random.Intn(40)), size))
	}
	return cases
}

func bytesOf(value byte, count int) []byte {
	result := make([]byte, count)
	for index := range result {
		result[index] = value
	}
	return result
}

func TestPercyCryptoBothPipelines(t *testing.T) {
	requireToolchain(t)
	t.Setenv("PERCY_STD_ROOT", repoPath(t, "..", "..", "std"))

	cases := buildCryptoCases()
	program := "import \"std/crypto.pcy\";\n\nfn main() {\n"
	expectedLines := make([]string, 0, len(cases)+3)
	for _, testCase := range cases {
		program += "    print(" + testCase.call + ");\n"
		expectedLines = append(expectedLines, testCase.expected)
	}
	program += "    if (constant_time_equal(crypto_from_hex(\"00ff10\"), crypto_from_hex(\"00ff10\"))) {\n" +
		"        print(\"equal\");\n    } else {\n        print(\"different\");\n    }\n" +
		"    if (constant_time_equal(crypto_from_hex(\"00ff10\"), crypto_from_hex(\"00ff11\"))) {\n" +
		"        print(\"equal\");\n    } else {\n        print(\"different\");\n    }\n" +
		"    if (constant_time_equal(crypto_from_hex(\"00ff10\"), crypto_from_hex(\"00ff\"))) {\n" +
		"        print(\"equal\");\n    } else {\n        print(\"different\");\n    }\n" +
		"    print(length(crypto_from_hex(\"zz\")));\n" +
		"    print(length(crypto_from_hex(\"abc\")));\n" +
		"    print(length(hkdf_sha256(crypto_from_hex(\"0b\"), crypto_from_hex(\"\"), crypto_from_hex(\"\"), 0)));\n" +
		"    print(length(hkdf_sha256(crypto_from_hex(\"0b\"), crypto_from_hex(\"\"), crypto_from_hex(\"\"), 8161)));\n" +
		"}\n"
	expectedLines = append(expectedLines, "equal", "different", "different", "0", "0", "0", "0")
	expected := strings.Join(expectedLines, "\n") + "\n"

	directory := t.TempDir()
	sourcePath := filepath.Join(directory, "crypto.pcy")
	if err := os.WriteFile(sourcePath, []byte(program), 0o644); err != nil {
		t.Fatalf("writing crypto probe: %v", err)
	}

	cExecutable := filepath.Join(directory, "crypto-c")
	if err := buildExecutable(sourcePath, cExecutable, os.Stderr); err != nil {
		t.Fatalf("C pipeline build: %v", err)
	}
	cRun := runExternal(t, cExecutable, nil, directory, nil)
	if cRun.status != 0 || cRun.stderr != "" || cRun.stdout != expected {
		t.Fatalf("C pipeline: status %d, stderr %q\nstdout:\n%s\nexpected:\n%s",
			cRun.status, cRun.stderr, cRun.stdout, expected)
	}

	native := nativeSeedToolchain(t)
	nativeExecutable := filepath.Join(directory, "crypto-native")
	built := runExternal(t, native, []string{"build", "--native", sourcePath, "-o", nativeExecutable}, directory, nil)
	if built.status != 0 || built.stderr != "" {
		t.Fatalf("native build: status %d, stdout %q, stderr %q", built.status, built.stdout, built.stderr)
	}
	nativeRun := runExternal(t, nativeExecutable, nil, directory, nil)
	if nativeRun.status != 0 || nativeRun.stderr != "" || nativeRun.stdout != expected {
		t.Fatalf("native pipeline: status %d, stderr %q\nstdout:\n%s\nexpected:\n%s",
			nativeRun.status, nativeRun.stderr, nativeRun.stdout, expected)
	}
}
