package main

// Guards for the native platform seam: runtime syscall numbers come from
// platform.pcy rather than inline literals.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestNativeRuntimeSyscallsComeFromPlatform(t *testing.T) {
	t.Parallel()
	root := repoPath(t, "..", "..")
	runtimeSource, err := os.ReadFile(filepath.Join(root, "selfhost", "native", "runtime.pcy"))
	if err != nil {
		t.Fatalf("reading runtime.pcy: %v", err)
	}
	literal := regexp.MustCompile(`ConstInt \{ target = (open|stat|fstat|close|read|write|mkdir|lstat|rmdir|unlink|access|getdents|lseek|getrandom|umask|pipe2|fork|execve|wait4|dup2|poll|kill|exit)_number, value = [0-9]+`)
	if match := literal.FindString(string(runtimeSource)); match != "" {
		t.Fatalf("runtime.pcy still has an inline syscall number: %s", match)
	}
	platformSource, err := os.ReadFile(filepath.Join(root, "selfhost", "native", "platform.pcy"))
	if err != nil {
		t.Fatalf("reading platform.pcy: %v", err)
	}
	for _, name := range []string{
		"syscall_mmap", "syscall_read", "syscall_write", "syscall_open", "syscall_close",
		"syscall_stat", "syscall_fstat", "syscall_lstat", "syscall_poll", "syscall_lseek",
		"syscall_access", "syscall_dup2", "syscall_fork", "syscall_execve", "syscall_wait4",
		"syscall_kill", "syscall_getcwd", "syscall_mkdir", "syscall_rmdir", "syscall_unlink",
		"syscall_umask", "syscall_getdents64", "syscall_pipe2", "syscall_getrandom",
		"syscall_exit", "syscall_exit_group",
	} {
		if !strings.Contains(string(platformSource), "public fn "+name+"() -> int") {
			t.Errorf("platform.pcy does not define %s", name)
		}
	}
}

// TestNativeSelectorEncodersAreInArchitectureModule checks that the selector
// consumes the x86-64 encoder module and that the moved encoders live there,
// while the byte buffer is architecture-neutral.
func TestNativeSelectorEncodersAreInArchitectureModule(t *testing.T) {
	t.Parallel()
	root := repoPath(t, "..", "..")
	read := func(relative string) string {
		data, err := os.ReadFile(filepath.Join(root, "selfhost", "native", relative))
		if err != nil {
			t.Fatalf("reading %s: %v", relative, err)
		}
		return string(data)
	}
	selector := read("selector.pcy")
	if !strings.Contains(selector, `import "x86_64.pcy";`) {
		t.Fatalf("selector.pcy does not import x86_64.pcy")
	}
	if !strings.Contains(selector, "public fn select_scene(NativeScene scene) -> SelectionResult") {
		t.Fatalf("selector.pcy does not dispatch select_scene")
	}
	encoders := []string{
		"push_slot_operand", "mov_rax_slot", "mov_rax_slot_other", "mov_slot_rax",
		"mov_slot_rdx", "mov_byte_slot", "mov_imm32_slot", "cmp_rax_slot",
		"cmp_qword_slot_imm8", "cmp_byte_slot_imm8", "idiv_slot", "ucomisd_slot",
		"syscall_argument_register", "movabs_rax", "patch32", "patch64",
	}
	architecture := read("x86_64.pcy")
	if !strings.Contains(architecture, `import "buffer.pcy";`) {
		t.Fatalf("x86_64.pcy does not import buffer.pcy")
	}
	for _, name := range []string{"x86_64_select_scene", "lower_instruction", "frame_prologue", "frame_epilogue"} {
		if !strings.Contains(architecture, "fn "+name+"(") {
			t.Errorf("x86_64.pcy does not define %s", name)
		}
	}
	for _, name := range encoders {
		if strings.Contains(selector, "fn "+name+"(") {
			t.Errorf("selector.pcy still defines the encoder %s", name)
		}
		if !strings.Contains(architecture, "public fn "+name+"(") {
			t.Errorf("x86_64.pcy does not define %s", name)
		}
	}
	buffer := read("buffer.pcy")
	for _, name := range []string{"public struct Bytes", "public fn push_hex(", "public fn push_int(", "public fn to_array("} {
		if !strings.Contains(buffer, name) {
			t.Errorf("buffer.pcy lacks %q", name)
		}
	}
}
