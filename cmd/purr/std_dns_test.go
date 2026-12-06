package main

// DNS A-record resolution through std/net, exercised by an HTTP fetch that
// uses a hostname resolved by a local UDP DNS fixture.

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// startDNSFixture answers A queries for name with ip and returns its address.
func startDNSFixture(t *testing.T, name string, ip [4]byte) string {
	t.Helper()
	connection, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("starting DNS fixture: %v", err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	go func() {
		buffer := make([]byte, 512)
		for {
			count, client, err := connection.ReadFrom(buffer)
			if err != nil {
				return
			}
			if count < 12 {
				continue
			}
			query := buffer[:count]
			offset := 12
			labels := []string{}
			for offset < len(query) && query[offset] != 0 {
				length := int(query[offset])
				if offset+1+length > len(query) {
					break
				}
				labels = append(labels, string(query[offset+1:offset+1+length]))
				offset += 1 + length
			}
			questionName := strings.Join(labels, ".")
			if offset+5 > len(query) {
				continue
			}
			questionEnd := offset + 5
			response := make([]byte, 0, questionEnd+16)
			response = append(response, query[0], query[1]) // id
			response = append(response, 0x81, 0x80)         // QR, RD, RA, no error
			response = append(response, 0x00, 0x01)         // QDCOUNT
			answerCount := byte(1)
			if questionName != name {
				answerCount = 0
			}
			response = append(response, 0x00, answerCount) // ANCOUNT
			response = append(response, 0x00, 0x00)        // NSCOUNT
			response = append(response, 0x00, 0x00)        // ARCOUNT
			response = append(response, query[12:questionEnd]...)
			if answerCount == 1 {
				response = append(response, 0xc0, 0x0c) // pointer to qname
				response = append(response, 0x00, 0x01) // A
				response = append(response, 0x00, 0x01) // IN
				response = append(response, 0, 0, 0, 60)
				response = append(response, 0x00, 0x04)
				response = append(response, ip[:]...)
			}
			_, _ = connection.WriteTo(response, client)
		}
	}()
	return connection.LocalAddr().String()
}

func TestPercyDNSResolutionBothPipelines(t *testing.T) {
	requireToolchain(t)
	root := repoPath(t, "..", "..")
	t.Setenv("PERCY_STD_ROOT", filepath.Join(root, "std"))
	dns := startDNSFixture(t, "fixture.test", [4]byte{127, 0, 0, 1})
	t.Setenv("PERCY_DNS_SERVER", dns)

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Host != "fixture.test" && !strings.HasPrefix(request.Host, "fixture.test:") {
			writer.WriteHeader(400)
			_, _ = writer.Write([]byte("wrong host"))
			return
		}
		writer.WriteHeader(200)
		_, _ = writer.Write([]byte("dns http"))
	}))
	defer server.Close()
	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("parsing server URL: %v", err)
	}
	url := "http://fixture.test:" + parsed.Port() + "/hello"

	directory := t.TempDir()
	sourcePath := filepath.Join(directory, "dns.pcy")
	if err := os.WriteFile(sourcePath, []byte(httpTestSource(url)), 0o644); err != nil {
		t.Fatalf("writing source: %v", err)
	}
	cExecutable := filepath.Join(directory, "dns-c")
	if err := buildExecutable(sourcePath, cExecutable, os.Stderr); err != nil {
		t.Fatalf("C pipeline build: %v", err)
	}
	cRun := runExternal(t, cExecutable, nil, directory, nil)
	if cRun.status != 0 || cRun.stderr != "" || cRun.stdout != "200\ndns http\n" {
		t.Fatalf("C pipeline: status %d, stdout %q, stderr %q", cRun.status, cRun.stdout, cRun.stderr)
	}
	native := nativeSeedToolchain(t)
	nativeRun := runExternal(t, native, []string{"run", sourcePath}, directory, nil)
	if nativeRun.status != 0 || nativeRun.stderr != "" || nativeRun.stdout != "200\ndns http\n" {
		t.Fatalf("native pipeline: status %d, stdout %q, stderr %q",
			nativeRun.status, nativeRun.stdout, nativeRun.stderr)
	}

	missing := filepath.Join(directory, "missing.pcy")
	if err := os.WriteFile(missing, []byte(httpTestSource("http://missing.test:"+parsed.Port()+"/")), 0o644); err != nil {
		t.Fatalf("writing missing source: %v", err)
	}
	missingExecutable := filepath.Join(directory, "missing-c")
	if err := buildExecutable(missing, missingExecutable, os.Stderr); err != nil {
		t.Fatalf("missing build: %v", err)
	}
	missingRun := runExternal(t, missingExecutable, nil, directory, nil)
	if missingRun.status != 0 || !strings.Contains(missingRun.stdout, "DNS has no A record for missing.test") {
		t.Fatalf("missing DNS: status %d, stdout %q, stderr %q",
			missingRun.status, missingRun.stdout, missingRun.stderr)
	}
}
