package main

// Differential tests for ChaCha20-Poly1305 in std/crypto against an
// independent Go oracle plus the RFC 8439 AEAD vector, through both pipelines.

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func chachaRotl(value uint32, count uint) uint32 {
	return value<<count | value>>(32-count)
}

func chachaQuarterRound(state *[16]uint32, a, b, c, d int) {
	state[a] += state[b]
	state[d] = chachaRotl(state[d]^state[a], 16)
	state[c] += state[d]
	state[b] = chachaRotl(state[b]^state[c], 12)
	state[a] += state[b]
	state[d] = chachaRotl(state[d]^state[a], 8)
	state[c] += state[d]
	state[b] = chachaRotl(state[b]^state[c], 7)
}

func chachaBlock(key []byte, counter uint32, nonce []byte) []byte {
	var state [16]uint32
	state[0] = 0x61707865
	state[1] = 0x3320646e
	state[2] = 0x79622d32
	state[3] = 0x6b206574
	for index := 0; index < 8; index++ {
		state[4+index] = binary.LittleEndian.Uint32(key[index*4:])
	}
	state[12] = counter
	state[13] = binary.LittleEndian.Uint32(nonce[0:])
	state[14] = binary.LittleEndian.Uint32(nonce[4:])
	state[15] = binary.LittleEndian.Uint32(nonce[8:])

	working := state
	for round := 0; round < 10; round++ {
		chachaQuarterRound(&working, 0, 4, 8, 12)
		chachaQuarterRound(&working, 1, 5, 9, 13)
		chachaQuarterRound(&working, 2, 6, 10, 14)
		chachaQuarterRound(&working, 3, 7, 11, 15)
		chachaQuarterRound(&working, 0, 5, 10, 15)
		chachaQuarterRound(&working, 1, 6, 11, 12)
		chachaQuarterRound(&working, 2, 7, 8, 13)
		chachaQuarterRound(&working, 3, 4, 9, 14)
	}
	output := make([]byte, 64)
	for index := 0; index < 16; index++ {
		binary.LittleEndian.PutUint32(output[index*4:], working[index]+state[index])
	}
	return output
}

func oracleChaChaXOR(key, nonce []byte, counter uint32, input []byte) []byte {
	output := make([]byte, len(input))
	for offset := 0; offset < len(input); offset += 64 {
		block := chachaBlock(key, counter+uint32(offset/64), nonce)
		for index := 0; index < 64 && offset+index < len(input); index++ {
			output[offset+index] = input[offset+index] ^ block[index]
		}
	}
	return output
}

func littleInt(data []byte) *big.Int {
	reversed := make([]byte, len(data))
	for index := range data {
		reversed[len(data)-1-index] = data[index]
	}
	return new(big.Int).SetBytes(reversed)
}

func oraclePoly1305(key, message []byte) []byte {
	rBytes := append([]byte{}, key[0:16]...)
	rBytes[3] &= 15
	rBytes[7] &= 15
	rBytes[11] &= 15
	rBytes[15] &= 15
	rBytes[4] &= 252
	rBytes[8] &= 252
	rBytes[12] &= 252
	r := littleInt(rBytes)
	s := littleInt(key[16:32])
	modulus := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 130), big.NewInt(5))
	accumulator := new(big.Int)
	for offset := 0; offset < len(message); offset += 16 {
		end := offset + 16
		if end > len(message) {
			end = len(message)
		}
		block := littleInt(message[offset:end])
		block.Add(block, new(big.Int).Lsh(big.NewInt(1), uint(8*(end-offset))))
		accumulator.Add(accumulator, block)
		accumulator.Mul(accumulator, r)
		accumulator.Mod(accumulator, modulus)
	}
	accumulator.Add(accumulator, s)
	mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 128), big.NewInt(1))
	accumulator.And(accumulator, mask)
	bigEndian := accumulator.Bytes()
	tag := make([]byte, 16)
	for index := 0; index < len(bigEndian); index++ {
		tag[index] = bigEndian[len(bigEndian)-1-index]
	}
	return tag
}

func aeadMACData(aad, ciphertext []byte) []byte {
	paddedAAD := (len(aad) + 15) / 16 * 16
	paddedCiphertext := (len(ciphertext) + 15) / 16 * 16
	data := make([]byte, paddedAAD+paddedCiphertext+16)
	copy(data, aad)
	copy(data[paddedAAD:], ciphertext)
	binary.LittleEndian.PutUint64(data[paddedAAD+paddedCiphertext:], uint64(len(aad)))
	binary.LittleEndian.PutUint64(data[paddedAAD+paddedCiphertext+8:], uint64(len(ciphertext)))
	return data
}

func oracleAEADEncrypt(key, nonce, aad, plaintext []byte) []byte {
	block := chachaBlock(key, 0, nonce)
	ciphertext := oracleChaChaXOR(key, nonce, 1, plaintext)
	tag := oraclePoly1305(block[0:32], aeadMACData(aad, ciphertext))
	return append(ciphertext, tag...)
}

type aeadCase struct {
	key        []byte
	nonce      []byte
	aad        []byte
	plaintext  []byte
	ciphertext []byte
}

func buildAEADCases() []aeadCase {
	random := rand.New(rand.NewSource(20261205))
	randomBytes := func(size int) []byte {
		value := make([]byte, size)
		for index := range value {
			value[index] = byte(random.Intn(256))
		}
		return value
	}

	rfcKey, _ := hex.DecodeString("808182838485868788898a8b8c8d8e8f909192939495969798999a9b9c9d9e9f")
	rfcNonce, _ := hex.DecodeString("070000004041424344454647")
	rfcAAD, _ := hex.DecodeString("50515253c0c1c2c3c4c5c6c7")
	rfcPlaintext := []byte("Ladies and Gentlemen of the class of '99: If I could offer you only one tip for the future, sunscreen would be it.")

	cases := []aeadCase{{
		key:       rfcKey,
		nonce:     rfcNonce,
		aad:       rfcAAD,
		plaintext: rfcPlaintext,
	}}
	for _, size := range []int{0, 1, 15, 16, 17, 31, 32, 63, 64, 65, 255, 1024} {
		testCase := aeadCase{
			key:       randomBytes(32),
			nonce:     randomBytes(12),
			aad:       randomBytes(random.Intn(48)),
			plaintext: randomBytes(size),
		}
		cases = append(cases, testCase)
	}
	for index := range cases {
		cases[index].ciphertext = oracleAEADEncrypt(cases[index].key, cases[index].nonce,
			cases[index].aad, cases[index].plaintext)
	}
	return cases
}

func hexCall(function string, parts ...[]byte) string {
	arguments := make([]string, 0, len(parts)+1)
	for _, part := range parts {
		arguments = append(arguments, "crypto_from_hex(\""+hex.EncodeToString(part)+"\")")
	}
	return function + "(" + strings.Join(arguments, ", ") + ")"
}

func TestPercyChaCha20Poly1305BothPipelines(t *testing.T) {
	requireToolchain(t)
	t.Setenv("PERCY_STD_ROOT", repoPath(t, "..", "..", "std"))

	cases := buildAEADCases()
	const rfcCiphertext = "d31a8d34648e60db7b86afbc53ef7ec2" +
		"a4aded51296e08fea9e2b5a736ee62d6" +
		"3dbea45e8ca9671282fafb69da92728b" +
		"1a71de0a9e060b2905d6a5b67ecd3b36" +
		"92ddbd7f2d778b8c9803aee328091b58" +
		"fab324e4fad675945585808b4831d7bc" +
		"3ff4def08e4b7a9de576d26586cec64b" +
		"6116" +
		"1ae10b594f09e26a7e902ecbd0600691"
	if got := hex.EncodeToString(cases[0].ciphertext); got != rfcCiphertext {
		t.Fatalf("RFC 8439 oracle mismatch:\n got %s\nwant %s", got, rfcCiphertext)
	}
	program := "import \"std/crypto.pcy\";\n\nfn main() {\n"
	expected := []string{}
	for _, testCase := range cases {
		encrypt := hexCall("chacha20_poly1305_encrypt", testCase.key, testCase.nonce,
			testCase.aad, testCase.plaintext)
		program += "    match (" + encrypt + ") {\n" +
			"        Ok(data) { print(crypto_hex(data)); }\n" +
			"        Failed(message) { print(\"failed\", message); }\n" +
			"    }\n"
		expected = append(expected, hex.EncodeToString(testCase.ciphertext))

		decrypt := hexCall("chacha20_poly1305_decrypt", testCase.key, testCase.nonce,
			testCase.aad, testCase.ciphertext)
		program += "    match (" + decrypt + ") {\n" +
			"        Ok(data) { print(crypto_hex(data)); }\n" +
			"        Failed(message) { print(\"failed\", message); }\n" +
			"    }\n"
		expected = append(expected, hex.EncodeToString(testCase.plaintext))

		tampered := append([]byte{}, testCase.ciphertext...)
		tampered[len(tampered)-1] ^= 0x80
		bad := hexCall("chacha20_poly1305_decrypt", testCase.key, testCase.nonce,
			testCase.aad, tampered)
		program += "    match (" + bad + ") {\n" +
			"        Ok(data) { print(\"ok\", crypto_hex(data)); }\n" +
			"        Failed(message) { print(\"failed\", message); }\n" +
			"    }\n"
		expected = append(expected, "failed authentication tag mismatch")
	}

	program += "    match (" + hexCall("chacha20_poly1305_encrypt",
		[]byte{1}, cases[0].nonce, nil, []byte("x")) + ") {\n" +
		"        Ok(data) { print(\"ok\"); }\n" +
		"        Failed(message) { print(\"failed\", message); }\n" +
		"    }\n"
	expected = append(expected, "failed invalid key length")

	program += "    match (" + hexCall("chacha20_poly1305_decrypt",
		cases[0].key, []byte{1}, nil, make([]byte, 16)) + ") {\n" +
		"        Ok(data) { print(\"ok\"); }\n" +
		"        Failed(message) { print(\"failed\", message); }\n" +
		"    }\n"
	expected = append(expected, "failed invalid nonce length")

	program += "    match (" + hexCall("chacha20_poly1305_decrypt",
		cases[0].key, cases[0].nonce, nil, make([]byte, 15)) + ") {\n" +
		"        Ok(data) { print(\"ok\"); }\n" +
		"        Failed(message) { print(\"failed\", message); }\n" +
		"    }\n"
	expected = append(expected, "failed ciphertext is too short")
	program += "}\n"

	want := strings.Join(expected, "\n") + "\n"
	directory := t.TempDir()
	sourcePath := filepath.Join(directory, "aead.pcy")
	if err := os.WriteFile(sourcePath, []byte(program), 0o644); err != nil {
		t.Fatalf("writing AEAD probe: %v", err)
	}

	cExecutable := filepath.Join(directory, "aead-c")
	if err := buildExecutable(sourcePath, cExecutable, os.Stderr); err != nil {
		t.Fatalf("C pipeline build: %v", err)
	}
	cRun := runExternal(t, cExecutable, nil, directory, nil)
	if cRun.status != 0 || cRun.stderr != "" || cRun.stdout != want {
		t.Fatalf("C pipeline: status %d, stderr %q\nstdout:\n%s\nexpected:\n%s",
			cRun.status, cRun.stderr, cRun.stdout, want)
	}

	native := nativeSeedToolchain(t)
	nativeExecutable := filepath.Join(directory, "aead-native")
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

var _ = fmt.Sprintf
