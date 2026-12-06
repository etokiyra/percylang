# Percy

**A small, statically typed, garbage-collected language that compiles to native
executables. The shipped toolchain emits static binaries directly; your programs
need no C compiler and no runtime.**

<p>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-GPL--3.0--or--later%20%2B%20MIT-ff69b4.svg"></a>
  <img alt="Status" src="https://img.shields.io/badge/status-early%20%C2%B7%20v0.1%20provisional-ffb6c1.svg">
  <img alt="Platform" src="https://img.shields.io/badge/platform-linux%20x86--64-9370db.svg">
  <img alt="Tool" src="https://img.shields.io/badge/tool-purr-ff1493.svg">
  <img alt="Files" src="https://img.shields.io/badge/files-.pcy-90b99f.svg">
</p>

Percy is designed to be easy to learn, cheap to run, and simple to ship. Programs
are checked at compile time, compiled ahead of time to static binaries, and run
without a runtime dependency, an interpreter, or a virtual machine.

The command-line tool is **`purr`**. The language is **Percy** (`percylang` where a
longer identity is needed). Source files use the **`.pcy`** extension.

---

## Install (pre-release)

The one-line installer lives at [kiyra.dev/install](https://kiyra.dev/install/):

```sh
curl -fsSL https://kiyra.dev/install.sh | sh
```

It installs into `~/.percy`, verifies the release archive with SHA-256, stages
the swap, writes `~/.percy/env`, and adds an idempotent `PATH` block to the
shell profiles that exist. The hosted release channel is not published yet, so
today the same script installs a checkout's native seed and standard library:

```sh
curl -fsSL https://kiyra.dev/install.sh | PERCY_INSTALL_SOURCE="$PWD" sh
```

See [`proposals/installer.md`](proposals/installer.md) for the artifact layout,
the env and PATH design, the uninstall steps, and what must be true before the
hosted channel becomes the primary install path. The checkout installer below
remains the supported development path.

## Quick start

On Linux x86-64 the first build needs no Go and no C compiler: the checkout
ships a native bootstrap seed that the installer verifies and runs.

```sh
git clone https://github.com/etokiyra/percylang.git
cd percylang

# Verify the native seed, build/verify/install the toolchain, and copy std/.
sh tools/install.sh
export PATH="$HOME/.local/bin:$PATH"
```

If the native seed is missing or fails its digest, the installer compiles the
checked-in C seed with `CC` and Boehm GC (`libgc`); that path builds the
compiler source, but the native backend still targets Linux x86-64. If
`PURR_BOOTSTRAP` or `purr` on `PATH` already names a Percy compiler, that
compiler is used and no seed is needed. See [`PLATFORMS.md`](PLATFORMS.md) for
the supported matrix and the port plan. `tools/install.sh` runs
`purr self install`: it installs `~/.local/bin/purr` and
`~/.local/lib/percy/std`, then uses the installed binary to rebuild the
toolchain as a bootstrap check. Every build after the first bootstrap is
performed by the native Percy compiler.

### Verification without Go or C

`tools/verify.sh` installs the toolchain from the native seed, then builds and
runs every fixture, `tests/modules`, the 30-case checker corpus, the 27-case
parser corpus, the 5-case semantic-model and 4-case declaration corpora, the
6-case line-level expression corpus, the 6-case function-body corpus (with
literal-pool ordering)
(expression, call, cross-module call, control, and struct rendering), the
13-tree loader corpus, the 4-case loader-environment corpus, the 5-unit
codegen corpus, the 4-file codegen
directive corpus (names, C types, escaping, output accumulation), the 4-case unit-error corpus, the
7 native lowering diagnostics, and the 93-program native corpus, compares their output, status,
and stderr with the checked-in expectations, exercises the `help`, `new`+`run`,
`test`, `doc`, and `fmt` commands against checked-in outputs, and finally
rebuilds `purr.pcy` twice to check that the compiler reproduces itself byte for
byte. Only a POSIX shell and basic file utilities are needed; no Go and no C
compiler are involved. The Go test
`TestGoFreeVerificationInCleanCopy` performs the same run from a clean copy of
just the shipped compiler, standard library, seeds, tools, and fixtures, with a
PATH that contains no Go or C compiler, and `TestNativeSeedReleaseFlow` runs the
release flow (install, `new`, project `run`, project `test`, and a byte-identical
self rebuild) the same way. `tools/update_native_expectations.sh` regenerates
the native corpus expectations, `tools/update_parser_expectations.sh`
regenerates the parser cases, and `tools/update_checker_expectations.sh`
regenerates the checker cases, `tools/update_model_expectations.sh` the semantic-model
and declaration cases, `tools/update_loader_expectations.sh` the loader trees,
`tools/update_loader_env_expectations.sh` the loader-environment cases,
`tools/update_codegen_expectations.sh` the codegen units,
`tools/update_codegen_directive_expectations.sh` the directive files,
`tools/update_unit_error_expectations.sh` the unit rejections,
`tools/update_function_expectations.sh` the function bodies,
`tools/update_expression_expectations.sh` the line-level expression cases, and
`tools/update_native_bad_expectations.sh` the native lowering diagnostics; the
Go corpus tests still compare them with the C, parser, checker, model,
declaration, expression, loader, function, and generator references.

Building and testing the frozen Go reference still needs Go:

```sh
go build -o /tmp/purr-bootstrap ./cmd/purr
go test ./...
```

Then, with only `purr` on `PATH`:

```sh
purr new hello-world
cd hello-world
purr run
```

`purr new` writes a manifest, a `src/` directory, and a `.gitignore`. `purr run`
builds into a temporary directory and executes the program. The toolchain that
does this is written in Percy and emits a static ELF directly.

`import "std/string.pcy";` brings the first standard-library module into a
program. The loader also finds a `std` directory at or above the source file,
which is what a checkout of this repository uses; see `std/README.md` for the
full discovery order.

A one-line installer is planned for `kiyra.lol`; until then, the source build
above is the supported path.

---

## A taste

```percy
struct Point {
    float x;
    float y;
}

enum Shape {
    Circle,
    Square,
    Triangle
}

fn describe(Shape shape) -> string {
    match (shape) {
        Circle { return "circle"; }
        Square { return "square"; }
        Triangle { return "triangle"; }
    }
}

fn main() {
    int[] values = new int[0];
    for (int i = 1; i <= 5; i++) {
        push(values, i * i);
    }

    int total = 0;
    for (int i = 0; i < length(values); i++) {
        total += values[i];
    }

    Point origin = Point { x = 0.0, y = 0.0 };
    print(describe(Shape.Square), total, origin.x, values[4]);
}
```

```text
$ purr run taste.pcy
square 55 0 25
```

Tagged unions carry typed payloads, and `match` binds them only after the tag is
checked:

```percy
union Expression {
    IntegerLiteral { int value; }
    Add { Expression left; Expression right; }
    Missing
}

fn evaluate(Expression expression) -> int {
    match (expression) {
        IntegerLiteral(value) { return value; }
        Add(left, right) { return evaluate(left) + evaluate(right); }
        Missing { return 0; }
    }
}
```

---

## Language

- **Static and explicit.** Variables and parameters carry explicit types; there is
  no type inference and no implicit conversion.
- **Safe by construction.** No null and no implicit conversions. Array accesses
  are bounds-checked, and a violation fails deterministically instead of
  corrupting memory.
- **Exhaustive matching.** `enum` and tagged `union` values are inspected with
  `match`, which must handle every variant and can bind each field.
- **Memory is managed.** A garbage collector owns the heap; Percy code never frees
  by hand.
- **Familiar control flow.** `if`/`else if`/`else`, `while`, C-style `for`,
  `break`, and `continue`.
- **A small, complete core.** `int`, `float`, `bool`, `string`, `byte`, arrays,
  string-keyed maps, structs, enums, unions, modules, and `import`.
- **Deterministic runtime failures.** A failed bounds check, division by zero, or
  invalid match tag writes a fixed message to standard error and exits nonzero.
- **A recoverable built-in family.** File, directory, environment, and process
  operations return result unions instead of terminating the program.
- **Native output.** The toolchain lowers a checked program to a typed IR, selects
  x86-64, and writes a static ELF64 executable.

The language has no generics, traits, closures, exceptions, or concurrency yet.
`SPEC.md` is the source of truth for what exists and what is deliberately
deferred.

---

## The `purr` toolchain

| Piece | What it does | Status |
| --- | --- | --- |
| `purr new` | scaffold a binary or library project with the standard layout | works |
| `purr build` | compile a source file, or a project in the current directory | works |
| `purr run` | build into a temporary directory, execute, and clean up | works |
| `purr self` | staged native build and verified install of the toolchain | works: `purr self build/install` |
| `purr.toml` | strict `[package]` and additive `[dependencies]` parsing | works |
| `purr.lock` | offline transitive vendor resolution, deterministic lockfile, `--check` | works: `purr lock [--check]` |
| `purr install` | checksum-verified copy from a local package source into `vendor/`, writes `purr.lock` | works: `purr install [--check]` |
| `purr fetch` | local or HTTP registry range resolution and verified cache population | works: `purr fetch [--check]` |
| `purr publish` | authenticated HTTP registry upload of a package bundle | works: `purr publish <name> <version>` |
| Package imports | `import "pkg/<name>"` through the project vendor tree, including cross-package imports | works |
| `purr add` / `remove` | manage dependencies | planned |
| `purr test` | per-test status, glob/substring selection, exclusions, skip markers | works: `purr test [--list] [pattern]...` |
| `purr fmt` | one canonical formatting, no options | works: `purr fmt <path>... [--check]` |
| `purr doc` | Markdown for one module or a whole project with an index | works: `purr doc <path> [-o <dir>]` |
| Diagnostics | position header, source excerpt, caret, and kind note/help for build/run | works || `purr lsp` | diagnostics, completion, navigation, hover | planned |

With no source argument and a `purr.toml` in the current directory, `build` and
`run` enter project mode: they read the manifest, use `src/main.pcy`, and write
`target/<name>`. Library projects are scaffolded, but building one remains an
explicit deferred error.

---

## Project status

| Area | State |
| --- | --- |
| Language core | implemented: types, control flow, functions, structs, enums, tagged unions, `match`, arrays, maps, strings, bytes, modules, recoverable built-ins |
| Compiler frontend | lexer, parser, checker, loader, and semantic model implemented in both the Go reference and Percy |
| Native backend | default for the shipped `purr`: typed IR, x86-64 selector, static ELF64 writer, conservative mark-sweep GC, exact `%g` float printing, 16-byte System V stack alignment |
| C backend | complete and kept as the frozen reference; the Go CLI still uses it and the bootstrap still needs a C compiler |
| Self-hosting | the C pipeline and the native pipeline each reach a byte-identical fixpoint; the native seed installs and verifies the toolchain without Go or a C compiler on Linux x86-64 |
| Standard library | twenty-eight modules: `std/string`, `test`, `sha256`, `crypto`, `bigint`, `ec`, `x509`, `array`, `io`, `map`, `path`, `sort`, `fs`, `os`, `platform`, `bytes`, `encoding`, `csv`, `json`, `clock`, `time`, `math`, `text`, `rand`, `format`, `set`, `net`, `http` |
| Package management, formatter, test runner, docs | implemented: `purr lock`, `install`, `fetch`, `publish`, `fmt`, `test`, `doc`, and `self` |
| LSP, editor integration, hosted registry | planned |
| Platforms | Linux x86-64 for the native backend and seed; see [`PLATFORMS.md`](PLATFORMS.md) |

The full test suite is differential: every fixture and corpus input is run through
the Go reference and the Percy implementation, and their generated output,
diagnostics, native ELFs, and program behavior are compared byte for byte. The
Go-free gate (`tools/verify.sh`) additionally checks the fixtures, native
corpus, CLI commands, and self-build fixpoint from the checked-in native seed
without Go or a C compiler.

---

## Repository layout

| Path | Contents |
| --- | --- |
| `SPEC.md` | the language specification and the list of deferred decisions |
| `AGENTS.md` | project process, architecture rules, and the phase history |
| `PLATFORMS.md` | supported platforms, seed matrix, and the port plan |
| `.github/workflows/verify.yml` | the Go-free acceptance job and the Go reference job |
| `VISION.md` | what Percy is for and the three kinds of independence it targets |
| `cmd/purr/` | the Go CLI: frozen bootstrap, test harness, and differential reference |
| `lexer/`, `parser/`, `checker/`, `loader/`, `codegen/`, `runtime/` | the Go reference implementation |
| `selfhost/` | the Percy-written lexer, parser, checker, C generator, loader, driver, and native backend |
| `purr/` | the Percy-written `purr` toolchain (`purr.pcy`, `purr/*.pcy`) and the embedded C runtime |
| `runtime/csrc/` | the MIT-licensed C runtime linked into programs built by the C reference |
| `runtime/pcy/` | the MIT-licensed Percy runtime helpers used by the native backend |
| `std/` | the MIT-licensed standard library written in Percy (`std/string`, `test`, `sha256`, `crypto`, `bigint`, `ec`, `x509`, `array`, `io`, `map`, `path`, `sort`, `fs`, `os`, `platform`, `bytes`, `encoding`, `csv`, `json`, `clock`, `time`, `math`, `text`, `rand`, `format`, `set`, `net`, `http`) |
| `tests/` | end-to-end fixtures and their expected output |
| `tests/native/` | the native backend's execution corpus |
| `bootstrap/` | the per-platform native seed matrix (`seeds/<os>_<arch>/`, Linux x86-64 populated) and the portable C seed that bootstrap the toolchain without Go |
| `tools/` | runtime embedding, seed build, and installer scripts |

The compiler is GPL-3.0-or-later. The runtime and everything linked into a
compiled program are MIT, so programs you write in Percy are yours to license as
you choose.

---

## Building and testing

The reference compiler and the bootstrap are Go programs:

```sh
go build -o /tmp/purr ./cmd/purr
go vet ./...
go test ./...
```

The suite builds the Percy-written compiler from source and drives it against the
Go reference. It expects `cc`, `gcc`, or `clang` and `libgc` for the reference
pipeline, and it verifies the native pipeline with no C compiler at all.

The full suite is `go test ./... -count=1 -timeout 60m`. It is roughly twice as
fast as it used to be (~8m23s to ~4m15s on the reference machine):

- The compiled C runtime is cached under `$HOME/.cache/percy-runtime`, keyed by
  the runtime bytes, the resolved compiler, and the compile flags. Set
  `PURR_RUNTIME_CACHE=off` to disable it, or set it to a directory to relocate
  it.
- The pure lexer, parser, checker, semantic, codegen, native, manifest, and
  embedded-runtime corpora call `t.Parallel()`. Use `-parallel N` to cap
  concurrency.
- The harness caches the stage-1 driver and stage probes under
  `$HOME/.cache/percy-verify/builds`; `PERCY_TEST_CACHE=off` disables that cache.

None of these caches store generated code, so a code change cannot produce a
stale result. The first run after a source change is the slowest; later runs
reuse the caches.

### Release gates and CI

`tools/verify.sh` is the primary acceptance gate for the shipped toolchain: it
uses only the checked-in native seed and basic shell utilities to verify the
fixtures, the native corpus, the CLI commands, and the self-build fixpoint with
no Go and no C compiler. `tools/ci.sh` runs that gate and then the Go reference
suite when Go is available; `sh tools/ci.sh --go-free-only` stops after the
primary gate.

`.github/workflows/verify.yml` runs the same two jobs: a Go-free acceptance job
on `ubuntu-latest` with a PATH restricted to shell utilities, `CC=/nonexistent`,
and `PURR_BOOTSTRAP=/nonexistent`, plus the Go reference suite (`go vet`,
`gofmt`, and `go test ./...`) with Boehm GC installed. Both are required; the Go
job is the reference oracle, not the bootstrap.

To regenerate the embedded runtime after changing `runtime/csrc/`:

```sh
/tmp/purr-bootstrap build tools/embed_runtime.pcy -o /tmp/embed_runtime
/tmp/embed_runtime .
```

---

## Contributing

Read `AGENTS.md` first. In short:

1. `SPEC.md` is the source of truth. If code and specification disagree, the
   specification wins until it is deliberately changed.
2. Never change established language semantics without authorization; update
   `SPEC.md` first and call the change out.
3. Every language feature needs tests, including a `.pcy` program with a matching
   `.expected` file where the behavior is observable.
4. Run `go test ./...`, `go vet ./...`, and `gofmt` before finishing.

The repository is in an early, fast-moving state. Small, focused changes with
clear commit messages are the most useful kind of contribution.

---

## License

Percy is licensed under **GPL-3.0-or-later**. The runtime under `runtime/csrc/`
and `runtime/pcy/` is **MIT**, so compiled programs do not inherit the compiler's
license. See `LICENSE`.
