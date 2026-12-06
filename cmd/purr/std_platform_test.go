package main

// Guards for the std-visible platform seam: std/net takes its syscall and
// socket constants from std/platform.pcy instead of inline Linux literals.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestStdNetSyscallsUsePlatform(t *testing.T) {
	t.Parallel()
	root := repoPath(t, "..", "..")
	netSource, err := os.ReadFile(filepath.Join(root, "std", "net.pcy"))
	if err != nil {
		t.Fatalf("reading std/net.pcy: %v", err)
	}
	if !strings.Contains(string(netSource), `import "platform.pcy";`) {
		t.Fatalf("std/net.pcy does not import platform.pcy")
	}
	numeric := regexp.MustCompile(`syscall\(\s*[0-9]`)
	if match := numeric.FindString(string(netSource)); match != "" {
		t.Fatalf("std/net.pcy still has an inline syscall number: %s", match)
	}
	platformSource, err := os.ReadFile(filepath.Join(root, "std", "platform.pcy"))
	if err != nil {
		t.Fatalf("reading std/platform.pcy: %v", err)
	}
	for _, name := range []string{
		"linux_clock_gettime", "linux_clock_monotonic", "linux_poll", "linux_pollin",
		"linux_socket", "linux_connect", "linux_close", "linux_write", "linux_read",
		"linux_af_inet", "linux_sock_dgram", "linux_sock_stream",
	} {
		if !strings.Contains(string(platformSource), "public fn "+name+"() -> int") {
			t.Errorf("std/platform.pcy does not define %s", name)
		}
	}
}
