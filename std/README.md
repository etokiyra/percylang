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
| `std/net.pcy` | implemented (Linux x86-64) | IPv4 TCP client sockets, DNS A-record resolution, monotonic deadlines, trusted syscall surface |
| `std/http.pcy` | implemented | HTTP/1.1 request/GET client with Content-Length, chunked bodies, and configurable read/write deadlines |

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
