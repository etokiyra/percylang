package main

// Differential tests for std/x509 against crypto/x509 and crypto/rsa:
// generated RSA PKCS#1, RSA-PSS, ECDSA, and SHA-384 certificates are parsed
// and verified through both Percy pipelines.

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type certificateFixture struct {
	ca            []byte
	leaf          []byte
	pss           []byte
	ecdsa         []byte
	ecdsaCA       []byte
	ecdsaLeaf     []byte
	ecdsaTampered []byte
	p384          []byte
	p384SHA256    []byte
	sha384        []byte
	tamperedTBS   []byte
	badSignature  []byte
}

func notBefore() time.Time {
	return time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
}

func notAfter() time.Time {
	return time.Date(2034, 1, 1, 0, 0, 0, 0, time.UTC)
}

func createCertificate(t *testing.T, template, parent *x509.Certificate, key, signer any) []byte {
	t.Helper()
	encoded, err := x509.CreateCertificate(rand.Reader, template, parent, key, signer)
	if err != nil {
		t.Fatalf("creating certificate %q: %v", template.Subject.CommonName, err)
	}
	return encoded
}

func buildCertificateFixture(t *testing.T) certificateFixture {
	t.Helper()
	caKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generating CA key: %v", err)
	}
	caTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Percy Test CA"},
		NotBefore:             notBefore(),
		NotAfter:              notAfter(),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	ca := createCertificate(t, caTemplate, caTemplate, &caKey.PublicKey, caKey)

	leafKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generating leaf key: %v", err)
	}
	leafTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: "leaf.example.test"},
		NotBefore:    notBefore(),
		NotAfter:     notAfter(),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"leaf.example.test", "www.example.test"},
	}
	leaf := createCertificate(t, leafTemplate, caTemplate, &leafKey.PublicKey, caKey)

	pssKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generating PSS key: %v", err)
	}
	pssTemplate := &x509.Certificate{
		SerialNumber:       big.NewInt(3),
		Subject:            pkix.Name{CommonName: "pss.example.test"},
		NotBefore:          notBefore(),
		NotAfter:           notAfter(),
		SignatureAlgorithm: x509.SHA256WithRSAPSS,
		DNSNames:           []string{"pss.example.test"},
	}
	pss := createCertificate(t, pssTemplate, pssTemplate, &pssKey.PublicKey, pssKey)

	ecdsaKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generating ECDSA key: %v", err)
	}
	ecdsaTemplate := &x509.Certificate{
		SerialNumber:       big.NewInt(4),
		Subject:            pkix.Name{CommonName: "ecdsa.example.test"},
		NotBefore:          notBefore(),
		NotAfter:           notAfter(),
		SignatureAlgorithm: x509.ECDSAWithSHA256,
		DNSNames:           []string{"ecdsa.example.test"},
	}
	ecdsaCertificate := createCertificate(t, ecdsaTemplate, ecdsaTemplate, &ecdsaKey.PublicKey, ecdsaKey)

	ecdsaCAKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generating ECDSA CA key: %v", err)
	}
	ecdsaCATemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(6),
		Subject:               pkix.Name{CommonName: "Percy ECDSA CA"},
		NotBefore:             notBefore(),
		NotAfter:              notAfter(),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	ecdsaCA := createCertificate(t, ecdsaCATemplate, ecdsaCATemplate, &ecdsaCAKey.PublicKey, ecdsaCAKey)

	ecdsaLeafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generating ECDSA leaf key: %v", err)
	}
	ecdsaLeafTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(7),
		Subject:      pkix.Name{CommonName: "ecdsa-leaf.example.test"},
		NotBefore:    notBefore(),
		NotAfter:     notAfter(),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"ecdsa-leaf.example.test"},
	}
	ecdsaLeaf := createCertificate(t, ecdsaLeafTemplate, ecdsaCATemplate, &ecdsaLeafKey.PublicKey, ecdsaCAKey)
	ecdsaTampered := append([]byte{}, ecdsaLeaf...)
	ecdsaPosition := bytes.Index(ecdsaTampered, []byte("ecdsa-leaf.example.test"))
	if ecdsaPosition < 0 {
		t.Fatalf("ECDSA leaf CN not found in DER")
	}
	ecdsaTampered[ecdsaPosition] = 'E'

	p384Key, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatalf("generating P-384 key: %v", err)
	}
	p384Template := &x509.Certificate{
		SerialNumber:       big.NewInt(8),
		Subject:            pkix.Name{CommonName: "p384.example.test"},
		NotBefore:          notBefore(),
		NotAfter:           notAfter(),
		SignatureAlgorithm: x509.ECDSAWithSHA384,
	}
	p384 := createCertificate(t, p384Template, p384Template, &p384Key.PublicKey, p384Key)

	p384SHA256Template := &x509.Certificate{
		SerialNumber:       big.NewInt(9),
		Subject:            pkix.Name{CommonName: "p384-sha256.example.test"},
		NotBefore:          notBefore(),
		NotAfter:           notAfter(),
		SignatureAlgorithm: x509.ECDSAWithSHA256,
	}
	p384SHA256 := createCertificate(t, p384SHA256Template, p384SHA256Template, &p384Key.PublicKey, p384Key)

	sha384Key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generating SHA-384 key: %v", err)
	}
	sha384Template := &x509.Certificate{
		SerialNumber:       big.NewInt(5),
		Subject:            pkix.Name{CommonName: "sha384.example.test"},
		NotBefore:          notBefore(),
		NotAfter:           notAfter(),
		SignatureAlgorithm: x509.SHA384WithRSA,
	}
	sha384 := createCertificate(t, sha384Template, sha384Template, &sha384Key.PublicKey, sha384Key)

	tamperedTBS := append([]byte{}, leaf...)
	position := bytes.Index(tamperedTBS, []byte("leaf.example.test"))
	if position < 0 {
		t.Fatalf("leaf CN not found in DER")
	}
	tamperedTBS[position] = 'L'

	badSignature := append([]byte{}, leaf...)
	badSignature[len(badSignature)-5] ^= 0x40

	return certificateFixture{
		ca:            ca,
		leaf:          leaf,
		pss:           pss,
		ecdsa:         ecdsaCertificate,
		ecdsaCA:       ecdsaCA,
		ecdsaLeaf:     ecdsaLeaf,
		ecdsaTampered: ecdsaTampered,
		p384:          p384,
		p384SHA256:    p384SHA256,
		sha384:        sha384,
		tamperedTBS:   tamperedTBS,
		badSignature:  badSignature,
	}
}

const x509ProbePrelude = `import "std/x509.pcy";
import "std/crypto.pcy";

fn describe(string name, byte[] der) {
    match (x509_parse(der)) {
        Ok(certificate) {
            print(name, certificate.signature_algorithm, certificate.public_key_algorithm, certificate.is_ca);
            print(name + ".serial", crypto_hex(certificate.serial));
            print(name + ".time", certificate.not_before, certificate.not_after);
            if (certificate.public_key_curve != "") {
                print(name + ".curve", certificate.public_key_curve);
            }
            print(name + ".sans", length(certificate.dns_names));
            int index = 0;
            while (index < length(certificate.dns_names)) {
                print(name + ".san", certificate.dns_names[index]);
                index++;
            }
            if (constant_time_equal(certificate.subject, certificate.issuer)) {
                print(name + ".self", true);
            } else {
                print(name + ".self", false);
            }
        }
        Failed(message) {
            print(name + ".failed", message);
        }
    }
}

fn verify(string name, byte[] certificate_der, byte[] issuer_der) {
    match (x509_parse(certificate_der)) {
        Ok(certificate) {
            match (x509_parse(issuer_der)) {
                Ok(issuer) {
                    match (x509_verify(certificate, issuer)) {
                        Ok(valid) { print(name + ".valid", valid); }
                        Failed(message) { print(name + ".unsupported", message); }
                    }
                }
                Failed(message) { print(name + ".issuer", message); }
            }
        }
        Failed(message) { print(name + ".certificate", message); }
    }
}

fn main() {
`

func TestPercyX509BothPipelines(t *testing.T) {
	requireToolchain(t)
	t.Setenv("PERCY_STD_ROOT", repoPath(t, "..", "..", "std"))
	fixture := buildCertificateFixture(t)

	call := func(name string, data []byte) string {
		return "    describe(\"" + name + "\", crypto_from_hex(\"" + hex.EncodeToString(data) + "\"));\n"
	}
	verify := func(name string, certificate, issuer []byte) string {
		return "    verify(\"" + name + "\", crypto_from_hex(\"" + hex.EncodeToString(certificate) +
			"\"), crypto_from_hex(\"" + hex.EncodeToString(issuer) + "\"));\n"
	}

	program := x509ProbePrelude +
		call("ca", fixture.ca) +
		call("leaf", fixture.leaf) +
		call("pss", fixture.pss) +
		call("ecdsa", fixture.ecdsa) +
		call("ecdsa-ca", fixture.ecdsaCA) +
		call("ecdsa-leaf", fixture.ecdsaLeaf) +
		call("p384", fixture.p384) +
		call("sha384", fixture.sha384) +
		verify("leaf", fixture.leaf, fixture.ca) +
		verify("leaf-with-leaf", fixture.leaf, fixture.leaf) +
		verify("pss-self", fixture.pss, fixture.pss) +
		verify("ecdsa-self", fixture.ecdsa, fixture.ecdsa) +
		verify("ecdsa-leaf", fixture.ecdsaLeaf, fixture.ecdsaCA) +
		verify("ecdsa-leaf-with-leaf", fixture.ecdsaLeaf, fixture.ecdsaLeaf) +
		verify("ecdsa-tampered", fixture.ecdsaTampered, fixture.ecdsaCA) +
		verify("ecdsa-leaf-with-rsa-ca", fixture.ecdsaLeaf, fixture.ca) +
		verify("p384-self", fixture.p384, fixture.p384) +
		verify("p384-curve", fixture.p384SHA256, fixture.p384SHA256) +
		verify("sha384-self", fixture.sha384, fixture.sha384) +
		verify("tampered-tbs", fixture.tamperedTBS, fixture.ca) +
		verify("bad-signature", fixture.badSignature, fixture.ca) +
		"    describe(\"bad\", crypto_from_hex(\"3003\"));\n" +
		"}\n"

	expected := []string{
		"ca 1.2.840.113549.1.1.11 1.2.840.113549.1.1.1 true",
		"ca.serial 01",
		"ca.time 240101000000Z 340101000000Z",
		"ca.sans 0",
		"ca.self true",
		"leaf 1.2.840.113549.1.1.11 1.2.840.113549.1.1.1 false",
		"leaf.serial 02",
		"leaf.time 240101000000Z 340101000000Z",
		"leaf.sans 2",
		"leaf.san leaf.example.test",
		"leaf.san www.example.test",
		"leaf.self false",
		"pss 1.2.840.113549.1.1.10 1.2.840.113549.1.1.1 false",
		"pss.serial 03",
		"pss.time 240101000000Z 340101000000Z",
		"pss.sans 1",
		"pss.san pss.example.test",
		"pss.self true",
		"ecdsa 1.2.840.10045.4.3.2 1.2.840.10045.2.1 false",
		"ecdsa.serial 04",
		"ecdsa.time 240101000000Z 340101000000Z",
		"ecdsa.curve 1.2.840.10045.3.1.7",
		"ecdsa.sans 1",
		"ecdsa.san ecdsa.example.test",
		"ecdsa.self true",
		"ecdsa-ca 1.2.840.10045.4.3.2 1.2.840.10045.2.1 true",
		"ecdsa-ca.serial 06",
		"ecdsa-ca.time 240101000000Z 340101000000Z",
		"ecdsa-ca.curve 1.2.840.10045.3.1.7",
		"ecdsa-ca.sans 0",
		"ecdsa-ca.self true",
		"ecdsa-leaf 1.2.840.10045.4.3.2 1.2.840.10045.2.1 false",
		"ecdsa-leaf.serial 07",
		"ecdsa-leaf.time 240101000000Z 340101000000Z",
		"ecdsa-leaf.curve 1.2.840.10045.3.1.7",
		"ecdsa-leaf.sans 1",
		"ecdsa-leaf.san ecdsa-leaf.example.test",
		"ecdsa-leaf.self false",
		"p384 1.2.840.10045.4.3.3 1.2.840.10045.2.1 false",
		"p384.serial 08",
		"p384.time 240101000000Z 340101000000Z",
		"p384.curve 1.3.132.0.34",
		"p384.sans 0",
		"p384.self true",
		"sha384 1.2.840.113549.1.1.12 1.2.840.113549.1.1.1 false",
		"sha384.serial 05",
		"sha384.time 240101000000Z 340101000000Z",
		"sha384.sans 0",
		"sha384.self true",
		"leaf.valid true",
		"leaf-with-leaf.valid false",
		"pss-self.valid true",
		"ecdsa-self.valid true",
		"ecdsa-leaf.valid true",
		"ecdsa-leaf-with-leaf.valid false",
		"ecdsa-tampered.valid false",
		"ecdsa-leaf-with-rsa-ca.valid false",
		"p384-self.unsupported unsupported signature algorithm 1.2.840.10045.4.3.3",
		"p384-curve.unsupported unsupported elliptic curve 1.3.132.0.34",
		"sha384-self.unsupported unsupported signature algorithm 1.2.840.113549.1.1.12",
		"tampered-tbs.valid false",
		"bad-signature.valid false",
		"bad.failed not a DER certificate",
	}
	want := strings.Join(expected, "\n") + "\n"

	directory := t.TempDir()
	sourcePath := filepath.Join(directory, "x509.pcy")
	if err := os.WriteFile(sourcePath, []byte(program), 0o644); err != nil {
		t.Fatalf("writing x509 probe: %v", err)
	}

	cExecutable := filepath.Join(directory, "x509-c")
	if err := buildExecutable(sourcePath, cExecutable, os.Stderr); err != nil {
		t.Fatalf("C pipeline build: %v", err)
	}
	cRun := runExternal(t, cExecutable, nil, directory, nil)
	if cRun.status != 0 || cRun.stderr != "" || cRun.stdout != want {
		t.Fatalf("C pipeline: status %d, stderr %q\nstdout:\n%s\nexpected:\n%s",
			cRun.status, cRun.stderr, cRun.stdout, want)
	}

	native := nativeSeedToolchain(t)
	nativeExecutable := filepath.Join(directory, "x509-native")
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
