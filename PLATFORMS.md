# Percy platforms

Percy's shipped toolchain is the Percy-written `purr` with the native x86-64
backend. This page records what runs today and the plan for additional
platforms, so the supported surface is explicit rather than implied.

## Supported today

| Platform | First build | Compiled programs |
| --- | --- | --- |
| Linux `x86_64` (`linux/amd64`) | checked-in native seed; no Go and no C compiler | static ELF64, no interpreter, no libc |
| Linux on another architecture | the portable C seed needs a C11 compiler and Boehm GC, but the native backend still emits x86-64 ELF | not supported |
| Non-Linux | not supported | not supported |

The production `purr` uses the native backend by default (Section 30 of
`SPEC.md`). The C backend remains the frozen reference and can generate C for
the host, but the shipped command does not use it. The native runtime is
Linux-specific: it makes Linux syscalls directly, and the selector, ELF machine
field, and runtime shells all assume x86-64.

The seed matrix is `bootstrap/seeds/<os>_<arch>/`, each directory holding a
`purr_seed` artifact and a `seed.toml` with its platform and SHA-256. The
installer and `tools/update_native_seed.sh` derive the directory from `uname`.
Only `bootstrap/seeds/linux_amd64/` is populated today, so this is the only
first-build artifact that produces a usable toolchain. The C seed
(`bootstrap/purr_seed.c`) remains as the reference and as a fallback that can
build the compiler source on another host, not as a working cross-platform
backend.

`selfhost/native/platform.pcy` is the beginning of the platform seam: the ELF
class, data encoding, machine value, segment bases, page size, and header size
are defined there and consumed by `selfhost/native/elf.pcy`. The selector's
instruction encodings and the runtime shells' syscall numbers remain
x86-64-specific and are the next pieces to move behind the seam.

## Matrix plan

1. **Split the platform seam.** The ELF identity, machine, and segment layout
   live in `selfhost/native/platform.pcy`, as do every syscall number
   `runtime.pcy` uses for files, directories, processes, polling, randomness,
   and the core `mmap`/`write`/`exit` paths. The std-visible
   `std/platform.pcy` now carries the network and clock constants `std/net.pcy`
   used to spell inline. The architecture seam is now complete for
   x86-64: `selector.pcy` is a dispatcher, and `selfhost/native/x86_64.pcy`
   owns scene lowering, frame layout, instruction-to-sequence lowering, and the
   byte encoders, built on the architecture-neutral `buffer.pcy`. A second
   architecture supplies a module with `x86_64_select_scene`'s signature plus
   its own frame and encoder code.
2. **Add an AArch64 backend.** Encode the existing stack-first scene for
   AArch64, emit `EM_AARCH64` static ELF64, and port the runtime shells that are
   currently x86-64 assembly or raw syscall sequences (memory, files, processes,
   DNS, time). The conservative GC's word-size and stack-scan assumptions must
   be checked on 64-bit ARM.
3. **Per-platform seeds.** The layout and selection are implemented:
   `bootstrap/seeds/<os>_<arch>/{purr_seed,seed.toml}` with `tools/install.sh`
   and `tools/update_native_seed.sh` selecting from `uname`. Populate
   `linux_aarch64` once the AArch64 backend lands.
4. **CI matrix.** Run the Go-free job from `tools/verify.sh` once per supported
   seed platform, on native runners (or QEMU only while a port is incubating).
   The Go reference job stays on `linux/amd64` until the reference pipeline is
   retired.
5. **Other operating systems are deferred.** Mach-O and Windows need a
   different object/executable writer and a different syscall or API layer;
   they are not part of the current roadmap.

Until step 2 lands, a checkout on a non-x86-64 host can build the compiler with
the C seed but cannot compile programs it can run. The native compiler's own
self-build is now a few seconds rather than tens of seconds (Phase 10.108), so
backend work iteration no longer pays a 30-second scene-validation tax. This is a deliberate
limitation, recorded in `AGENTS.md` and `SPEC.md`.

## Verifying an AArch64 port

An AArch64 selector and seed must be executed before they can be checked in.
That requires an arm64 runner: hardware, `qemu-aarch64`/`qemu-aarch64-static`
user-mode emulation, or a native CI machine. The development environment used
for the current work has only `qemu-system-x86_64`, so an arm64 ELF can be
assembled but not run; producing a seed without executing its compiler,
fixtures, and self-build fixpoint would violate the project's verification
rule. `tools/update_native_seed.sh` therefore refuses `aarch64` until such a
runner is available.
