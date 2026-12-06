package main

// Deadline tests for std/net and std/http: a server that accepts but never
// answers and a DNS server that never replies, through both pipelines.

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// startStalledTCPServer accepts connections and never writes or closes them.
func startStalledTCPServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("starting stalled server: %v", err)
	}
	var mutex sync.Mutex
	connections := []net.Conn{}
	t.Cleanup(func() {
		_ = listener.Close()
		mutex.Lock()
		defer mutex.Unlock()
		for _, connection := range connections {
			_ = connection.Close()
		}
	})
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			mutex.Lock()
			connections = append(connections, connection)
			mutex.Unlock()
		}
	}()
	return listener.Addr().String()
}

// startStalledDNSServer receives queries and never answers them.
func startStalledDNSServer(t *testing.T) string {
	t.Helper()
	connection, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("starting stalled DNS server: %v", err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	go func() {
		buffer := make([]byte, 512)
		for {
			if _, _, err := connection.ReadFrom(buffer); err != nil {
				return
			}
		}
	}()
	return connection.LocalAddr().String()
}

func writeTimeoutSource(t *testing.T, directory, name, url string) string {
	t.Helper()
	path := filepath.Join(directory, name+".pcy")
	if err := os.WriteFile(path, []byte(httpTestSource(url)), 0o644); err != nil {
		t.Fatalf("writing %s: %v", name, err)
	}
	return path
}

func TestPercyHTTPTimeoutBothPipelines(t *testing.T) {
	requireToolchain(t)
	t.Setenv("PERCY_STD_ROOT", repoPath(t, "..", "..", "std"))

	address := startStalledTCPServer(t)
	directory := t.TempDir()
	sourcePath := writeTimeoutSource(t, directory, "timeout", "http://"+address+"/")
	environment := []string{"PERCY_HTTP_TIMEOUT_MS=400"}

	cExecutable := filepath.Join(directory, "timeout-c")
	if err := buildExecutable(sourcePath, cExecutable, os.Stderr); err != nil {
		t.Fatalf("C pipeline build: %v", err)
	}
	started := time.Now()
	cRun := runExternal(t, cExecutable, nil, directory, environment)
	cElapsed := time.Since(started)
	if cRun.status != 0 || cRun.stderr != "" || !strings.Contains(cRun.stdout, "timed out") {
		t.Fatalf("C pipeline: status %d, stdout %q, stderr %q",
			cRun.status, cRun.stdout, cRun.stderr)
	}
	if cElapsed > 8*time.Second {
		t.Fatalf("C pipeline ignored PERCY_HTTP_TIMEOUT_MS: took %s", cElapsed)
	}

	native := nativeSeedToolchain(t)
	started = time.Now()
	nativeRun := runExternal(t, native, []string{"run", sourcePath}, directory, environment)
	nativeElapsed := time.Since(started)
	if nativeRun.status != 0 || nativeRun.stderr != "" ||
		!strings.Contains(nativeRun.stdout, "timed out") {
		t.Fatalf("native pipeline: status %d, stdout %q, stderr %q",
			nativeRun.status, nativeRun.stdout, nativeRun.stderr)
	}
	if nativeElapsed > 8*time.Second {
		t.Fatalf("native pipeline ignored PERCY_HTTP_TIMEOUT_MS: took %s", nativeElapsed)
	}
}

func TestPercyDNSTimeoutBothPipelines(t *testing.T) {
	requireToolchain(t)
	t.Setenv("PERCY_STD_ROOT", repoPath(t, "..", "..", "std"))

	address := startStalledDNSServer(t)
	directory := t.TempDir()
	sourcePath := writeTimeoutSource(t, directory, "dnstimeout", "http://stalled.test/")
	environment := []string{
		"PERCY_DNS_SERVER=" + address,
		"PERCY_DNS_TIMEOUT_MS=300",
	}

	cExecutable := filepath.Join(directory, "dnstimeout-c")
	if err := buildExecutable(sourcePath, cExecutable, os.Stderr); err != nil {
		t.Fatalf("C pipeline build: %v", err)
	}
	started := time.Now()
	cRun := runExternal(t, cExecutable, nil, directory, environment)
	cElapsed := time.Since(started)
	if cRun.status != 0 || cRun.stderr != "" ||
		!strings.Contains(cRun.stdout, "dns query timed out") {
		t.Fatalf("C pipeline: status %d, stdout %q, stderr %q",
			cRun.status, cRun.stdout, cRun.stderr)
	}
	if cElapsed > 1800*time.Millisecond {
		t.Fatalf("C pipeline ignored PERCY_DNS_TIMEOUT_MS: took %s", cElapsed)
	}

	native := nativeSeedToolchain(t)
	started = time.Now()
	nativeRun := runExternal(t, native, []string{"run", sourcePath}, directory, environment)
	nativeElapsed := time.Since(started)
	if nativeRun.status != 0 || nativeRun.stderr != "" ||
		!strings.Contains(nativeRun.stdout, "dns query timed out") {
		t.Fatalf("native pipeline: status %d, stdout %q, stderr %q",
			nativeRun.status, nativeRun.stdout, nativeRun.stderr)
	}
	if nativeElapsed > 1800*time.Millisecond {
		t.Fatalf("native pipeline ignored PERCY_DNS_TIMEOUT_MS: took %s", nativeElapsed)
	}
}
