package main

// Direct differential tests for std/ec P-256 verification: random keys,
// signatures, tampered signatures, invalid scalars, off-curve points, and
// unsupported encodings against Go's crypto/ecdsa.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type ecdsaCase struct {
	name     string
	point    []byte
	message  []byte
	r        []byte
	s        []byte
	expected string
}

func buildECDSACases(t *testing.T) []ecdsaCase {
	t.Helper()
	cases := []ecdsaCase{}
	signatures := []struct {
		point   []byte
		message []byte
		r, s    *big.Int
	}{}
	for keyIndex := 0; keyIndex < 4; keyIndex++ {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatalf("generating ECDSA key: %v", err)
		}
		point := elliptic.Marshal(elliptic.P256(), key.X, key.Y)
		for messageIndex := 0; messageIndex < 3; messageIndex++ {
			message := []byte(fmt.Sprintf("ecdsa message %d/%d", keyIndex, messageIndex))
			digest := sha256.Sum256(message)
			r, s, err := ecdsa.Sign(rand.Reader, key, digest[:])
			if err != nil {
				t.Fatalf("signing: %v", err)
			}
			cases = append(cases, ecdsaCase{
				name:     fmt.Sprintf("valid-%d-%d", keyIndex, messageIndex),
				point:    point,
				message:  message,
				r:        r.Bytes(),
				s:        s.Bytes(),
				expected: "true",
			})
			signatures = append(signatures, struct {
				point   []byte
				message []byte
				r, s    *big.Int
			}{point, message, r, s})
		}
	}

	first := signatures[0]
	one := big.NewInt(1)
	wrongMessage := append([]byte{}, first.message...)
	wrongMessage[0] ^= 0x01
	cases = append(cases,
		ecdsaCase{
			name:     "wrong-message",
			point:    first.point,
			message:  wrongMessage,
			r:        first.r.Bytes(),
			s:        first.s.Bytes(),
			expected: "false",
		},
		ecdsaCase{
			name:     "r-plus-one",
			point:    first.point,
			message:  first.message,
			r:        new(big.Int).Add(first.r, one).Bytes(),
			s:        first.s.Bytes(),
			expected: "false",
		},
		ecdsaCase{
			name:     "s-plus-one",
			point:    first.point,
			message:  first.message,
			r:        first.r.Bytes(),
			s:        new(big.Int).Add(first.s, one).Bytes(),
			expected: "false",
		},
		ecdsaCase{
			name:     "zero-r",
			point:    first.point,
			message:  first.message,
			r:        []byte{0},
			s:        first.s.Bytes(),
			expected: "false",
		},
		ecdsaCase{
			name:     "zero-s",
			point:    first.point,
			message:  first.message,
			r:        first.r.Bytes(),
			s:        []byte{0},
			expected: "false",
		},
	)
	// The first valid case's message is replaced with different content while
	// keeping its signature: a visible tamper.
	tampered := append([]byte{}, first.message...)
	tampered[len(tampered)-1] ^= 0x01
	cases = append(cases, ecdsaCase{
		name:     "tampered-message",
		point:    first.point,
		message:  tampered,
		r:        first.r.Bytes(),
		s:        first.s.Bytes(),
		expected: "false",
	})
	// An off-curve point: flip the low bit of Y.
	offCurve := append([]byte{}, first.point...)
	offCurve[len(offCurve)-1] ^= 0x01
	cases = append(cases, ecdsaCase{
		name:     "off-curve",
		point:    offCurve,
		message:  first.message,
		r:        first.r.Bytes(),
		s:        first.s.Bytes(),
		expected: "false",
	})
	return cases
}

func TestPercyECDSABothPipelines(t *testing.T) {
	requireToolchain(t)
	t.Setenv("PERCY_STD_ROOT", repoPath(t, "..", "..", "std"))
	cases := buildECDSACases(t)

	program := "import \"std/ec.pcy\";\nimport \"std/crypto.pcy\";\n\n" +
		"fn check(string name, byte[] point, byte[] message, byte[] r, byte[] s) {\n" +
		"    match (p256_verify(point, message, r, s)) {\n" +
		"        Ok(valid) { print(name, valid); }\n" +
		"        Failed(message_text) { print(name, \"failed\", message_text); }\n" +
		"    }\n" +
		"}\n\nfn main() {\n"
	expected := make([]string, 0, len(cases))
	for _, testCase := range cases {
		program += "    check(\"" + testCase.name + "\", crypto_from_hex(\"" +
			hex.EncodeToString(testCase.point) + "\"), crypto_from_hex(\"" +
			hex.EncodeToString(testCase.message) + "\"), crypto_from_hex(\"" +
			hex.EncodeToString(testCase.r) + "\"), crypto_from_hex(\"" +
			hex.EncodeToString(testCase.s) + "\"));\n"
		expected = append(expected, testCase.name+" "+testCase.expected)
	}
	// The compressed-point case is added separately because it has no scalars.
	compressed := append([]byte{0x02}, cases[0].point[1:33]...)
	program += "    check(\"compressed\", crypto_from_hex(\"" + hex.EncodeToString(compressed) +
		"\"), crypto_from_hex(\"\"), crypto_from_hex(\"01\"), crypto_from_hex(\"01\"));\n"
	expected = append(expected, "compressed failed unsupported public key point encoding")
	program += "}\n"

	want := strings.Join(expected, "\n") + "\n"
	directory := t.TempDir()
	sourcePath := filepath.Join(directory, "ecdsa.pcy")
	if err := os.WriteFile(sourcePath, []byte(program), 0o644); err != nil {
		t.Fatalf("writing ECDSA probe: %v", err)
	}

	cExecutable := filepath.Join(directory, "ecdsa-c")
	if err := buildExecutable(sourcePath, cExecutable, os.Stderr); err != nil {
		t.Fatalf("C pipeline build: %v", err)
	}
	cRun := runExternal(t, cExecutable, nil, directory, nil)
	if cRun.status != 0 || cRun.stderr != "" || cRun.stdout != want {
		t.Fatalf("C pipeline: status %d, stderr %q\nstdout:\n%s\nexpected:\n%s",
			cRun.status, cRun.stderr, cRun.stdout, want)
	}

	native := nativeSeedToolchain(t)
	nativeExecutable := filepath.Join(directory, "ecdsa-native")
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
