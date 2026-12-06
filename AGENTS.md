# AGENTS.md

Project instructions for everyone (human or AI) working on Percy.

## Current checkpoint (2026-12-04)

**State:** the language is **Percy**, the tool is **`purr`**, and source files
are **`.pcy`**. The repository is `etokiyra/percylang`; the local checkout is
`~/Projects/percy`. `main` carries the Phase 10.42–10.81 checkpoint: the
offline standard library, the Percy-written `purr` commands, production
diagnostics, the hash-indexed native maps, and the selector peepholes, with the
native and C bootstrap seeds checked in under `bootstrap/`; on Linux x86-64 the
first build needs neither Go nor a C compiler. The uncommitted working tree
adds Phase 10.82 (`std/path.pcy`), Phase 10.83 (`std/sort.pcy`), Phase 10.84
(`std/fs.pcy`), the Phase 10.85 toolchain consolidation, Phase 10.86
(`std/os.pcy`), the Phase 10.87 native seed, the Phase 10.88 Go-free
verification path, the Phase 10.89 corpus/CLI verification, and the Phase 10.90
release gates and platform matrix, the Phase 10.91 parser corpus, the Phase 10.92
checker corpus, the Phase 10.93 loader and codegen corpora, and the Phase 10.94
model, declaration, and native-bad corpora, the Phase 10.95 function corpus, and
the Phase 10.96 expression corpus, the Phase 10.97 platform seam and seed
matrix, the Phase 10.98 syscall seam, the Phase 10.99 file/process syscall
seam, the Phase 10.100 std-visible platform module, the Phase 10.101
architecture encoder module, the Phase 10.102 selector dispatch seam, and the
Phase 10.103 bytes module, the Phase 10.104 encoding module, the Phase 10.105
CSV module, the Phase 10.106 JSON module, the Phase 10.107 clock/time modules,
the Phase 10.108 self-build performance work, the Phase 10.109 unit-error
corpus, the Phase 10.110 codegen directive corpus, the Phase 10.111
loader-environment corpus, the Phase 10.112 output-accumulation directives, the
Phase 10.113 math module, the Phase 10.114 text module, the Phase 10.115
rand module, the Phase 10.116 format module, the Phase 10.117 set module, and
the Phase 10.118 arity diagnostic, and the Phase 10.119 deterministic
read_file directory diagnostic.

**Green:** `go test ./... -count=1 -timeout 60m` passes in full
(`percy/checker`, `percy/cmd/purr`, `percy/codegen`, `percy/lexer`,
`percy/loader`, `percy/parser`, `percy/runtime`), `go vet ./...` is clean, and
`gofmt -l .` prints nothing.

**Last landed:**
- Phase 10.39: `break`/`continue` in the lexers, parsers, checkers, both C
  generators, and the native lowering; `match` emits an `if`/`else if` chain so
  a `break` inside an arm targets the enclosing loop.
- Phase 10.40: `push(array, value)`, the array capacity word, capacity doubling,
  and the C and native runtime paths, with fixtures and corpora.
- Phase 10.41: the full rename to Percy — `.pcy` extension,
  `pcy_*` identifiers, `percy_runtime.{h,c}`, the `percy` Go module,
  `runtime/pcy`, and updated README, VISION, site, and profile.
- Phase 10.42: the standard-library first slice. `std/string.pcy` implements
  `starts_with`, `ends_with`, `contains`, `index_of`, `split`, `join`,
  `replace`, `trim`, `to_upper`, `to_lower`, `repeat`, `int_to_string`, and
  `string_to_int` in Percy over the existing built-ins. Both loaders resolve a
  reserved `std/` import against a discovered standard-library root
  (`PERCY_STD_ROOT`, a source ancestor, the compiler's location, or
  `$HOME/.local`), contain it by that root, and report matching diagnostics.
  The fixture `tests/std_string.pcy` and the native corpus programs
  `stdstring.pcy`, `stdparsefail.pcy`, and `stdoverflow.pcy` cover both
  pipelines.
- Phase 10.43: `remove(map, key)`. The built-in deletes an entry and returns
  whether it existed, with matching checker rules and diagnostics, a C runtime
  table rebuild that keeps open addressing tombstone-free, and a native
  swap-remove over the packed map. `tests/remove.pcy`,
  `tests/native/remove.pcy`, the checker and semantic corpora, and the Percy
  C-generator fixture run cover growth, removal, reinsertion, and both
  pipelines.
- Phase 10.44: `for (ElementType name in array)`. Both parsers lower the loop to
  an indexed `for` over a compiler-generated array temporary, so `break`,
  `continue`, empty arrays, nested arrays, and assignment to the loop variable
  keep their ordinary meanings in both C generators and the native backend. The
  bound uses the compiler-only `$array_length` alias, which the lexer cannot
  spell, so a user function named `length` cannot change it. `tests/foreach.pcy`,
  `tests/native/foreach.pcy`, `tests/native/foreachshadow.pcy`, and the parser,
  checker, semantic, fixture, and native corpora cover it.
- Phase 10.45: array literals, `new Element[] { value, ... }`. The C generators
  emit one runtime call carrying a C compound literal that
  `pcy_rt_array_literal` copies into a fresh array; the native backend allocates
  the same array and stores each element. Empty, scalar, string, byte, nested,
  and struct literals are covered by `tests/array_literal.pcy`,
  `tests/native/arrayliteral.pcy`, and the parser, checker, semantic, expression,
  fixture, and native corpora.
- Phase 10.46: array slices, `array[start..end]`. The parser lowers the range to
  the compiler-only `$array_slice` builtin; both checkers require an array and
  two int bounds, the C runtime copies the half-open range into a fresh array,
  and the native runtime uses a checked slice shell. `tests/slice.pcy`,
  `tests/native/slice.pcy`, `tests/native/slicefail.pcy`, and the parser,
  checker, semantic, fixture, and native corpora cover copies, empty ranges,
  nested and string arrays, and both failure texts.
- Phase 10.47: map iteration, `for (string key in map)`. The parser desugars
  every for-in through the compiler-only `$iter_items` builtin: an array is its
  own iterable, and a map yields a fresh keys array. Both checkers accept an
  array or a map, the C runtime adds `pcy_rt_map_keys`, and the native map shell
  copies its packed keys. `tests/map_iter.pcy`, `tests/native/mapiter.pcy`, and
  the parser, checker, semantic, fixture, and native corpora cover maps, empty
  maps, arrays, and key order independence.
- Phase 10.48: `purr test` and `std/test.pcy`. A project's top-level
  `tests/*.pcy` programs are compiled with the native backend, run with captured
  output, and aggregated; passing output is hidden, failures show status and
  captured streams, and every temporary artifact is removed. `std/test.pcy`
  adds `assert`, `assert_equal_int`, `assert_equal_string`,
  `assert_equal_bool`, and `fail`. `TestPurrPcyTestCommand` covers both toolchain
  builds, pass/fail/compile-failure, help, empty projects, bad usage, and library
  projects.
- Phase 10.49: `purr fmt`. One source file is validated with the Percy lexer and
  parser, then rewritten by a comment-preserving token formatter: four-space
  indentation, one statement per line, canonical operator/delimiter spacing,
  vertical braces and literals, at most one blank line, and exactly one final
  newline. `--check` reports a needed change without writing. The formatter is
  idempotent and leaves invalid files untouched. `TestPurrPcyFmtCommand` covers
  both toolchain builds, comments, match/enum/union/struct/map/slice syntax,
  idempotence, execution after formatting, help, missing files, and invalid
  sources.
- Phase 10.50: additive dependency manifests. `purr/manifest.pcy` accepts one
  optional `[dependencies]` table after `[package]`, validates each
  `name = "version"` entry with the package-name and version rules, rejects
  duplicates and bad tables, and exposes `parse_full_manifest` while
  `parse_manifest` keeps its old `(name, version)` result. A new dependency
  probe, the independent Go oracle, pinned cases, and 3,000 randomized
  both-pipeline cases verify it; existing `build`, `run`, `new`, and `test`
  callers accept manifests with dependencies unchanged.
- Phase 10.51: `purr lock`. The command writes a versioned, deterministic
  `purr.lock` with the root package and direct dependencies sorted bytewise, or
  verifies it without writing with `--check`. Missing or stale lockfiles exit 1;
  an up-to-date one exits 0 silently. `TestPurrPcyLockCommand` covers both
  toolchain builds, sorted output, empty dependencies, updates, help, usage,
  missing manifests, and malformed manifests.
- Phase 10.52: transitive vendor resolution. `purr lock` now reads
  `vendor/<name>/purr.toml` recursively, checks the declared package name and
  exact version, de-duplicates diamonds, rejects version conflicts and cycles,
  sorts the resolved set, and emits `lock_version = 2` with one `[[package]]`
  entry per package. `TestPurrPcyLockTransitive` covers diamonds, conflicts,
  cycles, missing vendors, and name/version mismatches through both builds.
- Phase 10.53: `purr install` and lock-aware project builds. The installer
  resolves from `PERCY_PACKAGE_SOURCE` (default `packages/`), verifies each
  package's FNV-1a CHECKSUM, copies verified trees into `vendor/`, repairs
  mismatched vendor trees, writes `purr.lock`, and supports a non-writing
  `--check`. Project `build`/`run` require an up-to-date lockfile whenever the
  manifest declares dependencies. `TestPurrPcyInstallCommand` covers both
  builds, copy/verify/idempotence/repair, lock generation, and build
  consumption; `TestPurrPcyInstallFailures` covers checksums, missing sources,
  conflicts, and cycles.
- Phase 10.54: package imports and dependency compilation. `import "pkg/<name>"`
  resolves through the nearest project's `vendor/<name>/src/lib.pcy`, and
  `pkg/<name>/<relative>` addresses other modules in the package. Both loaders
  contain package-relative imports by the package root, allow cross-package
  imports, reject traversal and invalid names, and diagnose missing projects,
  vendor roots, or files. `TestPurrPcyPackageImportEndToEnd` installs a
  two-package graph, imports it from `src/main.pcy` and a test, and runs it
  through both Percy builds and the Go C reference; the loader differential
  corpus covers the resolution shapes and errors.
- Phase 10.55: dependency version ranges and local registry fetch. Manifests
  accept exact versions, `^`, `~`, `=`, `>`, `>=`, `<`, `<=`, `*`, and
  space-separated comparators. The resolver reads a versioned
  `<root>/<name>/<version>` index, selects the highest version satisfying every
  range, repeats until stable, and rejects unsatisfiable ranges and cycles.
  `purr fetch` resolves against `PERCY_REGISTRY` (default `registry/`), verifies
  checksums, and populates the `PERCY_PACKAGE_SOURCE` cache; `purr install` then
  installs from that cache. `TestPurrPcyVersionRanges` covers selection and
  conflicts, and `TestPurrPcyFetchCommand` covers fetch, cache verification,
  repair, and install/run.
- Phase 10.56: `purr self build/install` and the installer script.
  `purr self build` compiles `purr.pcy` with the running native compiler;
  `purr self install` builds into `<prefix>/bin/purr`, copies `std/` into
  `<prefix>/lib/percy/std`, and uses the installed binary to rebuild `purr.pcy`
  as a bootstrap check. `tools/install.sh` wraps the install with an existing
  bootstrap. `TestPurrPcySelfCommand` covers both toolchain builds,
  deterministic staged output, installed layout, the standard library, and the
  installed binary rebuilding the compiler. The initial bootstrap binary is
  still an external input; a checked-in seed/download artifact remains.
- Phase 10.57: the Go-free C bootstrap seed. `bootstrap/purr_seed.c` is the
  generated C for `purr.pcy`, byte-identical to the Go reference's output.
  `tools/build_seed.sh` compiles it once with `CC` and the MIT runtime;
  `tools/install.sh` falls back to the seed when no bootstrap `purr` exists.
  `TestBootstrapSeedMatchesSource` rejects a stale seed,
  `TestBootstrapSeedBuildsToolchain` compiles it, builds/runs a program, and
  rebuilds the compiler, and `TestInstallerFallsBackToSeed` installs without a
  bootstrap binary. The first build now needs only a C compiler and Boehm GC,
  not Go.
- Phase 10.58: versioned seed updates. `bootstrap/seed.toml` records the seed
  version, file, and SHA-256; `std/sha256.pcy` implements SHA-256 in Percy.
  `purr self update --index <dir>` verifies and installs a local index,
  `tools/update_seed.sh` does the same for the installer with `sha256sum`, and
  `PERCY_SEED_INDEX` wires it into `tools/install.sh`. `file://` works; network
  seed URLs report that transport is not implemented. Tests cover the manifest
  digest, stale/corrupt indexes, local updates, the shell verifier, seed
  builds, and installer fallback.
- Phase 10.59: native networking and HTTP/1.1. `std/net.pcy` implements IPv4 TCP
  client sockets in Percy over the trusted `syscall` surface; a module loaded
  from the standard-library root carries a trust marker, so user modules still
  cannot use raw intrinsics. `std/http.pcy` adds a minimal HTTP/1.1 GET client
  with Content-Length and connection-close bodies. `purr self update` now
  fetches `http://` seed indexes and artifacts through this client. The C and
  native syscall wrappers both return negative errno values, so failure text
  agrees. `TestPercyHTTPClientBothPipelines` covers 200/404, `localhost`,
  refused connections, and HTTPS rejection; the seed update test covers an HTTP
  index.
- Phase 10.60: DNS A-record resolution. `std/net.pcy` now builds a UDP DNS
  query, uses `PERCY_DNS_SERVER` or the first `/etc/resolv.conf` nameserver,
  polls with a two-second timeout, handles compressed names and CNAME chains,
  and returns the first A record. `tcp_connect` resolves non-literal hosts, so
  `std/http.pcy` and `purr self update` work with host names. A local UDP DNS
  fixture and an HTTP server verify host-name fetches through both pipelines,
  and a missing A record reports `DNS has no A record for <host>`.
- Phase 10.61: chunked responses and the authenticated HTTP registry.
  `std/http.pcy` gained `http_request(method, url, headers, body)` with
  request bodies and header lines, plus `Transfer-Encoding: chunked` decoding
  with chunk extensions and the zero-size terminator; `http_get` is now its
  shorthand. `purr/bundle.pcy` defines a deterministic text bundle for one
  package tree (hex-encoded file bytes, validated relative paths and lengths).
  `purr publish <name> <version>` uploads a bundle with
  `PUT /package/<name>/<version>` and a `PERCY_REGISTRY_TOKEN` bearer token;
  `purr fetch` against an `http://` `PERCY_REGISTRY` reads `GET /index`, then
  downloads and verifies each bundle and its `CHECKSUM`. A `401`/`403` reports
  a rejected token, and `https://` reports that TLS is not implemented. The
  both-pipeline registry test publishes two packages, fetches, installs, and
  runs a project that imports them; the HTTP test covers chunked bodies.
- Phase 10.62: configurable network deadlines. `std/net.pcy` gained
  `net_now_millis` over `CLOCK_MONOTONIC`, `tcp_send_deadline` and
  `tcp_receive_deadline` with poll-based readiness and per-loop remaining-time
  recomputation, and `PERCY_DNS_TIMEOUT_MS` (default 2000). `std/http.pcy`
  computes one deadline from `PERCY_HTTP_TIMEOUT_MS` (default 30000, zero
  disables) and shares it across the request write and every response read.
  The pollfd event field is now little-endian; the previous big-endian write
  silently requested `POLLWRNORM`/`POLLMSG`, so the DNS timeout had never
  actually fired. `TestPercyHTTPTimeoutBothPipelines` uses a stalled TCP server
  and `TestPercyDNSTimeoutBothPipelines` a stalled UDP resolver, both through
  the C and native pipelines.
- Phase 10.63: `std/crypto.pcy`, the first TLS prerequisite. `std/sha256.pcy`
  gained `sha256_bytes` (a `byte[]` digest, since digests can contain NUL) and
  `sha256_hex` now wraps it. `std/crypto.pcy` adds HMAC-SHA256, RFC 5869
  HKDF-SHA256, constant-time comparison, and hex encode/decode over `byte[]`.
  `TestPercyCryptoBothPipelines` checks RFC 4231 and RFC 5869 vectors,
  randomized inputs, the 64-byte block boundary, long keys, an 82-byte HKDF
  output spanning three blocks, and invalid hex against a Go oracle through
  both pipelines.
- Phase 10.64: ChaCha20-Poly1305 AEAD. `std/crypto.pcy` gained
  `chacha20_xor`, `poly1305`, and the `AeadResult`-returning
  `chacha20_poly1305_encrypt`/`_decrypt` with constant-time tag checks and
  exact RFC 8439 MAC framing (byte-length fields, not bit lengths). The
  implementation is branch-free over key, nonce, and message bytes.
  `TestPercyChaCha20Poly1305BothPipelines` anchors the Go big-integer oracle to
  RFC 8439's ciphertext and tag, then compares Percy across random keys,
  nonces, AAD, and sizes 0–1024, round trips, tampered tags, and all error
  paths through both pipelines. A wrong bit-length MAC field was caught by the
  RFC anchor before landing.
- Phase 10.65: X.509 parsing and RSA signature verification. `std/bigint.pcy`
  implements 24-bit-limb unsigned big integers with Montgomery multiplication
  and `big_modexp_bytes`, verified against `math/big` for 1–256-byte moduli.
  `std/x509.pcy` parses DER certificates (TBS bytes, signature and algorithm
  OIDs, issuer/subject DER, serial, validity text, SPKI, basicConstraints,
  DNS SANs) and verifies `sha256WithRSAEncryption` (PKCS#1 v1.5) and
  `RSASSA-PSS` with SHA-256/MGF1-SHA256/32-byte salt, accepting both implicit
  and explicit saltLength encodings. ECDSA and SHA-384/512 report explicit
  unsupported errors. `TestPercyX509BothPipelines` generates CA/leaf,
  RSA-PSS, ECDSA, and SHA-384 certificates with Go's crypto/x509 and compares
  parsed fields, valid signatures, wrong-key/tampered-TBS/tampered-signature
  failures, and unsupported paths through both pipelines.
- Phase 10.66: ECDSA P-256 verification. `std/bigint.pcy` gained `BigContext`
  Montgomery contexts, `big_context_modexp(_montgomery)`, and modular
  add/sub/mul/reduce. `std/ec.pcy` implements NIST P-256 ECDSA verification
  with Jacobian coordinates, SEC 1 scalar arithmetic, curve-point validation,
  Fermat inversions, and uncompressed point parsing. `std/x509.pcy` now
  dispatches `ecdsa-with-SHA256` certificates through the new module, checks
  the subjectPublicKeyInfo curve OID, and treats ECDSA signatures with RSA
  keys as invalid. `TestPercyECDSABothPipelines` covers random keys and
  messages, tampered messages/scalars, off-curve points, and compressed-point
  rejection; the X.509 test covers P-256 CA/leaf chains plus P-384 unsupported
  messages through both pipelines.
- Phase 10.67: native string compound assignment. The native lowering now
  appends string struct fields and string map values with `+=` through the
  same runtime concatenation used for locals and array elements, closing the
  last C/native compound-assignment gap. `tests/string_field.pcy` and
  `tests/string_map.pcy` (with expected output) plus their `tests/native`
  copies run through the C pipeline, both C generators, and the native
  backend; the fixtures list and native corpus grow to sixteen and the
  whole suite stays green.
- Phase 10.68: `eprint(float)`. The native float writer chain now takes the
  output descriptor as a parameter (`$fwrite1(blob, fd)`,
  `$float_wchar/wdigit/wdigits/write/write_special`, `$print_float_raw`), so
  `print` passes 1 and `eprint` passes 2 through the same `%g` formatter. The
  print-kind prescan now counts `eprint` arguments too, and multi-argument
  `print` passes the descriptor to the raw float writer.
  `tests/native/eprint.pcy` gained zero/-0, fractions, a repeating decimal,
  mixed values, and a scientific value; the corpus compares stdout and
  stderr byte-for-byte with the C pipeline.
- Phase 10.69: `std/array.pcy`. The module adds int and string families for
  `contains`, `index_of`, `sum` (int only), `copy`, `reverse`, and `concat`
  over `length` and indexing, returning fresh arrays so results never alias
  inputs. `tests/std_array.pcy` covers empty arrays, duplicates, negatives,
  empty string elements, copies, reversals, concatenation, and alias
  independence; it runs through the reference C pipeline, the fully
  Percy-written loader/checker/generator pipeline
  (`TestPercyLoaderStandardArrayFullPipeline`), and the native backend
  (`tests/native/stdarray.pcy`). The standard library now has ten modules.
- Phase 10.70: `std/io.pcy`. The module narrows the `try_*` file and directory
  built-ins into `IoText`, `IoNames`, `IoStatus`, and `IoInfo`/`IoEntry`,
  adding `read_text`, `read_lines`, `write_text`, `write_bytes`, `write_lines`,
  `info`, `exists`, `file_size`, `make_directory`, `list_directory`,
  `remove_path`, and `current_directory`. `tests/std_io.pcy` covers text,
  line, and byte round trips, trailing-newline rules, missing paths,
  directory creation/listing, sizes, failure paths, and cleanup through the
  reference C pipeline, the fully Percy-written pipeline (three modules), and
  the native backend (`tests/native/stdio.pcy`). The standard library now has
  eleven modules.
- Phase 10.71: `std/map.pcy`. The module adds int and string families for
  `get_or`, `keys`, sorted keys, values, `merge` (right wins), and `copy` over
  `has`, `remove`, `length`, and map iteration. Key order is explicitly
  unspecified except in `sorted_keys_*`, which sorts bytewise locally.
  `tests/std_map.pcy` covers present/absent/zero/empty-key lookups, empty
  maps, merge precedence, copy independence, and both value types through the
  reference pipeline, the fully Percy-written pipeline (two modules), and the
  native backend (`tests/native/stdmap.pcy`). The standard library now has
  twelve modules.
- Phase 10.72: multi-file and directory `purr fmt`. The command accepts one or
  more paths: a file is formatted regardless of extension, and a directory
  contributes every `.pcy` file beneath it in sorted depth-first order.
  Symbolic links are not followed, `--check` prints each non-canonical path
  and aggregates exit 1, empty directories succeed, and missing paths report
  `no such file or directory`. `purr/fmt.pcy` gained `fmt_collect` and a
  suffix filter; `purr/cli.pcy` and the formatter help name `<path>...`.
  `TestPurrPcyFmtDirectories` covers both toolchain builds, traversal order,
  `.pcy` filtering, non-source files, top-level non-`.pcy` files, multiple
  explicit files, empty directories, missing paths, and help.
- Phase 10.73: `purr doc`. The new `purr/doc.pcy` lexes and parses one file
  with the Percy-written stages and prints deterministic Markdown for its
  public functions, structs, enums, and unions. Signatures render array and
  map types, struct/enum/union bodies, and optional return types; a contiguous
  `//` run directly above a declaration becomes its description. The command
  is wired through `purr/cli.pcy` with its own help and usage, and syntax or
  read errors use `purr doc: <file>:<line>:<column>: ...`. `TestPurrPcyDocCommand`
  covers both toolchain builds, comment adjacency, visibility filtering,
  signatures, empty output, help, usage, missing files, and parse errors.
  Multi-file/project output and HTML remain deferred.
- Phase 10.74: clearer `purr test` reporting. The report moved to stdout with
  `ok    <file>` passes, `FAIL  <file> (status n|build|run)` failures, labeled
  `stdout:`/`stderr:` captured sections, a singular/plural totals line, and a
  final `ok`/`FAILED` verdict. `--list` prints selected test names without
  compiling, and one positional pattern filters by file-name substring.
  `TestPurrPcyTestCommand` now asserts the exact list, filtered-list, and
  filtered-run outputs through both toolchain builds, the failure report
  shape, and the verdicts; the library-project test keeps its coverage.
- Phase 10.75: project-wide `purr doc`. `purr/doc.pcy` now discovers every
  `.pcy` file beneath a directory in sorted depth-first order (or takes one
  file), writes mirrored `.md` files into `<path>/docs` or `-o <dir>`, and
  creates `index.md` with one link per module. Relative paths become titles;
  missing output parents are created; an empty selection prints
  `no sources found` without creating output. `TestPurrPcyDocProject` covers
  discovery order, module contents, the index, default and `-o` output,
  single-file `-o`, empty input, missing paths, and usage errors through both
  toolchain builds.
- Phase 10.76: richer `purr test` selection. Any number of positional patterns
  now select tests: plain substrings, `*`/`?` globs, and leading-`!`
  exclusions (exclusions win, empty include lists select everything). A source
  line comment starting with `// purr:skip` marks a test skipped without
  compiling it; the rest of the line is the reason. The report gained
  `skip  <file>` lines, `--list` annotations, and a passed/failed/skipped
  totals line, and exits 0 when nothing failed even with skips.
  `TestPurrPcyTestSelection` covers globs, `?`, exclusions, skip reasons,
  bare markers, an excluded-all selection, and a bare `!` through both
  toolchain builds.
- Phase 10.77: production diagnostics, first slice. `purr/diagnostic.pcy`
  renders loader and checker errors as the unchanged position header, a
  source line with a sized gutter, a caret at the reported column, and
  kind-level `note`/`help` lines for the checker. `purr/build.pcy` maps every
  `ErrorKind` to static advice and falls back to the one-line header when the
  file cannot be read or the line is past the end. `TestPurrPcyDiagnostics`
  covers undefined names, type mismatches, parser and lexer errors, ordering,
  exact excerpt/caret text, advice presence/absence, and `run` through both
  toolchain builds; the Go/Percy parity tests now compare diagnostic headers
  instead of whole stderr.
- Phase 10.78: native-backend diagnostics. `purr/diagnostic.pcy` gained a
  `file:line:column: message` parser, and `purr/build.pcy` now renders
  positioned lowering failures with an excerpt. A missing entry point adds a
  note and `fn main()` suggestion; unsupported constructs add rewrite advice.
  Scene validation, selection, and assembly failures render as
  `native backend error during <stage>` with an internal-failure note and a
  report request. `TestPurrPcyDiagnostics` covers the no-entry lowering excerpt
  and advice through both toolchain builds, and the Go/Percy parity test now
  requires an excerpt for that case too.
- Phase 10.79: multi-span diagnostics and name suggestions. `CheckError`
  gained an underlined span length, optional replacement text, and an optional
  related span. The checker suggests the closest visible name for undefined
  identifiers and functions using deterministic Levenshtein matching, and
  duplicate top-level declarations carry the earlier position. The renderer
  underlines whole spans with `^`, replaces the advice with
  `replace the highlighted span with "<name>"`, and appends a second excerpt
  for related spans. `TestPurrPcyDiagnostics` covers name and function
  suggestions, span underlines, and the duplicate related excerpt through both
  toolchain builds; checker and semantic differential corpora stay green.
- Phase 10.80: hash-indexed native maps. The map object gained a sixth word
  for an open-addressed 64-bit index beside the packed key/value buffers.
  `$map_hash` implements 64-bit FNV-1a; `$map_find` probes with tombstones and
  confirms candidates with content equality; `$map_index_insert` fills empty
  or tombstoned slots; growth reindexes every live entry; swap-remove
  tombstones the removed key, repoints the moved entry, and clears the vacated
  key and value bytes. `tools/bench/map_lookup.pcy` measures 4,000 hits and
  4,000 misses: 4 ms and 5 ms with the index against 343 ms and 384 ms with
  the previous linear table. The existing map, remove, iteration, string-map,
  and missing-key corpora stay byte-identical to the C pipeline. The
  `purr-pcy-percy` test-build cache key now includes `selfhost/`: the built
  toolchain embeds those modules, so omitting them could serve a stale binary
  after a native-runtime change and make the self-build determinism check
  compare different compilers.
- Phase 10.81: selector instruction peepholes. `ConstInt` values in the signed
  32-bit range store directly as `mov [slot], imm32`; zero uses `xor eax,eax`
  plus the slot store and keeps `rax` cached; larger values keep `movabs`.
  `Copy` with identical target and source emits nothing, and the four raw
  load/store forms omit a zero displacement. The self-build ELF fell from
  2,918,000 to 2,697,016 bytes (7.6%) and a compiled map benchmark from 75,696
  to 67,504 bytes (10.8%), with self-build time unchanged within noise. The
  native corpus, self-build determinism, fixpoint, and full suite stay green.
- Phase 10.82: `std/path.pcy`. `path_is_absolute`, `path_clean`, `path_join`,
  `path_join_all`, `path_base`, `path_dir`, and `path_extension` implement pure
  lexical POSIX path rules over byte strings; the `path_` prefix avoids the
  shared-namespace collision with `std/string.pcy`'s `join` and the compiler's
  loader `join_path`. Cleaning folds `.` and `..` lexically, keeps leading `..`
  in relative paths, and never climbs above `/`. `tests/std_path.pcy` and `tests/native/stdpath.pcy` cover the
  edges, the fully Percy-written loader pipeline runs the module
  (`TestPercyLoaderStandardPathFullPipeline`), and
  `TestStdPathMatchesFilepath` compares 400 generated cases plus fixed edges
  with Go's `path/filepath` through both the C and native pipelines.
- Phase 10.83: `std/sort.pcy`. `sort_int` and `sort_string` order arrays in
  place with a stable merge sort, and `sorted_int`/`sorted_string` return fresh
  sorted copies without changing the input. Ints sort by signed value and
  strings bytewise, so `"A"` precedes `"a"` and prefixes precede longer
  elements. `tests/std_sort.pcy` and `tests/native/stdsort.pcy` cover empty,
  single, ordered, reversed, duplicate, and prefix cases; the fully
  Percy-written loader pipeline runs the module
  (`TestPercyLoaderStandardSortFullPipeline`, three modules); and
  `TestStdSortMatchesGoSort` compares 300 generated integers and 300 generated
  strings with Go's `sort.Ints`/`sort.Strings` through both pipelines.
- Phase 10.84: `std/fs.pcy`. `fs_walk` lists every descendant in sorted
  depth-first order, `fs_walk_files` keeps the regular files,
  `fs_ensure_directory` creates missing parents, and `fs_remove_tree` deletes a
  tree idempotently. Symbolic links are never followed: walks list links
  without descending, `fs_walk_files` omits them, and `fs_remove_tree` removes
  the link rather than its target. `tests/std_fs.pcy` and `tests/native/stdfs.pcy` cover the operations
  and failures; the fully Percy-written loader pipeline runs the module
  (`TestPercyLoaderStandardFsFullPipeline`, five modules); and
  `TestStdFsMatchesWalk` compares random trees with an independent
  operating-system walk through both pipelines and checks link-target safety.
- Phase 10.85: toolchain and stdlib consolidation. `std/map.pcy`'s sorted-key
  helpers call `std/sort.pcy` instead of a private insertion sort;
  `purr/fmt.pcy` collects directory inputs through `std/fs`'s sorted
  regular-file walk; `purr/doc.pcy` discovers modules through the same walk,
  derives project-relative titles lexically, and creates output directories
  through `std/fs` instead of local copies. The path and fs helpers gained
  `path_`/`fs_` prefixes and the compiler-reserved runtime writers became
  `runtime_write_executable`/`runtime_write_bytes`, because every public
  declaration shares one program namespace with the toolchain. The bootstrap
  seed was regenerated; the fmt, doc, map, path, sort, and fs tests stay green.
- Phase 10.86: `std/os.pcy`. `os_env`/`os_env_or`, `os_run`,
  `os_run_capture`, `os_temp_directory`, and `os_succeeded` wrap the
  recoverable environment, process, and temporary-directory built-ins in
  `OsEnvironment`, `OsRun`, `OsCapture`, and `OsTempDirectory` unions.
  Processes run directly with inherited environment and streams; captured
  streams have `/dev/null` stdin and the 16 MiB cap, and only start failures
  are `Failed`. `tests/std_os.pcy` and `tests/native/stdos.pcy` cover unset and
  invalid environment names, exits, missing programs, captured and empty
  streams, and accepted/rejected temporary prefixes; the fully Percy-written
  loader pipeline runs the module (`TestPercyLoaderStandardOsFullPipeline`,
  six modules); and `TestStdOsMatchesSystem` compares environment, run,
  capture, and temp behavior with the operating system through both pipelines.
- Phase 10.87: the native bootstrap seed. `bootstrap/purr_seed_linux_amd64` is a
  static ELF written by the native backend from `purr.pcy`, indexed by
  `bootstrap/native_seed.toml` with its SHA-256 and `linux/amd64` platform.
  `tools/install.sh` verifies and runs it on Linux x86-64, so the first build
  needs no Go and no C compiler; other platforms or a missing/corrupt seed fall
  back to the C seed. `TestNativeBootstrapSeedMatchesSource` regenerates the ELF
  through the native backend and rejects drift, `TestNativeBootstrapSeedManifest`
  checks the digest, and `TestInstallerUsesNativeSeedWithoutGoOrC` installs from
  a PATH holding only basic shell utilities (no `go`, no `cc`, `CC=/nonexistent`)
  and builds and runs a program with the installed binary.
- Phase 10.88: Go-free verification. `tools/verify.sh` installs the toolchain
  from the native seed, then builds and runs every fixture and
  `tests/modules`, compares the output with the `.expected` files, and rebuilds
  `purr.pcy` twice to check the native self-build fixpoint, using only a POSIX
  shell and basic file utilities. `TestGoFreeVerificationInCleanCopy` copies
  the shipped compiler, standard library, seeds, tools, and fixtures into a
  clean directory and runs the script with a PATH that contains no Go and no C
  compiler. Toolchain-dependent tests that do not compare against the Go
  reference now start from the checked-in native seed (std crypto, AEAD,
  bigint, DNS, ECDSA, HTTP, timeouts, X509; run temp cleanup, install and test
  failures, native standard library, seed update, and the zero-dependency
  rung); explicit Go-vs-Percy parity and oracle tests keep the Go pipeline.
- Phase 10.89: corpus and CLI verification. Every `tests/native/*.pcy` program
  now has a checked-in `<name>.expected` (stdout) plus optional `<name>.status`,
  `<name>.stderr`, and `<name>.args`; `tools/update_native_expectations.sh`
  regenerates them from the native seed, and `TestNativeProbeLowerCorpus`
  compares the native run with both the C reference and the checked-in
  expectation. `tools/verify.sh` runs all 94 corpus programs and compares
  `help`, `new`+project `run`, `test`, `doc`, and `fmt` against checked-in
  outputs under `tests/cli/`. `TestNativeSeedReleaseFlow` installs from the seed
  in a clean copy with no Go or C compiler, scaffolds and runs a project, runs
  its tests, and requires the seed-driven rebuild to be byte-identical.
- Phase 10.90: release gates and the platform matrix. `tools/ci.sh` makes the
  Go-free `tools/verify.sh` gate the primary acceptance path and then runs the
  Go reference suite when Go is available; `.github/workflows/verify.yml` runs
  a Go-free job with a PATH restricted to shell utilities and a reference job
  (`go vet`, `gofmt`, `go test ./...`) with Boehm GC. `PLATFORMS.md` records the
  supported matrix honestly: only Linux x86-64 produces runnable programs today,
  because the native backend emits x86-64 ELF and the runtime makes Linux
  syscalls; the C seed builds the compiler on another host but does not change
  the target. The plan covers the platform seam, an AArch64 backend,
  `bootstrap/seeds/<os>_<arch>/` selection, and a per-platform CI matrix.
- Phase 10.91: the first ported reference corpus. `tests/parser/` holds 27
  checked-in parser cases (valid canonical AST renderings and lexical/syntax
  diagnostics) with expectations generated from the Percy-written parser by
  `tools/update_parser_expectations.sh`. `tools/verify.sh` builds
  `selfhost/parse.pcy` with the installed toolchain and checks every case
  without Go; `TestParserCorpusMatchesReference` parses the same cases with the
  Go reference and requires byte-identical output, keeping the Go differential
  test as the cross-check. The corpus is ASCII-only so columns and quoted text
  compare exactly.
- Phase 10.92: the checker corpus. `tests/checker/` holds 30 checked-in cases
  (16 valid programs and 14 diagnostics, including a two-module visibility
  case) with expectations generated from the Percy-written checker driver,
  `selfhost/check.pcy`, by `tools/update_checker_expectations.sh`. Each case
  supplies `input.txt` and an optional `<name>.import.pcy` as `input2.txt`
  (empty otherwise, which is inert). `tools/verify.sh` builds the checker with
  the installed toolchain and checks every case without Go;
  `TestCheckerCorpusMatchesReference` checks the same cases with the Go
  reference and requires byte-identical rendering. The corpus is ASCII-only.
- Phase 10.93: loader and codegen corpora. `tests/loader/` holds 13 module
  trees (single file, chains, diamonds, duplicates, relative and normalized
  spellings, nested directories, cycles, missing imports, outside-root
  traversal, lex and parse errors, and a missing root) whose loader rendering
  is checked in with the corpus path as a `%LOADER%` placeholder;
  `tools/update_loader_expectations.sh` regenerates them and
  `TestLoaderCorpusMatchesReference` compares them with the reference loader.
  `tests/codegen/` holds 5 complete C units (minimal, printing, structs, enums,
  and collections) emitted through `selfhost/loadunit.pcy`;
  `tools/update_codegen_expectations.sh` regenerates them and
  `TestCodegenCorpusMatchesReference` generates the same units with the
  reference loader, checker, and generator. `tools/verify.sh` runs both groups
  with no Go.
- Phase 10.94: model, declaration, and native-bad corpora. `tests/semantics/`
  holds 5 checked-in semantic-model renderings and `tests/declarations/` 4
  declaration-section renderings, generated by `selfhost/semantics.pcy` and
  `selfhost/declarations.pcy` through
  `tools/update_model_expectations.sh`; the Go cross-checks compare them with
  `referenceModel` and `referenceDeclarations`. The 7
  `tests/native/bad/*.pcy` lowering diagnostics now have checked-in
  `%BAD%`-placeholder expectations generated by
  `tools/update_native_bad_expectations.sh`, and
  `TestNativeProbeLowerFailures` reads them instead of hardcoded message
  tables. `tools/verify.sh` runs all three groups with no Go.
- Phase 10.95: the function-body corpus, covering the expression and call
  emitters. `tests/functions/` holds 5 checked-in cases (expressions and every
  operator family, direct and nested calls, a cross-module call, control flow
  with enum/union matches, and struct/array/map rendering). Expectations are
  the literal pool plus `=== functions ===` bodies emitted by
  `selfhost/functions.pcy`, regenerated by
  `tools/update_function_expectations.sh`;
  `TestFunctionsCorpusMatchesReference` reconstructs the same text from the
  reference generator’s pool and definitions and requires byte equality.
  `tools/verify.sh` runs the group with no Go.
- Phase 10.96: the line-level expression corpus. `tests/expressions/` holds 6
  checked-in cases from `selfhost/expressions.pcy` (all operators and call
  shapes, cross-module calls, control flow, struct/array/map/member/index
  kinds, and literals). The expectation is the full `expr`/`fail` line stream
  plus the literal pool, regenerated by
  `tools/update_expression_expectations.sh`.
  `TestExpressionsCorpusMatchesReference` rebuilds the expected lines with
  `referenceExpressions`, checks every line’s kind and position and every
  compared rendering, and compares the pool with the reference literal pool.
  `tools/verify.sh` runs the group with no Go.

- Phase 10.97: the platform seam and seed matrix. `selfhost/native/platform.pcy`
  now owns the ELF class, data encoding, machine value, segment bases, page
  size, and header size, and `selfhost/native/elf.pcy` consumes them; the seed
  remains byte-identical aside from the compiler's changed code, and the native
  fixpoint holds. Seeds moved to `bootstrap/seeds/<os>_<arch>/{purr_seed,
  seed.toml}`; `tools/install.sh` and the new
  `tools/update_native_seed.sh` select the directory from `uname`, and
  `PERCY_NATIVE_SEED_DIR` overrides it. Only `linux_amd64` is populated; the
  selector encodings and runtime syscall numbers remain x86-64-specific, which
  is the next seam step before an AArch64 target.
- Phase 10.98: the syscall seam. `selfhost/native/platform.pcy` now owns the
  `mmap`, `write`, `exit`, and `exit_group` syscall numbers, and the heap,
  `print`/`eprint`, and `exit` shells consume them through `syscall_*`
  functions. The compiled ELFs for `fizzbuzz`, `std_string`, and `maps` are
  byte-identical before and after, and the native self-build fixpoint holds.
  The remaining file/process/network syscall numbers and the selector's
  x86-64 instruction encodings still live in `runtime.pcy` and `selector.pcy`.
  The AArch64 selector and `bootstrap/seeds/linux_aarch64/` are blocked in this
  environment: only `qemu-system-x86_64` is installed, so an arm64 artifact
  cannot be executed or verified, and an unverified seed is not acceptable.
- Phase 10.99: the file, process, and polling syscall seam. `platform.pcy` now
  defines every syscall number `runtime.pcy` uses for files, directories,
  processes, polling, and randomness: open, read, close, stat, fstat, lstat,
  poll, lseek, access, dup2, fork, execve, wait4, kill, getcwd, mkdir, rmdir,
  unlink, umask, getdents64, pipe2, and getrandom, plus mmap, write, exit, and
  exit_group. Compiled ELFs for 13 fixtures covering files, directories,
  processes, captures, and temporary directories are byte-identical before and
  after; the native fixpoint holds; both seeds were regenerated.
  `TestNativeRuntimeSyscallsComeFromPlatform` rejects a reintroduced literal.
  Network and clock syscall numbers live in `std/net.pcy` as user-space
  constants and need a std-visible platform module, which remains open.
- Phase 10.100: the std-visible platform module. `std/platform.pcy` exposes the
  Linux x86-64 clock, poll, socket, close, read/write, address-family, and
  socket-type constants through `linux_*` functions, and `std/net.pcy` imports
  it instead of spelling inline syscall numbers.
  `TestStdNetSyscallsUsePlatform` rejects a reintroduced literal, the HTTP, DNS,
  and timeout tests pass through both pipelines, and both seeds were
  regenerated with the larger module set. The module is Linux x86-64 only and
  carries exactly the constants `std/net` uses; `sendto`, `recvfrom`, and
  `setsockopt` are added when used.
- Phase 10.101: the architecture encoder module. `selfhost/native/buffer.pcy`
  now holds the `Bytes` buffer and its byte/hex/integer/string appenders, and
  `selfhost/native/x86_64.pcy` holds the instruction-byte encoders
  (`push_slot_operand`, the mov/cmp/idiv/ucomisd forms, syscall argument
  registers, `movabs_rax`, and the 32/64-bit patchers). `selector.pcy` imports
  both; `elf.pcy` and `native.pcy` import the buffer. Compiled ELFs for
  arithmetic, strings, maps, files, processes, captures, directories, and temp
  directories are byte-identical before and after, the native fixpoint holds,
  and both seeds were regenerated. Frame layout, scene walking, and the
  instruction-to-sequence lowering remain in `selector.pcy` and are the next
  architecture-specific pieces; the AArch64 module is still blocked by the
  missing arm64 runner.
- Phase 10.102: the selector dispatch seam. `selector.pcy` is now a small
  target dispatcher: it imports the architecture module and forwards
  `select_scene` to `x86_64_select_scene`. All scene lowering, frame layout,
  instruction-to-sequence lowering, and byte encoders live in
  `selfhost/native/x86_64.pcy`, which imports the architecture-neutral
  `buffer.pcy` and the scene types. Compiled ELFs for arithmetic, strings,
  maps, files, processes, captures, directories, and temp directories are
  byte-identical before and after, the native fixpoint holds, and both seeds
  were regenerated. Registering a second target now means adding an
  architecture module with the same entry point and a dispatch branch; the
  AArch64 module itself remains blocked by the missing arm64 runner.
- Phase 10.103: `std/bytes.pcy`. `bytes_index_of`, `bytes_contains`,
  `bytes_slice`, `bytes_concat`, `bytes_equal`, `bytes_hex`, and
  `bytes_from_hex` provide content-based byte-array helpers; array results are
  fresh, and decoding returns a `BytesDecode` union with deterministic odd-length
  and non-hex failures. `tests/std_bytes.pcy` and `tests/native/stdbytes.pcy`
  cover empty arrays and needles, overlapping needles, slices, concatenation,
  alias independence, equality, hex round trips, and both failure paths; the
  fully Percy-written pipeline runs the module
  (`TestPercyLoaderStandardBytesFullPipeline`, two modules). The standard
  library now has eighteen modules, and the Go-free verifier picks up the new
  fixture and corpus program automatically.
- Phase 10.104: `std/encoding.pcy`. `base64_encode` and `base64_decode` provide
  standard RFC 4648 base64 with `=` padding; decoding accepts padded and
  unpadded text and returns a `Base64Decode` union for invalid lengths,
  non-alphabet bytes, and misplaced padding. `tests/std_encoding.pcy` and
  `tests/native/stdencoding.pcy` cover the RFC vectors, all 256 byte values, a
  full round trip, unpadded and empty input, and every failure path; the fully
  Percy-written pipeline runs the module
  (`TestPercyLoaderStandardEncodingFullPipeline`, three modules). The standard
  library now has nineteen modules, and the Go-free verifier picks up the new
  fixture and corpus program automatically.
- Phase 10.105: `std/csv.pcy`. `csv_encode_row`, `csv_encode`, and `csv_parse`
  provide RFC 4180-style records over `string[][]`; fields containing commas,
  quotes, CR, or LF are quoted with doubled quotes, parsing accepts LF/CRLF and
  multiline quoted fields, and malformed input returns a `CsvResult` with the
  first error's line, column, and message. `tests/std_csv.pcy` and
  `tests/native/stdcsv.pcy` cover encoding, quoted/multiline/CRLF/empty/
  blank-line/trailing-comma parsing, and all three failures; the fully
  Percy-written pipeline runs the module
  (`TestPercyLoaderStandardCsvFullPipeline`, three modules). The standard
  library now has twenty modules, and the Go-free verifier picks up the new
  fixture and corpus program automatically.
- Phase 10.106: `std/json.pcy`. `JsonValue` (`Null`, `Bool`, integer `Number`,
  `Text`, ordered `Array`, ordered `Object`), `json_encode`, and `json_decode`
  provide deterministic JSON with a `JsonParseResult` carrying one-based error
  positions. Encoding escapes control bytes; decoding accepts `\u` escapes as
  UTF-8 and rejects fractional/exponent numbers, surrogate escapes, and nesting
  deeper than 128 with deterministic messages. `tests/std_json.pcy` and
  `tests/native/stdjson.pcy` cover every kind, ordered objects, nested round
  trips, whitespace, and fifteen failure paths; the fully Percy-written pipeline
  runs the module (`TestPercyLoaderStandardJsonFullPipeline`, three modules).
  The standard library now has twenty-one modules, and the Go-free verifier
  picks up the new fixture and corpus program automatically.
- Phase 10.107: `std/clock.pcy` and `std/time.pcy`. `clock_now_millis` reads
  `CLOCK_MONOTONIC` through the trusted syscall surface, and `std/net`'s
  `net_now_millis` now delegates to it. The trust rule was extended from
  `std/net.pcy` to `std/clock.pcy` in both checkers. `time_format_rfc3339`
  renders UTC timestamps (including negative epochs), `time_parse_rfc3339`
  accepts offsets, an ignored fractional second, and `t`/`z` case variants and
  returns a `TimeParseResult` with the first error's one-based byte position,
  and `time_now_millis` exposes the monotonic clock. `tests/std_time.pcy` and
  `tests/native/stdtime.pcy` cover formatting, offsets, leap day, fractions,
  failures, and the monotonic check; the fully Percy-written pipeline runs the
  module (`TestPercyLoaderStandardTimeFullPipeline`, five modules). The standard
  library now has twenty-three modules, and both seeds were regenerated for the
  trust change.
- Phase 10.108: compiler self-build performance. Profiling the native
  self-build showed `check_scene` taking about 30.3s of a 32s build: every
  label was checked by rescanning all instructions (quadratic), and every
  instruction built its diagnostic position string and role concatenations
  even when valid. `defined_labels` now marks labels in one pass, and the
  scene-check helpers take the function and instruction index and build the
  position only on failure, preserving every diagnostic byte. `buffer.pcy`
  appenders also reserve capacity once and write directly instead of checking
  per byte. The native self-build fell from ~32s to ~2.5s (~13x), compiled
  program ELFs and all failure messages are byte-identical, the fixpoint holds,
  and both seeds were regenerated.
- Phase 10.109: the unit-error corpus. `tests/unit-errors/` holds four checked-in
  rejection programs (no entry point, entry point with a parameter, entry point
  with a return value, and an imported entry point that does not count), with
  the driver's `error Generate input.txt ...` line as their expectation.
  `tools/update_unit_error_expectations.sh` regenerates them from the native
  seed; `TestUnitErrorCorpusMatchesReference` renders the same rejection with
  the Go generator; and `tools/verify.sh` runs the group through
  `selfhost/unit.pcy` with no Go. It is the last remaining Go-only unit
  differential behavior; the whole-unit success corpus was ported earlier.
- Phase 10.110: the codegen directive corpus and literal-pool ordering.
  `tests/codegen-directives/` holds `names.txt`, `types.txt`, and `escape.txt`
  with checked-in expectations; the name and C-type lines come from the
  reference-verified case tables and the escape lines are recomputed with the
  reference generator. `tools/update_codegen_directive_expectations.sh`
  regenerates them from the native seed, `TestCodegenDirectiveCorpusMatchesReference`
  keeps the Go cross-check, and `tools/verify.sh` runs the files through
  `selfhost/codegen.pcy` with no Go. `tests/functions/pool.pcy` adds a
  literal-pool ordering case (`second`, `first`, `third`) to the six-case
  function-body corpus.
- Phase 10.111: the loader-environment corpus. `tests/loader-env/` holds four
  checked-in discovery cases (explicit `PERCY_STD_ROOT`, a per-user
  `HOME/.local/lib/percy/std` installation, a non-directory root, and a missing
  root), each with an `env` file using `%ROOT%` for its copied case directory.
  `tools/update_loader_env_expectations.sh` regenerates the expectations from
  the native seed; `TestLoaderEnvironmentCorpusMatchesReference` loads the same
  copies with the Go reference loader; and `tools/verify.sh` runs them through
  `selfhost/load.pcy` with no Go. The cases are copied outside the repository so
  the nearest-`std` ancestor cannot mask the environment path.
- Phase 10.112: output-accumulation directives. `tests/codegen-directives/output.txt`
  and `output.expected` pin `output <capacity> <lines>` and `fragments <capacity>`
  behavior: empty, exact-capacity, overflow, partial-line, and unterminated-tail
  cases. The existing generator regenerates them, the Go cross-check rebuilds
  the directives and expected text from `codegenOutputCases`, and
  `tools/verify.sh` runs them with the other directive files (now four).
- Phase 10.113: `std/math.pcy`. `math_abs`, `math_min`, `math_max`, `math_gcd`,
  `math_lcm`, `math_pow`, and `math_isqrt` cover integer arithmetic edges
  (most-negative abs, zero gcd/lcm, negative exponents, large square roots),
  and `math_parse_int`/`math_parse_int_or` parse the full signed 64-bit range
  with one-based byte positions and deterministic messages for empty, signed,
  non-digit, and overflowing input. `tests/std_math.pcy` and
  `tests/native/stdmath.pcy` cover every helper and failure path; the fully
  Percy-written pipeline runs the module
  (`TestPercyLoaderStandardMathFullPipeline`, two modules). The standard library
  now has twenty-four modules, and the Go-free verifier picks up the fixture and
  corpus program automatically.
- Phase 10.114: `std/text.pcy`. `text_pad_left`, `text_pad_right`, and
  `text_pad_center` provide fixed-width space padding; `text_wrap` wraps each
  explicit line at spaces/tabs, hard-breaks long words, preserves blank lines,
  and passes text through for non-positive widths; `text_equal_ignore_case`
  folds ASCII letters through `std/string` and compares bytes. `tests/std_text.pcy`
  and `tests/native/stdtext.pcy` cover padding edges, word/hard-word wrapping,
  blank lines, separator collapsing, zero width, and ASCII/non-ASCII case pairs;
  the fully Percy-written pipeline runs the module
  (`TestPercyLoaderStandardTextFullPipeline`, three modules). The standard
  library now has twenty-five modules, and the Go-free verifier picks up the
  fixture and corpus program automatically.
- Phase 10.115: `std/rand.pcy`. A deterministic SplitMix64 generator
  (`rand_seed`, `rand_next`) with rejection-sampled `rand_below` and
  `rand_between`, `rand_bool`, and a Fisher-Yates `rand_shuffle_int` over a
  fresh array, implemented over the language's defined 64-bit wraparound with
  an explicit logical right shift. `TestStdRandMatchesSplitMix64` drives
  `purr/rand_probe.pcy` through the C and native pipelines over fixed edge cases
  and 60 generated seeds, bounds, and ranges and requires both to match an
  independent Go SplitMix64 oracle byte for byte; `tests/std_rand.pcy` and
  `tests/native/stdrand.pcy` cover seeding, repeatability, bounded and negative
  ranges, coin flips, shuffles, and every failure path, and the fully
  Percy-written pipeline runs the module
  (`TestPercyLoaderStandardRandFullPipeline`, four modules). The standard
  library now has twenty-six modules, and the Go-free verifier picks up the
  fixture and corpus program automatically.
- Phase 10.116: `std/format.pcy`. `format_decimal` renders signed base ten with
  sign-aware zero padding, and `format_hex`/`format_binary` render the 64-bit
  two's-complement bit pattern in lowercase with no leading zeros (so -1 is
  `ffffffffffffffff`); `format_parse_base` decodes bases 2 through 36 with both
  letter cases, the full signed range, and a `FormatParseResult` carrying
  one-based positions for unsupported bases, empty text, bare signs, invalid
  digits, overflow, and underflow. `tests/std_format.pcy` and
  `tests/native/stdformat.pcy` cover the renderings and failure paths; the fully
  Percy-written pipeline runs the module
  (`TestPercyLoaderStandardFormatFullPipeline`, three modules), and
  `TestStdFormatMatchesGo` checks every rendering against `strconv` and every
  decode against `math/big` through the C and native pipelines
  (`purr/format_probe.pcy`, 207 value and 67 parse cases). The standard library
  now has twenty-seven modules, and the Go-free verifier picks up the fixture
  and corpus program automatically.
- Phase 10.117: `std/set.pcy`. String sets are a `map[string]bool`, so
  add/remove/contains/size reuse the hash index; `set_values` is unspecified
  order and `set_sorted_values` sorts through `std/sort`, while union,
  intersection, difference, and copy return fresh maps that never alias their
  inputs, and `set_is_subset`/`set_equal` compare members structurally.
  `tests/std_set.pcy` and `tests/native/stdset.pcy` cover empty sets, duplicate
  adds, removals, every algebra operation, input and copy independence, subset
  and equality edges; the fully Percy-written pipeline runs the module
  (`TestPercyLoaderStandardSetFullPipeline`, three modules). The standard
  library now has twenty-eight modules, and the Go-free verifier picks up the
  fixture and corpus program automatically.
- Phase 10.118: the arity diagnostic's related span. `function_declaration_position`
  reads a user function's recorded declaration position from its module, and a
  call with the wrong argument count now renders a second excerpt under the
  declaration with a `function "<name>" is declared here` note. Built-in arity
  errors keep the single span because they have no user declaration.
  `TestPurrPcyDiagnostics` covers the new excerpt and note through both
  toolchain builds; checker and semantic corpora are unchanged because their
  renderings carry only the position header. Both seeds were regenerated.
- Phase 10.119: the deterministic fatal `read_file` directory diagnostic.
  GitHub Actions caught the C runtime sizing a directory with `fseek`/`ftell`,
  which succeeds on the runner's filesystem with a length above the 256 MiB
  limit, while the native backend rejected it as `Invalid argument`. Both
  runtimes now `fstat` the descriptor first and reject every non-regular file:
  a directory is `EINVAL` and any other non-regular file is `ESPIPE`, so the
  message no longer depends on the filesystem. `tests/native/readfiledir.pcy`
  pins the Go-free corpus behavior, the native/C comparison test requires the
  exact message, and `TestNativeProbeReadFileFatal` keeps the other paths. This
  is the first CI-only failure found after the checkpoint push.

**Focus (2026-12-04): offline core first.** Work from here on prioritizes the
language, compiler, `purr` toolchain, and standard library as they work on one
machine with no network. Network transport, TLS/HTTPS, certificate chains,
server sockets, the registry, publishing, hosted indexes, and package-manager
web operations are **frozen**: keep what exists and its tests green, but do not
extend them. Do not begin Go or C removal work while offline language gaps
remain. The ordered offline work is:

1. Native/C pipeline parity for every language feature (for example compound
   assignment on string, bool, byte, and reference struct fields and map
   values), with both pipelines tested.
2. Offline standard library: `std/array`, `std/io`, collections (growable and
   string-keyed helpers beyond the built-ins), and any offline module the
   compiler or toolchain needs.
3. `purr` tooling as a local tool: formatter coverage (directories, multiple
   files, long lines, trailing comments), test discovery and reporting, the
   project manifest/lock/install/fetch paths over local files, and docs
   generation.
4. Diagnostics quality: precise spans, source excerpts, notes, and suggestions
   for the lexer, parser, checker, and the native backend.
5. Performance of the offline toolchain and generated programs: native map
   data structures, register allocation, inlining, escape analysis, and
   bounds-check elimination.
6. Only then: Go and C independence, hosted infrastructure, and platforms.

**Next, in order:**
1. Diagnostics: multi-span notes, semantic suggestions, and native-backend
   positions; then offline documentation polish.
2. Offline performance work.
3. Go/C independence and platform expansion (paused).

**Known limits:** networking is IPv4-only, HTTP-only, and Linux x86-64; there
is no IPv6, TLS/HTTPS, UDP public API, or server socket; HTTP write/read and
DNS waits have configurable deadlines, but a TCP connect deadline does not;
chunked responses are decoded but chunked request bodies and streaming are not;
DNS is A-record-only; seed updates are HTTP or local, with no hosted index or
HTTPS; package transport is HTTP or local with a bearer token, no registry
server, and no publication beyond one bundle upload; the standard library has
twenty-eight modules (`std/string`, `std/test`, `std/sha256`, `std/crypto`,
`std/bigint`, `std/ec`, `std/x509`, `std/array`, `std/io`, `std/map`,
`std/path`, `std/sort`, `std/fs`, `std/os`, `std/platform`, `std/bytes`,
`std/encoding`, `std/csv`, `std/json`, `std/clock`, `std/time`, `std/math`,
`std/text`, `std/rand`, `std/format`, `std/set`, `std/net`, `std/http`);
`std/x509` verifies
RSA PKCS#1/PSS and ECDSA P-256 SHA-256 but not SHA-384/512, chains, validity
windows, or key usage yet; the AEAD is pure Percy and currently a few megabytes
per second, so optimization is deferred; test files cannot import `../src`
because the loader root is the test file's directory (package imports do work);
`purr fmt` accepts files and directories but does not wrap long lines, relocate
trailing comments to their own line, or replace files atomically; it also has
no `.pcy`-only filter for directly named files; `purr doc` writes Markdown
without links outside its index, HTML, or per-member pages; `purr test`
selects with substrings, `*`/`?` globs, and `!` exclusions but has no regular
expressions, timeouts, or parallel runs; `purr` diagnostics add spans,
candidate-name replacement text, and related spans for duplicates and
argument-count mismatches, but no automated edits, multi-note chains, or
suggestions for every error kind; the
native map uses a hash index with tombstones and does not shrink; the selector
still uses stack slots plus one cached register, with no full register
allocation, inlining, or bounds-check elimination; the Go pipeline remains the
reference oracle and test runner, but the shipped toolchain's install, fixture,
corpus, CLI, and fixpoint verification run from the native seed with no Go or C;
only Linux x86-64 is a supported target today, because the selector encodings
and most runtime syscall numbers are still x86-64-specific even though the ELF
metadata, the runtime's file/process/polling syscall numbers, and the
std-visible network/clock constants now sit behind platform modules, and the
selector is a dispatcher over the x86-64 architecture module that owns frame
layout, lowering, and encoders; only the AArch64 module is missing, and the C
seed builds the compiler on another host without changing the target (see
`PLATFORMS.md`);
library object builds are an approved deferred error; the Go CLI does not dispatch `new`, `test`, `fmt`, `doc`, `lock`,
`install`, `fetch`, `self`, `publish`, or network operations.

---

## Source of truth

1. `SPEC.md` is the source of truth for language semantics. If code and
   `SPEC.md` disagree, the specification wins until it is deliberately changed.
2. Never change established language semantics without explicit authorization.
   If a change is needed, update `SPEC.md` first and call the change out.
3. If a design decision is unresolved and affects implementation, ask before
   proceeding when necessary. Do not silently invent semantics. Record the open
   question under "Deferred decisions and unresolved semantics" in `SPEC.md`.

## Testing

4. Every language feature must have appropriate tests. Once executable language
   features exist, add a `.pcy` program and a matching `.expected` file under
   `tests/`, and compare the program's actual output against the expected output.
5. Run `go test ./...` before completing a task. Also run `go vet ./...` and
   `gofmt` (or `gofmt -l .`) when Go code changed. Build the CLI with
   `go build -o /tmp/purr ./cmd/purr` when the command or its packaged code
   changed. The repository-root `purr/` source directory prevents the default
   output name `purr`.
6. Never claim a feature is implemented without verifying it. Run the relevant
   tests or commands and report what actually happened.

`sh tools/verify.sh` is the Go-free and C-free verification of the shipped
toolchain: it installs from the native seed, checks every fixture,
`tests/modules`, and native corpus program against its expected output, status,
and stderr, exercises the `help`, `new`, `run`, `test`, `doc`, and `fmt`
commands against checked-in outputs, and confirms the native self-build
fixpoint. `TestGoFreeVerificationInCleanCopy` runs it from a clean copy with no
Go or C compiler, and `TestNativeSeedReleaseFlow` covers install, scaffolding,
project run and test, and a reproducible self rebuild. Regenerate corpus
expectations with `sh tools/update_native_expectations.sh` and parser cases
with `sh tools/update_parser_expectations.sh`, checker cases with
`sh tools/update_checker_expectations.sh`, model and declaration cases with
`sh tools/update_model_expectations.sh`, loader trees with
`sh tools/update_loader_expectations.sh`, loader environment cases with
`sh tools/update_loader_env_expectations.sh`, codegen units with
`sh tools/update_codegen_expectations.sh`, unit rejections with
`sh tools/update_unit_error_expectations.sh`, codegen directives with
`sh tools/update_codegen_directive_expectations.sh`, function bodies with
`sh tools/update_function_expectations.sh`, expression cases with
`sh tools/update_expression_expectations.sh`, and native diagnostics with
`sh tools/update_native_bad_expectations.sh` when the compiler changes, and
review the diff before committing. `tools/ci.sh` runs the Go-free gate and then the Go reference
gates; `.github/workflows/verify.yml` runs the same two jobs in CI. Run the
verifier when changing the compiler, fixtures, seeds, or the installer.

Verification runs in tiers, so correctness claims stay tied to what a run
actually covered: the required baseline above is the full suite under the
discovered C compiler; the `CC=gcc` and `CC=clang` runs the README documents
belong to milestone and freeze runs (for example the 9.9 freeze report),
where every claim is checked under each compiler; ordinary slices verify the
full suite under one compiler and name anything they could not run. The
test harness builds the same large binaries repeatedly — the stage-1 driver,
both purr-pcy builds, and the stage probes — and caches them under
`$HOME/.cache/percy-verify/builds`, keyed by every input's content, the
resolved compiler, and the GC flags, with `PERCY_TEST_CACHE` overriding or
disabling the directory. A cache hit can never be stale: any change to the
sources a build depends on produces a different key, and every cache key's
verification happens when its bytes are first built.

The native build path separately caches the compiled C runtime under
`$HOME/.cache/percy-runtime`, keyed by the runtime bytes, the resolved C
compiler (path, size, and modification time), and the compile flags. It never
caches generated code, so a codegen or program change cannot produce a stale
object. `PURR_RUNTIME_CACHE=off` disables the cache and compiles
`percy_runtime.c` inline with the generated program, exactly as before; setting
it to a directory relocates the cache.

Tests that only compare in-memory results — the lexer, parser, checker,
semantic, expression, call, declaration, function, literal, unit, native,
manifest, and embedded-runtime corpora — call `t.Parallel()`. Tests that change
the working directory or environment, inspect the process table, or assert
timing stay serial by design; keep new tests in the appropriate group. The
parallel group runs after the serial tests, so a serial test's `t.Setenv` or
`os.Chdir` cannot leak into a parallel one. On the reference machine the full
suite dropped from about 8m23s to about 4m15s with these caches and the
parallel corpora; the first run after a source change is the slowest.

The `.pcy` files under `tests/` are end-to-end tests: the lexer tokenizes them,
the parser builds a syntax tree, the checker validates them, the code generator
emits C, and the native executable's output is compared byte-for-byte with the
matching `.expected` file. Some fixtures are multi-file: `tests/modules/` has a
root file with imports; add the matching `.expected` next to the root file. Keep
the `.expected` files in sync with actual, verified program output; never edit
them to match buggy behavior.

## Architecture

7. Keep lexer, parser, loader, checker, code generator, and runtime concerns
   separated into their own packages: `lexer`, `parser`, `loader`, `checker`,
   `codegen`, `runtime`. A package must not reach into another phase's
   responsibilities.
8. Keep the compiler's architecture easy to test and extend. Prefer clear
   interfaces and table-driven tests over clever or tightly coupled code.
9. Use descriptive identifiers. Avoid unexplained single-letter variable names.
   Conventional short names are fine for loop indices and local coordinates.
10. Components written in Percy for the eventual self-hosting compiler live
    under `selfhost/`. They are compiled and tested by the bootstrap compiler but
    are not wired into `purr build` or `purr run`, which keep using the Go
    implementation. Do not make the production pipeline depend on them without
    explicit authorization.

## Process

11. Make small, focused changes. One coherent change per commit, with a clear
    message.
12. Do not begin future phases without explicit authorization. Phase 7.0
    authorizes the **design** of Goal 2 (a native backend and a runtime with no
    C), but not its implementation; implementation needs a separate, later
    authorization after the design is approved. Do not implement self-hosting
    beyond the proven C-level fixpoint, a native backend, or standard-library
    features without explicit authorization.
13. Update documentation when established behavior changes: `SPEC.md` for
    language behavior, `AGENTS.md` for process and architecture.

## Licensing

Percy is GPL-3.0-or-later, with one deliberate exception: the runtime under
`runtime/csrc/` is MIT. The split exists to serve two goals at once. The GPL
keeps the compiler free and stops anyone from forking this implementation into a
closed product. The permissive runtime keeps compiled programs free of the
compiler's license, so people can distribute what they build under any terms
they choose.

14. Keep the toolchain GPL-3.0-or-later and code linked into compiled programs
    MIT. Do not move runtime or standard-library sources under the GPL, and do
    not apply the GPL to anything that ends up inside a user's executable.
15. When adding a component, decide which side of that line it is on and give it
    the matching notice. The compiler and its tools are GPL; anything compiled
    and linked into user programs is MIT.
16. Leave the license notices at the top of the `runtime/csrc/` files intact.
    Those files are copied next to generated code and compiled by third parties,
    so the notice has to travel with them.

## Naming

The language is **Percy** (the project is **Percy**, `percylang` where a longer
identity is needed), source files are **`.pcy`**, and the command-line tool is
**`purr`**. `purr` is the tool's own name and stays independent of the language
name: the language is **Percy** while the tool is **`purr`**. The project
manifest is `purr.toml` and the lockfile is `purr.lock`.

17. Write documentation against `purr`. The compiler binary is built from
    `cmd/purr` and installed as `purr`. The language is **Percy** and source
    files are `.pcy`; generated C, runtime files, and identifiers use the `pcy_`
    and `pcy_rt_*` prefixes, and generated C includes `percy_runtime.h`.

## Current phase

Phase 1 delivered the project skeleton, the provisional specification, the
example programs, and the lexer. Phase 2A delivered the parser and the abstract
syntax tree. Phase 2B delivered semantic analysis and the type checker. Phase 2C
delivered the C code generator, the C runtime, and native compilation through
`purr build` and `purr run`. Phase 3A delivered dynamic strings:
concatenation with `+` and `+=`, and content-based equality, over the existing
NUL-terminated representation. Phase 3B delivered dynamic arrays: typed array
declarations, `new Element[length]` creation, bounds-checked indexing,
`length`, and GC-managed reference semantics. Phase 3C delivered file I/O
(`read_file`), a module system with `import`, cross-module visibility, and
multi-file compilation. Phase 3D delivered enums and tagged unions: named
alternatives, variants with typed payloads, safe construction, and an exhaustive
`match` statement for inspecting variants. Phase 3E delivered typed maps:
`map[string]V` with string keys, GC-managed reference semantics, and a hash
table in the runtime. Phase 3F prepared for a Percy-written lexer: string byte
length, bounds-checked byte indexing, and byte ranges (`substring`). Phase 3G
delivered the first real component written in Percy: a lexer under
`selfhost/lexer` that mirrors the Go reference lexer and is checked against it by
a differential corpus of 772 inputs in `cmd/purr`. Phase 3H gave strings a
stored byte length alongside the bytes, so `length` and indexing are
constant-time while the bytes stay NUL-terminated; the observable string
semantics did not change, and the Percy-written lexer now scans linearly. Phase
4A added the next self-hosted component: a parser under `selfhost/parser`, driven
by `selfhost/parse.pcy`, that reproduces the Go reference parser's grammar,
precedence, tree, and diagnostics, and is checked against it by a differential
corpus of 262 inputs in `cmd/purr`. Phase 4B added a semantic checker under
`selfhost/checker`, driven by `selfhost/check.pcy`, that reproduces the Go
checker's passes, rules, and diagnostics. Phase 4C exposed the checker's resolved
semantic model — the types, symbols, variants, and declarations a generator reads
— for a future code generator. Phase 4D.1 began the C code generator written in
Percy: its C naming, C type mapping, string-literal escaping, and bounded output
accumulation under `selfhost/codegen`, exposed by `selfhost/codegen.pcy` and
checked against the Go generator in `cmd/purr`. Phase 4D.2 added the declaration
emitter under `selfhost/codegen/declarations.pcy`, driven by
`selfhost/declarations.pcy`: it reproduces the nine sections the reference
generator emits before any function body, byte for byte, and is checked against
the reference over a targeted corpus, the checker corpus, and representative
native compilations. Phase 4D.3 added the core expression emitter under
`selfhost/codegen/expressions.pcy`, driven by `selfhost/expressions.pcy`: integer,
floating-point, boolean, and string literals, identifiers, unary expressions, and
binary expressions, checked against the reference node by node. Phase 4D.4 added
the string literal pool under `selfhost/codegen/literals.pcy`, which the expression
emitter fills as it renders and which the differential harness compares with the
reference's own pooled declarations. Phase 4D.5 added the statement and function
emitter under `selfhost/codegen/statements.pcy`, driven by `selfhost/functions.pcy`:
blocks, local declarations, expression statements, `if`/`else`, `while`, `for`,
`return`, and `match`, checked against the reference's own function definitions byte
for byte. At that point assignments, calls, member access, struct and variant
literals, allocation, and indexing were still reported as not implemented rather than
rendered when a statement needed one. Phase 4D.6 added the translation unit emitter
under `selfhost/codegen/unit.pcy`, driven by `selfhost/unit.pcy`: the entry point rule,
the C entry point, and the assembly of the declaration sections, the literal pool, the
bodies, and the entry point into one complete translation unit, checked against the
reference's whole output byte for byte. Phase 4D.7 added calls: user-defined
functions, cross-module calls, and the built-ins `print`, `length`, `has`,
`substring`, and `read_file`, so a generated program can now produce output, which
the differential harness compiles, runs under GCC and Clang, and compares against the
reference program's output. Phase 4D.8 added member access and qualified variant
references, struct and variant literals, array and map creation, and indexing under
`selfhost/codegen/expressions.pcy`, so a program that constructs and inspects values
is now emitted byte for byte. Phase 4D.9 added the assignment expression, the last
unimplemented expression kind: plain assignment to every l-value form, map-entry
insertion, compound `+=` and `-=`, `++`/`--`, and string append, with the string and
map runtime helpers named in `names.pcy`. Every expression kind is now emitted, all
nine top-level fixtures under `tests/` compile, run, and match their expected output
through the Percy backend under GCC and Clang. Phase 4E.1 added the module loader
under `selfhost/loader`, driven by `selfhost/load.pcy` and
`selfhost/loadunit.pcy`: it loads an absolute root path into the same ordered module
set as the Go loader, with the same canonical paths, ids, depth-first order, cycle
and duplicate handling, outside-root diagnostic, and lex/parse diagnostics. All
15 multi-file checker corpus programs, 33 targeted trees, and `tests/modules/` match
the reference loader byte for byte, and `tests/modules/` runs end-to-end through the
fully Percy-written loader, lexer, parser, checker, and generator. Missing and
unreadable files were completed by 5.5; relative root paths remain out of scope
because the self-hosted runtime has no working-directory primitive. Phase
5.1 added the `argv()` built-in end to end in both pipelines: the generated C entry
point now takes `argc`/`argv`, saves them with `pcy_rt_set_args`, and user code sees
the vector through `pcy_rt_argv`. The phase also added a runtime test with zero, one,
and several arguments, including an empty argument and one containing spaces. Phase
5.2 added `eprint(...)` end to end: the runtime's `pcy_rt_eprint_*` helpers mirror
the print helpers, the newline helper flushes stdout before the diagnostic and then
flushes stderr, and the runtime fixture captures stdout and stderr separately through
both pipelines. Phase 5.3 added `exit(status)` and one shared flush path:
`pcy_rt_exit` flushes stdout then stderr and terminates, `pcy_rt_fail` routes through
it while keeping its message and status 1, and the runtime fixture checks stdout,
stderr, and the exact status, including POSIX low-eight-bit behavior. Phase 5.6
added the Percy-written driver `selfhost/driver.pcy` and the temporary POSIX-sh
wrapper `selfhost/driver/purr-bootstrap.sh`: the driver takes one source path,
emits byte-identical C on stdout, reports diagnostics on stderr, and uses exit
statuses 0/1/2; the wrapper builds and runs fixtures and `tests/modules/` under
GCC and Clang. The implementation order changed: `ReadFileResult`/`try_read_file`
(5.4) and loader read-error parity (5.5) were postponed until after the fixpoint
(5.7). Both are now complete: `try_read_file` is implemented in both pipelines,
and the loader reports missing, unreadable, and directory paths with the
reference's `cannot read source file: ` diagnostic. Phase 5.7 reached the C-level fixpoint: Go builds
stage 1 from `selfhost/driver.pcy`, stage 1 builds stage 2, stage 2 builds stage 3,
and the generated C for `driver.pcy` is byte-identical across Go and all three
stages; stage 2 also reproduces the Go reference for all nine fixtures and
`tests/modules/`. The stage binaries were byte-identical in the measured run, but
the claim rests on the C, not the binaries.

Phase 6.0 renamed the command-line tool from its original name to `purr`: the source
directory is `cmd/purr`, the built binary is `purr`, CLI text says `purr`, the
temporary wrapper is `selfhost/driver/purr-bootstrap.sh` with
`PURR_BOOTSTRAP_DRIVER` and `PURR_RUNTIME_DIR`, and tests, build commands, and
documentation use the new name. The language name, source extension, and
generated identifiers were unchanged by that phase; Phase 10.41 renamed the
language to Percy, the extension to `.pcy`, and the identifiers to `pcy_`.

Phase 5.4b implemented the adopted `ReadFileResult`/`try_read_file` design in the
C runtime and the Go pipeline: the predeclared union and on-use prelude, the Go
checker/generator, and Go-compatible errno text. Phase 5.4c mirrored it in the
Percy-written checker, semantic model, and generator: the checker appends the
fixed prelude as module `n` on a syntactic trigger, reserves `ReadFileResult`,
and registers the builtin after collecting the type; the generator emits the
normal union and a non-static helper and lowers the call to it. The shared
checker, semantic, expression, function, unit, declarations, and loader corpora
grew, and a both-pipeline runtime fixture covers existing, empty, missing,
directory, and unreadable paths under both compilers. Phase 5.5 completed loader
read-error parity: the Percy loader uses `try_read_file`, returns the canonical
path with no position and the `cannot read source file: ` prefix, keeps the
outside-root check before the read, and matches the Go loader byte for byte,
including through stage 1 and stage 2. Phase 8.1 implemented the adopted
defined-integer-arithmetic design in both pipelines and the C runtime:
`+ - *`, unary `-`, `+=`, `-=`, `++`, and `--` wrap modulo 2^64; `/` and `%`
have defined truncation/remainder rules; zero divisors fail with
`integer division by zero`; `INT64_MIN / -1` wraps and `% -1` is zero; decimal
literals above `INT64_MAX` are rejected with `integer literal out of range`;
and generated C calls the MIT `pcy_rt_i64_*` helpers rather than evaluating
signed overflow. Phase 8.2 added `& | ^ ~ << >>`, C#-style precedence and
arithmetic shifts, checked shift counts, and lowercase `0x`/`0b` literals with
64-bit bit-pattern semantics and identical lexical/checker errors. Phase 8.3a
renamed every `byte` identifier in Percy source, fixtures, and embedded test
source to `octet`, with no language change. Phase 8.3b added `byte` as a reserved
unsigned 8-bit type, `byte[]`, byte comparisons and printing, and the four
conversions `int_from_byte`, `byte_from_int`, `string_to_bytes`, and
`bytes_to_string`. Phase 8.4 added the recoverable file and directory built-ins,
their `FileResult` and `ListDirectoryResult` prelude unions, Go-compatible error
text, and the generalized on-use prelude. Phase 8.5 added the recoverable
`try_run` process-launch built-in and its `RunResult` prelude union, with direct
`execve` semantics, inherited environment/working directory/descriptors, status
and signal reporting, and pre-fork stream flushing. Phase 8.6 added the
recoverable `try_current_directory` built-in and its `CurrentDirectoryResult`
prelude union, using the kernel's `getcwd` path, ignoring `$PWD`, and growing its
buffer on `ERANGE`. Phase 8.7 added the compiler-reserved `<runtime>` synthetic
module and its harness-only injection hook, runtime-only intrinsics, C lowering,
and the MIT `runtime/pcy/memory.pcy` helper source. The primitive checklist is
complete. Phase 9.0 produced the design-only `proposals/purr-in-percy.md` for
rewriting `purr`, `purr new`, and `purr.toml`; it is **ADOPTED as the plan;
implementation complete through 9.9**. Phase 9.1 implemented its first step, the `try_getenv`
built-in and predeclared `EnvResult` union, and Phase 9.2 implemented
`try_run_capture` and `CapturedRunResult`, Phase 9.3 implemented
`try_file_info` and `FileInfoResult`, Phase 9.4 implemented
`try_create_temp_directory` and `TempDirectoryResult`, Phase 9.5 embedded the C
runtime sources in `purr/embedded.pcy`, Phase 9.6 implemented the `purr.toml`
subset parser in `purr/manifest.pcy`, Phase 9.7 implemented the `purr new`
module and probe in `purr/new.pcy` and `purr/new_probe.pcy`, and Phase 9.8a
implemented the `purr-pcy` entry point, help/usage, and `new` dispatch in
`purr.pcy` and `purr/cli.pcy`, in both pipelines, including the dedicated
`purr new -h`/`--help` text. Phase 9.8b added the
in-process `build` command in `purr/build.pcy`, and Phase 9.8c implemented the
`run` command in `purr/cli.pcy` with focused both-pipeline tests. Project mode
then added `purr/project.pcy`, current-directory manifest discovery, and
`target/<name>` build/run for binary projects; library builds remain the
approved deferred error. The 9.8c parity suite is now complete: the cases from
`proposals/purr-in-percy.md` Section 12 are covered across
`cmd/purr/purr_build_test.go`, `purr_build_fake_test.go`, `purr_run_test.go`,
`purr_project_test.go`, and `purr_pcy_test.go`, including the last path-only
loader failure (unreadable source), loader import cycles and generated-C
identity, the `.pcy`/`a.out` default-output fallback, lex-error diagnostics,
`pkg-config` absent and failing modes, and `CC`/`cc`/`gcc`/`clang` discovery.
Phase 9.9 then completed the freeze and name swap: the suite's freeze run
passed under the discovered `cc`, `CC=gcc`, and `CC=clang`;
`TestPercyPurrReleaseBuild` verifies the documented release flow from a clean
git checkout (bootstrap `go build -o ./cmd/purr`, then build `purr.pcy`, install
the result as `purr`, and use it for `new` and a project `run`); the Go CLI is
frozen as the bootstrap and testing reference, and the Percy-written sidecar
takes over the `purr` name — `purr-pcy` survives only as the harness label for
pipeline-specific test builds. Library object builds (Proposal Section 12.3)
remain the approved deferred case.
`try_find_program` is
intentionally dropped: PATH search will be Percy code over `try_getenv` and
`try_file_info`.
Phase 9.10 then resolved the deferred relative loader roots:
`selfhost/loader/resolve_root` resolves an absolute and a relative root exactly
as the reference's `canonicalPath` does with `filepath.Abs`, using
`try_current_directory` (the kernel's `getcwd`, ignoring `$PWD`) for the
relative case; `load_program`, the `load.pcy`/`loadunit.pcy` probes, and
`selfhost/driver.pcy` accept relative roots, and the differential corpus grew to
165 relative spellings plus `tests/modules/` and the whole unit pipeline in both
root forms. File writing now unblocks `purr new` and process launch
makes `purr run`-style tooling writable in Percy, both as separate later
phases. A SPEC cleanup of Go/C-flavored wording remains a later candidate. The
native backend and a standard library remain unauthorized.

### Bootstrap seed

Two seeds are checked in. The native seed lives in the per-platform matrix at
`bootstrap/seeds/<os>_<arch>/purr_seed`; `bootstrap/seeds/linux_amd64/seed.toml`
records its platform and SHA-256. `tools/install.sh` derives the directory from
`uname` (with `PERCY_NATIVE_SEED_DIR` as an override) and runs the verified seed
directly, so the first build needs neither Go nor a C compiler on Linux x86-64.
Only `linux_amd64` is populated today, and only Linux x86-64 is a supported
target: the selector encodings and runtime syscalls are still x86-64-specific,
and the C seed builds the compiler on another host without changing the target
(see `PLATFORMS.md`). The ELF is produced by `purr self build` (or the native probe's
`lower` mode) and is deterministic; `TestNativeBootstrapSeedMatchesSource`
regenerates it and fails on drift, `TestNativeBootstrapSeedManifest` checks the
digest, and `TestInstallerUsesNativeSeedWithoutGoOrC` installs with a PATH that
contains no Go and no C compiler.

`bootstrap/purr_seed.c` remains the portable fallback: the generated C for
`purr.pcy`, byte-identical to the Go reference's generated C, indexed by
`bootstrap/seed.toml`. It needs a C compiler and Boehm GC for that one step.
`tools/build_seed.sh` compiles it; `TestBootstrapSeedMatchesSource` fails when
it is stale, and `TestBootstrapSeedManifest` checks the digest.

Regenerate both from the repository root after changing the compiler, `purr/`,
or any module the toolchain imports:

```sh
/tmp/purr-bootstrap build selfhost/driver.pcy -o /tmp/driver-c
/tmp/driver-c "$PWD/purr.pcy" > bootstrap/purr_seed.c
hash=$(sha256sum bootstrap/purr_seed.c | cut -d' ' -f1)
printf 'seed_version=1\nfile=purr_seed.c\nsha256=%s\n' "$hash" > bootstrap/seed.toml

sh tools/update_native_seed.sh
```

`purr self update --index <dir>` verifies a local C seed index with the
pure-Percy `std/sha256.pcy` and writes the artifact and manifest into
`bootstrap/`. `file://` and `http://` are accepted; `https://` reports that TLS
is not implemented. `tools/update_seed.sh` is the shell verifier used by the
installer, and `PERCY_SEED_INDEX` makes `tools/install.sh` update the local C
seed before bootstrapping. Native seed updates are local regeneration only.
`TestPurrPcySelfUpdate`, `TestUpdateSeedScript`,
`TestBootstrapSeedBuildsToolchain`, and `TestInstallerFallsBackToSeed` cover the
C path with `PERCY_NATIVE_SEED` forced to a missing file. Neither seed makes
user programs depend on C.

### Generated runtime embedding

`purr/embedded.pcy` is generated from `runtime/csrc/percy_runtime.h` and
`runtime/csrc/percy_runtime.c` by `tools/embed_runtime.pcy`. Regenerate it from
the repository root with:

```sh
purr build tools/embed_runtime.pcy -o /tmp/embed_runtime
/tmp/embed_runtime .
```

Any change under `runtime/csrc/` requires regenerating and committing
`purr/embedded.pcy`; the three-way drift test regenerates it through the Go
pipeline, the Percy pipeline, and an independent Go reference and fails if the
committed file differs. The embedded strings are MIT-licensed runtime sources
with their notices preserved; the generated file's own header records the
toolchain license.

Because `purr/` is now a source directory, `go build ./cmd/purr` cannot write a
repository-root binary named `purr`; build it to an external path or install
location, for example `go build -o /tmp/purr ./cmd/purr`.

### Manifest parser

`purr/manifest.pcy` is the plain-Percy parser for the strict `[package]`
manifest subset. It has no imports and performs no file I/O; its public API is
`parse_manifest(text) -> ManifestResult`. `purr/manifest_probe.pcy` is the
test/CLI-shaped probe; it lives under `purr/` because the loader only permits
imports below the root source's directory, so `tools/manifest_probe.pcy` could
not import `../purr/manifest.pcy`.

The pinned, randomized, both-pipeline, performance, and sanitizer tests live in
`cmd/purr/manifest_test.go`; the independent Go oracle is in
`cmd/purr/manifest_oracle_test.go`. Additional keys, `[dependencies]`, and a
manifest writer remain deferred and must grow additively.

### Project creation module

`purr/new.pcy` implements `new_project(name, library)` and the `NewResult`
union; `purr/new_probe.pcy` is the command-shaped test driver. The module
imports `manifest.pcy` for name validation and uses only `try_file_info`,
`try_create_directory`, `try_write_file`, and `try_remove` for filesystem work.
It tracks only paths it created, removes them in reverse order on failure, never
recurses, and reports cleanup notes. Modes honor the umask; no chmod exists.

The Go CLI does not dispatch `new` yet, so `purr/new_probe.pcy` built with the
Go pipeline remains the reference. `purr-pcy` dispatches `new` with the probe's
argument grammar, messages, and statuses. Any change to the templates or cleanup
behavior must update the both-pipeline tests in `cmd/purr/new_test.go` and the
purr-pcy parity tests in `cmd/purr/purr_pcy_test.go`.

### Percy `purr` sidecar

`purr.pcy` is the repository-root entry point; `purr/cli.pcy` parses argv and
imports `new.pcy`, `build.pcy`, and `project.pcy`. `purr/build.pcy` imports the
in-process loader, lexer, parser, checker, code generator, loader path helpers,
and `embedded.pcy`; it does not import the probe drivers that define their own
`main`. The binary name is always `purr-pcy`; the Go CLI remains the authoritative
`purr`. Help and usage name the program `purr` deterministically, never argv[0].

`purr-pcy` supports `help`, `new`, `build`, and `run`. `new -h`/`--help` prints
the dedicated project-scaffolding text from `purr/new.pcy`. The build path
mirrors the Go CLI's argument grammar, compiler/PATH/pkg-config discovery,
compiler argv, output validation, diagnostics, and statuses, with the two
documented deviations for combined stream order and signal status. `run`
shares that argument grammar, rejects `-o`, builds into a `purr-run.` temporary
directory, executes with `try_run`, propagates the child's status, and cleans up
non-recursively with notes. A signaled child therefore reports `128 + signal`
through `try_run`; the Go CLI's `ExitCode()` path reports `-1`, observed as 255
on POSIX. That difference is unavoidable while the documented `try_run` mapping
remains. Without a source argument, no output option, and a `purr.toml` in the
current directory, `build` and `run` enter binary project mode: they use the
manifest and `src/main.pcy`, write `target/<name>`, and run that executable.
Library projects report the approved deferred errors. The run feature and
project mode are implemented, the 9.8c parity suite is complete, and after the
9.9 freeze the binary built from `purr.pcy` takes over the `purr` name while
the Go CLI at `./cmd/purr` stays frozen as the bootstrap and testing
reference. Tests must keep the Go CLI behavior unchanged.

### Adding a built-in

A built-in is not registered in one place. Every item below must change together,
or the Go and Percy pipelines stop agreeing:

1. **SPEC.md** — Section 18.8 for the signature, argument rules, output, and errors;
   Section 16 when a deferred capability is removed; Section 19.3 for runtime ABI
   names; Section 28 for the Percy generator's expansion.
2. **Go checker** — `checker/symbols.go` (`BuiltinKind`), `checker/checker.go`
   (`builtinFunctions`, including signature/return type), and `checker/expr.go`
   (`checkCall`) for any argument rule that is not the generic exact-arity path.
3. **Percy checker** — `selfhost/checker/state.pcy` (`BuiltinKind`,
   `builtin_functions`, and any signature helper), plus
   `selfhost/checker/expr.pcy` (`check_call`).
4. **Semantic-model naming** — `selfhost/checker/semantics.pcy`
   (`builtin_kind_name`) and the Go mirror in
   `cmd/purr/semantics_differential_test.go` (`builtinKindName`).
5. **Runtime names** — `runtime/runtime.go` for the Go generator's constants and
   `selfhost/codegen/names.pcy` for the Percy generator's helpers.
6. **Runtime implementation** — `runtime/csrc/percy_runtime.h` and
   `runtime/csrc/percy_runtime.c`, kept under the MIT runtime notice. State
   flushing and failure behavior explicitly.
7. **Go generator** — `codegen/emit.go` (call dispatch and any expansion helper);
   add or use a runtime name constant rather than a literal C name.
8. **Percy generator** — `selfhost/codegen/expressions.pcy` (call dispatch and
   expansion) and `selfhost/codegen/names.pcy`.
9. **Harnesses and fixtures** — checker corpus valid and invalid uses, expression
   corpus, call/unit whole-unit cases, a runtime fixture when behavior is
   observable, and `selfhost/codegen/README.md` counts.
10. **Documentation** — `README.md`, `AGENTS.md`, and the relevant
    `selfhost/*/README.md`; update measured counts, never invent them.

A **prelude built-in** additionally changes `checker/prelude.go` and
`selfhost/checker/prelude.pcy` (source blocks, syntactic trigger, late
registration, and reserved names), both generators' helper emission, and the
prelude subset and whole-unit corpora.

A **runtime intrinsic** additionally changes the synthetic-module table and
`<runtime>` hook in both checkers, the runtime-only resolution gate, both
generators' lowering, the MIT `runtime/csrc` header helpers, and the runtime
module fixture. Intrinsic names are never reserved in user modules.

For a new **operator or primitive type**, this built-in checklist is not enough:
also update both lexers' token kinds and scans, both parsers' precedence or type
grammar, both checker type tables and operator rules, both code generators' C
type/operator lowering, the semantic-model type rendering, and the lexer,
parser, checker, semantic, expression, function, unit, and call corpora. A
prelude type follows the prelude rows above in addition to these.

None of the self-hosted components is part of the production pipeline: `purr
build` and `purr run` still use the Go lexer, parser, checker, generator, and
loader, which remain authoritative. The Percy-written driver and its POSIX
wrapper are test infrastructure for the fixpoint, not the production CLI. Their
deliberate differences (byte-oriented positions, an absolute-root Percy loader,
and no production driver integration) are
documented in SPEC.md Sections 25 to 28, `selfhost/lexer/README.md`,
`selfhost/parser/README.md`, `selfhost/checker/README.md`,
`selfhost/codegen/README.md`, `selfhost/loader/README.md`, and
`selfhost/driver/README.md`.

The C-level self-hosting fixpoint is reached, but full independence from Go is
not: Go still builds stage 1. The design of the zero-dependency native toolchain
(Goal 2) lives in `proposals/zero-dependency-toolchain.md`, and **Phase 10.0
approved its Section 14 answers, authorizing implementation**: the typed-IR,
stack-first, direct-ELF backend is approved; unsafe operations stay only in the
compiler-reserved `<runtime>` module; the first shippable GC is non-moving
conservative mark-sweep; the native runtime implements `%g` exactly; and after
native parity the Go source is removed entirely — an accepted loss of the
independent cross-check oracle, with the Go files frozen until that parity is
proven. The staged native-backend work is in that proposal's implementation
order; a complete standard library remains not designed. Do not claim
zero dependencies, a native fixpoint, or Go removal before the proposal's
staged evidence exists. Phase 10.1 then landed the backend's input
representation: the typed-IR scene under `selfhost/native` — shapes, binding
tables, labels, calls, blob data — with the whole-scene `check_scene` gate,
its deterministic validation messages, and a text renderer pinned through
`selfhost/native.pcy` and `cmd/purr/native_test.go` in both pipelines
(Go and Percy). Phase 10.2 then landed the skeleton slice: the x86-64
selector and the static ELF64 writer, with the proposal's internal stack
convention, two backend-internal raw instructions (a raw 64-bit load and a
raw syscall), in-place patching of every recorded fixup, and the program's
opening paragraph calling the entry and exiting through `exit_group`. The
skeleton's execution rung passed: `native elf <path>` writes a static ELF
with no C compiler, it runs with an empty `PATH`, `readelf -ld` shows two
program headers and no interpreter or dynamic section, the output and status
match the C pipeline's program, and both pipelines produce byte-identical
ELFs. The full instruction set — no lowering from language source yet — and
a standard library remain designed but unimplemented; relative work per the
proposal order continues. Phase 10.3 landed proposal step 2, scalar
functions and control flow: the selector now encodes every instruction form
— `add` through `whole_remainder`, `negate`, `equal`, `less_than`, `jump`,
`branch`, `label` — with no allocation. Division follows SPEC's defined
rules: a zero divisor jumps to a shared failure paragraph that writes the C
runtime's exact `purr: integer division by zero` text and exits with status
1, and a minus-one divisor takes the wrap path so `idiv` can never trap.
`push_instruction` now snapshots call argument arrays, so the scene stays an
immutable snapshot even when a builder reuses one array. The probe gained an
arithmetic-and-control-flow scene pinned byte for byte and `elf-arith` and
`elf-divzero` executables whose output, status, and standard error match the
C pipeline's builds of mirrored sources; both pipelines produce
byte-identical ELFs for all three scene kinds. Phase 10.4 then landed the
lowering: `selfhost/native/lower.pcy` reduces a checked single-module
program's semantic model into a `NativeScene` for the scalar,
allocation-free subset — int/bool/string values, arithmetic, comparisons
and boolean operators through branch patterns (with short-circuit `&&`/`||`),
the assignment family, if/while/for statements, calls, `print` with one
string argument, and `exit` — failing every unsupported construct with one
deterministic positioned message and never returning a partial scene. The
probe's `lower` mode runs real `.pcy` sources through the Percy-written
loader, checker, lowering, selector, and ELF writer; the corpus under
`tests/native` (15 programs plus one-pinned-message-per-failure sources in
`bad/`) matches the C pipeline's output, status, and stderr exactly, all
pipelines produce byte-identical ELFs and agreeing renders and messages, and
a pooled-literal render is pinned. Phase 10.5 then added the float slice:
`selfhost/native/floats.pcy` encodes decimal literal text into exact IEEE 754
binary64 bit patterns in pure integer Percy (16-bit limbs, one 53-bit
rounding against guard and sticky, deterministic failure past seventeen
significant digits, saturation and underflow exactly as the C toolchain's
text conversion), the scene grew nine SSE2 forms (constf, four float
arithmetic ops, three comparison ops, negatef) whose setCC/parity sequences
carry the C generators' exact NaN behavior, float results return in xmm0,
the probe gained a `float` mode differential-driven against Go's strconv
oracle, and the corpus covers the edges — tie rounding, NaN unorderedness,
infinity, the subnormal-to-zero edge, both increment positions — with
byte-identical C-pipeline parity and a pinned float render. Phase 10.6
landed the runtime foundations: every data blob is one object on the
8-byte-header ABI (the whole size in the header, then length, payload
pointer, payload — SPEC §19.10 and §30.7), with the string literals rebuilt
on it; `GetStatic`/`SetStatic` reach a blob's payload at a raw offset for
the heap cursor, which `runtime.pcy`'s `$heap`/`$map`/`$alloc` shells walk —
a lazy 256 MiB (later raised to 512 MiB in Phase 10.25) `mmap` bump allocator whose exhaustion, negative size, or
wrapped cursor halts with the C runtime's exact `purr: out of memory` at
status 1 — and `print(int)`/`print(bool)` lower into decimal-digit and
true/false helpers that byte-match the C pipeline, including INT64_MIN.
The print-kind prescan registers one print helper per argument kind, print
is supported with exactly one string, int, or bool argument, and the probe
gained `elf-oom` plus three pinned static-form validation messages.
Phase 10.7 then built the mark-sweep collector: every heap block is one
object behind a size-only header word, mark state lives in a
one-byte-per-word ledger beside the heap, and a conservative stack scan
(from the current stack pointer to the capture made at mapping time — a
new `StackPointer` form) marks live objects only where the ledger
certifies a header, so a stale value or an interior pointer can neither
corrupt nor miss memory. The sweep builds an address-ordered free list
whose adjacent holes coalesce, allocation goes first-fit through the list
(splitting tails) before trying the untouched cursor, and after one full
collection the exact `purr: out of memory` halt at status 1 is still the
end. The scene grew `RawStore64`, `RawLoad8`, `RawStore8`, and
`StackPointer`, and the string runtime — concat (`+`, `+=`), content
equality (`==`, `!=`), and the `length` built-in — is the first
user-reachable `$alloc` client. The probe gained `elf-gc`: six hundred
one-megabyte allocations through the collector, exit 0. Phase 10.8 then
landed exact `%g` float printing in the native backend: a FloatBits scene
form, a 16-bit-limb bigint substrate, sign/exponent/mantissa decomposition,
a six-digit significand with round-half-even, and fixed/scientific
formatting. A follow-up repair fixed the shared newline tail, the bigint
copy-back capacity when a remainder grows by a limb, and the roll's
six-digit clearing; `tests/native/printfloat.pcy` now pins zero and negative
zero, fixed/scientific thresholds, six-digit leading-zero values, rounding
edges, specials, and rational values against the C pipeline through both
pipelines' corpus runs. Phase 10.9 then raised the native selector's frame
capacity from fourteen parameters and fourteen locals to 4096 of each, later
raised to 8192 in Phase 10.33 when `try_run_capture` pushed the capture
builder past the old budget,
selecting disp32 ModRM forms and imm32 frame and argument adjustment only
when an offset needs them; small frames keep their previous bytes. The
corpus gained `bigframe.pcy` (sixty-four locals), `manyparams.pcy` (twenty
parameters), and a regenerated frame-limit probe (8194 locals after the Phase
10.33 budget raise). Phase 10.10 then
made the collector trace pointers stored inside heap objects:
`$mark_at` reports whether it newly marked a header, `$scan_heap` walks
marked payloads conservatively, and `$collect` repeats that pass to a
fixpoint before sweeping. The probe's `elf-gc-graph` scene is the white-box
proof — an outer payload's only edge to an inner block, with the stack scan
bypassed — and disabling the heap pass flips its `marked`/`changed` output
to `missed`/`nochange`. Phase 10.11 then added arrays of int, bool, float,
string, and reference elements: `new T[n]`, `a[i]`, element assignment and
compound assignment, `length(a)`, array parameters and returns, a separate
zeroed data buffer stored by block base, the exact C-runtime null/negative/
overflow/bounds failure texts on stderr, and the `BitsFloat` scene form for
float element loads. The corpus gained `arrays.pcy`, `arrayfns.pcy`, and
`arrayfail.pcy`, and the old "array values are not supported yet" fixture is
gone; string indexing, maps, structs, unions, field access, tag switches, and
arrays of composite values remain staged. Phase 10.12 then added byte values
as 0..255 int slots, byte arrays (element size one), unsigned comparisons,
`print(byte)`, the truncating `byte_from_int`, identity `int_from_byte`,
`string_to_bytes`, and the NUL-checking `bytes_to_string` with its exact
failure text. `bytes.pcy` and `bytesnul.pcy` joined the corpus. Phase 10.13
then added structs: the header-first aligned layout, struct literals,
member reads, `=` and compound member assignment, nested structs, struct
parameters/returns, and arrays of structs. Composite values now shape as
references (struct/union/map) or eight-byte tags (enum), so they can travel
through locals, parameters, returns, fields, and arrays while union/enum/map
operations stay unsupported. `structs.pcy` and `structmixed.pcy` joined the
corpus and the old "struct declarations are not supported yet" fixture is
gone. Phase 10.14 then made the lowering multi-module: every module's
functions register before bodies, imported names take an `m<id>_` scene
prefix, calls key through the resolved function's module, and each body
lowers against its own annotations and path. It also made `print` variadic
through raw helpers for each kind plus a space separator and one newline.
`tests/modules` runs through both probe pipelines, `printmany.pcy` covers
mixed multi-argument prints, and the old single-module and single-print
fixtures are gone. Union/enum construction and `match`, maps, string byte
indexing, stack alignment, register allocation, file/process built-ins, and
the native compiler stage also remain. Phases 10.15–10.19 then added enum
tags and enum `match`, flat union construction and union `match` with field
bindings, string indexing and `substring` with their exact failure texts,
descriptor-2 `eprint`, and `argv()` backed by an args blob saved from the
initial stack. The corpus gained `enums.pcy`, `unions.pcy`, `stringops.pcy`,
`stringindexfail.pcy`, `substringfail.pcy`, `eprint.pcy`, `argv.pcy`, and
`TestNativeProbeArgv`. The old enum/union/index/substring/eprint failure
fixtures are gone. Phase 10.20 then added maps: a header-plus-five-word
object, separate zeroed key/value buffers, a linear packed entry table with
capacity growth, string-content keys, inline value bytes, `$map_new`/
`$map_set`/`$map_at`/`$map_has`/`$map_length`, and the exact null and missing-
key failures. Lowering covers `new map[string]V`, indexing, insertion,
compound int/float updates, `has`, and `length`; `maps.pcy` and
`mapmissing.pcy` joined the corpus and the old map-creation fixture is gone.
The native lowering of `selfhost/driver.pcy` now reaches the file/process
built-in family. Phases 10.21–10.23 then added `try_current_directory`,
`try_read_file`, `try_write_file`, and `try_write_bytes` with their exact
recoverable failures, and Phases 10.24–10.25 added bitwise/shift operators,
bool equality, a stack-top capture for the conservative GC scan, and a
512 MiB heap for the native compiler's working set. Phase 10.26 reached the
native stage fixpoint: the C-pipeline probe compiles `selfhost/native.pcy`
into native stage 2, stage 2 compiles itself into byte-identical stage 3,
stage 3 reproduces stage 4, and stage 2 produces the same `arith` ELF as the
C pipeline and runs it with an empty `PATH`; `TestNativeProbeNativeFixpoint`
pins this. The native backend now compiles the C-emitting driver as well,
byte-identically to the Go reference for every fixture and `tests/modules`.
Phase 10.27 added the native `try_getenv`: the shell walks the `envp` vector
saved off the initial stack, stops on a null entry pointer, rejects empty and
`=`-containing names, and copies matching values into fresh GC-managed
strings. Phases 10.28–10.31 then added `try_create_directory`/`try_remove`,
`try_list_directory` through two `getdents64` passes and a bytewise insertion
sort, `try_file_info` with `lstat`/`stat`/`access`, and
`try_create_temp_directory` with prefix validation, `$TMPDIR` resolution,
`getrandom` suffix filling, and `mkdir(0700)` retries. Phase 10.32 added
`try_run`: a NUL-terminated argv, `fork`/`execve` with the inherited `envp`, a
close-on-exec pipe carrying the child's errno, and the exit/signal status
mapping. Phase 10.33 added `try_run_capture`: `/dev/null` stdin, separate
stdout/stderr pipes multiplexed with `poll`, 16 MiB per-stream buffers, NUL
and limit failures with exact text, and the `CapturedRunResult` status/stdout/
stderr shape. The native backend now also compiles `purr.pcy` into a working
native `purr` (`TestNativeProbeToolchain`: help, direct run, `new`, and project
run), and a natively built probe compiles the production toolchain. Phase 10.34
added the production native build path: the checker's reserved
`runtime/pcy/memory.pcy` and `runtime/pcy/io.pcy` helper paths, the
`runtime_write_executable`/`runtime_write_bytes` syscall writers, native lowering for every
runtime intrinsic, null-string normalization and the remaining string/map
compound assignments, and `purr build --native` / `purr run --native`, which
write a static ELF through the native backend with no C compiler
(`TestPurrPcyNativeBuild` and `TestRuntimeIoWriterBothPipelines`). The Percy
`purr` now uses the native path by default: `purr/build.pcy` no longer imports
the C runtime or C code generator, the CLI help states the native backend, and
the C-only fake-compiler, CC/GC discovery, pkg-config, and compiler-diagnostic
parity cases are retired with that deviation. The Go C pipeline remains the
frozen reference and the stage-1 bootstrap. Phase 10.35 added
`TestPercyPurrZeroDependency`, the Section 8 rung-6 check: the shipped `purr`
runs with a PATH holding only itself and `CC=/nonexistent`, builds and runs all
fixtures and `tests/modules/`, produces static ELFs (`readelf -d`), and reaches
a byte-identical native self-build fixpoint. Stack alignment, register
allocation, the Go-free bootstrap artifact, and the Goal 3 ecosystem remain.
Phase 10.36 aligned the native stack to the System V contract: frames round
their local bytes up to sixteen and odd-argument calls carry a below-argument
pad, with `TestNativeProbeAlign`'s white-box `elf-align` scene and its
disable-either-fix sensitivity check. Phase 10.37 added the native fatal
`read_file`: the `$read_file` shell's open/fstat/read path, the 256 MiB limit,
the directory/non-regular fseek-style failures, the libc-cased fatal reasons,
and the `TestNativeProbeReadFileFatal` both-pipeline comparison over regular,
empty, directory, missing, and oversized paths. Phase 10.38 added the first
register-allocation slice: a straight-line `rax` cache in the selector, with
invalidation at joins, calls, and memory writes, which shrank the native
compiler's own ELF by about 10.4%. Phase 10.39 added loop control: `break;` and `continue;` across the lexers,
parsers, checkers, both generators, and the native lowering, with
`InvalidLoopControl` outside a loop. It also changed match codegen from a C
`switch` to an `if`/`else if` chain so a `break` inside an arm targets the
enclosing loop; `tests/break_continue.pcy` and `tests/native/loopcontrol.pcy`
cover it. Phase 10.40 added `push(array, value)`, the first growable-array operation: the
array object gained a capacity word after its data pointer (the earlier fields
keep their offsets), growth doubles the buffer and copies the live payload, Go
and Percy generators emit `pcy_rt_array_push` with the element as a compound
literal, and the native selector's `$array_push` shell stores one or eight bytes
through the same capacity word. `tests/append.pcy`, `tests/native/push.pcy`, and
the checker, unit, and native corpora cover it. Phase 10.41 then renamed the
language, extension, runtime prefixes, Go module, documentation, website, and
profile to Percy: `.pcy` files, `pcy_*` and `pcy_rt_*` identifiers,
`percy_runtime.{h,c}`, the `percy` module, and `runtime/pcy`; the tool remains
`purr`. Full register allocation (callee-saved registers and liveness), the
Go-free bootstrap artifact, and the Goal 3 ecosystem remain. The release-flow
test skips on a dirty checkout because it clones committed HEAD. Phase 10.42
added the standard-library first slice: `std/string.pcy` with thirteen
byte-oriented helpers written in Percy, a reserved `std/` import that both
loaders resolve against a discovered standard-library root and contain by that
root, matching diagnostics for a missing or unusable root, and differential,
end-to-end, fully self-hosted, and native-corpus coverage. The Go and Percy
loaders search the same locations: `PERCY_STD_ROOT`, the nearest `std` ancestor
of the root source, the compiler's directory, and the per-user install
locations. Phase 10.43 added `remove(map, key)`: the checker rules and messages
match `has`, the C runtime rebuilds the open-addressed table from its surviving
entries so probing stays correct without tombstones, and the native map
swap-removes the last packed entry in constant time. Growth, removal,
reinsertion, and both pipelines are covered end to end. Phase 10.44 added
`for (ElementType name in array)`: the parsers desugar it to an indexed loop over
a compiler-generated array temporary, the bound calls the compiler-only
`$array_length` alias so a user `length` cannot change it, and `break`,
`continue`, empty and nested arrays all keep their ordinary meanings through
both generators and the native backend. Phase 10.45 added array literals
`new Element[] { value, ... }`: the C generators pass a C compound literal to
the MIT runtime's `pcy_rt_array_literal`, which copies it into a fresh array,
and the native backend allocates and stores each element. Empty, scalar, string,
byte, nested, and struct literals are covered across both pipelines. Phase
10.46 added array slices `array[start..end]`: the parser lowers the range to the
compiler-only `$array_slice` builtin, the C runtime copies the half-open range
into a fresh array, the native runtime checks the same range and copies it, and
the failure texts match across pipelines. Phase 10.47 added map iteration
`for (string key in map)`: every for-in lowers through the compiler-only
`$iter_items` builtin, arrays stay their own iterable, maps produce a fresh keys
array through `pcy_rt_map_keys` and the native map shell, and order is
explicitly unspecified. Phase 10.48 added `purr test` and `std/test.pcy`: the
command discovers a project's top-level tests, compiles each with the native
backend, runs it with captured output, reports per-test and aggregate status,
and removes every temporary artifact. The stdlib module provides typed
assertions that exit with a diagnostic and status 1. Phase 10.49 added
`purr fmt`: a validated, comment-preserving token formatter with canonical
indentation, spacing, one statement per line, vertical braces, one final
newline, an idempotent rewrite, and a non-writing `--check` mode. Phase 10.50
added the additive `[dependencies]` manifest table: `parse_full_manifest`
returns ordered name/version pairs, `parse_manifest` still returns the package
identity, and the independent Go oracle plus pinned and randomized
both-pipeline tests cover the new surface. Phase 10.51 added `purr lock`: a
versioned, deterministic `purr.lock` listing the root package and direct
dependencies sorted bytewise, with a non-writing `--check` stale check. Phase
10.52 made resolution transitive over `vendor/<name>/purr.toml`: declared names
and exact versions are checked, diamonds are de-duplicated, conflicts and cycles
are rejected, the resolved set is sorted, and the lockfile emits one
`[[package]]` entry per package. Fetching, install, the registry, and build
consumption remain. Phase 10.53 added `purr install`: it resolves from
`PERCY_PACKAGE_SOURCE` (default `packages/`), verifies each package's FNV-1a
CHECKSUM, copies verified trees into `vendor/`, repairs mismatches, writes
`purr.lock`, and supports `--check`. Project `build`/`run` now reject a missing
or stale lockfile when dependencies are declared. Network fetching, publication,
and package-name imports remain. Phase 10.54 added package imports: `pkg/<name>`
loads `vendor/<name>/src/lib.pcy`, `pkg/<name>/<relative>` addresses other
modules, both loaders contain package-relative imports by the package root and
reject traversal, and a vendored multi-package graph compiles and runs through
both pipelines. Network fetching, publication, and version ranges remain.
Phase 10.55 added semver ranges (`^`, `~`, comparisons, and `*`), a versioned
source/registry index with highest-satisfying selection and fixpoint conflict
detection, and `purr fetch` for checksum-verified cache population from
`PERCY_REGISTRY`. Network transport, publication, and authentication remain.
Phase 10.56 added `purr self build/install`: the running native compiler builds
and installs the toolchain, copies the standard library, and verifies the
installed binary by rebuilding `purr.pcy`. `tools/install.sh` wraps the install
with an existing bootstrap; a checked-in or downloaded bootstrap seed remains.
Phase 10.57 added the checked-in C seed `bootstrap/purr_seed.c`, generated by
the Percy-written compiler and checked byte-for-byte against the Go reference.
`tools/build_seed.sh` compiles it with `CC` and the MIT runtime, and
`tools/install.sh` falls back to it when no bootstrap `purr` exists, so the first
build no longer needs Go. Phase 10.58 added `bootstrap/seed.toml`,
`std/sha256.pcy`, and `purr self update --index`: local seed indexes are
SHA-256-verified and installed, `PERCY_SEED_INDEX` wires the shell updater into
the installer, and network seed URLs report that transport is not implemented.
Phase 10.59 added `std/net.pcy` and `std/http.pcy`: IPv4 TCP client sockets and
a minimal HTTP/1.1 GET run in Percy over the trusted syscall surface, the C and
native syscall wrappers agree on negative errno values, and `purr self update`
now fetches `http://` seed indexes. DNS, TLS, chunked responses, timeouts,
server sockets, and an HTTP registry remain. Phase 10.60 added DNS A-record
resolution over UDP in `std/net.pcy`: `PERCY_DNS_SERVER` or `/etc/resolv.conf`,
a two-second poll timeout, compressed names and CNAME chains, and host-name
`tcp_connect`/`http_get`, tested against a local UDP DNS fixture through both
pipelines. Phase 10.61 added chunked response decoding, `http_request` with
headers and bodies, the deterministic package bundle, `purr publish` with a
bearer token, and `purr fetch` against an `http://` registry index. Phase 10.62
added monotonic deadlines: `net_now_millis`, `tcp_send_deadline`,
`tcp_receive_deadline`, `PERCY_DNS_TIMEOUT_MS`, and `PERCY_HTTP_TIMEOUT_MS`,
with stalled-server tests through both pipelines and a corrected little-endian
pollfd event field. Phase 10.63 added `std/crypto.pcy` with HMAC-SHA256, RFC
5869 HKDF-SHA256, constant-time comparison, and hex helpers over `byte[]`, plus
`sha256_bytes`. Phase 10.64 added ChaCha20-Poly1305 AEAD to `std/crypto.pcy`,
anchored to RFC 8439 and verified through both pipelines, with tampered-tag and
error-path coverage. Phase 10.65 added `std/bigint.pcy` (Montgomery modular
exponentiation verified against math/big) and `std/x509.pcy` (DER certificate
parsing, DNS SANs, basicConstraints, RSA PKCS#1 v1.5, RSA-PSS SHA-256, and
ECDSA P-256 verification against Go-generated certificates). Phase 10.66 added
`std/ec.pcy` and X.509 ECDSA dispatch. Phase 10.67 added native string
compound assignment for struct fields and map values, with new fixtures and
native corpus programs. Phase 10.68 added descriptor-parameterized float
writers so native `eprint(float)` uses the same `%g` formatter as `print`,
with stderr parity in `tests/native/eprint.pcy`. Phase 10.69 added
`std/array.pcy` with int/string contains, index_of, sum, copy, reverse, and
concat, exercised through the reference pipeline, the Percy-written
loader/checker/generator pipeline, and the native backend. Phase 10.70 added
`std/io.pcy` with typed file, line, byte, directory, and path wrappers,
exercised through the same three pipelines. Phase 10.71 added `std/map.pcy`
with string-keyed get_or, keys, sorted keys, values, merge, and copy helpers,
also exercised through all three pipelines. Phase 10.72 made `purr fmt` accept
multiple paths and directory trees with sorted `.pcy` traversal and aggregated
`--check`. Phase 10.73 added `purr doc`, which prints deterministic Markdown
for one file's public declarations with signature rendering and adjacent `//`
descriptions. Phase 10.74 clarified `purr test` reporting with ok/FAIL lines,
labeled failure streams, totals, verdicts, `--list`, and a substring filter.
Phase 10.75 made `purr doc` project-wide: sorted `.pcy` discovery, mirrored
`.md` files, an `index.md`, and `-o`/default `docs` output. Phase 10.76 added
glob and exclusion selection plus `// purr:skip` markers to `purr test`, with
passed/failed/skipped totals. Phase 10.77 added source excerpts, carets, and
kind-level note/help lines to `purr build` and `purr run` diagnostics. Phase
10.78 extended the renderer to positioned native-lowering failures and labeled
internal scene/selection/assembly failures. Phase 10.79 added full-span and
related-span diagnostics with candidate-name replacement text. Phase 10.80
replaced the native map's linear lookup with an open-addressed hash index,
cutting the 4,000-key lookup benchmark from 343/384 ms to 4/5 ms. Phase 10.81
added selector peepholes that shrank the self-built compiler by 7.6% and a
compiled benchmark binary by 10.8% without a measurable time regression. Phase
10.82 added `std/path.pcy` with lexical `path_is_absolute`, `path_clean`,
`path_join`, `path_join_all`, `path_base`, `path_dir`, and `path_extension`
helpers, a fixed both-pipeline fixture, a fully Percy-written loader run, and a
randomized 400-case differential against Go's `path/filepath` through the C and
native pipelines. Phase 10.83 added `std/sort.pcy` with stable in-place int and string
merge sorts, fresh-copy `sorted_*` helpers, a fixed both-pipeline fixture, a
fully Percy-written loader run, and a randomized 300-integer/300-string
differential against Go's `sort` package through the C and native pipelines.
Phase 10.84 added `std/fs.pcy` with sorted depth-first walks, a regular-file
subset, recursive parent creation, and idempotent tree removal that never
follows symbolic links, covered by a fixed both-pipeline fixture, a fully
Percy-written loader run, and a randomized operating-system-walk differential
through the C and native pipelines. Phase 10.85 then replaced `std/map`'s
private key sort with `std/sort`, moved `purr fmt` and `purr doc` discovery
onto `std/fs`, replaced doc's local directory creation with `std/fs`, prefixed
the path and fs APIs, renamed the runtime writers to
`runtime_write_executable`/`runtime_write_bytes`, and regenerated the bootstrap
seed. Phase 10.86 added `std/os.pcy` with recoverable environment lookup,
direct process launch and capture, status helpers, and temporary-directory
creation, covered by a fixed both-pipeline fixture, a fully Percy-written
loader run, and an operating-system differential through the C and native
pipelines. Phase 10.87 checked in a native ELF bootstrap seed, had the
installer verify it by SHA-256 and platform before use, kept the C seed as the
portable fallback, and added drift and no-Go/no-C installer tests. Phase 10.88
added `tools/verify.sh`, a Go-free and C-free verification mode that installs
from the native seed, checks every fixture and `tests/modules` against its
expected output, and confirms the native self-build fixpoint; a clean-copy test
runs it with no Go or C compiler, and toolchain-only tests now start from the
seed instead of building stage 1 with Go. Phase 10.89 extended the verifier to
all 83 native corpus programs through checked-in stdout/status/stderr/args
expectations and to the `help`, `new`, `run`, `test`, `doc`, and `fmt`
commands, enforced the corpus expectations in the Go differential test, and
added a seed-driven release-flow test (install, scaffold, run, test, and a
byte-identical self rebuild). Phase 10.91 ported the first reference-only
corpus: 27 checked-in parser cases with generated canonical AST/diagnostic
expectations, run by the Go-free verifier through `selfhost/parse.pcy` and still
cross-checked against the Go reference. Phase 10.92 did the same for the
checker: 30 checked-in valid and diagnostic cases, including two-module
visibility, run through `selfhost/check.pcy` by the Go-free verifier and
cross-checked against the reference checker. Phase 10.93 did the same for the
loader and codegen: 13 module trees with a `%LOADER%` path placeholder and 5
whole C units, run by the Go-free verifier and cross-checked against the
reference loader, checker, and generator. Phase 10.94 added 5 semantic-model
renderings, 4 declaration-section renderings, and 7 native lowering diagnostics
as checked-in expectations, each with its generator, Go cross-check where a
reference exists, and a Go-free verifier group. Phase 10.95 added 5 function-body
cases covering expression and call rendering, pool and bodies pinned byte for
byte and cross-checked against the reference generator. Phase 10.96 checked in
6 line-level expression cases (renderings and literal pool) and cross-checked
them with `referenceExpressions`. SHA-384/512, chain building, TLS, server
sockets, and a hosted registry remain, and network work is frozen in favor of
the offline core.

## Roadmap

1. Go-based compiler frontend and C backend. **Done** (Phases 1–2C).
2. A working, tested native compiler for the current language, including the
   language foundations self-hosting needs. **In progress** (Phase 3A added
   dynamic strings; Phase 3B added dynamic arrays; Phase 3C added file I/O and
   modules; Phase 3D added enums and tagged unions; Phase 3E added typed maps;
   Phase 3F added string byte access; Phase 3G added a Percy-written lexer
   checked against the Go lexer, without replacing it; Phase 3H made strings
   length-carrying so that scanning is linear; Phase 4A added a Percy-written
   parser checked against the Go parser, without replacing it; Phase 4B added a
   Percy-written semantic checker checked against the Go checker, without
   replacing it; Phase 4C exposed the checker's resolved semantic model for a
   future code generator; Phase 4D.1 began the Percy-written C generator with
   its naming, C type mapping, string escaping, and bounded output accumulation;
   Phase 4D.2 added its declaration emitter, checked against the reference
   generator byte for byte; Phase 4D.3 added its core expression emitter, checked
   node by node against the reference; Phase 4D.4 added string literal pooling,
   checked against the reference's pooled declarations; Phase 4D.5 added the
   statement and function-body emitter, checked against the reference's own
   definitions; Phase 4D.6 added the entry point rule and the complete translation
   unit assembly, checked against the reference's whole output; Phase 4D.7 added
   function calls and built-ins, with generated programs compiled, run, and compared
   against the reference's; Phase 4D.8 added member access, qualified variant
   references, struct and variant literals, array and map creation, and indexing;
   Phase 4D.9 added assignment, map-entry insertion, compound assignment,
   increment/decrement, and string append, so every expression kind is emitted and
   all nine top-level fixtures now compile and run through the Percy backend;
   Phase 4E.1 added the Percy-written module loader for absolute roots, with the
   same order, ids, paths, and diagnostics as Go over the loader corpus, and a
   fully Percy-written path through `tests/modules/`. Relative roots were
   deferred then because there was no working-directory primitive, and were
   accepted in Phase 9.10; Phase 5.1
   added `argv()` in both pipelines and the `argc`/`argv`-capturing C entry point;
   Phase 5.2 added `eprint(...)`, the flushing stderr helpers, and separate-stream
   runtime coverage; Phase 5.3 added `exit(status)`, a shared flush-and-exit path,
   and exact status/stream runtime coverage; Phase 5.6 added the Percy-written
   driver and temporary POSIX-shell wrapper, with byte-identical C and native
   fixture execution under GCC and Clang; Phase 5.7 reached the C-level fixpoint;
   Phase 5.4c brought `try_read_file` and `ReadFileResult` to the Percy-written
   checker and generator; Phase 5.5 closed loader read-error parity; Phase 8.1
   made integer arithmetic and decimal literal ranges defined in both pipelines
   and the C runtime; Phase 8.2 added bitwise/shift operators and hex/binary
   literals; Phase 8.3a freed the `byte` identifier by renaming it to `octet`
   in source and fixtures; Phase 8.3b added the `byte` type, `byte[]`, and
   explicit byte/string conversions; Phase 8.4 added recoverable file and
   directory operations and their on-use result unions; Phase 8.5 added
   recoverable process launch and `RunResult`; Phase 8.6 added the current
   directory query and `CurrentDirectoryResult`; Phase 8.7 added the
   compiler-reserved `<runtime>` module and its intrinsic mechanism).
3. Rewrite the compiler in Percy and verify it through an actual bootstrap. This
   is independence from Go. **C-level fixpoint reached** (5.7): Go builds stage 1,
   stage 1 builds stage 2, stage 2 builds stage 3, and the C for `driver.pcy` is
   byte-identical across Go and all stages. The native seed now builds and
   verifies the shipped toolchain without Go or C on Linux x86-64 (Phases 10.87
   and 10.88); the Go pipeline remains the reference oracle and test runner until
   it is retired.
4. Explore an LLVM IR or native assembly/object-code backend, and eventually move
   the runtime off C as well. This is independence from C. **Authorized** (Phase
   10.0): the typed-IR/stack-first/direct-ELF design is approved and
   implementation proceeds in the proposal's staged order. Phase 10.1 landed
   the typed-IR scene; Phase 10.2 the static-ELF skeleton; Phase 10.3 scalar
   arithmetic and control flow in the selector; Phase 10.4 the lowering of
   checked programs into scenes and corpus executable parity with the C
   pipeline; Phase 10.5 floats end to end (encoder to SSE2); the GC, the
   native runtime, and the native build path are implemented. Full register
   allocation, broader platforms, and the standard library remain.
5. Grow a broader standard library and an ecosystem for command-line tools first,
   then GUI, servers, and games. This is independence from other languages'
   ecosystems, and it includes the whole `purr` toolchain: one-command install of
   the toolchain, the language server and editor and shell completion, `purr new`
   scaffolding for binaries and libraries, dependency management, the registry,
   publishing, and the standard library that makes them useful.
6. One-line installer (rustup-style) that installs `purr` and the whole
   toolchain: components, update model, completion, and language server. **Planned,
   not designed**; design it after the zero-dependency path is designed so it does
   not advertise a toolchain that still needs Go, C, or libgc.

The initial compiler is written in Go. The long-term goal is for Percy to
compile its own compiler, to stop depending on C, and to stand on its own
tooling. Those are three separate goals that do not depend on each other;
`VISION.md` states them in full. This is a direction for future design, not
permission to add language features or phases early.
