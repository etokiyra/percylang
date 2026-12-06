package main

// End-to-end tests for std/net and std/http: a real local HTTP server, the C
// reference pipeline, and the native Percy toolchain.

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func httpTestSource(url string) string {
	return "import \"std/http.pcy\";\n\nfn main() {\n    match (http_get(\"" + url + "\")) {\n" +
		"        Ok(status, body) {\n            print(status);\n            print(body);\n        }\n" +
		"        Failed(message) {\n            print(\"failed\", message);\n        }\n    }\n}\n"
}

func TestPercyHTTPClientBothPipelines(t *testing.T) {
	requireToolchain(t)
	t.Setenv("PERCY_STD_ROOT", repoPath(t, "..", "..", "std"))

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/hello":
			writer.WriteHeader(200)
			_, _ = writer.Write([]byte("hello http"))
		case "/missing":
			writer.WriteHeader(404)
			_, _ = writer.Write([]byte("missing"))
		case "/chunked":
			writer.WriteHeader(200)
			_, _ = writer.Write([]byte("chunked"))
			if flusher, ok := writer.(http.Flusher); ok {
				flusher.Flush()
			}
			_, _ = writer.Write([]byte(" body"))
			if flusher, ok := writer.(http.Flusher); ok {
				flusher.Flush()
			}
		default:
			writer.WriteHeader(200)
			_, _ = writer.Write([]byte("root"))
		}
	}))
	defer server.Close()

	directory := t.TempDir()
	native := nativeSeedToolchain(t)
	for _, testCase := range []struct {
		name string
		url  string
		want string
	}{
		{"ok", server.URL + "/hello", "200\nhello http\n"},
		{"404", server.URL + "/missing", "404\nmissing\n"},
		{"chunked", server.URL + "/chunked", "200\nchunked body\n"},
		{"localhost", strings.Replace(server.URL, "127.0.0.1", "localhost", 1) + "/hello", "200\nhello http\n"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			sourcePath := filepath.Join(directory, testCase.name+".pcy")
			if err := os.WriteFile(sourcePath, []byte(httpTestSource(testCase.url)), 0o644); err != nil {
				t.Fatalf("writing source: %v", err)
			}
			cExecutable := filepath.Join(directory, testCase.name+"-c")
			if err := buildExecutable(sourcePath, cExecutable, os.Stderr); err != nil {
				t.Fatalf("C pipeline build: %v", err)
			}
			cRun := runExternal(t, cExecutable, nil, directory, nil)
			if cRun.status != 0 || cRun.stderr != "" || cRun.stdout != testCase.want {
				t.Fatalf("C pipeline: status %d, stdout %q, stderr %q", cRun.status, cRun.stdout, cRun.stderr)
			}
			nativeRun := runExternal(t, native, []string{"run", sourcePath}, directory, nil)
			if nativeRun.status != 0 || nativeRun.stderr != "" || nativeRun.stdout != testCase.want {
				t.Fatalf("native pipeline: status %d, stdout %q, stderr %q",
					nativeRun.status, nativeRun.stdout, nativeRun.stderr)
			}
		})
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserving refused port: %v", err)
	}
	refused := "http://" + listener.Addr().String() + "/"
	_ = listener.Close()
	refusedPath := filepath.Join(directory, "refused.pcy")
	if err := os.WriteFile(refusedPath, []byte(httpTestSource(refused)), 0o644); err != nil {
		t.Fatalf("writing refused source: %v", err)
	}
	refusedExecutable := filepath.Join(directory, "refused-c")
	if err := buildExecutable(refusedPath, refusedExecutable, os.Stderr); err != nil {
		t.Fatalf("refused build: %v", err)
	}
	refusedRun := runExternal(t, refusedExecutable, nil, directory, nil)
	if refusedRun.status != 0 || !strings.Contains(refusedRun.stdout, "connection refused") {
		t.Fatalf("refused: status %d, stdout %q, stderr %q", refusedRun.status, refusedRun.stdout, refusedRun.stderr)
	}
	nativeRefused := runExternal(t, native, []string{"run", refusedPath}, directory, nil)
	if nativeRefused.status != 0 || !strings.Contains(nativeRefused.stdout, "connection refused") {
		t.Fatalf("native refused: status %d, stdout %q, stderr %q",
			nativeRefused.status, nativeRefused.stdout, nativeRefused.stderr)
	}

	httpsPath := filepath.Join(directory, "https.pcy")
	if err := os.WriteFile(httpsPath, []byte(httpTestSource("https://example.invalid/")), 0o644); err != nil {
		t.Fatalf("writing https source: %v", err)
	}
	httpsExecutable := filepath.Join(directory, "https-c")
	if err := buildExecutable(httpsPath, httpsExecutable, os.Stderr); err != nil {
		t.Fatalf("https build: %v", err)
	}
	httpsRun := runExternal(t, httpsExecutable, nil, directory, nil)
	if httpsRun.status != 0 || !strings.Contains(httpsRun.stdout, "only http:// URLs are supported") {
		t.Fatalf("https: status %d, stdout %q, stderr %q", httpsRun.status, httpsRun.stdout, httpsRun.stderr)
	}
}
