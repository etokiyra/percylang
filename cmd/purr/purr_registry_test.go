package main

// Authenticated HTTP registry tests: publish bundles with a bearer token, then
// fetch them into a cache and build/run a project that imports the package.

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
)

type registryFixture struct {
	mutex    sync.Mutex
	token    string
	packages map[string]string
}

func newRegistryFixture(token string) *registryFixture {
	return &registryFixture{token: token, packages: map[string]string{}}
}

func (r *registryFixture) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	switch {
	case request.Method == http.MethodGet && request.URL.Path == "/index":
		keys := make([]string, 0, len(r.packages))
		for key := range r.packages {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			parts := strings.SplitN(key, "/", 2)
			if len(parts) == 2 {
				_, _ = writer.Write([]byte(parts[0] + " " + parts[1] + "\n"))
			}
		}
	case request.Method == http.MethodGet && strings.HasPrefix(request.URL.Path, "/package/"):
		key := strings.TrimPrefix(request.URL.Path, "/package/")
		bundle, ok := r.packages[key]
		if !ok {
			http.NotFound(writer, request)
			return
		}
		_, _ = writer.Write([]byte(bundle))
	case request.Method == http.MethodPut && strings.HasPrefix(request.URL.Path, "/package/"):
		if request.Header.Get("Authorization") != "Bearer "+r.token {
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		body, err := io.ReadAll(request.Body)
		if err != nil {
			writer.WriteHeader(http.StatusBadRequest)
			return
		}
		key := strings.TrimPrefix(request.URL.Path, "/package/")
		r.packages[key] = string(body)
		writer.WriteHeader(http.StatusOK)
	default:
		http.NotFound(writer, request)
	}
}

func TestPurrPcyHTTPRegistry(t *testing.T) {
	requireToolchain(t)
	stage1 := buildStage1(t)
	executables := []string{
		buildPurrPcyWithGo(t),
		buildPurrPcyWithPercy(t, stage1),
	}
	registry := httptest.NewServer(newRegistryFixture("secret"))
	defer registry.Close()

	source := t.TempDir()
	writeVersionedSourcePackage(t, source, "a", "1.0.0", "b = \"^1.0.0\"\n",
		map[string]string{"src/lib.pcy": "import \"pkg/b\";\npublic fn a_value() -> int { return b_value() + 1; }\n"})
	writeVersionedSourcePackage(t, source, "b", "1.0.0", "",
		map[string]string{"src/lib.pcy": "public fn b_value() -> int { return 41; }\n"})

	for _, executable := range executables {
		t.Run(filepath.Base(executable), func(t *testing.T) {
			environment := []string{
				"PERCY_REGISTRY=" + registry.URL,
				"PERCY_REGISTRY_TOKEN=secret",
				"PERCY_PACKAGE_SOURCE=" + source,
			}
			for _, packageVersion := range [][2]string{{"a", "1.0.0"}, {"b", "1.0.0"}} {
				published := runExternal(t, executable,
					[]string{"publish", packageVersion[0], packageVersion[1]}, t.TempDir(), environment)
				if published.status != 0 || published.stderr != "" ||
					published.stdout != "published "+packageVersion[0]+" "+packageVersion[1]+"\n" {
					t.Fatalf("publish %s: status %d, stdout %q, stderr %q",
						packageVersion[0], published.status, published.stdout, published.stderr)
				}
			}

			badToken := runExternal(t, executable, []string{"publish", "a", "1.0.0"}, t.TempDir(),
				[]string{"PERCY_REGISTRY=" + registry.URL, "PERCY_REGISTRY_TOKEN=wrong", "PERCY_PACKAGE_SOURCE=" + source})
			if badToken.status != 1 || !strings.Contains(badToken.stderr, "rejected the token") {
				t.Fatalf("bad token publish: status %d, stdout %q, stderr %q",
					badToken.status, badToken.stdout, badToken.stderr)
			}

			project := t.TempDir()
			if err := os.MkdirAll(filepath.Join(project, "src"), 0o755); err != nil {
				t.Fatalf("creating project src: %v", err)
			}
			if err := os.WriteFile(filepath.Join(project, "purr.toml"),
				[]byte("[package]\nname = \"demo\"\nversion = \"1.0.0\"\n[dependencies]\na = \"^1.0.0\"\n"), 0o644); err != nil {
				t.Fatalf("writing project manifest: %v", err)
			}
			if err := os.WriteFile(filepath.Join(project, "src", "main.pcy"),
				[]byte("import \"pkg/a\";\nfn main() {\n    print(a_value());\n}\n"), 0o644); err != nil {
				t.Fatalf("writing project main: %v", err)
			}

			cache := filepath.Join(project, "packages")
			fetched := runExternal(t, executable, []string{"fetch"}, project,
				[]string{"PERCY_REGISTRY=" + registry.URL, "PERCY_PACKAGE_SOURCE=" + cache})
			if fetched.status != 0 || fetched.stderr != "" || fetched.stdout != "fetched 2 packages\n" {
				t.Fatalf("fetch: status %d, stdout %q, stderr %q", fetched.status, fetched.stdout, fetched.stderr)
			}
			check := runExternal(t, executable, []string{"fetch", "--check"}, project,
				[]string{"PERCY_REGISTRY=" + registry.URL, "PERCY_PACKAGE_SOURCE=" + cache})
			if check.status != 0 || check.stdout != "" || check.stderr != "" {
				t.Fatalf("fetch --check: status %d, stdout %q, stderr %q", check.status, check.stdout, check.stderr)
			}

			installed := runPurrInstall(t, executable, project, cache, nil)
			if installed.status != 0 || installed.stdout != "installed 2 packages\n" || installed.stderr != "" {
				t.Fatalf("install: status %d, stdout %q, stderr %q", installed.status, installed.stdout, installed.stderr)
			}
			run := runExternal(t, executable, []string{"run"}, project, nil)
			if run.status != 0 || run.stdout != "42\n" || run.stderr != "" {
				t.Fatalf("run: status %d, stdout %q, stderr %q", run.status, run.stdout, run.stderr)
			}
		})
	}
}
