# Percy standard library

The standard library is written in Percy over the language's built-ins. Every
module here is MIT-licensed because it is compiled into user programs.

## Using it

Import a standard module by its reserved `std/` path:

```percy
import "std/string.pcy";

fn main() {
    print(to_upper("hello"));
}
```

A `std/` import is resolved against the **standard-library root**, not the
importing file's directory, and it is not restricted by the program's own
source-directory rule; it stays contained by the standard-library root itself.
Other imports keep the ordinary relative rule.

The root is discovered once per compilation, in this order:

1. the `PERCY_STD_ROOT` environment variable, when set and non-empty;
2. the nearest `std` directory at or above the root source file;
3. `std`, `../lib/percy/std`, or `../share/percy/std` beside the `purr`
   executable;
4. `$HOME/.local/lib/percy/std` or `$HOME/.local/share/percy/std`.

An installed toolchain should place this directory at
`$HOME/.local/lib/percy/std`, which the quick start does.

## Modules

| Module | Status | Contents |
| --- | --- | --- |
| `std/string.pcy` | implemented | byte-oriented search, case, trim, split/join/replace, repeat, integer conversion |
| `std/test.pcy` | implemented | `assert`, `assert_equal_int`, `assert_equal_string`, `assert_equal_bool`, and `fail` for `purr test` programs |
| `std/sha256.pcy` | implemented | SHA-256 digest bytes and lowercase hex rendering |
| `std/crypto.pcy` | implemented | HMAC-SHA256, HKDF-SHA256, ChaCha20-Poly1305 AEAD, constant-time compare, hex helpers |
| `std/bigint.pcy` | implemented | unsigned big integers, Montgomery multiplication, modular exponentiation |
| `std/x509.pcy` | implemented | DER certificate parsing, RSA PKCS#1/PSS and ECDSA P-256 SHA-256 verification |
| `std/ec.pcy` | implemented | ECDSA verification over NIST P-256 with Jacobian coordinates |
| `std/array.pcy` | implemented | int/string contains, index_of, sum, copy, reverse, concat |
| `std/io.pcy` | implemented | typed text, line, byte, directory, and path wrappers |
| `std/map.pcy` | implemented | string-keyed get_or, keys, sorted keys, values, merge, copy |
| `std/path.pcy` | implemented | lexical absolute, clean, join, base, dir, and extension helpers |
| `std/sort.pcy` | implemented | stable int and bytewise string sorts, in place or on a fresh copy |
| `std/fs.pcy` | implemented | recursive walk, file walk, ensure-directory, and remove-tree; symlinks are never followed |
| `std/os.pcy` | implemented | environment lookup, direct process launch and capture, statuses, temporary directories |
| `std/platform.pcy` | implemented (Linux x86-64) | the syscall, address-family, socket, and poll constants std/net uses |
| `std/bytes.pcy` | implemented | byte-array search, slice, concat, equality, and hex encoding/decoding |
| `std/encoding.pcy` | implemented | standard-alphabet base64 encoding and result-union decoding |
| `std/csv.pcy` | implemented | RFC 4180-style field quoting and result-union parsing |
| `std/json.pcy` | implemented | ordered JSON values, deterministic encoding, and result-union decoding with positions |
| `std/clock.pcy` | implemented (Linux x86-64) | the trusted monotonic millisecond clock |
| `std/time.pcy` | implemented | RFC 3339 formatting/parsing and monotonic-millisecond helpers |
| `std/math.pcy` | implemented | integer abs/min/max/gcd/lcm/pow/isqrt and recoverable integer parsing |
| `std/text.pcy` | implemented | fixed-width padding, word wrapping, and byte-safe case-insensitive comparison |
| `std/rand.pcy` | implemented | deterministic SplitMix64, bounded ints, coin flips, and shuffles |
| `std/format.pcy` | implemented | decimal/hex/binary integer formatting and 2..36 base decoding |
| `std/set.pcy` | implemented | string sets over `map[string]bool` with union, intersection, and difference |
| `std/net.pcy` | implemented (Linux x86-64) | IPv4 TCP client sockets, DNS A-record resolution, monotonic deadlines, trusted syscall surface |
| `std/http.pcy` | implemented | HTTP/1.1 request/GET client with Content-Length, chunked bodies, and configurable read/write deadlines |

`std/path.pcy` and `std/fs.pcy` prefix their public helpers with `path_` and
`fs_` because every public declaration joins one program-wide namespace:
`std/string.pcy` already exports `join`, and the compiler's own loader and
installer declare `join_path`, `ensure_directory`, and `remove_tree`. Path
cleaning and joining are lexical; they never consult the filesystem or the
current directory.

`std/sort.pcy` sorts stably: equal elements keep their order. `sort_int` and
`sort_string` order the array in place, while `sorted_int` and `sorted_string`
return a fresh sorted copy and leave the input unchanged.

`std/fs.pcy` builds on `std/io` and `std/path`. Walking is sorted depth-first
and never follows a symbolic link; `remove_tree` deletes links as links and
never touches their targets. `ensure_directory` creates missing parents and is
idempotent, and removing a missing tree succeeds.

`std/set.pcy` treats a `map[string]bool` as a string set: add/remove/contains,
unspecified-order and bytewise-sorted values, fresh union/intersection/difference
and copy results, subset and equality checks, all without aliasing inputs.

`std/format.pcy` renders signed decimals with zero padding, renders the 64-bit
bit pattern in lowercase hexadecimal and binary, and decodes text in bases 2
through 36 through a `FormatParseResult` that reports the first failing byte.

`std/rand.pcy` implements SplitMix64 over the language's defined 64-bit
wraparound with the same sequence in both pipelines: `rand_seed`, `rand_next`,
`rand_below`, `rand_between`, `rand_bool`, and `rand_shuffle_int`. Bounded draws
use rejection sampling over the high 63 bits, so there is no modulo bias.

`std/text.pcy` adds `text_pad_left`, `text_pad_right`, `text_pad_center`,
`text_wrap`, and `text_equal_ignore_case` over `std/string`; wrapping is
byte-oriented and case folding covers ASCII letters only.

`std/math.pcy` provides integer helpers (`math_abs`, `math_min`, `math_max`,
`math_gcd`, `math_lcm`, `math_pow`, `math_isqrt`) and the recoverable
`math_parse_int`/`math_parse_int_or`, which accepts the full signed 64-bit range
and reports the first failing byte position.

`std/clock.pcy` reads `CLOCK_MONOTONIC` through the trusted syscall surface;
`std/time.pcy` builds RFC 3339 formatting and parsing on it (`time_format_rfc3339`,
`time_parse_rfc3339`, `time_now_millis`). Parsing converts offsets to UTC epoch
seconds and reports the first error's one-based byte position.

`std/json.pcy` provides `JsonValue` (null, bool, integer number, text, ordered
array, ordered object), `json_encode`, and `json_decode`. Decoding returns a
`JsonParseResult` with the first error's line and column; fractional/exponent
numbers and unicode surrogate escapes are rejected deterministically.

`std/csv.pcy` provides `csv_encode_row`, `csv_encode`, and `csv_parse` over
`string[][]` records. Fields containing commas, quotes, CR, or LF are quoted
with doubled quotes; parsing accepts LF or CRLF, quoted multiline fields, and
returns a `CsvResult` union with the first error's line, column, and message.

`std/encoding.pcy` provides `base64_encode` and `base64_decode`. Encoding uses
the RFC 4648 alphabet with `=` padding; decoding accepts padded and unpadded
text and returns a `Base64Decode` union with deterministic invalid-length,
non-alphabet, and misplaced-padding failures.

`std/bytes.pcy` is the content-oriented companion to the byte type:
`bytes_index_of`, `bytes_contains`, `bytes_slice`, `bytes_concat`,
`bytes_equal`, `bytes_hex`, and `bytes_from_hex`. Array results are fresh, so
they never alias their inputs; `bytes_from_hex` returns a `BytesDecode` union
and rejects odd-length or non-hexadecimal text instead of failing fatally.

`std/platform.pcy` is the std-visible side of the platform seam. It carries the
Linux x86-64 syscall numbers, address family, socket types, and poll event that
`std/net.pcy` uses, so a second platform supplies its own module with the same
function names. The native backend and standard library currently support Linux
x86-64 only (`PLATFORMS.md`).

`std/os.pcy` wraps environment lookup, direct process launch and capture, and
temporary-directory creation in `Os*` result unions. Processes are executed
without a shell or `PATH` search, inherit the environment and standard streams,
and report `0..255` or `128 + signal` as `Ok`; only a start failure is
`Failed`. Captured streams are capped at 16 MiB each and stdin is `/dev/null`.

## `std/string.pcy`

All operations are byte-oriented, matching the language's string model. A
"character" is an ASCII byte; multi-byte UTF-8 text is processed byte by byte.

| Function | Result |
| --- | --- |
| `starts_with(text, prefix)` | `bool`; an empty prefix matches everything |
| `ends_with(text, suffix)` | `bool`; an empty suffix matches everything |
| `index_of(text, needle)` | first byte index, or `-1`; an empty needle returns 0 |
| `contains(text, needle)` | `bool` |
| `split(text, separator)` | `string[]`; adjacent separators produce empty parts; an empty separator splits per byte |
| `join(parts, separator)` | `string`; an empty array yields the empty string |
| `replace(text, old, replacement)` | `string`; replaces non-overlapping matches; an empty `old` is a no-op |
| `trim(text)` | `string`; removes leading and trailing ASCII whitespace |
| `to_upper(text)` / `to_lower(text)` | `string`; maps ASCII letters only |
| `repeat(text, count)` | `string`; a count of zero or less yields the empty string |
| `int_to_string(value)` | decimal `string`, including the most negative integer |
| `string_to_int(text)` | `int`; accepts an optional sign and decimal digits |

`string_to_int` is strict. Empty input, a sign without digits, any non-digit
byte, and a value outside the signed 64-bit range are fatal runtime errors with
the message `purr: invalid integer: "<text>"` and status 1. A recoverable
parser will be added with the result-union conventions used by the file
built-ins, without changing this function.
