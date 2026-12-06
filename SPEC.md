# Percy Language Specification — v0.1 (Provisional)

Status: **Provisional.** This document is the source of truth for the Percy
language. Semantics marked as deferred are not decided and must not be assumed by
any component.

This revision covers the language surface, its static semantics, and the native
compilation model. The Go reference and the Percy-written toolchain both
implement this surface: the reference lexer, parser, checker, C generator, and C
runtime, and the Percy lexer, parser, checker, loader, C generator, and native
backend that writes static ELF64 executables. `purr build` and `purr run` use the
native backend by default and need no C compiler. A complete standard library,
the hosted package ecosystem, and a Go-free bootstrap remain future work; the
first standard-library module is `std/string.pcy` (Section 20.9).

---

## 1. Language goals and design philosophy

Percy is a compiled, statically typed, garbage-collected general-purpose
programming language.

Goals:

- **Familiar.** The syntax should feel natural to developers coming from C# and
  similar curly-brace languages, with low ceremony.
- **Concise.** Prefer short, readable declarations. Do not require noise such as
  a `var` keyword for ordinary variables.
- **Explicit where it matters.** Variables and parameters carry explicit types.
  There is no type inference in the current design.
- **Practical for real software.** The long-term target is CLI tools, GUI
  applications, games, and general-purpose software.
- **Safe by default.** Memory is managed automatically; ordinary programs do not
  free memory by hand.
- **Native.** Programs are compiled ahead of time to native executables.
- **Self-hosting.** The initial compiler is written in Go, but the long-term
  goal is for Percy to compile its own compiler. This constrains the language
  toward being expressive and complete enough to implement a compiler, and it
  is a roadmap target only: self-hosting is not implemented now and must not
  drive premature feature work.
- **Testable and extensible.** The compiler is built as cleanly separated
  phases with tests at each stage.

Design philosophy in one line: a small, readable language that compiles to fast
native code and grows a real ecosystem (standard library, package manager,
formatter, test runner, language server, third-party libraries).

---

## 2. Source file conventions

- Source files use the `.pcy` extension.
- A source file is a sequence of Unicode code points, conventionally UTF-8
  encoded on disk. No byte-order mark handling is specified in this revision.
- Statements are terminated by a semicolon `;`.
- Blocks are delimited by braces `{` and `}`.
- A program is organized as a sequence of top-level declarations: functions and
  structs. The exact set of legal top-level declarations is finalized as the
  language grows.
- Whitespace, including newlines, separates tokens and is otherwise
  insignificant. See Section 8.
- Whether a single file may contain multiple modules is **no**: one source file
  is one module. Whether a module may span several files is also **no** in this
  revision. Modules may import one another (Section 22).

---

## 3. Lexical conventions

The lexer converts source text into a stream of tokens. Each token carries:

- a **kind**, identifying its category;
- its **text**, the exact original spelling from the source (for a string
  literal this includes the quotation marks and any escape sequences);
- a one-based **line**;
- a one-based **column**, counted in Unicode code points (a tab counts as one
  column).

The lexer exposes:

```go
func Lex(source string) ([]Token, error)
```

`Lex` scans the whole input and returns every token followed by exactly one
`EOF` token. On malformed input it stops and returns the **first** lexical error
together with a `nil` token slice. Errors report a `line:column` position. The
lexer never panics on malformed or truncated input.

Token kinds are grouped as follows:

- **Special:** `EOF`.
- **Names:** `Ident`.
- **Literals:** `Int`, `Float`, `String`, plus the boolean literals `True` and
  `False`.
- **Keywords:** see Section 5.
- **Built-in type names:** see Section 5.
- **Operators and punctuation:** see Section 7.

Each keyword, type name, operator, and punctuation mark that the parser may need
to distinguish has its own distinct token kind. The parser does not have to
re-inspect raw token text to tell tokens apart. Operator scanning uses
**longest match**, so `==`, `!=`, `<=`, `>=`, `&&`, `||`, `++`, `--`, `+=`,
`-=`, and `->` are each a single token rather than two.

Recognized token kinds (implementation names):

| Category | Kinds |
| --- | --- |
| Special | `EOF` |
| Names | `Ident` |
| Literals | `Int`, `Float`, `String` |
| Boolean literals | `True`, `False` |
| Keywords | `Struct`, `If`, `Else`, `While`, `For`, `Return`, `Fn`, `New`, `Import`, `Public`, `Private`, `Enum`, `Union`, `Match`, `Map` |
| Type names | `TypeInt`, `TypeFloat`, `TypeBool`, `TypeString`, `TypeVoid` |
| Operators | `Plus`, `Minus`, `Star`, `Slash`, `Percent`, `Assign`, `Eq`, `Neq`, `Lt`, `Lte`, `Gt`, `Gte`, `And`, `Or`, `Not`, `Inc`, `Dec`, `PlusAssign`, `MinusAssign`, `Arrow` |
| Punctuation | `LParen`, `RParen`, `LBrace`, `RBrace`, `LBracket`, `RBracket`, `Comma`, `Dot`, `Semicolon`, `Colon` |

---

## 4. Identifiers and naming conventions

An identifier begins with a letter (`A`–`Z`, `a`–`z`) or an underscore `_`, and
continues with letters, digits (`0`–`9`), or underscores.

Naming conventions (conventions only; **not enforced** by the lexer or compiler):

- `snake_case` for functions and variables.
- `PascalCase` for types, including structs.

Because naming is not enforced, `MyFunction` and `my_function` are both valid
identifiers. Supporting non-ASCII letters in identifiers is **deferred**; the
current lexer accepts ASCII letters only.

`print` is the name of a built-in function, not a reserved word. It tokenizes as
an ordinary identifier (Section 13).

---

## 5. Keywords and built-in type names

The following words are reserved keywords and cannot be used as ordinary
identifiers:

```text
struct if else while for in break continue return
fn new import public private
enum union match
map
int float bool string void
true false
```

The built-in type names are:

- `int`
- `float`
- `bool`
- `string`
- `void`

`void` denotes "no value". It is permitted only as a function return type; it
is never the type of a variable, parameter, or struct field. Whether
`fn main() -> void` is accepted in addition to `fn main()` is answered in
Section 18.6: both are accepted and mean the same thing.

`true` and `false` are the boolean literal keywords.

`var` is **not** a keyword. Variables are declared with an explicit type
(Section 10).

`public` and `private` are visibility modifiers for top-level `fn` and `struct`
declarations. A declaration is visible to other modules only when it is marked
`public`; the default is `private`, so a declaration without a modifier is
visible only within its own module. Struct fields and local variables do not
take modifiers. See Section 22.

---

## 6. Literal syntax

### 6.1 Integer literals

Integer literals are decimal, hexadecimal, or binary. A leading minus sign is
not part of the literal; it is the unary minus operator. An `int` value is a
signed 64-bit integer (Section 18.1).

```text
decimal = digit { digit } ;
hex     = "0x" hex_digit { hex_digit } ;
binary  = "0b" ( "0" | "1" ) { "0" | "1" } ;
```

The prefixes are lowercase `0x` and `0b` only. Hexadecimal digits may be upper
or lower case. Underscores and octal forms are not accepted.

A decimal integer literal must not denote a value greater than `INT64_MAX`
(`9223372036854775807`). Its value is checked by the checker. A hexadecimal or
binary literal denotes a 64-bit bit pattern: values at or above
`0x8000000000000000` denote the corresponding negative two's-complement `int`,
so `0xFFFFFFFFFFFFFFFF` is `-1` and `0x8000000000000000` is `INT64_MIN`.
Hexadecimal literals have at most 16 digits after the prefix; binary literals
have at most 64 digits.

A decimal literal above `INT64_MAX`, or a hexadecimal/binary literal with too
many digits, is a checker error with the message `integer literal out of range`.
An empty digit run (`0x`, `0b`), a non-digit suffix (`0x1g`, `0b102`), an
uppercase prefix (`0X`, `0B`), or an octal-looking form (`0o17`) is a lexical
error with the message `invalid integer literal`. Both errors are positioned at
the beginning of the literal.

`INT64_MIN` cannot be written as one decimal literal because the magnitude is
not representable; it is written with arithmetic, such as
`-9223372036854775807 - 1`, or as `0x8000000000000000`.

There is no `byte` literal. A byte constant is written explicitly, for example
`byte_from_int(65)` (Section 18.8).

Not supported in this revision (and therefore not to be added without a
specification change): octal forms, digit separators, numeric suffixes, and
exponent notation.

### 6.2 Floating-point literals

A floating-point literal is a sequence of decimal digits, a decimal point, and
at least one further decimal digit, for example `12.5` and `0.25`.

A decimal point belongs to a float literal only when it is immediately followed
by a decimal digit. Consequently:

- `1.` tokenizes as an integer (`1`) followed by a dot (`.`);
- `.5` tokenizes as a dot (`.`) followed by an integer (`5`).

A `float` value is an IEEE 754 binary64 (double-precision) value
(Section 18.1). Rounding, range, and the runtime behavior of floating-point
operations are **deferred**. Literal syntax is fixed: only the forms above.

### 6.3 String literals

String literals are enclosed in double quotes, for example `"hello"`. They may
not span multiple lines; a raw newline inside a string is a lexical error.

The following escape sequences are supported:

| Escape | Meaning |
| --- | --- |
| `\n` | newline |
| `\t` | horizontal tab |
| `\"` | double quote |
| `\\` | backslash |

Any other escape sequence is a lexical error. The token text preserves the
original spelling, including the quotes and the escapes; the lexer performs no
decoding. A string literal denotes an immutable NUL-terminated byte sequence.
String representation and dynamic string operations are described in Section 20;
byte length, byte indexing, and byte ranges are implemented there.

An unterminated string, a newline inside a string, or an unsupported escape is
reported as a lexical error at a specific `line:column`. A trailing backslash
reaching end of input is reported as an unterminated string.

> Tooling note: the separate `purr.toml` subset parser uses these escapes. In
> its diagnostics, an invalid escape whose following byte is a control byte is
> echoed as `\\xNN` after the literal escape backslash, producing two
> backslashes. This is a parser-diagnostic convention, not a language rule;
> the parser tests pin it.

### 6.4 Boolean literals

`true` and `false` are the boolean literals.

---

## 7. Operators and punctuation

Operators:

```text
+ - * / % = == != < <= > >= && || ! ++ -- += -=
```

Punctuation:

```text
( ) { } [ ] , . ; : ->
```

Notes:

- `->` is used to introduce a function return type (Section 9).
- `::` is **not** an operator in Percy.
- Square brackets `[` and `]` are used for array types and for indexing, and by
  the array creation operator `new` (Section 21). They are also reserved for a
  possible future generic parameter syntax such as `[T]`. Generics are **not**
  implemented in this revision.
- `++` and `--` are recognized in both prefix and postfix positions, and the
  parser accepts both. What they mean, and whether their operand is a valid
  target, is **deferred** to the checker.
- The precedence and associativity of operators are defined in Section 17.
- `=` is assignment or initialization; `==` is equality. `+=` and `-=` are
  compound assignments. Assignment is an expression and associates to the
  right, so `a = b = c` parses as `a = (b = c)`.

---

## 8. Comments and whitespace

- The only comment form in this revision is the `//` line comment, which runs
  from `//` to the end of the line. Block comments are **not** specified.
- Whitespace is spaces, tabs, carriage returns, and newlines. Whitespace and
  comments separate tokens and are otherwise insignificant.
- Newlines advance the line counter and reset the column counter. Comments and
  whitespace are tracked with the same position rules as all other input, so
  token positions remain accurate across multi-line files.

---

## 9. Function declaration syntax

A function is declared with `fn`, a name, a parenthesized parameter list, an
optional return type introduced by `->`, and a body block:

```text
fn main() {
    print("hello");
}

fn add(int left, int right) -> int {
    return left + right;
}
```

- Parameters are written `type name`, separated by commas.
- The return type follows the parameter list after `->`.
- A function without a return type annotation returns no value; write the bare
  form `fn main()` and omit the arrow entirely.
- A return type may be written after `->`. Writing `-> void` is accepted and is
  exactly equivalent to omitting the return type: the function returns no value
  (Section 18.6).
- `return value;` returns a value; a bare `return;` returns no value. A bare
  `return;` is valid only in a function that returns no value, and
  `return value;` requires an exact type match with the declared return type
  (Section 18.6).
- Visibility modifiers `public` and `private` may appear before a top-level `fn`
  or `struct`. `public` makes the declaration visible to other modules; the
  default is private, so an unmarked declaration is visible only within its own
  module (Section 22). Modifiers are not accepted on struct fields or local
  variables.
- Function overloading, method semantics, default arguments, and variadic
  parameters are **deferred**.

---

## 10. Variable declaration syntax

Variables are declared with an explicit type, a name, an initializer, and a
semicolon:

```text
int score = 5;
float temperature = 21.5;
bool is_ready = true;
string username = "percy";
```

- **Types are always written explicitly.** There is no type inference, and
  `var` is not part of the language.
- **Variables are mutable by default.** This revision introduces no immutability
  modifier such as `const`, `let`, or `final`.
- The initializer is **optional** in the language: both `int x;` and
  `int x = 1;` are valid (Section 17 and Section 18.4). A declaration without
  an initializer leaves the variable uninitialized; reading it before assigning
  is not diagnosed in this revision (Section 18.10).
- The scope and lifetime rules for variables are defined in Section 18.5.
- Local variables do not take visibility modifiers.

---

## 11. Struct declaration and literal syntax

A struct declaration names a type and lists fields, each `type name;`:

```text
struct Rectangle {
    int width;
    int height;
}
```

A struct literal names the type and assigns fields by name inside braces:

```text
Rectangle room = Rectangle {
    width = 4,
    height = 5
};
```

**Reference semantics (provisional).** A struct value is a reference to a
garbage-collected object, not an inline copy of its fields. Evaluating a struct
literal allocates an object. Assigning one struct variable to another copies the
reference, so both names refer to the same object, and a field mutated through
either name is visible through the other. Nested struct fields use the same
model, and passing or returning a struct passes or returns the reference. See
Section 19 for the full model and its consequences.

- The lexer recognizes this syntax but does not validate field names, field
  order, or struct semantics. The checker validates all of these
  (Section 18.7): field types must exist and not be `void`, field names must be
  unique, and a struct literal must name a struct and initialize every field
  exactly once with a value of the declared type.
- A struct literal is recognized whenever an identifier is immediately followed
  by `{` in an expression position (Section 17). This means a missing `)` before
  a block, as in `if (x {`, is interpreted as a struct literal named `x` and
  reported as a different error than a missing parenthesis would be.
- Struct fields take no initializer in this revision: they are written
  `type name;` (Section 17). Whether fields may be initialized at the
  declaration is **deferred**.
- Every field must be supplied in a struct literal. Omitting a field is an
  error; whether fields may be omitted later is **deferred**.
- Trailing commas are **not** accepted in struct literals in this revision
  (Section 17).
- Field visibility and the default visibility of struct members are
  **deferred**. All fields are mutable and writable in this revision
  (Section 18.7).

---

## 12. Control flow

Percy supports `if`/`else if`/`else`, `while`, C-style `for`, and
`for`-`in` over an array:

```text
if (condition) {
    // ...
} else if (other_condition) {
    // ...
} else {
    // ...
}

while (condition) {
    // ...
}

for (int index = 0; index < 10; index++) {
    // ...
}

for (int value in values) {
    // ...
}
```

- Conditions are always parenthesized.
- Bodies are brace-delimited blocks.
- The C-style `for` header is `(init; condition; increment)`, where `init` may
  declare a variable or be any expression. The example uses the postfix
  increment `index++`. Each of the three clauses may be empty, as in `for (;;)`
  or `for (int i = 0; ; )` (Section 17).
- A `for`-`in` header is `(ElementType name in collection)`. The collection must
  have type `ElementType[]` for an array or a map whose key type is
  `ElementType`; the name is bound to a fresh mutable local of `ElementType` on
  each iteration, and the collection expression is evaluated once before the
  first iteration. For an array, iteration starts at index 0 and visits every
  element in increasing index order. For a map, iteration visits each key once,
  in an order that is **not specified**; the keys are a snapshot taken before the
  first iteration, and the loop body can look up `map[key]`. Nested arrays work
  because `ElementType` may itself be an array type. The loop is defined as the
  equivalent indexed `for`, so `break` and `continue` keep their ordinary
  meanings, an empty array or map performs no iterations, and assigning to the
  loop variable changes only that local. The lowering uses compiler-generated
  local names and the internal `$iter_items` and `$array_length` builtins, which
  the lexer cannot spell, so a user function named `length` cannot change the
  loop bound.
- `break;` and `continue;` are supported. Both are statements terminated by a
  semicolon and require an enclosing `while` or `for`; outside a loop they are a
  checker error. `break` exits the innermost enclosing loop. `continue` begins
  the loop's next iteration: for `while` it re-evaluates the condition, and for
  `for` it runs the increment and then the condition. A loop `else` clause is
  **deferred**; there is none.
- `break` and `continue` are ordinary statements for return-path analysis: they
  never make a function "definitely return".

---

## 13. Built-in `print(...)` direction

`print` is a built-in function intended to write its arguments to standard
output, one line per call, so that a later `print` appears on the following
line:

```text
print("hello, percy");
print("5! =", factorial(5));
```

- `print` is **not** a reserved keyword; it tokenizes as an ordinary identifier
  (`Ident`). Reserving it is unnecessary because a program may name other things
  `print`-adjacent, and the parser can resolve it by name.
- `print` accepts one or more arguments. The checker models it as a built-in
  function that accepts one or more arguments, each of type `int`, `float`,
  `bool`, or `string`. Calling it with no arguments, or with a struct value, is
  a semantic error (Section 18.8). A user-defined `print` shadows the built-in.
- **Output format.** Each call writes its arguments separated by a single
  space, then a newline. An `int` is written in decimal; a `float` is written
  with C's `%g` conversion (six significant digits by default), so `2.5` prints
  as `2.5` and `4.0` prints as `4`; a `bool` is written as `true` or `false`; a
  `string` is written as its bytes. This fixes the behavior the `.pcy` fixtures
  depend on. The `float` and `bool` renderings are provisional (no fixture
  covers them) and are recorded in Section 19.

---

## 14. Memory-management direction

- Percy is garbage-collected. Ordinary programs allocate objects and strings
  and never free them manually.
- The shipped Percy-written `purr` compiles with the native backend and uses
  the Percy-written non-moving conservative mark-sweep collector; no C
  compiler or Boehm GC is involved.
- The frozen Go reference/bootstrap pipeline still generates C and links Boehm
  GC (`libgc`); it remains the cross-check oracle and the stage-1 bootstrap.
- The precise collector configuration, finalization behavior, and any
  distinction between stack, heap, and static storage are **deferred**
  (Section 16). There is no finalizer support and no way to trigger collection
  from Percy code.

---

## 15. Compiler architecture

The shipped compiler is the Percy-written `purr`; the Go implementation is the
frozen bootstrap and cross-check oracle. The Go reference is organized into
clearly separated packages, one per phase:

| Package | Responsibility | Status |
| --- | --- | --- |
| `lexer` | Source text → tokens | Implemented (Phase 1) |
| `parser` | Tokens → syntax tree | Implemented (Phase 2A) |
| `loader` | Source files → parsed modules, resolving imports | Implemented (Phase 3C) |
| `checker` | Semantic analysis and type checking | Implemented (Phase 2B) |
| `codegen` | Checked modules → C source | Implemented (Phase 2C) |
| `runtime` | C runtime: GC initialization, allocation, strings, arrays, file reads, print | Implemented (Phase 2C) |

Supporting layout:

- `cmd/purr` — the frozen Go bootstrap/reference CLI. It runs the C pipeline
  and invokes the system C compiler and linker.
- `purr.pcy` and `purr/` — the shipped Percy-written CLI. It loads, checks,
  lowers, selects, and assembles a static ELF with no C compiler.
- `tests/` — `.pcy` programs and matching `.expected` output files. They are
  compiled and executed by the end-to-end tests.

Pipelines: the Go reference is root source → loader → checker → C code
generator → C compiler/linker → Boehm GC → native executable. The shipped
Percy `purr` is root source → Percy loader → Percy checker → native lowering
→ x86-64 selector → static ELF writer → executable, with the Percy-written
runtime and collector linked into the program. See Section 19 for the
compilation model and Section 22 for modules.

Phase boundaries are strict: a package must not take on another phase's
responsibility, and later phases are not started without explicit authorization.

---

## 16. Deferred decisions and unresolved semantics

This revision deliberately leaves the following undecided. None of them may be
invented silently in code. When a decision is needed, raise it and record the
outcome here.

**Types and numbers**

- Exact bit widths of `int` and `float` are now provisionally fixed as signed
  64-bit and IEEE 754 binary64 (Section 18.1). Integer arithmetic is defined by
  two's-complement wraparound (Section 18.3); runtime floating-point rounding
  remains **deferred**.
- Numeric conversions and promotion rules: **no implicit conversions** exist
  (Section 18.2). Explicit conversion syntax is **deferred**; there are no casts
  yet.
- Whether additional numeric types beyond `byte` exist.

**Strings**

- In-memory representation, mutability, indexing, and slicing. In this revision
  a string is an immutable, length-carrying byte sequence represented as a
  pointer to the runtime's `pcy_string`, whose header and bytes are one object
  for constructed strings and static storage for literals (Sections 19 and 20).
  Byte indexing, byte length, and byte ranges (`substring`) are implemented, and
  length and indexing are constant-time; strings remain immutable.
- Runtime operations (length, concatenation, comparison). Concatenation (`+`,
  `+=`), value equality (`==`, `!=`), byte length, byte indexing, and byte
  ranges are implemented (Section 20).
- String/bytes conversions are `string_to_bytes` and `bytes_to_string`
  (Section 18.8). Numeric conversions and code-point operations remain
  **deferred** (Section 20.7).
- Whether string interpolation or raw/multiline strings exist.
- Whether the representation should also support embedded NUL bytes. It does
  not: the bytes stay NUL-terminated so they remain usable with C library
  functions, and no operation can create one (Section 20.1).

**Visibility and declarations**

- Default visibility for top-level declarations is **private** (module-local);
  `public` makes a declaration visible to other modules (Section 22). Struct
  members do not take visibility modifiers and remain visible wherever the
  struct type is.
- Exactly which declarations accept `public` and `private`, and where the
  modifier is written: top-level `fn` and `struct` only.
- Whether `fn main() -> void` is accepted in addition to `fn main()`: **yes**,
  both are accepted and equivalent (Section 18.6). The entry point must be in
  the root module (Section 22).
- Whether a variable initializer is mandatory: **it is optional**
  (Section 18.4). Reading an uninitialized variable is not diagnosed.
- Whether reading an uninitialized variable should be an error.

**Functions and types**

- Function overloading and method semantics.
- Default and variadic parameters.
- Generics and other advanced type-system features. Square brackets `[` `]` are
  used for arrays (Section 21) and map types (Section 24), and remain reserved
  for a possible future `[T]` generic syntax. Maps are not generic: keys are
  always `string`.
- Whether `::` or any namespacing operator is ever introduced (currently it is
  not an operator).

**Statements and expressions**

- Operator precedence and associativity, now provisionally defined in
  Section 17. A future revision may change it, which would be a breaking
  change.
- `break` and `continue` exist and are keywords (Section 12).
- Whether a bare `return;` is allowed and how it interacts with return types: a
  bare `return;` is valid only in a function that returns no value, and
  `return value;` must match the declared return type (Section 18.6).
- Whether return-path analysis should account for loops and other constructs
  that the conservative analysis currently ignores (Section 18.6).
- The full set of statement forms. In this revision `match` is a statement, not
  an expression, and a match must be exhaustive with no wildcard arm; whether
  either should change is **deferred**.

**Modules and program structure**

- Imports and modules: **implemented** (Section 22). A source file is one
  module; modules import one another by relative path.
- Entry-point requirements and program startup. The native build requires a
  zero-parameter, void-returning `main` declared in the root module
  (Sections 19 and 22); the language itself has no implicit `main`, and `main`
  is an ordinary function to the checker.
- Qualified names, re-exporting, and non-transitive imports are **deferred**.

**Errors, concurrency, and runtime**

- Error handling.
- Reading a field of a struct reference that is null, which is what an
  unassigned struct array element or struct field holds. Arrays, maps, and
  `match` on a union all report null references as fatal runtime errors, but
  struct field access does not check: it dereferences the reference, so
  `new Label[1][0].text` faults instead of reporting an error. Making struct
  field access reject a null reference is **deferred**; the current behavior is
  a pre-existing limitation, not a property of the string representation.
- Concurrency.
- The precise behavior of the garbage collector and runtime, and the concrete
  Boehm GC configuration.
**Parser clarifications deferred**

- Whether an empty `enum` body (`enum E {}`, no cases) and an empty `union` body
  (`union U {}`, no variants) are legal. The reference parser accepts both, while
  Section 23.1 and Section 23.2 require at least one case or variant, so the
  grammar and the parser disagree (Section 17.4). The discrepancy is documented
  and neither implementation was changed.

**Lexical clarifications deferred**

- Whether identifiers may contain non-ASCII letters. The current lexer accepts
  ASCII letters only.
- Handling of a byte-order mark at the start of a file.
- Whether block comments will ever be added.

**Native production build boundary resolved**

- The native backend compiles the production `purr` toolchain, and the Percy
  `purr` accepts `--native` to lower, select, and assemble a static ELF with no
  C compiler. The executable bit and the raw file operation are supplied by
  the reserved `runtime/pcy/io.pcy` helper, which uses the `syscall` intrinsic
  under the reserved-path rule in Section 19.8. The Go C pipeline remains the
  default and the frozen reference until the native path's parity suite is
  retired with the zero-dependency cut.

**Implementation status**

- The parser is implemented (Phase 2A) and accepts the grammar in Section 17.
- The checker is implemented (Phase 2B) and enforces the rules in Section 18.
- The C code generator and C runtime are implemented (Phase 2C), and
  `purr build` and `purr run` compile to native executables on the host
  platform.
- The `.pcy` fixtures lex, parse, check, compile, and execute; the end-to-end
  tests compare their output with the matching `.expected` files byte-for-byte.
- A lexer written in Percy itself exists under `selfhost/lexer` and is compared
  against the Go reference lexer by a differential test, but it is not part of
  the production pipeline (Section 25).
- A parser written in Percy itself exists under `selfhost/parser`, with its
  driver in `selfhost/parse.pcy`, and is compared against the Go reference parser
  by a differential test. It also is not part of the production pipeline
  (Section 26).
- A semantic checker written in Percy itself exists under `selfhost/checker`,
  with its driver in `selfhost/check.pcy`, and is compared against the Go
  reference checker by a differential test. It also is not part of the production
  pipeline (Section 27).
- The native backend that writes static ELF64 executables is implemented and is
  the default for the shipped `purr`; the C backend remains the frozen
  reference. Self-hosting is complete at the C level and at the native stage
  fixpoint, but Go still builds stage 1. The standard library currently
  provides twenty-eight modules (Sections 20.9-20.32).

---

## 17. Grammar and operator precedence (provisional)

This section records the grammar the parser accepts and the operator
precedence it applies. It settles only the decisions needed to parse the
currently supported language. Everything here is **provisional** and may change
in a later revision; a change to precedence is a breaking change.

### 17.1 Notation

The grammar is written in a simplified EBNF: `{ x }` means zero or more
repetitions of `x`, `[ x ]` means optional `x`, and `|` separates
alternatives. Terminals are quoted; `IDENT`, `INT`, `FLOAT`, and `STRING` are
the lexer's identifier and literal tokens (Section 3). `EOF` is the end of
input.

### 17.2 Grammar

```text
program          = { declaration } EOF ;

declaration      = [ visibility ] ( function | struct | enum | union ) | import ;
visibility       = "public" | "private" ;
import           = "import" STRING ";" ;

function         = "fn" IDENT "(" [ parameters ] ")" [ "->" type ] block ;
parameters       = parameter { "," parameter } ;
parameter        = type IDENT ;

struct           = "struct" IDENT "{" { field } "}" ;
field            = type IDENT ";" ;

enum             = "enum" IDENT "{" case { "," case } "}" ;
case             = IDENT ;
union            = "union" IDENT "{" { variant } "}" ;
variant          = IDENT [ "{" { field } "}" ] ;

type             = map_type | base_type { "[]" } ;
base_type        = "int" | "float" | "bool" | "string" | "void" | IDENT ;
map_type         = "map" "[" type "]" type ;

block            = "{" { statement } "}" ;

statement        = block
                 | if
                 | while
                 | for
                 | for_each
                 | break
                 | continue
                 | return
                 | match
                 | variable_declaration
                 | expression_statement ;

break            = "break" ";" ;
continue         = "continue" ";" ;

if               = "if" "(" expression ")" block [ "else" ( if | block ) ] ;
while            = "while" "(" expression ")" block ;
for              = "for" "(" [ for_init ] ";" [ expression ] ";" [ expression ] ")" block ;
for_init         = variable_declaration | expression ;
for_each         = "for" "(" type IDENT "in" expression ")" block ;
return           = "return" [ expression ] ";" ;
match            = "match" "(" expression ")" "{" { arm } "}" ;
arm              = IDENT [ "(" [ IDENT { "," IDENT } ] ")" ] block ;

variable_declaration = type IDENT [ "=" expression ] ";" ;
expression_statement = expression ";" ;

expression       = assignment ;
assignment       = bitwise_or { ( "=" | "+=" | "-=" ) bitwise_or } ;   // right-associative
bitwise_or       = bitwise_xor { "|" bitwise_xor } ;
bitwise_xor      = bitwise_and { "^" bitwise_and } ;
bitwise_and      = equality { "&" equality } ;
equality         = relational { ( "==" | "!=" ) relational } ;
relational       = shift { ( "<" | "<=" | ">" | ">=" ) shift } ;
shift            = additive { ( "<<" | ">>" ) additive } ;
additive         = multiplicative { ( "+" | "-" ) multiplicative } ;
multiplicative   = unary { ( "*" | "/" | "%" ) unary } ;
unary            = ( "-" | "~" | "!" | "++" | "--" ) unary | postfix ;
postfix          = primary { call | member | index | slice | "++" | "--" } ;
call             = "(" [ arguments ] ")" ;
arguments        = expression { "," expression } ;
member           = "." IDENT ;
index            = "[" expression "]" ;
slice            = "[" expression ".." expression "]" ;
primary          = INT | FLOAT | STRING | "true" | "false"
                 | IDENT
                 | struct_literal
                 | variant_literal
                 | array_creation
                 | map_creation
                 | "(" expression ")" ;
array_creation   = "new" type "[" expression "]"
                 | "new" type "{" [ expression { "," expression } ] "}" ;
map_creation     = "new" "map" "[" type "]" type ;
struct_literal   = IDENT "{" [ field_inits ] "}" ;
variant_literal  = IDENT "." IDENT "{" [ field_inits ] "}" ;
field_inits      = field_init { "," field_init } ;
field_init       = IDENT "=" expression ;
```

Notes on the grammar:

- A `variable_declaration` begins with a type name. At statement level the
  parser treats an identifier optionally followed by `[]` array suffixes and
  then another identifier (`Rectangle room ...`, `Rectangle[] rooms ...`) as the
  start of a declaration. An identifier followed by `[expression]` is an
  indexing expression statement, so `rooms[0] = ...;` is an assignment rather
  than a declaration.
- Array creation uses the `new` keyword so that `new T[n]` is never confused
  with indexing an identifier (`x[n]`). The element type may itself be an array
  type written with `[]`, so `new int[][3]` creates an array of three `int[]`
  elements. Only the outermost bracket pair carries a length.
- A `struct_literal` is recognized when an identifier is immediately followed
  by `{` in an expression position. A `variant_literal` is recognized when an
  identifier is followed by `.`, another identifier, and then `{`. Neither form
  conflicts with anything else in expression position, so an expression such as
  `a.b` is member access while `A.b { ... }` constructs a union variant.
- `Type.Variant` without braces is an ordinary member access to the parser; the
  checker reinterprets it as a variant reference when `Type` names an enum or
  union (Section 23).
- Parentheses group expressions but produce no distinct syntax-tree node.
- The assignment operators are the only right-associative operators. All other
  binary operators are left-associative.
- `:` has **no syntactic role** in this grammar. Encountering it is a syntax
  error. `[` and `]` are used by array types, indexing, and array creation
  (Section 21).

### 17.3 Precedence and associativity

From lowest binding to highest:

| Level | Operators | Associativity |
| --- | --- | --- |
| 1 (lowest) | `=` `+=` `-=` | right |
| 2 | logical OR (&#124;&#124;) | left |
| 3 | `&&` | left |
| 4 | `==` `!=` | left |
| 5 | `<` `<=` `>` `>=` | left |
| 6 | `+` `-` | left |
| 7 | `*` `/` `%` | left |
| 8 | prefix `-` `!` `++` `--` | right (unary) |
| 9 (highest) | postfix `()` `[]` `.` `++` `--` | left |

### 17.4 Provisional decisions recorded

These decisions were needed to parse the language. Each is provisional:

1. A conventional C-like precedence table is used (Section 17.3), with
   assignment lowest and right-associative.
2. Both prefix and postfix `++`/`--` are accepted as expressions. Their meaning
   and operand validity are deferred to the checker.
3. An optional `public`/`private` modifier is accepted on top-level `fn` and
   `struct` declarations, and nowhere else.
4. A local variable initializer is optional (`int x;` and `int x = 1;`).
5. Struct fields are declared `type name;` with no initializer.
6. Trailing commas are **not** accepted in argument lists, parameter lists, or
   struct literals.
7. A call or struct literal with no arguments or fields (`f()`, `Point {}`) is
   accepted.
8. All three `for` header clauses may be empty.
9. Assignment is an expression with no syntactic restriction on its target;
   whether the target is assignable is deferred to the checker.
10. The parser is fail-fast: it reports the first syntax error and stops.

**Observed inconsistencies between the grammar and the reference parser**

The reference parser accepts two bodies the grammar above does not, and the
reference checker then rejects both:

- `enum E {}` is accepted with no cases, although `enum` requires at least one
  `case` and Section 23.1 states that an enum must have at least one case. The
  reference checker reports `enum "E" must have at least one case` at the
  declaration, so the rule is enforced one phase later than the grammar places it.
- `union U {}` is accepted with no variants, although Section 23.2 states that a
  union must have at least one variant; the grammar above does allow an empty
  union body (`{ variant }`), so only the prose in Section 23.2 disagrees with the
  grammar. The reference checker reports `union "U" must have at least one
  variant`, enforcing the prose.

`struct S {}` with no fields is accepted by both and is consistent with the
grammar and Section 11.

Neither discrepancy changes which programs are accepted: a program with an empty
enum or union body is rejected, by the checker rather than by the parser. The
difference is only *where* it is reported, and it is **documented, not resolved**:
moving the rule into the grammar would change the parser's accepted language, so
the choice is deferred (Section 16). The Percy-written parser and checker follow
the reference in both places, and the differential corpora include both empty
bodies.

---

## 18. Semantic analysis and type rules (provisional)

This section records the semantic rules the checker enforces. It is
**provisional**: the rules are sufficient to check the currently supported
language and may change in a later revision. The checker is fail-fast: it
reports the first error it finds and stops. Every diagnostic carries a one-based
`line:column` position and a category.

### 18.1 Primitive types

| Name | Meaning |
| --- | --- |
| `int` | Signed 64-bit integer. |
| `float` | IEEE 754 binary64 floating-point value. |
| `bool` | Boolean. |
| `string` | String value. |
| `byte` | Unsigned 8-bit integer, 0 through 255. |
| `void` | No value. Permitted only as a function return type. |

`int` and `float` widths are provisional language semantics, not a commitment
about the runtime representation. `int` uses two's-complement 64-bit arithmetic,
defined in Section 18.3; floating-point rounding remains **deferred**. `void` is
never the type of a variable, parameter, or struct field; using it there is an
error.

### 18.2 Type compatibility

Types are compared by **exact matching**, with no implicit conversions. An `int`
is not interchangeable with a `float` or a `byte`, and mixing them in one
operation is an error. There are no casts and no generic or parameterized types;
explicit conversions are the four built-ins in Section 18.8.

A value of type `void` may not be used as a value: it may not be assigned,
returned, passed as an argument, used as a condition or operand, or used to
initialize a variable or field.

### 18.3 Operator rules

| Operators | Operand types | Result |
| --- | --- | --- |
| `+` | two `int`, two `float`, or two `string` | the operand type (`string` concatenates) |
| `-` `*` `/` | two `int`, or two `float` | the operand type |
| `%` | two `int` | `int` |
| `&` `\|` `^` | two `int` | `int` |
| `<<` `>>` | two `int` | `int` |
| `<` `<=` `>` `>=` | two `int`, or two `float` | `bool` |
| unary `~` | one `int` | `int` |
| `==` `!=` | two of the same primitive type | `bool` |
| `<` `<=` `>` `>=` | two `byte` | `bool` |
| `&&` `\|\|` | two `bool` | `bool` |
| unary `-` | one `int` or `float` | the operand type |
| unary `!` | one `bool` | `bool` |

Notes:

- Both operands of a binary operation must have the same type. Mixing `int` and
  `float`, or a `string` with a non-`string`, is an error, not a conversion.
- `+` on two `string` values concatenates them (Section 20). `+` on two `bool`,
  two struct, or two array values is an error.
- `-`, `*`, `/` are not defined for `string`.
- `%` is not defined for `float`.
- Relational operators are numeric-only, except that two `byte` values support
  unsigned `<`, `<=`, `>`, and `>=`; comparing `bool`, `string`, or mixed
  `byte`/`int` values with `<` is an error.
- Equality is defined for the primitive types and enums. Comparing two struct
  values, two array values, two union values, or two map values with `==` is an
  error. Comparing two `string` values compares their contents, never their
  addresses, and comparing two enum values compares their cases (Section 23).
- There is no unary `+` operator: the grammar in Section 17 does not include it.
- `&&` and `||` **short-circuit**: the right operand is evaluated only when the
  left operand does not determine the result, and the right operand is always
  type-checked. This is what makes the common bound-check idiom
  `position < size && text[position] != 32` safe, since the indexed access is
  not evaluated once `position < size` is false.
- `&`, `|`, and `^` are bitwise operations on the 64-bit two's-complement
  pattern. `~` is the bitwise complement. `<<` shifts left, discarding bits
  shifted out; `>>` is an arithmetic right shift, copying the sign bit into
  vacated high bits. The shift count must be an `int` in `0..63`; any other
  count is a fatal runtime error with the message
  `shift count <n> is outside 0..63`, where `<n>` is signed decimal. This check
  is performed at runtime even for a constant count.
- These operators bind as the C#-style precedence table in Section 17.2:
  `a & b == c` parses as `a & (b == c)` and is a type error; that consequence is
  intentional.
- Indexing is defined for arrays, maps, and strings. A string index is an `int`
  (a byte), not a one-character `string`; see Section 20.6.
- `int` arithmetic is defined by two's-complement 64-bit wraparound. The
  operations `+`, `-`, `*`, unary `-`, `+=`, `-=`, `++`, and `--` produce the
  unique result modulo 2^64 interpreted as a signed two's-complement 64-bit
  integer; overflow wraps and is not a runtime failure.
- The bitwise operators `&`, `|`, `^`, `~`, `<<`, and `>>` are defined for
  `int` only. Shifts outside `0..63` fail at runtime rather than relying on C
  behavior; `>>` is arithmetic for negative values.
- `byte` supports equality and unsigned relational comparison only. It has no
  arithmetic, bitwise, shift, unary `-`, `~`, `++`, `--`, `+=`, or `-=`
  operators. Convert explicitly with `int_from_byte` and `byte_from_int`.
- `/` truncates toward zero. `%` is the remainder with the sign of the dividend.
  A zero divisor is a fatal runtime error with the message
  `integer division by zero`. `INT64_MIN / -1` is `INT64_MIN` and
  `INT64_MIN % -1` is `0`; neither is undefined.

### 18.4 Variables and assignment

- A variable declaration names a type and a name, with an optional initializer.
  The declared type must exist and must not be `void`.
- If an initializer is present, its type must exactly match the declared type.
- Assignment (`=`) requires the value type to match the target type exactly.
- The assignment target must be a mutable l-value: a local variable, a
  parameter, a struct field, or an array element, each reached through an
  l-value. Assigning to a literal, a call, or any other expression is an error.
- Compound assignment (`+=`) requires both operands to be the same numeric type,
  or two `string` values, in which case it appends. `-=` requires two operands
  of the same numeric type. The result has the target's type.
- Prefix and postfix `++`/`--` require a mutable numeric l-value (`int` or
  `float`) and produce the operand's type. They are not defined for `string`,
  `bool`, or struct values.
- An assignment expression's value has the target's type, so a chain such as
  `a = b = c` type-checks when the types agree.

### 18.5 Scopes and names

- Top-level functions and structs share **one** namespace. Declaring two
  top-level names that are equal is a duplicate-declaration error, whether they
  are two functions, two structs, or one of each.
- A function's parameters and the function body's outermost statements share one
  scope. Declaring a local with the same name as a parameter is an error.
- Each nested block introduces a new scope. An inner scope may shadow names from
  an outer scope, including a parameter or an outer local.
- Declaring the same name twice in one scope is a duplicate-declaration error.
- A local variable is not visible before its declaration, including in its own
  initializer, so `int x = x;` is an undefined-name error.
- A `for` loop introduces its own scope containing the initializer, so an
  initializer variable is visible in the condition, the increment, and the body,
  but not after the loop.
- `print` is provided by the language on its own (Section 18.8). A user-defined
  top-level `print` shadows the built-in and is not a duplicate declaration.
- Name resolution inside a function searches local scopes first, then top-level
  functions, then built-ins.

### 18.6 Functions and returns

- Every argument in a call must match the corresponding parameter type exactly,
  and the number of arguments must match the number of parameters.
- The callee must be a plain identifier naming a user function or a built-in.
  Calling a variable, a type name, a member, or any other expression is an
  error.
- A function whose return type is `void` may not return a value: only a bare
  `return;` (or falling off the end) is allowed.
- A function whose return type is not `void` must return a value of exactly that
  type. A bare `return;` in such a function is an error, and a returned value of
  the wrong type is an error.
- Writing `-> void` is exactly equivalent to omitting the return type.
- Return-path analysis is conservative. A non-void function is accepted if its
  body **definitely returns**, defined as:
  - a `return value;` statement definitely returns;
  - a block definitely returns if any of its statements definitely returns;
  - an `if` statement definitely returns only when it has an `else` branch and
    both the `then` and `else` branches definitely return.
  - `while` and `for` loops never definitely return, even with a constant
    condition, and expression statements never definitely return.
  A non-void function that does not definitely return is an error. Unreachable
  code is not diagnosed, and loops are not analyzed for termination; a function
  can satisfy this rule with a return in a loop that is provably reached.
- There is no implicit `main`. `main` is an ordinary function; entry-point
  requirements and startup behavior are **deferred** to the compilation phase.

### 18.7 Structs

- A struct declaration must reference field types that exist, and a field type
  may not be `void`. Duplicate field names are an error.
- A struct may contain fields of struct type, including another struct declared
  later in the file.
- A struct literal must name a struct type. Every supplied field must exist in
  that struct, must be initialized at most once, and its value must exactly
  match the field's declared type.
- Every field of the struct must be initialized in a struct literal. Omitting a
  field is an error.
- Member access requires the receiver to be a struct value; accessing a member
  of a primitive or of a `void` value is an error. The member must be a field of
  that struct, and the member expression has the field's type.
- Struct fields are mutable; a field reached through an l-value is assignable.
- Methods, inheritance, and implicit constructors are **not** implemented.
  Whether a struct may contain itself, directly or indirectly, is **deferred**.

### 18.8 Built-in functions

Twenty-six functions are provided by the language: `print`, `eprint`, `exit`,
`length`, `push`, `argv`, `has`, `remove`, `substring`, `read_file`,
`try_read_file`, `try_write_file`, `try_write_bytes`, `try_create_directory`,
`try_remove`, `try_list_directory`, `try_run`, `try_run_capture`,
`try_current_directory`, `try_getenv`, `try_file_info`,
`try_create_temp_directory`, `int_from_byte`, `byte_from_int`,
`string_to_bytes`, and `bytes_to_string`. All are represented in the semantic
environment rather than special-cased in expression checking. A user-defined
top-level declaration with the same name shadows the built-in.

**`print`**

- It accepts **one or more** arguments, and every argument must be `int`,
  `float`, `bool`, `string`, or `byte`. A `byte` prints its unsigned decimal
  value. Calling it with no arguments, or with a struct, array, enum, union, or
  map value, is an error.
- Its return type is `void`, so a call to `print` cannot be used as a value.
- The output format is defined in Section 13 and the runtime in Section 19.4.

**`eprint`**

- It accepts **one or more** arguments, with exactly the same allowed types,
  separators, formatting, and trailing-newline rule as `print`: every argument
  must be `int`, `float`, `bool`, `string`, or `byte`, values are separated by
  single spaces, and the line ends with a newline.
- It writes to **standard error**, not standard output. Diagnostics therefore
  never share a stream with generated program output or generated C.
- Its return type is `void`, so a call to `eprint` cannot be used as a value.
- Calling it with no arguments, or with a struct, array, enum, union, or map
  value, is an error with the same rule and wording as `print`.
- **Flushing and ordering.** Each `eprint` line flushes standard output before
  writing its terminating newline, then writes the newline and flushes standard
  error. This makes output written by earlier `print` calls appear before the
  diagnostic when both streams share a terminal. `print` itself remains buffered
  and is flushed at normal process exit, when its buffer fills, or before a fatal
  runtime error. The streams are independent: standard output carries only
  `print` output and standard error carries only `eprint` output.

**`exit`**

- `exit(status)` takes exactly one `int` and terminates the process with that
  status. It never returns and has type `void`, so it cannot be used as a value.
  Calling it with no arguments, more than one argument, or a non-`int` argument
  is an error.
- Before terminating, it flushes standard output first and then standard error,
  so output produced before the exit is not lost and appears in that order. No
  other flushing or cleanup is promised.
- The status is passed to the host without validation or conversion. On POSIX
  systems only the low eight bits are observable, so `exit(256)` is observed as
  status 0 and `exit(-1)` as status 255. Other hosts may interpret the status
  differently.
- `exit` **does not change control-flow analysis**. It is an ordinary expression
  statement to the checker, not a terminating statement: a function with a
  non-void return type still needs a `return` on every path the conservative
  analysis accepts, even if an `exit` call precedes that path.
- The compiler driver conventionally uses status 0 for success, 1 for a
  compilation or execution failure, and 2 for a usage error. The language does
  not enforce those values.

**`length`**

- `length(collection)` takes exactly one argument, which must be an array, a
  map, or a string, and returns its number of elements or bytes as an `int`
  (Sections 20.6, 21, and 24).
- Calling it with no arguments, more than one argument, or an argument that is
  not a collection is an error.
- Its return type is `int`, and it is not variadic.

**`push`**

- `push(array, value)` takes exactly two arguments: an array and a value whose
  type is exactly the array's element type. It appends the value and returns the
  array's new length as an `int` (Section 21.6).
- The array's identity is preserved, so aliases see the appended element.
- Passing a non-array first argument, a value of the wrong element type, or the
  wrong number of arguments is an error.
- Its return type is `int`, and it is not variadic.

**`argv`**

- `argv()` takes no arguments and returns the process argument vector as a
  `string[]`. Index 0 is the program name as the host reported it, followed by
  the program arguments in order. The program name is not necessarily an absolute
  path. No arguments beyond the program name adds no elements.
- Every call returns a fresh array. Mutating that array, including assigning to
  its elements, does not change the process arguments or the result of a later
  `argv()` call.
- Calling it with any argument is an error.
- Its return type is `string[]`, and it is not variadic.

**`has`**

- `has(map, key)` takes exactly two arguments: a map and a key of the map's key
  type. It returns `true` when the key is present and `false` otherwise
  (Section 24).
- Passing a non-map first argument, a key of the wrong type, or the wrong number
  of arguments is an error.
- Its return type is `bool`.

**`remove`**

- `remove(map, key)` takes exactly two arguments: a map and a key of the map's
  key type. It deletes the entry when the key is present and returns `true`; when
  the key is absent it changes nothing and returns `false` (Section 24.6).
- Passing a non-map first argument, a key of the wrong type, or the wrong number
  of arguments is an error.
- Its return type is `bool`.
- Iteration order is not specified, so removal does not promise a particular
  order for the remaining entries.

**`substring`**

- `substring(text, start, end)` takes a `string` and two `int` byte offsets and
  returns a `string` holding the bytes in `[start, end)` (Section 20.6).
- Passing a non-`string` first argument, a non-`int` offset, or the wrong number
  of arguments is an error.
- A range that does not satisfy `0 <= start <= end <= byte length` is a fatal
  runtime error.
- Its return type is `string`.

**`read_file`**

- `read_file(path)` takes exactly one `string` argument and returns a `string`
  holding the entire contents of the file at that path (Section 22.2).
- Calling it with the wrong number of arguments or a non-`string` argument is an
  error.
- A failed read is a fatal runtime error, not a recoverable result; see
  Section 22.2.

**`try_read_file`**

- The language provides a predeclared public union:

  ```percy
  union ReadFileResult {
      Ok { string text; }
      Failed { string message; }
  }
  ```

- `try_read_file(path)` takes exactly one `string` and returns a
  `ReadFileResult`. On success it returns `Ok` with the complete file contents;
  an empty file is `Ok { text = "" }`. On failure it returns `Failed` with the
  Go-compatible operating-system error text, without the loader's
  `cannot read source file: ` prefix. For example, a missing file is
  `Failed { message = "open /x.pcy: no such file or directory" }`.
- The type is visible from every module without an import. It is introduced
  implicitly when a module contains a syntactic `try_read_file` call. The name
  `ReadFileResult` is reserved: any user top-level declaration with that name is
  an error, whether or not the implicit type is introduced.
- `try_read_file` remains shadowable like the other built-ins; a user-defined
  function with that name takes precedence.
- Users may construct `ReadFileResult.Ok { text = ... }` and
  `ReadFileResult.Failed { message = ... }` directly; the type behaves as an
  ordinary union.
- `try_read_file` uses the same 256 MiB (`PCY_RT_MAX_FILE_SIZE`) limit as
  `read_file`. A larger file is a `Failed` result, not a fatal read. The same
  NUL-byte limitation as `read_file` applies.
- Calling it with the wrong number of arguments or a non-`string` argument is an
  error.
- Its return type is `ReadFileResult`, and it is not variadic.

**Predeclared result types and prelude injection**

- The language also provides the following predeclared public unions:

  ```percy
  union FileResult {
      Ok
      Failed { string message; }
  }

  union ListDirectoryResult {
      Ok { string[] entries; }
      Failed { string message; }
  }

  union RunResult {
      Ok { int status; }
      Failed { string message; }
  }

  union CurrentDirectoryResult {
      Ok { string path; }
      Failed { string message; }
  }

  union EnvResult {
      Set { string value; }
      Unset
  }

  union CapturedRunResult {
      Ok { int status; string stdout; string stderr; }
      Failed { string message; }
  }

  union FileInfoResult {
      Ok { bool is_file; bool is_directory; bool is_symlink; bool executable; int size; }
      Missing
      Failed { string message; }
  }

  union TempDirectoryResult {
      Ok { string path; }
      Failed { string message; }
  }
  ```

- `FileResult.Ok` carries no payload; it is written without braces, as
  `FileResult.Ok`. `FileResult.Failed { message = ... }`,
  `ListDirectoryResult.Ok { entries = ... }`, `ListDirectoryResult.Failed`,
  `RunResult.Ok { status = ... }`, `RunResult.Failed { message = ... }`,
  `CurrentDirectoryResult.Ok { path = ... }`,
  `CurrentDirectoryResult.Failed { message = ... }`,
  `EnvResult.Set { value = ... }`, `EnvResult.Unset`,
  `CapturedRunResult.Ok { ... }`, `CapturedRunResult.Failed { ... }`,
  `FileInfoResult.Ok { ... }`, `FileInfoResult.Missing`,
  `FileInfoResult.Failed { ... }`, `TempDirectoryResult.Ok { ... }`, and
  `TempDirectoryResult.Failed { ... }` are ordinary variant constructions.
- The nine predeclared union names `ReadFileResult`, `FileResult`,
  `ListDirectoryResult`, `RunResult`, `CurrentDirectoryResult`, `EnvResult`,
  `CapturedRunResult`, `FileInfoResult`, and `TempDirectoryResult` are reserved
  in **every** program: any user top-level declaration with one of those names
  is an error, whether or not the corresponding implicit type is introduced.
- The prelude built-ins use one synthetic prelude module, appended
  after every loaded module with `id = module count` and path `<prelude>`. The
  module contains only the result unions required by the program's syntactic
  calls, in the fixed order `ReadFileResult`, `FileResult`,
  `ListDirectoryResult`, `RunResult`, `CurrentDirectoryResult`, `EnvResult`,
  `CapturedRunResult`, `FileInfoResult`, `TempDirectoryResult`, with each
  union's fixed source text concatenated directly (each block ends with its
  closing brace and newline). A program using only `try_read_file` therefore
  gets exactly the existing `ReadFileResult` prelude and is otherwise unchanged.
- The trigger is syntactic for each built-in name, as it is for
  `try_read_file`: an identifier call named `try_write_file` (even if shadowed
  by a user function) introduces `FileResult` and its generated helper; the same
  applies to the other new built-ins, including `try_run`/`RunResult`,
  `try_current_directory`/`CurrentDirectoryResult`,
  `try_getenv`/`EnvResult`, `try_run_capture`/`CapturedRunResult`,
  `try_file_info`/`FileInfoResult`, and
  `try_create_temp_directory`/`TempDirectoryResult`. A program with no new
  built-in and no `try_read_file` gets no prelude module.
- The same prelude module also carries a non-static generated helper for each
  used built-in. Helpers build the result union with the generated constructors;
  the runtime only returns success/failure and a message or payload. A user
  function that shadows a built-in still causes its prelude helper to be
  emitted, just as in the existing `try_read_file` rule.

**`try_write_file`**

- `try_write_file(path, text)` takes exactly one `string` path and one `string`
  text. It creates the file if necessary or truncates it, writes the string's
  bytes as stored, and closes the file. It never appends and never creates
  parent directories. The creation mode is `0644`, subject to the process
  umask.
- It returns `FileResult`. Success is `FileResult.Ok`; every failure is
  `FileResult.Failed { message = ... }` and never terminates the program.
- A failure to open or create is `open <path>: <reason>`, matching Go's
  `os.WriteFile` text. A write failure is `write <path>: <reason>`; a short
  write is `write <path>: short write`. A close failure is
  `close <path>: <reason>`. Reasons are lower-case operating-system text, such
  as `no such file or directory`, `permission denied`, or `is a directory`.
  There is no loader prefix.
- Calling it with the wrong number of arguments or with arguments that are not
  two `string` values is an error. Its return type is `FileResult`, and it is
  not variadic.

**`try_write_bytes`**

- `try_write_bytes(path, data)` has the same create-or-truncate, `0644`,
  full-write, close, and `FileResult` rules as `try_write_file`, but writes the
  elements of a `byte[]` in order. NUL bytes and arbitrary non-UTF-8 bytes are
  valid file content.
- Its open, write, short-write, and close failure texts are the same
  `open`/`write`/`close <path>: <reason>` forms.
- Calling it with the wrong number of arguments or with a non-`string` path or
  non-`byte[]` data is an error. Its return type is `FileResult`, and it is not
  variadic.

**`try_create_directory`**

- `try_create_directory(path)` creates exactly one directory level with mode
  `0755`, subject to the process umask. It does **not** create missing parents
  and fails if the path already exists. It returns `FileResult`; success is
  `FileResult.Ok`.
- A failure is `FileResult.Failed { message = ... }` with
  `mkdir <path>: <reason>`, matching Go's `os.Mkdir` text (for example
  `mkdir /x: file exists` or `mkdir /x/y: no such file or directory`).
- Calling it with the wrong number of arguments or a non-`string` argument is an
  error. Its return type is `FileResult`, and it is not variadic.

**`try_remove`**

- `try_remove(path)` removes one regular file, one symbolic link (the link
  itself, not its target), or one empty directory. It is never recursive; a
  non-empty directory is a recoverable failure. It returns `FileResult`.
- A failure is `FileResult.Failed { message = ... }` with
  `remove <path>: <reason>`, matching Go's `os.Remove` text (for example
  `remove /x: no such file or directory` or
  `remove /x: directory not empty`).
- Calling it with the wrong number of arguments or a non-`string` argument is an
  error. Its return type is `FileResult`, and it is not variadic.

**`try_list_directory`**

- `try_list_directory(path)` reads one directory and returns
  `ListDirectoryResult`. Success is `ListDirectoryResult.Ok { entries = ... }`,
  where `entries` is a fresh `string[]` containing only entry names, with no
  path prefix, excluding `.` and `..`. The names are sorted bytewise ascending,
  so the result does not depend on filesystem order. An empty directory yields
  an empty array.
- A failure is `ListDirectoryResult.Failed { message = ... }`. A failure to open
  the directory is `open <path>: <reason>` (for example
  `open /x: not a directory` for a regular file); a failure while reading
  directory entries is `readdirent <path>: <reason>`. There is no loader prefix.
- Calling it with the wrong number of arguments or a non-`string` argument is an
  error. Its return type is `ListDirectoryResult`, and it is not variadic.

**`try_run`**

- `try_run(program, args)` takes exactly one `string` program path and one
  `string[]` argument array. It executes `program` **directly** with
  `execve`-style semantics. It does not invoke a shell, search `PATH`, perform
  word splitting, or add quoting. A `program` containing no slash is resolved
  relative to the current working directory, exactly as `execv` would; it is
  **not** looked up in `PATH`. `argv[0]` is `program` as given, and the elements
  of `args` become `argv[1]`, `argv[2]`, and so on in order. Empty-string
  arguments are passed intact. Percy strings cannot contain NUL, so no NUL
  validation is needed.
- The child inherits the environment, the current working directory, and file
  descriptors 0, 1, and 2. Before forking, the runtime flushes standard output
  and then standard error, so buffered Percy output precedes child output and
  is not duplicated into the child. There is no stdin redirection, output
  capture, environment control, or timeout; those are **deferred**.
- `RunResult` is the predeclared result union:

  ```percy
  union RunResult {
      Ok { int status; }
      Failed { string message; }
  }
  ```

- A child that runs and exits normally returns `RunResult.Ok { status = n }`,
  where `n` is its exit status in `0..255`. A child terminated by signal `s`
  returns `Ok { status = 128 + s }`. A stopped child is not reported; the
  runtime waits until it terminates. A nonzero child status is still `Ok`, never
  `Failed`.
- Failure to start the program (missing file, not executable, a directory, a
  resource limit, and so on) returns `RunResult.Failed { message = ... }` with
  `fork/exec <program>: <reason>`, using the same lower-case Go-compatible reason
  mapping as the file and directory built-ins. There is no loader prefix.
- Calling it with the wrong number of arguments, a non-`string` program, or a
  non-`string[]` argument array is an error. Its return type is `RunResult`, and
  it is not variadic.

**`try_run_capture`**

- `try_run_capture(program, args)` has exactly the execution semantics of
  `try_run`: it executes `program` directly with no shell or `PATH` search;
  `program` is `argv[0]`, `args` are `argv[1..]`, and the environment, working
  directory, and umask are inherited. The parent flushes stdout and stderr
  before forking. A normal exit yields `0..255`; a signal termination yields
  `128 + signal`; a nonzero exit is `Ok`, never `Failed`.
- The child's stdin is `/dev/null`. Its stdout and stderr are captured
  separately into fresh GC-managed strings. A failure to start is
  `Failed { message = "fork/exec <program>: <reason>" }`, using the same
  Go-compatible reason mapping as `try_run`.
- `CapturedRunResult` is the predeclared result union:

  ```percy
  union CapturedRunResult {
      Ok { int status; string stdout; string stderr; }
      Failed { string message; }
  }
  ```

- Each captured stream is capped at exactly 16 MiB (16,777,216 bytes). Exactly
  that many bytes is allowed. If either stream would exceed it, the runtime
  kills the child with `SIGKILL`, closes both pipes, reaps the child, and returns
  `Failed` with
  `run <program>: stdout exceeds the 16777216 byte limit` (or `stderr`).
- A NUL byte in either captured stream is a `Failed` result after the child has
  been reaped, with
  `run <program>: stdout contains a NUL byte at offset <n>` (or `stderr`),
  where `<n>` is the zero-based decimal offset of the first NUL. Bytes above
  `0x7F` and invalid UTF-8 are preserved as bytes. A `byte[]`-returning variant
  is **deferred**.
- Calling it with the wrong number of arguments, a non-`string` program, or a
  non-`string[]` argument array is an error. Its return type is
  `CapturedRunResult`, and it is not variadic.

**`try_file_info`**

- `try_file_info(path)` takes exactly one `string` and returns
  `FileInfoResult`:

  ```percy
  union FileInfoResult {
      Ok { bool is_file; bool is_directory; bool is_symlink; bool executable; int size; }
      Missing
      Failed { string message; }
  }
  ```

- `lstat` classifies the path itself. `ENOENT` or `ENOTDIR` is `Missing`; any
  other `lstat` failure is `Failed` with `lstat <path>: <reason>`.
- `is_symlink` reports whether the path itself is a symbolic link. If it is,
  `stat` follows it. A dangling target (`ENOENT`/`ENOTDIR` from `stat`) is
  `Ok { is_symlink = true, all other booleans false, size = 0 }`. Any other
  `stat` failure is `Failed` with `stat <path>: <reason>`.
- `is_file` and `is_directory` describe the followed target (or the non-link
  path): regular file and directory respectively. FIFOs, sockets, and devices
  give both false. `size` is the followed target's byte size when it is a
  regular file, otherwise 0.
- `executable` is true when `access(path, X_OK)` succeeds. The kernel uses the
  real UID/GID for this check. A directory with its search bit is executable.
  PATH-style program lookup must therefore require `is_file && executable`, not
  `executable` alone.
- Calling it with the wrong number of arguments or a non-`string` argument is an
  error. Its return type is `FileInfoResult`, and it is not variadic.

**`try_create_temp_directory`**

- `try_create_temp_directory(prefix)` takes exactly one `string` prefix and
  returns `TempDirectoryResult`:

  ```percy
  union TempDirectoryResult {
      Ok { string path; }
      Failed { string message; }
  }
  ```

- The base directory is `$TMPDIR` when it is set to a non-empty value, and
  `/tmp` otherwise. An empty `TMPDIR` is treated as unset. There is no silent
  fallback when a non-empty `TMPDIR` is not usable; the result is `Failed`.
- A relative `TMPDIR` is made absolute against the process's current directory
  using the same `getcwd` behavior as `try_current_directory`. The returned path
  is always absolute.
- The prefix must be non-empty, at most 64 bytes, and contain only ASCII
  letters, digits, `.`, `_`, and `-`. The prefix `..` is additionally rejected
  even though its bytes are allowed. An invalid prefix is
  `Failed { message = "invalid temporary directory prefix" }` before any
  filesystem access.
- The directory is created atomically by `mkdtemp(3)` with the template
  `<base>/<prefix>.XXXXXX`. The six replacement characters are the C library's
  random name characters; on the verified Linux/glibc host they are ASCII
  letters and digits. The creation mode is exactly `0700` regardless of the
  process umask: the runtime clears the umask only around the atomic
  `mkdtemp` call and restores it immediately. Thread-safe use is not required,
  and a post-creation `chmod` would race with another process.
- A failure to create is `Failed`. When `mkdtemp` reports `ENOENT` or
  `ENOTDIR`, the base is checked with `stat`; if that check also reports
  `ENOENT` or `ENOTDIR`, the message is `stat <base>: <reason>`, matching Go's
  `os.MkdirTemp`. Otherwise the message is `mkdir <base>/<prefix>.XXXXXX:
  <reason>`, using the same lower-case Go-compatible reason mapping as the other
  file built-ins. A missing base therefore reports
  `stat <base>: no such file or directory`; a regular-file or unwritable base
  reports `mkdir <base>/<prefix>.XXXXXX: <reason>`.
- The returned path is a fresh GC-managed string. The runtime registers no
  cleanup hook: the caller removes the directory with `try_remove` after
  emptying it.
- The built-in opens no file descriptor and installs no signal handler. Its
  runtime ABI is:

  ```c
  bool pcy_rt_try_create_temp_directory(const pcy_string *prefix,
                                        const pcy_string **path,
                                        const pcy_string **message);
  ```

- Calling it with the wrong number of arguments or a non-`string` argument is an
  error. Its return type is `TempDirectoryResult`, and it is not variadic.
- The future libc-free runtime must obtain the random suffix from
  `getrandom(2)` or `/dev/urandom` and create the directory with `mkdir(2)` in
  mode `0700` while no umask can reduce it, retrying on `EEXIST`.

**`try_current_directory`**

- `try_current_directory()` takes no arguments and returns the process's current
  working directory as an absolute path. It uses the kernel's `getcwd` result
  and does **not** consult `$PWD`. There is no `chdir` built-in. The runtime grows
  its buffer when `getcwd` reports `ERANGE`, so there is no `PATH_MAX`-sized
  limit.
- `CurrentDirectoryResult` is the predeclared result union:

  ```percy
  union CurrentDirectoryResult {
      Ok { string path; }
      Failed { string message; }
  }
  ```

- Success returns `CurrentDirectoryResult.Ok { path = ... }` with a fresh
  GC-managed absolute path. Failure is recoverable and returns
  `CurrentDirectoryResult.Failed { message = ... }` with
  `getwd: <reason>`, using the same lower-case Go-compatible reason mapping as
  the other recoverable built-ins. A removed current directory therefore fails
  with `getwd: no such file or directory`.
- Calling it with any argument is an error. Its return type is
  `CurrentDirectoryResult`, and it is not variadic.

**`try_getenv`**

- `try_getenv(name)` takes exactly one `string` and returns `EnvResult`:

  ```percy
  union EnvResult {
      Set { string value; }
      Unset
  }
  ```

- It reads the process environment. A variable set to the empty string returns
  `Set { value = "" }`; a variable that is not present returns `Unset`. An empty
  name, or a name containing `=`, returns `Unset`, matching `getenv` returning
  no match. The value is copied as the bytes stored by the OS, including bytes
  above `0x7F`, and is a fresh GC-managed string. NUL cannot occur because
  Percy strings cannot contain it.
- There is no setter: `setenv` is not provided, and `try_run` continues to
  inherit the environment unchanged. The future native runtime must read the
  environment from the process's initial stack (`envp`), because there is no
  libc `getenv` in that runtime.
- Calling it with the wrong number of arguments or a non-`string` argument is
  an error. Its return type is `EnvResult`, and it is not variadic.

**`int_from_byte`**

- `int_from_byte(value)` takes exactly one `byte` and returns the same numeric
  value as an `int` in `0..255`.
- Calling it with the wrong number of arguments or a non-`byte` argument is an
  error.
- Its return type is `int`.

**`byte_from_int`**

- `byte_from_int(value)` takes exactly one `int` and returns its low eight bits
  as a `byte`, `0..255`. It wraps and never fails.
- Calling it with the wrong number of arguments or a non-`int` argument is an
  error.
- Its return type is `byte`.

**`string_to_bytes`**

- `string_to_bytes(value)` takes exactly one `string` and returns a fresh
  `byte[]` containing the string's bytes, in stored order and without the NUL
  terminator.
- Calling it with the wrong number of arguments or a non-`string` argument is an
  error.
- Its return type is `byte[]`.

**`bytes_to_string`**

- `bytes_to_string(value)` takes exactly one `byte[]` and returns a fresh
  `string` containing the same bytes.
- A NUL byte anywhere in the array is a fatal runtime error with the message
  `byte array contains a NUL byte at index <i>`, where `<i>` is decimal.
- Calling it with the wrong number of arguments or a non-`byte[]` argument is an
  error.
- Its return type is `string`.

`byte[]` is an ordinary array type. It is created with `new byte[n]`, is
zero-filled, supports indexing and assignment with the existing bounds checks,
and may be used as a parameter type, return type, struct field, union payload,
and map value. Map keys remain `string`-only. String indexing and
`length(string)` remain as they are: indexing yields an `int` byte value, and
`length` yields the byte count.

### 18.9 Diagnostics

The checker reports a single `Error` containing:

- a **category**: undefined name, duplicate declaration, invalid operator, type
  mismatch, invalid assignment, bad call, invalid return, invalid type, or
  invalid expression;
- a one-based `line:column` position taken from the AST (the checker never
  re-lexes source); and
- a message naming the actual mismatch or unresolved name.

Diagnostics are deterministic for the same input. The checker does not panic on
malformed or incomplete syntax trees.

### 18.10 Provisional decisions recorded

1. `int` is signed 64-bit, `float` is IEEE 754 binary64, and `byte` is
   unsigned 8-bit.
2. Types match exactly; there are no implicit conversions and no casts.
3. `void` is only a function return type.
4. `-> void` is equivalent to no return type.
5. Struct equality is not supported; string `==`/`!=` compare contents.
6. Relational operators are numeric-only; equality is defined for primitives
   and enums and is not supported for structs, arrays, or unions.
7. A variable initializer is optional, and reading an uninitialized variable is
   not diagnosed.
8. Visibility modifiers are accepted on top-level `fn` and `struct`; the default
   is private (module-local) and `public` exports a declaration (Section 22).
9. Return-path analysis is conservative: loops never definitely return, and
   unreachable code is not diagnosed.
10. Struct literals must initialize every field.
11. Checker errors are fail-fast: only the first error is reported.
12. There is no implicit `main`; the entry point is validated at build time and
    must be in the root module (Sections 19 and 22).
13. Maps are reference types whose only creator is assignment to a new key; a
    missing-key lookup is fatal (Section 24).

---

## 19. Compilation model (provisional)

This section records how Percy programs are compiled to native executables. It
is **provisional**: the representation choices are the first working backend and
are expected to evolve.

### 19.1 C type mapping

| Percy | C |
| --- | --- |
| `int` | `int64_t` (signed 64-bit) |
| `float` | `double` (IEEE 754 binary64) |
| `bool` | `bool` (`<stdbool.h>`) |
| `byte` | `uint8_t` (unsigned 8-bit) |
| `string` | `const pcy_string *` (an immutable, length-carrying byte string) |
| `void` | `void` (function return position only) |
| struct type `S` | `pcy_s_S *` (a GC-managed object reference) |
| enum type `E` | `pcy_e_E` (a typedef for `int64_t`) |
| union type `U` | `pcy_s_U *` (a GC-managed object reference) |
| map type `map[string]V` | `pcy_map *` (a GC-managed hash table) |
| array type `T[]` | `pcy_array *` (a GC-managed dynamic array) |

Generated code includes `<stdint.h>` and `<stdbool.h>` through the runtime
header, so no C integer-width assumption is made and no undefined behavior is
relied upon. Integer arithmetic is emitted through the runtime's
`pcy_rt_i64_*` helpers, which use unsigned bit patterns and explicit division
checks; generated C never evaluates signed overflow, division by zero, or a
signed shift with an out-of-range count. `&`, `|`, `^`, and `~` may use direct C
operators; `<<` and `>>` use `pcy_rt_i64_shl` and `pcy_rt_i64_shr`.

### 19.2 Struct representation and reference semantics

A struct value is a **reference to a heap object**, not an inline copy:

- Evaluating a struct literal allocates a fresh object with the garbage
  collector and initializes its fields. The collector zeroes the memory, so the
  object is safely initialized before fields are written.
- Assigning one struct variable to another copies the reference. Both names then
  refer to the same object, and mutating a field through either name is visible
  through the other.
- Nested struct fields are references, so a field access chain such as
  `line.start.x` reads the object reached through the outer references.
- Passing a struct as a function argument, and returning a struct from a
  function, pass and return the reference. A function that mutates a struct
  parameter mutates the caller's object.
- Struct fields are mutable; a field reached through an l-value is assignable,
  including fields at any nesting depth.

Because values are references, two struct expressions are never structurally
equal; struct equality is a checker error (Section 18.3). Whether Percy should
instead offer value semantics, an explicit reference type, or copy-on-assignment
is **deferred**.

### 19.3 Runtime and garbage collection

- The runtime is written in C and has no dependency on the compiler's
  implementation language.
- `pcy_rt_init` initializes the Boehm–Demers–Weiser conservative collector. The
  generated C entry point calls it before any allocation, then calls
  `pcy_rt_set_args(argc, argv)` before the Percy `main` runs.
- `pcy_rt_alloc` allocates a zero-initialized, pointer-scanned object with the
  collector. Struct allocation and constructed strings go through it. The
  collector reclaims objects automatically; Percy code never frees memory by
  hand.
- `pcy_string` is the runtime's string object: it stores a byte length and a
  pointer to the bytes, which are still NUL-terminated (Section 20.1). A
  constructed string is one GC-managed object holding its header and its bytes
  together; a literal is a `static const pcy_string` whose bytes are static.
- The runtime also provides `pcy_rt_string_equal`, `pcy_rt_string_concat`,
  `pcy_rt_string_append`, `pcy_rt_string_length`, `pcy_rt_string_at`,
  `pcy_rt_substring`, `pcy_rt_array_new`, `pcy_rt_array_at`,
  `pcy_rt_array_literal`, `pcy_rt_array_slice`,
  `pcy_rt_array_length`, `pcy_rt_array_push`, `pcy_rt_set_args`,
  `pcy_rt_argv`, `pcy_rt_map_new`,
  `pcy_rt_map_set`, `pcy_rt_map_at`, `pcy_rt_map_has`, `pcy_rt_map_remove`,
  `pcy_rt_map_keys`, `pcy_rt_map_length`,
  `pcy_rt_read_file`, `pcy_rt_try_read_file`, `pcy_rt_try_write_file`,
  `pcy_rt_try_write_bytes`, `pcy_rt_try_create_directory`,
  `pcy_rt_try_remove`, `pcy_rt_try_list_directory`, `pcy_rt_try_run`,
  `pcy_rt_try_current_directory`, `pcy_rt_try_getenv`,
  `pcy_rt_try_run_capture`, `pcy_rt_try_file_info`,
  `pcy_rt_try_create_temp_directory`, `pcy_rt_exit`, the
  `pcy_rt_i64_*` integer helpers, `pcy_rt_string_to_bytes`,
  `pcy_rt_bytes_to_string`, and the built-in print and eprint helpers.
- Strings are pointer-carrying objects, so structs may still contain pointers
  (to strings and to nested structs) and must be scanned; the runtime therefore
  uses the scanning allocator (`GC_MALLOC`), not the atomic one. Array element
  buffers and map key, hash, and value buffers use the same scanning allocator,
  so arrays and maps of strings, structs, unions, and nested collections are
  handled correctly, and a string stored in any of them keeps its bytes alive
  for as long as it is reachable.
- Exceptions and finalizers are **not** implemented.

### 19.4 Built-in `print` behavior

`print` is expanded by the code generator into calls to typed runtime helpers.
Each argument is written with the helper for its type; arguments are separated
by a single space; the call ends with a newline (Section 13). Printed strings
are written with `fputs`, never as a `printf` format string, so a string value
cannot be interpreted as a format specifier.

Rendering is provisional: `int` uses `%lld` of the 64-bit value; `float` uses
`%g` (six significant digits by default); `bool` prints `true` or `false`;
`string` prints its bytes. The `float` and `bool` renderings are not exercised
by the current fixtures and may change.

### 19.5 Entry-point contract

To build an executable, a program must define:

```text
fn main() {
    // ...
}
```

or the equivalent `fn main() -> void`. The entry point:

- must be named `main`;
- must take no parameters; and
- must return no value.

A missing or invalid entry point is rejected at build time with a diagnostic;
the compiler never invents a `main`. The generated C entry point is the C
function `main`, which calls the runtime initializer, saves its `argc`/`argv` for
`argv()` (Section 18.8), and then calls the compiled Percy `main` function. The
two never collide because Percy functions are emitted with a reserved prefix.

### 19.6 Native build pipeline and command line

`purr build <file.pcy> [-o <output>]` runs the whole pipeline and writes a
native executable. Without `-o`, the executable is written to the current
directory as the source file's base name without the `.pcy` extension. The
command never reports success unless the executable was produced.

`purr run <file.pcy>` compiles through the same pipeline into a temporary
location, executes the program, forwards its standard output and standard error,
and removes the temporary artifacts. It returns the program's exit status.

Toolchain discovery:

- A compiler set through the `CC` environment variable is used, before
  `cc`/`gcc`/`clang` are searched for on `PATH`.
- Boehm GC flags are taken from `pkg-config bdw-gc` when available, and
  otherwise link against `-lgc` using the system include path.
- Missing compilers, headers, or libraries are reported as actionable errors.
  The compiler does not install packages or run privileged commands, and never
  falls back to a non-GC implementation.

The compiler invokes subprocesses with argument arrays, never through a shell,
so paths containing spaces or shell metacharacters are safe. The initial backend
targets the host platform; cross-compilation and Windows are **not** supported.

### 19.7 Generated code conventions

- Generated C is deterministic for a given program: declarations are emitted in
  source order and generated names follow a fixed scheme.
- Percy identifiers are never copied verbatim into C. Functions, variables,
  struct types, struct fields, and constructors are emitted with reserved
  prefixes (`pcy_fn_`, `pcy_var_`, `pcy_s_`, `pcy_f_`, `pcy_new_`), so C
  keywords and generated helper names cannot collide, and shadowing maps onto C
  block scoping.
- Struct declarations are forward-declared, and function prototypes are emitted
  before bodies, so functions and structs may refer to declarations that appear
  later in the source, including recursion and mutual recursion.
- String literals are decoded and then re-encoded for C: quotes, backslashes,
  control characters, question marks, and non-ASCII bytes are escaped
  explicitly. Source text is never inserted into a C string literal unchanged.
- Code generation returns an error, rather than panicking, when the syntax tree
  is inconsistent with the checked result.

### 19.8 The compiler-reserved `<runtime>` module

- `<runtime>` is a compiler-reserved synthetic module, separate from
  `<prelude>`. It is never loadable from disk, cannot be imported by user code,
  and is never injected by `purr build` or `purr run`. An explicit Go/Percy
  harness hook supplies its source text; the production CLI cannot reach that
  hook.
- The hook parses the supplied source with the ordinary lexer and parser and
  appends it after every loaded module and after `<prelude>` if that module
  exists. Its path is `<runtime>` and its id is the current module count. A
  program using both synthetic modules therefore has loaded modules, then
  `<prelude>`, then `<runtime>`; a program using neither has no synthetic
  module.
- **Reserved runtime helper paths.** The checker also permits the intrinsics in
  two ordinary files, `runtime/pcy/memory.pcy` and `runtime/pcy/io.pcy`. They
  are loaded through a normal `import` from the compiler's own source, never
  injected into a user program, so a program that does not import them never
  sees them. The match is on the canonical path suffix, and the two file names
  are reserved: another file with either name and an intrinsic call is checked
  as a runtime helper, so the names are part of the compiler's boundary.
  `runtime/pcy/io.pcy` exposes `runtime_write_executable(path, data)` (mode `0755`) and
  `runtime_write_bytes(path, data)` (mode `0644`), both implemented over the `syscall`
  intrinsic; `purr`'s native build path uses `runtime_write_executable` to create its
  ELF. Both helpers return `0` on success or a negative errno.
- Intrinsic names resolve only while checking `<runtime>`. In every other
  module they are ordinary names: an undeclared intrinsic call is the ordinary
  undefined-function error, a user may declare a function with that name, and
  no intrinsic name is reserved. The intrinsic names are:

  ```text
  raw_load8(int address) -> byte
  raw_store8(int address, byte value)
  raw_load64(int address) -> int
  raw_store64(int address, int value)
  raw_copy(int destination, int source, int count)
  raw_zero(int address, int count)
  address_of(byte[] data) -> int
  address_of(string value) -> int
  syscall(int number, int a, int b, int c, int d, int e, int f) -> int
  ```

  `address_of` is the one overloaded intrinsic; its argument type selects the
  byte-array or string data pointer. `raw_alloc` and `stack_bounds` are
  **deferred** to the GC phase.
- Raw memory operations are trusted code. They do not validate addresses and
  cannot uphold the language's no-undefined-behavior guarantee; that guarantee
  applies to every module reachable from user source, where the intrinsics are
  unreachable. A negative size passed to `raw_copy` or `raw_zero` is a fatal
  runtime error with `negative size <n>`.
- Generated C lowers raw loads/stores with `memcpy` on an `unsigned char *`
  cast of the address, raw copy/zero with `memmove`/`memset`, `address_of` to a
  data-pointer cast to `int64_t`, and `syscall` to the C library `syscall()`
  with `long` casts. The helpers are static inline `pcy_rt_raw_*` and
  `pcy_rt_syscall` in the MIT runtime header.
- The runtime module source lives under `runtime/pcy/` with the MIT notice. Its
  public functions live in that module under the ordinary public/private rules.

### 19.9 Limitations and provisional decisions

1. Struct values are GC-managed references with pointer-copy assignment.
2. `int` is `int64_t` and `float` is `double`.
3. Strings are immutable NUL-terminated byte sequences. `+` and `+=`
   concatenate, `==`/`!=` compare content, and byte length, byte indexing, and
   byte ranges are implemented (Section 20); embedded NUL bytes are unsupported,
   and there are no string/number conversions or code-point operations.
4. The runtime provides GC initialization, struct allocation, string
   concatenation/append/equality/length/indexing/ranges, dynamic arrays, maps,
   the process argument vector, print and eprint helpers, and process exit.
5. The entry point must be a zero-parameter, void-returning `main`; the generated
   C entry point captures `argc`/`argv` for `argv()` before calling it.
6. Default `build` output is the source base name in the current directory.
7. Only the host platform is supported; there is no cross-compilation.
8. Code generation targets C; there is no LLVM or native object-code backend.
9. `float` prints with `%g` and `bool` prints as `true`/`false`.
10. Optimization is left to the system C compiler; the compiler passes no
    optimization level of its own.
11. Self-hosting is not complete, and a complete standard library is not
    implemented; twenty-eight modules exist (Sections 20.9-20.32). A Go-free
    bootstrap and the rest of the ecosystem remain on the roadmap recorded in
    AGENTS.md.
12. Arrays are GC-managed references with pointer-copy assignment; elements are
    zero-initialized; access is bounds-checked at runtime (Section 21).
13. A program may span several modules; a file is a module, imports resolve by
    relative path, and default visibility is private (Section 22).
14. File reading is `read_file` (fatal on failure) or `try_read_file`
    (recoverable `ReadFileResult`); both use the same 256 MiB limit
    (Sections 18.8 and 22.2).
15. Enums are value types compared by case; unions are GC-managed references
    inspected only with an exhaustive `match` (Section 23).
16. Maps are GC-managed references with string keys, an inline value, and a
    fatal missing-key lookup (Section 24).
17. String length and indexing are byte-oriented, `text[i]` yields an `int`
    byte, and `substring` yields a byte range (Section 20.6).

### 19.10 The native backend's runtime ABI (provisional)

The native backend (AGENTS.md roadmap item 4, design in
`proposals/zero-dependency-toolchain.md`, record in Section 30) compiles the
same language to a static x86-64 ELF executable with no C compiler, no libc,
and no linker. Its memory ABI so far is this, recorded here because both the
compiler and the native runtime must agree on it, and both may refine it
before the native fixpoint as later rungs land:

- **Object header ABI.** Every data object — the string literals, and the
  GC-managed blocks the collector will own later — begins with one 8-byte
  header word holding the object's whole size in bytes, including the
  header, rounded up to eight; the three low bits are reserved for the
  collector and stay zero in this slice. A string object is the header word,
  an 8-byte byte length, an 8-byte pointer to the payload, and the bytes,
  the whole object aligned to eight. There is no NUL terminator behind the
  payload: the length rules.
- **Static mutable data.** The data section is one file-backed writable
  segment. The backend's own instruction forms read and write 8 bytes at a
  raw offset inside a data object's whole mapped size; the language still
  has no globals (Section 19.9), so mutable static data is backend-owned —
  today the allocator's cursor and limit.
- **Allocator.** Every lowered program receives the collector: one anonymous
  `mmap` of 256 MiB for the heap, mapped once, lazily, through a raw
  syscall on first allocation (with a one-byte-per-word mark ledger beside
  it), a first-fit search over the sweep-built free list, a bump
  allocation against the untouched cursor, and one conservative
  mark-sweep collection between the two (Sections 30.7 and 30.8). Objects
  are 8-aligned, preceded by the size-only header word. Exhaustion after
  the collection, a negative size, or a wrapped cursor is a fatal runtime
  error with the C runtime's `pcy_rt_fail` spelling — `purr: out of
  memory` to standard error and exit status 1 — and a failed mapping fails
  the same way. The mark-sweep collection reuses the same header ABI on
  every block; the collector's shape can still refine before the native
  fixpoint as later rungs land. No source construct allocates anything but
  strings yet.
- **Native print helpers.** `print` on the lowered argument kinds writes
  exactly the C runtime's bytes (Section 19.4): decimal text for `int`
  including the minus sign and INT64_MIN, `true`/`false` for `bool`, the
  payload bytes for `string`, and one trailing newline each; the native
  helpers rebuild their argument's rendering as one or a few `write(2)`
  calls whose bytes equal the C pipeline's output.

The C pipeline's behavior remains the oracle for every observable byte these
ABIs touch.

---

## 20. Strings (provisional)

This section records the implemented string semantics. It is **provisional**:
the representation is the first working model and may evolve.

### 20.1 Representation

- A `string` is an immutable, length-carrying sequence of bytes. The C
  representation is `const pcy_string *` (Section 19.1): the runtime's
  `pcy_string` stores the number of bytes and a pointer to the bytes, which are
  NUL-terminated as well so that they remain usable with C library functions.
  Storing the length makes `length` and indexing constant-time (Section 20.6).
- A string literal denotes a string backed by static storage: the code generator
  emits one `static const pcy_string` per distinct literal, with the byte length
  it computed from the decoded text and the bytes as a static C string. The lexer
  supports the escapes `\n`, `\t`, `\"`, and `\\` (Section 6.3); the code
  generator decodes them and re-encodes the bytes safely for C.
- A string produced by concatenation or by `substring` is a freshly allocated,
  exactly-sized, GC-managed `pcy_string` whose header and bytes are one object.
  It remains valid as long as Percy code can reach it, and it is never freed by
  hand. Copying the pointer copies the string value, and because strings are
  immutable the copies never diverge.
- Strings are byte sequences, not necessarily valid text; concatenation and
  equality are byte operations.
- **Embedded NUL bytes are not supported.** Because the bytes are
  NUL-terminated, a string cannot contain a NUL byte in the middle. Percy
  provides no way to create one: there is no `\0` escape, and concatenation of
  NUL-free strings is NUL-free. This is a limitation of the representation, not
  a hidden behavior.

### 20.2 Concatenation

- `left + right` concatenates two `string` values and produces a new `string`.
- Both operands must be `string`. A `string` operand mixed with an `int`,
  `float`, `bool`, or struct is a type error; there are no implicit conversions
  (there is no automatic conversion of other values to text).
- Concatenation is left-associative, so `a + b + c` groups as `(a + b) + c`.
- `target += value` appends `value` to `target` when both are `string`. It
  requires `target` to be a mutable l-value, exactly like other compound
  assignments.
- Concatenating with an empty string (`""`) yields a string equal to the other
  operand. Concatenating two empty strings yields an empty string.
- Repeated concatenation copies each intermediate result, so a long chain costs
  more than a builder would. A builder or join operation is **deferred**;
  correctness is prioritized over this optimization.

### 20.3 Equality

- `==` and `!=` compare two `string` values **by content**, never by address.
  Two distinct strings with the same bytes are equal.
- Equality requires both operands to be `string`; mixing types is a type error.
- Ordering comparisons (`<`, `<=`, `>`, `>=`) are numeric-only and are not
  defined for `string`.

### 20.4 Print behavior

`print` writes a string as its bytes (Section 19.4). Printing an empty string
produces an empty field; printing a string containing `\n` produces multiple
output lines.

### 20.5 Type rules summary

| Expression | Operand types | Result |
| --- | --- | --- |
| `a + b` | `string`, `string` | `string` (concatenation) |
| `a += b` | `string` target, `string` | `string` |
| `a == b`, `a != b` | `string`, `string` | `bool` (content comparison) |
| `length(a)` | `string` | `int` (byte count) |
| `a[i]` | `string`, `int` | `int` (byte value 0..255) |
| `substring(a, start, end)` | `string`, `int`, `int` | `string` |

### 20.6 Byte length, indexing, and ranges

String access is **byte-oriented, never code-point-oriented**. This is
consistent with the rest of the string design: concatenation, equality, and the
NUL-terminated representation all operate on bytes, so length and indexing do
too. No operation mixes bytes and code points.

- `length(text)` returns the number of **bytes**, excluding the terminator. An
  empty string has length 0. For example, `"é"` has length 2 because the
  character is encoded as two UTF-8 bytes.
- `text[index]` returns the **byte value** at `index` as an `int` in 0..255. A
  byte is a number, not a one-character string, so it is classified with integer
  comparisons (`byte >= 97 && byte <= 122` is a lowercase ASCII letter). A
  multi-byte UTF-8 character occupies several indices.
- Indexing is bounds-checked. A negative index, or an index at or beyond the
  byte length, is a **fatal runtime error**; it is never an out-of-bounds read
  and never a fabricated value.
- String indexing is **read-only**: strings are immutable, and assigning to
  `text[index]` is a checker error.
- `substring(text, start, end)` returns a new string holding the bytes in
  `[start, end)` — `start` inclusive, `end` exclusive. The range must satisfy
  `0 <= start <= end <= byte length`; any other range is a fatal runtime error.
  `substring(text, i, i)` is the empty string, and `substring(text, i, i + 1)`
  is the byte at `i` as a one-byte string.
- `length` and indexing are constant-time, because the length is stored with
  the bytes; they do not scan the string. `substring` and concatenation copy the
  bytes they produce, so they are linear in the size of their result, and they
  allocate one object per result.

### 20.7 Deferred string operations

The following are **not** implemented as language operations and must not be
assumed. Several are now provided by the standard library (Section 20.9), but
none of them is a built-in, an operator, or new syntax.

- Ordering comparisons and string ordering (so range checks over strings must be
  written as explicit byte comparisons).
- Interpolation, raw strings, and multiline strings.
- Mutable strings and in-place mutation.
- **Code-point (Unicode) operations**: there is no way to decode a UTF-8
  sequence into a code point, and no character type. Non-ASCII text is handled
  as bytes.

### 20.8 Provisional decisions recorded

1. Strings keep the single NUL-terminated `const char *` representation; no
   separate string type or struct wrapper was introduced.
2. Concatenation allocates a fresh GC buffer of exactly `len(left) + len(right)
   + 1` bytes; empty operands are handled by the same path.
3. `+` and `+=` are concatenation for two strings; `-=` and the other arithmetic
   operators remain numeric-only.
4. Equality is content-based, as it already was.
5. Embedded NUL bytes are unsupported and cannot be created.
6. No implicit conversion from other types to `string` was added.
7. Length, indexing, and substrings are **byte-oriented**; no code-point
   operation exists, and none is implied.
8. `text[index]` yields an `int` byte value, which makes byte classification use
   the existing integer comparisons without new syntax.
9. Indexing is read-only, and both indexing and `substring` fail deterministically
   when out of range.
10. `int`-to-`string` and `string`-to-`int` conversion are **library functions**
    in `std/string.pcy`, not built-ins or operators (Section 20.9).

### 20.9 Standard library: `std/string.pcy`

The first standard-library module is `std/string.pcy`, written in Percy over the
existing built-ins. Its functions are ordinary `public` declarations, so they
join the program's shared public namespace and are called without qualification
after `import "std/string.pcy";`. They are MIT-licensed and compiled into the
user program like any other module.

Every operation is byte-oriented, consistent with Section 20.6. A "character"
test is an ASCII byte test; multi-byte UTF-8 text is processed byte by byte.

| Function | Result |
| --- | --- |
| `starts_with(text, prefix)` | `bool`; an empty prefix matches every string |
| `ends_with(text, suffix)` | `bool`; an empty suffix matches every string |
| `index_of(text, needle)` | first byte index, or `-1`; an empty needle returns 0 |
| `contains(text, needle)` | `bool`; an empty needle is contained |
| `split(text, separator)` | `string[]`; adjacent separators produce empty parts; splitting the empty string yields one empty part; an empty separator splits into one part per byte, so the empty string yields an empty array |
| `join(parts, separator)` | `string`; an empty array yields the empty string |
| `replace(text, old, replacement)` | `string`; replaces non-overlapping occurrences; an empty `old` leaves the text unchanged |
| `trim(text)` | `string`; removes leading and trailing ASCII whitespace (bytes 9 through 13 and 32) |
| `to_upper(text)` | `string`; maps ASCII `a`..`z`, leaving other bytes unchanged |
| `to_lower(text)` | `string`; maps ASCII `A`..`Z`, leaving other bytes unchanged |
| `repeat(text, count)` | `string`; a count of zero or less yields the empty string |
| `int_to_string(value)` | decimal `string`, including the minus sign and the most negative 64-bit value |
| `string_to_int(text)` | `int`; accepts an optional leading `+` or `-` and one or more decimal digits |

`string_to_int` is strict. Empty input, a sign without digits, any other byte,
and a value outside the signed 64-bit range are **fatal runtime errors**: the
program writes `purr: invalid integer: "<text>"` to standard error and exits
with status 1. A recoverable variant belongs with the result-union conventions
of Section 22.2 and is deferred.

The library's helpers are private to its module and do not enter the public
namespace. Adding a standard module follows the loader rule in Section 22.4 and
does not change the language's built-in set.

### 20.10 Standard library: `std/net.pcy`

`std/net.pcy` implements minimal IPv4 TCP client sockets in Percy over the
compiler-reserved `syscall` intrinsic. Only the copies of `std/net.pcy` and
`std/clock.pcy` loaded from the configured standard-library root are trusted to
use the raw surface; an ordinary user module still cannot call `syscall`,
`address_of`, or the raw memory intrinsics.

- `tcp_connect(host, port) -> NetConnectResult` accepts a dotted IPv4 literal, a
  host name resolved through DNS A records, or `localhost`, and a port in
  `1..65535`. It returns `Ok { socket }` with a descriptor the caller must close,
  or `Failed { message }` with the Go-style operating-system text
  (`connection refused`, `network is unreachable`, and so on).
- `resolve_a(host) -> ResolveResult` queries the configured resolver over UDP
  and returns the first A record as dotted text. `PERCY_DNS_SERVER` selects
  `ip` or `ip:port`; otherwise the first `nameserver` in `/etc/resolv.conf` is
  used with port 53. `PERCY_DNS_TIMEOUT_MS` bounds the wait for a reply,
  defaulting to 2000. The query handles DNS name compression and CNAME chains
  by scanning for an A record; AAAA/MX and other record types are not queried.
- `tcp_send(socket, data)` writes all bytes, retrying short writes, and returns
  the byte count. `tcp_receive(socket, limit)` reads up to `limit` bytes; an
  empty string means the peer closed the connection.
- `tcp_send_deadline(socket, data, deadline)` and
  `tcp_receive_deadline(socket, limit, deadline)` take an absolute
  `net_now_millis()` deadline; `-1` waits indefinitely. A poll timeout returns
  `write timed out` or `read timed out`. Writes and reads wait for readiness
  with `poll` and recompute the remaining time on every loop, so one deadline
  bounds the whole operation.
- `net_now_millis()` reads `CLOCK_MONOTONIC` through the trusted syscall
  surface and returns milliseconds, or `-1` when the clock is unavailable.
- `tcp_close(socket) -> int` closes the descriptor and returns 0 or a negative
  errno.

The raw syscall wrapper now returns a negative errno on both the C and native
backends, so these messages agree across pipelines. `tcp_connect` remains a
blocking connect, so its upper bound is the operating system's; IPv6, UDP as a
public API, TLS, server sockets, and non-Linux hosts are **deferred**. The
module is Linux x86-64 only, matching the native backend.

### 20.11 Standard library: `std/http.pcy`

`std/http.pcy` provides a minimal HTTP/1.1 client:

- `http_request(method, url, extra_headers, body) -> HttpResponse` where a
  success is `Ok { int status; string body; }`. It supports `http://` URLs with
  an IPv4 literal, a DNS-resolved host name, or `localhost`, an optional port
  (default 80), and a path. The request uses `Connection: close` and sends any
  extra header lines verbatim; `body` is sent with a computed `Content-Length`.
  The response is read to EOF or a 16 MiB cap.
- `http_get(url)` is `http_request("GET", url, "", "")`.

`Content-Length` bounds the body when present. A `Transfer-Encoding: chunked`
response is decoded, including chunk extensions and the zero-size terminator;
a malformed chunked body is a `Failed` result. A non-2xx status is still a
successful `Ok` carrying that status, so the caller can inspect the body.

`PERCY_HTTP_TIMEOUT_MS` bounds the request after the connection is established,
covering both the write and every response read, and defaults to 30000. Zero
disables the deadline. The deadline is computed once from `net_now_millis()`
and shared by `tcp_send_deadline` and `tcp_receive_deadline`, so a stalled peer
cannot hang the client indefinitely. A DNS lookup is bounded separately by
`PERCY_DNS_TIMEOUT_MS`.

HTTPS, redirects, request streaming, keep-alive, and a connect deadline are
**deferred**. This client exists to unblock the network seed update and the
registry transport; it is not a general web client.

### 20.12 Standard library: `std/sha256.pcy` and `std/crypto.pcy`

`std/sha256.pcy` exposes `sha256_bytes(data: byte[]) -> byte[]` for the 32-byte
digest and `sha256_hex(text: string) -> string` for 64 lowercase hex digits.
The digest is returned as `byte[]` because a digest can contain NUL bytes,
which Percy strings cannot represent.

`std/crypto.pcy` provides the first TLS prerequisites:

- `hmac_sha256(key, message: byte[]) -> byte[]` implements HMAC-SHA256, hashing
  keys longer than the 64-byte block first.
- `hmac_sha256_hex(key, message: string) -> string` is the text convenience.
- `hkdf_sha256(ikm, salt, info: byte[], size: int) -> byte[]` implements RFC
  5869 extract-and-expand, treating an empty salt as 32 zero bytes. A size of
  zero, a negative size, or a size above 255*32 yields an empty array.
- `hkdf_sha256_hex(...)` is the text convenience.
- `constant_time_equal(left, right: byte[]) -> bool` compares without an early
  exit.
- `crypto_hex(data) -> string` and `crypto_from_hex(text) -> byte[]` encode and
  decode lowercase/uppercase hex; invalid or odd-length input decodes to an
  empty array.
- `chacha20_xor(key, nonce, counter, input: byte[]) -> byte[]` applies the
  RFC 8439 ChaCha20 keystream.
- `poly1305(key, message: byte[]) -> byte[]` computes the one-time
  authenticator over a 32-byte key.
- `chacha20_poly1305_encrypt(key, nonce, aad, plaintext: byte[]) -> AeadResult`
  returns `Ok { data }` with ciphertext followed by the 16-byte tag, or
  `Failed { message }`.
- `chacha20_poly1305_decrypt(key, nonce, aad, ciphertext: byte[]) -> AeadResult`
  expects the tag at the end, authenticates in constant time, and returns
  `Ok { data }` or `Failed { message = "authentication tag mismatch" }`. A key
  that is not 32 bytes or a nonce that is not 12 bytes is
  `invalid key length` / `invalid nonce length`; fewer than 16 ciphertext bytes
  is `ciphertext is too short`.

The AEAD MAC input follows RFC 8439 exactly: `AAD || pad16(AAD) ||
ciphertext || pad16(ciphertext) || le64(len(AAD)) || le64(len(ciphertext))`.
The length fields are **byte** counts, not bit counts. The implementation is
branch-free with respect to key, nonce, and message bytes; all selection uses
arithmetic masks.

The differential test covers RFC 4231 HMAC vectors, RFC 5869 HKDF vectors
(including an 82-byte output spanning three blocks), RFC 8439's AEAD vector
(checked against a hard-coded ciphertext and tag), random keys, nonces, AAD,
and plaintext sizes from zero through 1024 bytes, round trips, tampered tags,
and every error path through both pipelines. The AEAD is written in Percy and
is not yet optimized: a 1 MiB encrypt-plus-decrypt round trip takes roughly
1.5 seconds under the current native and C pipelines, which is adequate for
small registry and seed records but is a performance target after independence.
The TLS handshake and record layer remain **deferred**; they build on this
module, SHA-256, HKDF, and the certificate module in Section 20.13.

### 20.13 Standard library: `std/bigint.pcy` and `std/x509.pcy`

`std/bigint.pcy` implements unsigned big integers as little-endian arrays of
24-bit limbs and provides `big_from_bytes`, `big_to_bytes`, `big_compare`,
`big_is_less`, `big_is_zero`, and `big_modexp_bytes`, which computes
`base^exponent mod modulus` through Montgomery multiplication. The modulus
must be odd; a base at least as large as the modulus, an empty exponent, or a
zero modulus returns an empty array. A differential test compares it with
Go's `math/big` for moduli from one through 256 bytes, exponents including
65537, and zero/one edge cases through both pipelines.

`std/x509.pcy` parses a DER certificate into `Certificate`:

- `der`, `tbs` (the exact TBS bytes), `signature`, `signature_algorithm` (a
  dotted OID), and the raw `signature_parameters`.
- `public_key_algorithm` and `public_key` (the subjectPublicKeyInfo algorithm
  OID and BIT STRING payload).
- `subject` and `issuer` (the exact Name DER), `serial` (INTEGER bytes with
  sign padding removed), and `not_before`/`not_after` (the raw UTCTime or
  GeneralizedTime text).
- `is_ca` from basicConstraints and `dns_names` from subjectAltName dNSName
  entries.

`x509_parse(der) -> CertificateResult` rejects truncated or non-certificate
DER with `not a DER certificate` and reports specific field errors.
`x509_verify(certificate, issuer) -> VerifyResult` checks the certificate's
signature with the issuer's public key:

- `sha256WithRSAEncryption` (1.2.840.113549.1.1.11) verifies RSA PKCS#1 v1.5
  over SHA-256.
- `RSASSA-PSS` (1.2.840.113549.1.1.10) verifies PSS with SHA-256,
  MGF1-SHA256, and a 32-byte salt; both implicit `[2]` and explicit `[2]`
  saltLength encodings are accepted. Other PSS parameters report
  `unsupported RSASSA-PSS parameters`.
- `ecdsa-with-SHA256` (1.2.840.10045.4.3.2) verifies ECDSA over NIST P-256
  (secp256r1) when the issuer's key is an uncompressed P-256 point. The curve
  OID from subjectPublicKeyInfo is checked; other curves report
  `unsupported elliptic curve <oid>`, and other ECDSA hash algorithms report
  `unsupported signature algorithm <oid>`. Verification follows SEC 1 with
  Montgomery field arithmetic and Jacobian coordinates, validates the public
  point is on the curve, and rejects r or s outside `1..n-1`.
  SHA-384/SHA-512 variants, chain building, validity-time checks, key usage,
  and name constraints are **deferred**. A valid signature yields
  `Ok { valid = true }`; a wrong key, tampered TBS, tampered signature,
  invalid scalar, or off-curve point yields `Ok { valid = false }`.

The differential test generates RSA-2048 CA/leaf, RSA-PSS, ECDSA P-256
CA/leaf, P-384, and SHA-384 certificates with Go's crypto/x509, then compares
parsed fields, successful and failing verifications, and the explicit
unsupported paths through both pipelines.

### 20.14 Standard library: `std/array.pcy`

`std/array.pcy` provides array helpers over the built-in `length` and indexing.
Percy has no generics, so the functions are named by element type; the int and
string families follow identical rules.

| Function | Result |
| --- | --- |
| `contains_int(values, needle)` | `bool`; the empty array contains nothing |
| `index_of_int(values, needle)` | first index, or `-1` when absent |
| `sum_int(values)` | sum of every element; the empty array sums to 0 |
| `copy_int(values)` | fresh array with the same elements |
| `reverse_int(values)` | fresh array in reverse order; empty stays empty |
| `concat_int(left, right)` | fresh array with `left` then `right`; either may be empty |
| `contains_string(values, needle)` | `bool`; compares string content |
| `index_of_string(values, needle)` | first index, or `-1` when absent |
| `copy_string(values)` | fresh array with the same elements |
| `reverse_string(values)` | fresh array in reverse order |
| `concat_string(left, right)` | fresh array with `left` then `right` |

Every function that returns an array allocates a fresh one, so mutating a
result never changes an input. `tests/std_array.pcy` covers empty arrays,
duplicates, negative integers, empty string elements, copies, reversals,
concatenation, and alias independence; it runs through the reference C
pipeline, the fully Percy-written loader/checker/generator pipeline, and the
native backend via `tests/native/stdarray.pcy`.

### 20.15 Standard library: `std/io.pcy`

`std/io.pcy` narrows the compiler's `try_*` file and directory unions into four
stable result shapes. Error messages stay the built-ins' Go-compatible
operating-system text.

- `IoText { Ok { string text; } Failed { string message; } }`
- `IoNames { Ok { string[] names; } Failed { string message; } }`
- `IoStatus { Ok { bool done; } Failed { string message; } }`
- `IoInfo { Ok { IoEntry entry; } Failed { string message; } }`, where
  `IoEntry` carries `exists`, `is_file`, `is_directory`, `is_symlink`,
  `executable`, and `size`.

Functions:

| Function | Result |
| --- | --- |
| `read_text(path)` | `IoText`; complete file contents |
| `read_lines(path)` | `IoNames`; split on `\n`, one trailing newline adds no final empty line, a CR stays part of the line, an empty file has no lines |
| `write_text(path, text)` | `IoStatus`; create or truncate |
| `write_bytes(path, data)` | `IoStatus`; create or truncate with `byte[]` contents |
| `write_lines(path, lines)` | `IoStatus`; one line per element, `\n` separators, final newline, empty array writes an empty file |
| `info(path)` | `IoInfo`; a missing path is `Ok` with `exists = false` |
| `exists(path)` | `bool`; a failing lookup reports false |
| `file_size(path)` | `int`; `-1` when missing or the lookup fails |
| `make_directory(path)` | `IoStatus`; an existing directory is success, an existing non-directory fails |
| `list_directory(path)` | `IoNames`; sorted bytewise entry names |
| `remove_path(path)` | `IoStatus`; one file, link, or empty directory, never recursive |
| `current_directory()` | `IoText`; the kernel's working directory |

`tests/std_io.pcy` exercises text, line, and byte writes and reads, line
splitting, missing paths, directory creation and listing, sizes, the current
directory, failure paths, and cleanup. It runs through the reference C
pipeline, the fully Percy-written pipeline
(`TestPercyLoaderStandardIoFullPipeline`, three modules including
`std/string.pcy`), and the native backend via `tests/native/stdio.pcy`.

### 20.16 Standard library: `std/map.pcy`

`std/map.pcy` provides string-keyed map helpers. Percy has no generics, so the
int and string value families are named separately and follow identical rules.

| Function | Result |
| --- | --- |
| `get_or_int(values, key, fallback)` | value at `key`, or `fallback` when absent |
| `get_or_string(values, key, fallback)` | value at `key`, or `fallback` when absent |
| `keys_int(values)` / `keys_string(values)` | `string[]`; **unspecified order** |
| `sorted_keys_int(values)` / `sorted_keys_string(values)` | `string[]`; bytewise ascending |
| `values_int(values)` / `values_string(values)` | values in the same unspecified order as `keys_*` |
| `merge_int(left, right)` / `merge_string(left, right)` | fresh map with `left`, then `right`; `right` wins on a shared key |
| `copy_int(values)` / `copy_string(values)` | fresh map with the same entries |

The `keys_*` and `values_*` order is the map's iteration order and is
deliberately unspecified; the `sorted_keys_*` helpers sort bytewise through
`std/sort.pcy`'s stable merge sort, so sorting does not depend on
language-level string ordering. `merge_*` and `copy_*` allocate fresh maps, so mutating a result
never changes an input. An empty map yields empty arrays, and `get_or_*`
distinguishes a present zero value from an absent key.

`tests/std_map.pcy` covers present and absent lookups (including a zero value
and an empty-string key), unsorted lengths, sorted key/value display, empty
maps, merge precedence, copy independence, and the string family. It runs
through the reference C pipeline, the fully Percy-written pipeline
(`TestPercyLoaderStandardMapFullPipeline`, two modules), and the native
backend via `tests/native/stdmap.pcy`.

### 20.17 Standard library: `std/path.pcy`

`std/path.pcy` provides pure, lexical path helpers over the language's
byte-oriented strings. `/` is the only separator; nothing consults the
filesystem, the working directory, or the environment; and the results match
the POSIX lexical behavior of Go's `path/filepath` for these functions.

| Function | Result |
| --- | --- |
| `path_is_absolute(path)` | `bool`; true when the first byte is `/` |
| `path_clean(path)` | canonical lexical form; collapses separators, removes `.` and trailing separators, folds `..` lexically, keeps leading `..` in relative paths, and never climbs above the root |
| `path_join(left, right)` | joins two elements with one separator and cleans; two empty elements yield `""` |
| `path_join_all(parts)` | joins every non-empty element and cleans; an empty selection yields `""` |
| `path_base(path)` | final element after trailing separators; an empty path is `"."` and separators-only is `"/"` |
| `path_dir(path)` | every element except the last, cleaned; a bare name is `"."` |
| `path_extension(path)` | suffix from the final dot of the last element, including the dot; `""` when absent |

Every public declaration joins one shared program namespace, so the helpers
carry a `path_` prefix: `std/string.pcy` already exports `join`, and the
compiler's own loader declares `join_path`. Cleaning is lexical:
`path_clean("a/../../b")` is `"../b"` and `path_clean("/a/../b")` is `"/b"`
regardless of what exists on disk.

`tests/std_path.pcy` covers empty and root paths, dot and dot-dot components,
duplicate and trailing separators, leading parent components, absolute
climbing, joining, base, dir, and extension edges. It runs through the
reference C pipeline, the fully Percy-written pipeline
(`TestPercyLoaderStandardPathFullPipeline`, two modules), and the native
backend via `tests/native/stdpath.pcy`. `TestStdPathMatchesFilepath` compares
400 generated cases plus the fixed edges with Go's `path/filepath` through both
the C pipeline and the native backend.

### 20.18 Standard library: `std/sort.pcy`

`std/sort.pcy` provides stable ascending sorts for `int[]` and `string[]`.
Percy has no generics, so the int and string families are named separately.

| Function | Result |
| --- | --- |
| `sort_int(values)` | orders an `int[]` in place, signed ascending |
| `sort_string(values)` | orders a `string[]` in place, bytewise ascending |
| `sorted_int(values)` | fresh ascending copy; the input is unchanged |
| `sorted_string(values)` | fresh bytewise-ascending copy; the input is unchanged |

The implementation is a stable merge sort with one scratch array; equal
elements keep their relative order. Ints compare by signed value, and strings
compare bytewise: a shorter prefix comes first and bytes compare as unsigned
values, so `"A"` sorts before `"a"` and `"ab"` before `"abc"`. Empty and
one-element arrays are already sorted.

`tests/std_sort.pcy` covers empty, single-element, ordered, reversed, and
duplicate int arrays, the string byte order with empty strings and prefixes,
and the copy independence of `sorted_*`. It runs through the reference C
pipeline, the fully Percy-written pipeline
(`TestPercyLoaderStandardSortFullPipeline`, three modules including
`std/string.pcy`), and the native backend via `tests/native/stdsort.pcy`.
`TestStdSortMatchesGoSort` compares 300 generated integers and 300 generated
strings (with duplicates and empty strings) against Go's `sort.Ints` and
`sort.Strings` through both the C pipeline and the native backend.

### 20.19 Standard library: `std/fs.pcy`

`std/fs.pcy` builds recoverable tree operations over `std/io.pcy` and
`std/path.pcy`.

| Function | Result |
| --- | --- |
| `fs_walk(root)` | `IoNames`; every descendant of root, root excluded, sorted depth-first |
| `fs_walk_files(root)` | `IoNames`; the regular files from `fs_walk`, in the same order |
| `fs_ensure_directory(path)` | `IoStatus`; creates path and every missing parent (`mkdir -p`) |
| `fs_remove_tree(path)` | `IoStatus`; removes one file or a whole directory tree |

The `fs_` prefix follows the same shared-namespace rule as `std/path`; the
compiler's installer already declares `ensure_directory` and `remove_tree`.
Symbolic links are never followed: `fs_walk` lists a link entry without
descending into it, `fs_walk_files` omits links, and `fs_remove_tree` removes
the link itself rather than its target. A missing `fs_remove_tree` target
succeeds, so cleanup is idempotent. `fs_walk` reports
`no such file or directory: <root>` for a missing root and
`not a directory: <root>` for a file or link root; operating-system failures
keep the built-ins' own messages.

`tests/std_fs.pcy` covers nested parent creation, repeated
`fs_ensure_directory` and `fs_remove_tree`, the walk order, the regular-file
subset, an existing-file `fs_ensure_directory` failure, and walk failures for a
file and a missing root. It runs through the reference C pipeline, the fully
Percy-written pipeline (`TestPercyLoaderStandardFsFullPipeline`, five modules
including `std/io` and `std/path`), and the native backend via
`tests/native/stdfs.pcy`. `TestStdFsMatchesWalk` builds random trees and
compares `fs_walk`, `fs_walk_files`, `fs_ensure_directory`, and
`fs_remove_tree` with an independent operating-system walk through both
pipelines, and verifies that removing a tree containing a symbolic link leaves
the link's target untouched.

### 20.20 Standard library: `std/os.pcy`

`std/os.pcy` wraps the recoverable environment, process, and
temporary-directory built-ins in stable `Os*` result unions.

| Function | Result |
| --- | --- |
| `os_env(name)` | `OsEnvironment`; `Set { value }` or `Unset`; empty names and names containing `=` are unset |
| `os_env_or(name, fallback)` | the variable's value, or fallback when unset |
| `os_run(program, arguments)` | `OsRun`; direct execution with inherited environment, working directory, and standard streams |
| `os_run_capture(program, arguments)` | `OsCapture`; status plus captured stdout and stderr, stdin at `/dev/null`, 16 MiB per stream |
| `os_temp_directory(prefix)` | `OsTempDirectory`; a fresh absolute directory under `$TMPDIR` or `/tmp` |
| `os_succeeded(status)` | `bool`; true only for status zero |

There is no shell and no `PATH` search: `program` is executed directly, so a
bare name resolves against the current directory. A normal exit and a signal
termination are both `Ok` with the runtime's status mapping (`0..255` or
`128 + signal`); only a failure to start the program is `Failed`, keeping the
`fork/exec <program>: <reason>` text. The `os_` and `Os` prefixes follow the
shared-namespace rule used by `std/path` and `std/fs`.

`tests/std_os.pcy` covers unset and invalid environment names, the fallback
helper, zero and nonzero exits, a missing program, captured stdout/stderr and
empty streams, success predicates, a temporary directory round trip through
`std/io` and `std/fs`, and rejected prefixes. It runs through the reference C
pipeline, the fully Percy-written pipeline
(`TestPercyLoaderStandardOsFullPipeline`, six modules), and the native backend
via `tests/native/stdos.pcy`. `TestStdOsMatchesSystem` compares set, empty, and
unset environment lookups, exit statuses, inherited child output, captured
streams (including bytes above `0x7F` and NUL rejection), a missing program,
and valid and invalid temporary prefixes with the operating system through both
pipelines.

### 20.21 Standard library: `std/platform.pcy`

`std/platform.pcy` is the std-visible side of the platform seam. It exposes the
Linux x86-64 constants `std/net.pcy` needs as functions, so the module carries
no inline syscall numbers:

| Function | Value |
| --- | --- |
| `linux_clock_gettime()` / `linux_clock_monotonic()` | `228` / `1` |
| `linux_poll()` / `linux_pollin()` | `7` / `1` |
| `linux_socket()` / `linux_connect()` | `41` / `42` |
| `linux_close()` / `linux_write()` / `linux_read()` | `3` / `1` / `0` |
| `linux_af_inet()` / `linux_sock_dgram()` / `linux_sock_stream()` | `2` / `2` / `1` |

The functions cover exactly the constants `std/net.pcy` uses today; `sendto`,
`recvfrom`, and `setsockopt` numbers are added when a module needs them. The
module is Linux x86-64 only, matching the native backend and runtime; a second
platform supplies its own module with the same names. `TestStdNetSyscallsUsePlatform`
rejects an inline syscall number in `std/net.pcy`.

### 20.22 Standard library: `std/bytes.pcy`

`std/bytes.pcy` provides content-oriented helpers for `byte[]` values.

| Function | Result |
| --- | --- |
| `bytes_index_of(data, needle)` | first index of `needle`, `0` for an empty needle, `-1` when absent |
| `bytes_contains(data, needle)` | `bool`; equivalent to `bytes_index_of(...) >= 0` |
| `bytes_slice(data, start, end)` | fresh copy of the half-open range; ordinary slice bounds failures |
| `bytes_concat(left, right)` | fresh array holding `left` then `right` |
| `bytes_equal(left, right)` | content and length equality |
| `bytes_hex(data)` | lowercase hexadecimal, two digits per byte |
| `bytes_from_hex(text)` | `BytesDecode`; `Ok { data }`, or `Failed` for odd length or a non-hex digit |

Array results are always freshly allocated, so changing a result never changes an
input. `bytes_from_hex` accepts either case and returns deterministic failure
messages (`hexadecimal text has an odd length`,
`hexadecimal text contains a non-hex digit`) instead of a fatal runtime error.
The names carry the `bytes_` prefix because every public declaration joins one
program-wide namespace and `std/string.pcy` already owns the unprefixed string
operations.

`tests/std_bytes.pcy` covers empty arrays and needles, repeated-byte overlap,
slices including an empty range, concatenation and alias independence, equality,
hex round trips with uppercase input, empty decoding, and both failure paths. It
runs through the reference C pipeline, the fully Percy-written pipeline
(`TestPercyLoaderStandardBytesFullPipeline`, two modules), and the native backend
via `tests/native/stdbytes.pcy`.

### 20.23 Standard library: `std/encoding.pcy`

`std/encoding.pcy` provides base64 over `byte[]` values.

| Function | Result |
| --- | --- |
| `base64_encode(data)` | standard RFC 4648 alphabet with `=` padding |
| `base64_decode(text)` | `Base64Decode`; `Ok { data }`, or `Failed` with a deterministic message |

Decoding accepts padded and unpadded text. It rejects text whose unpadded length
is one more than a multiple of four, padded text whose total length is not a
multiple of four, `=` anywhere except a final group of one or two, more than two
padding bytes, and any byte outside the alphabet. The failure messages are
`base64 text has an invalid length`, `base64 text contains a non-alphabet
character`, and `base64 text has misplaced padding`. Empty text decodes to an
empty array.

`tests/std_encoding.pcy` covers the RFC 4648 one-through-four-byte vectors, all
256 byte values with a round trip, unpadded input, empty input, and every failure
path. It runs through the reference C pipeline, the fully Percy-written pipeline
(`TestPercyLoaderStandardEncodingFullPipeline`, three modules including
`std/bytes.pcy`), and the native backend via `tests/native/stdencoding.pcy`.

### 20.24 Standard library: `std/csv.pcy`

`std/csv.pcy` provides RFC 4180-style comma-separated values over `string[][]`.

| Function | Result |
| --- | --- |
| `csv_encode_row(fields)` | one record, quoting fields that contain `,`, `"`, CR, or LF and doubling quotes |
| `csv_encode(rows)` | records separated by LF with a final LF; no records yields `""` |
| `csv_parse(text)` | `CsvResult`; `Ok { rows }`, or `Failed { line, column, message }` |

Parsing accepts LF and CRLF record endings and quoted fields containing commas
and newlines. An empty input has no records; a blank line is one empty field; a
trailing newline does not create an extra record. An unquoted quote, an
unterminated quoted field, and text after a closing quote fail with
`unexpected quote in an unquoted field`, `unterminated quoted field`, and
`unexpected character after a quoted field` at the current line and column.

`tests/std_csv.pcy` covers encoding simple and quoted fields, parsing simple,
quoted, multiline, CRLF, empty, blank-line, and trailing-comma inputs, and all
three failure paths. It runs through the reference C pipeline, the fully
Percy-written pipeline (`TestPercyLoaderStandardCsvFullPipeline`, three modules
including `std/bytes.pcy`), and the native backend via
`tests/native/stdcsv.pcy`.

### 20.25 Standard library: `std/json.pcy`

`std/json.pcy` provides ordered JSON values, encoding, and decoding.

| Item | Result |
| --- | --- |
| `JsonValue` | `Null`, `Bool`, `Number` (signed 64-bit integer), `Text`, `Array`, `Object` |
| `json_encode(value)` | deterministic JSON text; object members keep their array order |
| `json_decode(text)` | `JsonParseResult`; `Ok { value }`, or `Failed { line, column, message }` |

Encoding escapes quotes, backslashes, and control bytes (`\b`, `\t`, `\n`,
`\f`, `\r`, or `\u00XX`). Decoding accepts whitespace, LF/CRLF, JSON string
escapes, four-digit `\u` escapes (encoded as UTF-8), arrays, objects, and
`true`/`false`/`null`, and rejects trailing text after the value. Fractional and
exponent numbers report `fractional and exponent numbers are not supported yet`;
surrogate escapes report `unicode surrogate escapes are not supported`; nesting
deeper than 128 reports `nesting is too deep`. All failures carry one-based line
and column positions.

`tests/std_json.pcy` covers every value kind, control-character escaping, ordered
object encoding, nested round trips, whitespace, `\u` decoding, and fifteen
failure paths (empty input, invalid literal, unterminated string/object/array,
bad escapes, surrogate, leading zero, fraction, exponent, missing colon,
trailing array/object commas, trailing text, and a raw control byte). It runs
through the reference C pipeline, the fully Percy-written pipeline
(`TestPercyLoaderStandardJsonFullPipeline`, three modules including
`std/string.pcy`), and the native backend via `tests/native/stdjson.pcy`.

### 20.26 Standard library: `std/clock.pcy`

`std/clock.pcy` is the monotonic clock over the trusted syscall surface.

| Function | Result |
| --- | --- |
| `clock_now_millis()` | `CLOCK_MONOTONIC` in milliseconds, or `-1` when unavailable |

It imports `std/platform.pcy` for the `clock_gettime` and `CLOCK_MONOTONIC`
constants and reads a 16-byte `timespec`. Like `std/net.pcy`, only the copy
loaded from the configured standard-library root may call `syscall`,
`address_of`, or the raw memory intrinsics.

### 20.27 Standard library: `std/time.pcy`

`std/time.pcy` formats and parses RFC 3339 timestamps and exposes the
monotonic clock.

| Function | Result |
| --- | --- |
| `time_format_rfc3339(epoch_seconds)` | UTC `YYYY-MM-DDTHH:MM:SSZ`; years `0000..9999` |
| `time_parse_rfc3339(text)` | `TimeParseResult`; `Ok { epoch_seconds }`, or `Failed { position, message }` |
| `time_now_millis()` | `clock_now_millis()`, the monotonic millisecond clock |

Parsing accepts LF-free RFC 3339 text with `T`/`t`, an optional fractional
second (accepted and not kept), and `Z`/`z` or a `+HH:MM`/`-HH:MM` offset,
converting the result to UTC epoch seconds. It validates the calendar date
(including leap years), hour, minute, second, and offset ranges and reports the
one-based byte position of the first error. `epoch_seconds` formatting handles
negative epochs.

`tests/std_time.pcy` covers epoch and negative-epoch formatting, UTC and offset
parsing, leap day, lowercase `t`/`z`, fractional input, nine failure paths, and
the monotonic clock (available and non-decreasing). It runs through the
reference C pipeline, the fully Percy-written pipeline
(`TestPercyLoaderStandardTimeFullPipeline`, five modules including
`std/clock.pcy`, `std/platform.pcy`, and `std/string.pcy`), and the native
backend via `tests/native/stdtime.pcy`.

### 20.28 Standard library: `std/math.pcy`

`std/math.pcy` provides integer helpers and recoverable integer parsing.

| Function | Result |
| --- | --- |
| `math_abs(value)` | absolute value; the most negative integer is returned unchanged |
| `math_min(left, right)` / `math_max(left, right)` | the smaller / larger value |
| `math_gcd(left, right)` | non-negative greatest common divisor; `gcd(0, 0)` is 0 |
| `math_lcm(left, right)` | least common multiple, or 0 when either value is 0; products wrap |
| `math_pow(base, exponent)` | exponentiation by squaring; negative exponent yields 0, `0^0` is 1, products wrap |
| `math_isqrt(value)` | floor square root; a negative value yields 0 |
| `math_parse_int(text)` | `MathParseResult`; `Ok { value }`, or `Failed { position, message }` |
| `math_parse_int_or(text, fallback)` | the parsed value, or fallback on failure |

Parsing accepts an optional `+`/`-`, decimal digits, leading zeros, and the full
signed 64-bit range including the most negative integer. Empty text, a sign
without digits, whitespace, non-digits, and overflow/underflow fail with a
one-based byte position and `empty integer`, `expected a digit after the sign`,
`expected a digit`, or `integer out of range`.

`tests/std_math.pcy` covers every helper, the zero and sign edges, large square
roots, the full integer range, leading zeros, both overflow directions, and the
fallback helper. It runs through the reference C pipeline, the fully
Percy-written pipeline (`TestPercyLoaderStandardMathFullPipeline`, two modules),
and the native backend via `tests/native/stdmath.pcy`.

### 20.29 Standard library: `std/text.pcy`

`std/text.pcy` provides fixed-width padding, word wrapping, and byte-safe
case-insensitive comparison over `std/string`.

| Function | Result |
| --- | --- |
| `text_pad_left(text, width)` | left-pads with spaces to `width` bytes; longer text is unchanged |
| `text_pad_right(text, width)` | right-pads with spaces |
| `text_pad_center(text, width)` | centers, with an odd extra space on the right |
| `text_wrap(text, width)` | wraps each explicit line to at most `width` bytes |
| `text_equal_ignore_case(left, right)` | folds ASCII letters with `to_lower` and compares |

Wrapping treats spaces and tabs as word separators, joins fitting words with
one space, collapses separator runs, preserves explicit newlines and empty
lines, and hard-breaks a word longer than the width. A width of zero or less
returns the text unchanged. Case-insensitive comparison only folds ASCII
letters; bytes above `0x7F` compare unchanged, so it is safe for arbitrary byte
strings.

`tests/std_text.pcy` covers left/right/center padding below, at, and above the
width, word and hard-word wrapping, width one, explicit blank lines, separator
collapsing, the zero-width passthrough, and ASCII/non-ASCII case pairs. It runs
through the reference C pipeline, the fully Percy-written pipeline
(`TestPercyLoaderStandardTextFullPipeline`, three modules including
`std/string.pcy`), and the native backend via `tests/native/stdtext.pcy`.

### 20.30 Standard library: `std/rand.pcy`

`std/rand.pcy` provides a deterministic SplitMix64 generator. Seeded with the
same value, every helper produces the same numbers on every run and platform,
which makes randomized tests reproducible. The generator is not cryptographic.

| Function | Result |
| --- | --- |
| `rand_seed(seed)` | a `RandState` holding the seed |
| `rand_next(state)` | advances the state and returns the next 64-bit value |
| `rand_below(state, bound)` | `RandInt`; uniform `0..bound-1`, or a failure for a non-positive bound |
| `rand_between(state, low, high)` | `RandInt`; uniform `low..high` inclusive, or a failure for an empty or too-large range |
| `rand_bool(state)` | a fair coin flip |
| `rand_shuffle_int(values, state)` | a fresh uniformly shuffled copy; the input is unchanged |

Bounded generation uses rejection sampling over the generator's high 63 bits,
so values are uniform and no modulo bias occurs. `rand_between` requires a range
of at most 9223372036854775807 values, so `high - low + 1` cannot wrap; wider
ranges fail with `random range is too large`. A non-positive bound fails with
`random bound must be positive, found <n>`, and `high < low` fails with
`empty random range: <low> exceeds <high>`. `RandState` is a mutable struct, so
passing it to a helper advances it in place.

`tests/std_rand.pcy` pins the first values of a fixed seed, the repeated-seed
prefix, a different seed, bounded draws, inclusive negative ranges, coin flips,
a shuffle and its unchanged input, and every failure path. It runs through the
reference C pipeline, the fully Percy-written pipeline
(`TestPercyLoaderStandardRandFullPipeline`, four modules including `std/array`
and `std/string`), and the native backend via `tests/native/stdrand.pcy`.
`TestStdRandMatchesSplitMix64` runs `purr/rand_probe.pcy` through both pipelines
over fixed edge cases and sixty generated seeds, bounds, and ranges, comparing
every raw, bounded, and ranged draw with an independent Go SplitMix64
implementation byte for byte.

### 20.31 Standard library: `std/format.pcy`

`std/format.pcy` renders integers and decodes text in an arbitrary base.

| Function | Result |
| --- | --- |
| `format_decimal(value, width)` | signed base-ten text; a positive width zero-pads to at least that many bytes, counting the sign |
| `format_hex(value, width)` | the 64-bit two's-complement bit pattern in lowercase hexadecimal with no leading zeros; a positive width zero-pads |
| `format_binary(value, width)` | the same bit pattern in binary; a positive width zero-pads |
| `format_parse_base(text, base)` | `FormatParseResult`; `Ok { value }` or `Failed { position, message }` |

Formatting never truncates: a width smaller than the natural text leaves it
unchanged, and `-1` renders as `ffffffffffffffff` in hexadecimal and as
sixty-four ones in binary, because the value is a 64-bit bit pattern rather
than a sign-and-magnitude form. `format_decimal` handles the most negative
integer without overflowing.

`format_parse_base` accepts an optional `+`/`-`, digits in base 2 through 36,
and both letter cases, so `ff`, `FF`, and `-ff` all decode. The full signed
64-bit range parses. Failures carry a one-based byte position:
`base <n> is outside 2..36`, `empty number`,
`expected a digit after the sign`, `invalid digit for base <n>`, and
`integer out of range` for both overflow directions.

`tests/std_format.pcy` pins decimal, hexadecimal, and binary rendering at,
below, and above natural width, both integer extremes, base-2 through base-36
decoding, both letter cases, a signed hexadecimal value, and every failure path.
It runs through the reference C pipeline, the fully Percy-written pipeline
(`TestPercyLoaderStandardFormatFullPipeline`, three modules including
`std/string`), and the native backend via `tests/native/stdformat.pcy`.
`TestStdFormatMatchesGo` runs `purr/format_probe.pcy` through both pipelines over
207 value cases and 67 parse cases, comparing every rendering with `strconv`
and every decode with `math/big` byte for byte.

### 20.32 Standard library: `std/set.pcy`

`std/set.pcy` provides string sets over the built-in map representation. A set
is a `map[string]bool` whose keys are the members and whose values are always
true, so membership and insertion reuse the runtime's hash index.

| Function | Result |
| --- | --- |
| `set_add(set, value)` | inserts `value`; true when it was absent |
| `set_remove(set, value)` | deletes `value`; true when it was present |
| `set_contains(set, value)` / `set_size(set)` / `set_is_empty(set)` | membership queries |
| `set_values(set)` | members in unspecified order |
| `set_sorted_values(set)` | members sorted bytewise ascending through `std/sort` |
| `set_copy(set)` | a fresh set with the same members |
| `set_union(left, right)` / `set_intersection(left, right)` / `set_difference(left, right)` | fresh result sets |
| `set_is_subset(left, right)` / `set_equal(left, right)` | structural comparison |

The mutating helpers affect only the set passed in. Union, intersection,
difference, and copy always allocate a fresh map, so a result never aliases its
inputs. Iteration order is explicitly unspecified; deterministic output should
use `set_sorted_values`.

`tests/std_set.pcy` covers the empty set, duplicate adds, present and absent
removes and lookups, unions, intersections, differences, input independence,
copy independence, equality, subset and non-subset cases, and empty-set edges.
It runs through the reference C pipeline, the fully Percy-written pipeline
(`TestPercyLoaderStandardSetFullPipeline`, three modules including `std/sort`),
and the native backend via `tests/native/stdset.pcy`.

---

## 21. Arrays (provisional)

This section records the implemented dynamic-array semantics. It is
**provisional**: the representation is the first working model and may evolve.

### 21.1 Representation

- An array value is a reference to a GC-managed object holding the length, the
  element size, and a pointer to the element storage. Its C representation is
  `pcy_array *` (Section 19.1).
- The element storage is allocated with the scanning collector (`GC_MALLOC`)
  and zero-initialized, so arrays of `string`, structs, and nested arrays are
  handled correctly by the collector.
- All array types share this one representation. The element type is enforced by
  the checker, not by the C type; generated code casts the element pointer to
  the element's C type.

### 21.2 Array types

- An array type is written by appending `[]` to an element type: `int[]`,
  `float[]`, `bool[]`, `string[]`, `Rectangle[]`, and nested `int[][]`.
- An element type must not be `void`; `void[]` and `new void[3]` are errors.
- Array types match exactly. `int[]` and `float[]` are different types, and there
  are no implicit conversions between array types.

### 21.3 Creation

- `new Element[length]` creates an array of `length` elements of type `Element`.
  The `length` expression must be `int`.
- The `length` expression is evaluated once when the array creation expression is
  evaluated.
- The element type may itself be an array type written with `[]`, so
  `new int[][3]` creates an array of three `int[]` elements; each element starts
  as a null reference and must be assigned before use.
- `new Element[] { value, ... }` is an **array literal**. Its element type is the
  type before the braces, which must itself be written with at least one `[]`
  suffix; its length is the number of listed values, and every value must have
  exactly that element type. Values are evaluated once, left to right, and copied
  into a fresh array, so later mutation of the array does not affect the source
  values. `new int[] { }` is a valid empty literal.
- The two forms are distinct: `new int[3]` allocates three zero elements, while
  `new int[] { 1, 2, 3 }` copies three listed elements. `new int[]` without a
  following `{` or `[` is incomplete.
- A negative length at runtime is a fatal runtime error (Section 21.7).
- Every element of `new Element[length]` is zero-initialized (Section 21.9).

### 21.4 Indexing, assignment, and slices

- `array[index]` reads the element at `index`. The index expression must be
  `int`, and the result has the array's element type.
- `array[start..end]` copies the half-open element range `[start, end)` into a
  fresh array of the same element type. Both bounds must be `int`, the array and
  both bounds are each evaluated exactly once, and the range must satisfy
  `0 <= start <= end <= length`. Any other range is a fatal runtime error
  (`array slice range is out of range`), and a null array reference is a fatal
  error (`array slice on a null array reference`). An empty range such as
  `array[2..2]` is valid and yields a fresh empty array. The copy is independent:
  mutating either array leaves the other unchanged. Slicing a string is
  **deferred**; `substring` is the string operation.
- An indexed element is an l-value. `array[index] = value`,
  `array[index] += value`, `array[index] -= value`, `array[index]++`, and
  `array[index]--` are all allowed when the element type supports the operation.
  A slice expression is not an l-value.
- The array expression and the index expression are each evaluated exactly once,
  including for compound assignment and increment, because element access is
  compiled to a single C l-value.
- Assignment requires the element type and the assigned value to match exactly.
- An element reached only through a non-l-value (for example `f()[0]`, where `f`
  returns an array) may be read but not assigned as an l-value; bind the array
  to a variable first.

### 21.5 Length

- `length(array)` returns the number of elements as an `int` (Section 18.8).
- An empty array has length 0. `new int[0]` is valid.

### 21.6 Appending with push

- `push(array, value)` appends `value` to `array` and returns the array's new
  length as an `int`. The value's type must match the element type exactly, as
  in assignment.
- The array's identity does not change. Appending therefore mutates the shared
  array object, so every reference to the same array observes the new element
  and the new length; an alias is not invalidated (Section 21.7).
- The array expression and the value expression are each evaluated exactly once
  before the element is stored. Their relative evaluation order is unspecified,
  so neither expression should depend on the other's side effects.
- Appending to an array whose storage is full replaces the element buffer with a
  larger one (twice the previous capacity, at least one element) and copies the
  live elements. Growth is therefore amortized constant time, and the buffer is
  an implementation detail that no Percy program can observe.
- The value is copied into the array; later changes to the source variable do not
  change the stored element. For a reference element type, this copies the
  reference, not the referenced value.
- Appending to a null array reference, or growing an array past the addressable
  limit, is a fatal runtime error.
- `push` returns the new length rather than the array, so a program that keeps
  the array in a variable does not need to rebind it:
  `push(values, 4);` suffices, and `length(values)` is one larger afterward.

### 21.7 Bounds checking and runtime errors

- Every element access is bounds-checked against the array length before the
  element is addressed.
- A negative index, or an index greater than or equal to the length, terminates
  the program with a message on standard error and a nonzero exit status. This
  is deterministic; there is no out-of-bounds memory access or undefined
  behavior.
- Accessing a null array reference, such as an unassigned nested-array element,
  is also a fatal runtime error rather than undefined behavior.
- The checker statically rejects indexing a value that is not an array and
  indexing with a non-`int`. The runtime check covers indices, which cannot be
  validated statically.

### 21.8 Aliasing and mutation

- Arrays are references. Assigning one array variable to another copies the
  reference, so both names refer to the same storage and a mutation through
  either name is visible through the other.
- Passing an array as a function argument and returning an array from a function
  pass and return the reference. A function that mutates an element mutates the
  caller's array.
- Arrays cannot be compared with `==` or `!=`; compare elements or lengths
  instead.

### 21.9 Element types and zero values

- Every element is zero-initialized when the array is created: `int` is `0`,
  `float` is `0.0`, `bool` is `false`, `byte` is `0`, `string` is the empty
  string, and a struct or nested-array reference is null.
- Because the zero value of `string` is the empty string, a string element is
  safe to read and print before it is assigned (Section 20.1).
- The zero value of a struct or nested-array element is a null reference. It
  must be assigned before it is used. Array access on a null array is caught
  (Section 21.7), but member access on a null struct reference is not checked in
  this revision and is a defect in the program.
- Any supported element type may be used: the primitive types, `string`, structs,
  and other arrays.

### 21.10 Print behavior

`print` does not accept arrays: passing an array to `print` is a semantic error
(Section 18.8). Print elements individually, for example in a loop over
`length(array)`.

### 21.11 Deferred array operations

The following are **not** implemented in this revision and must not be assumed:

- Array literals and initializer lists.
- Resizing, inserting, and removing elements; `push` appends but there is no
  `pop`, `insert`, `remove`, truncation, or explicit capacity control.
- Slicing and subarrays.
- Multi-dimensional creation syntax such as `new int[3][4]` (nest manually).
- Iteration helpers such as a `for value in array` form.
- Array equality by content.
- Sorting, searching, copying, and other library operations.
- A null/optional concept, and null-reference checking for structs.

### 21.12 Provisional decisions recorded

1. All array types share the C representation `pcy_array *`; element types are
   enforced by the checker.
2. Array creation uses the `new` keyword: `new Element[length]`, and an array
   literal uses `new Element[] { ... }`. This avoids the ambiguity between
   creating an array of a named type and indexing a variable of the same name.
3. `length` is a built-in function, not a method or an operator.
4. Elements are zero-initialized by the collector; an array literal copies its
   listed values into a fresh, exactly sized array instead.
5. Element access is bounds-checked at runtime; an out-of-range index is a fatal
   error rather than undefined behavior.
6. Arrays are references with pointer-copy assignment.
7. Array equality is not supported.
8. Null struct and nested-array references are not dereference-checked in this
   revision.
9. Element access compiles to a single C l-value, so compound assignment and
   increment evaluate the array and index exactly once.
10. A slice `array[start..end]` is lowered by the parser to the compiler-only
    `$array_slice` builtin; the lexer cannot spell that name, so user code cannot
    call or shadow it. Slices copy into a fresh array and are not l-values.

---

## 22. File I/O and modules (provisional)

This section records how a Percy program reads files and how a program can be
split across several source files. It is **provisional**: the module model is a
first working design and may evolve.

### 22.1 Modules

- One source file is one **module**. A module's identity is the canonical
  (absolute, cleaned) path of its file.
- A module begins with any number of **import declarations**:

  ```text
  import "geometry.pcy";
  import "util/text.pcy";
  ```

  The path is a string literal naming a file relative to the directory of the
  file that contains the import. Escapes in the literal are decoded as in any
  string (Section 6.3). Imports are top-level declarations and may appear
  anywhere among a module's declarations.
- The module reachable from the file being compiled is the **root module**. The
  root module and every module it imports, directly or indirectly, make up the
  program.
- Import declarations themselves introduce no names.

### 22.2 File I/O

The file and directory built-ins are recoverable except for the existing
fatal `read_file`. All return fresh GC-managed strings and arrays, close every
descriptor on every path, and use Go-compatible operating-system text without a
loader prefix.

- `read_file(path) -> string` reads the entire contents of the regular file at
  `path` into a new GC-managed string. An empty file yields the empty string, so
  an empty file is distinguishable from an error: a successful read of an empty
  file returns `""`, while a failure terminates the program.
- `try_read_file(path) -> ReadFileResult` is the recoverable form: it returns
  `Ok { text }` with the complete contents, or `Failed { message }` with the
  Go-compatible operating-system error text (Section 18.8). The loader adds its
  own `cannot read source file: ` prefix when it consumes this result.
- `read_file` failure is a **fatal runtime error**: a missing or unreadable file,
  a path that is not a seekable regular file, a file larger than the runtime's
  maximum read size (256 MiB), or a read error prints a message on standard
  error and exits with a nonzero status. `try_read_file` reports those file
  failures as `Failed` instead, without terminating. `read_file` rejects a
  non-regular file before sizing it, so the message does not depend on the
  filesystem's `fseek`/`ftell` behavior for directories: a directory reports
  `read_file: cannot determine the size of '<path>': Invalid argument`, and any
  other non-regular file reports `...: Illegal seek`. Both pipelines make the
  same `fstat` type check.
- `try_write_file(path, text) -> FileResult` creates or truncates the file and
  writes the string bytes with creation mode `0644` subject to the umask.
  `try_write_bytes(path, data) -> FileResult` does the same for a `byte[]`.
  Neither appends nor creates parent directories. Success is `FileResult.Ok`;
  failures are recoverable and use `open`, `write`, or `close` path text.
- `try_create_directory(path) -> FileResult` creates one level with mode `0755`
  subject to the umask. It neither creates parents nor treats an existing path
  as success; failures use `mkdir <path>: <reason>`.
- `try_remove(path) -> FileResult` removes a regular file, a symbolic link
  itself, or an empty directory, never recursively. A non-empty directory is a
  recoverable failure; failures use `remove <path>: <reason>`.
- `try_list_directory(path) -> ListDirectoryResult` returns entry names only,
  sorted bytewise ascending, excluding `.` and `..`; an empty directory yields
  an empty array. Failures use `open <path>: <reason>` or
  `readdirent <path>: <reason>`.
- Every result is a snapshot at the time of the call. The read functions apply
  the 256 MiB limit and are always closed, including on failure paths. The
  returned read string is NUL-terminated; because strings cannot contain an
  embedded NUL byte (Section 20.1), content after the first NUL byte in the file
  is not represented, while `try_write_bytes` can write NUL bytes and
  `string_to_bytes`/`bytes_to_string` preserve byte content except for the
  NUL restriction on `bytes_to_string`.
- `try_run(program, args) -> RunResult` executes a program directly with the
  inherited environment, working directory, and standard descriptors. The
  runtime flushes both streams before forking, passes `program` as `argv[0]`,
  and passes each string in `args` unchanged as the remaining arguments. It
  does not use a shell or search `PATH`; a name without a slash is resolved
  relative to the current working directory. A normal exit yields its `0..255`
  status; a signal termination yields `128 + signal`. A failure to start is a
  recoverable `fork/exec <program>: <reason>`. Output capture, stdin
  redirection, environment control, and timeouts are **deferred**.
- `try_current_directory() -> CurrentDirectoryResult` returns the kernel's
  absolute current-directory path. It ignores `$PWD`, has no `chdir`
  counterpart, grows its buffer on `ERANGE`, and reports a removed directory as
  `getwd: no such file or directory`. The path is a fresh GC-managed string.
- `try_getenv(name) -> EnvResult` returns the environment value as `Set`, or
  `Unset` for an absent variable, an empty name, or a name containing `=`. The
  empty-string value is distinct from `Unset`. Environment values are copied
  bytes and are not modifiable through this API; `try_run` inherits the
  environment unchanged. The future native runtime must read `envp` from the
  process's initial stack.
- `try_run_capture(program, args) -> CapturedRunResult` executes exactly as
  `try_run`, but with stdin from `/dev/null` and stdout/stderr captured into
  separate strings. It caps each stream at 16 MiB and rejects NUL bytes with the
  exact `run ...` messages above. A byte-array capture variant is deferred.
- `try_file_info(path) -> FileInfoResult` reports the path's own symlink status
  and the followed target's file/directory/executable/size facts. Missing paths,
  dangling links, symlink loops, and permission failures use the exact shapes
  above. It opens no file descriptor.
- `try_create_temp_directory(prefix) -> TempDirectoryResult` creates an
  absolute, uniquely named directory under a non-empty `$TMPDIR` or `/tmp`,
  using an atomic `mkdtemp` creation with a six-character random suffix and mode
  `0700`. Invalid prefixes are rejected before filesystem access, an unusable
  `$TMPDIR` is a recoverable failure with Go-compatible text, and the caller
  removes the directory with `try_remove`.

Current-working-directory changes, recursive removal, atomic replacement, and
file metadata beyond the operations above are **not** implemented.

### 22.3 Visibility and name resolution

- A top-level `fn` or `struct` is visible to other modules only when it is
  marked `public`. The default is **private**: an unmarked declaration is
  visible only within its own module. Struct fields and local variables do not
  take visibility modifiers.
- Within a module, a name resolves against the module's own declarations first
  (its private and public declarations), then against the public declarations of
  all modules in the program, then against the built-ins.
- The public declarations of all loaded modules form one shared namespace, so a
  public declaration is visible to every module, including transitively imported
  ones.
- Two modules may each declare a private declaration with the same name; private
  names are module-local and do not conflict. Two modules may **not** declare
  public declarations with the same name: that is a duplicate-declaration error
  that names both modules.
- Referencing a name that is declared privately in another module is a
  **private access** error that names the module that declared it.

### 22.4 Import resolution and the resolution root

- Import paths are resolved relative to the directory of the file that contains
  the import, then canonicalized.
- The **resolution root** is the directory of the root source file. An import
  whose canonical path lies outside that directory (for example `../outside.pcy`
  from the root) is rejected with an error. This keeps a program's sources
  inside the directory the compilation was started from.
- Resolution does not depend on the current working directory, only on the root
  file's location.

#### Standard-library imports

- A path that begins with the component `std/` is a **standard-library import**.
  It is resolved against the **standard-library root**, not the importing file's
  directory, and it is exempt from the program's resolution-root rule. It must
  still stay inside the standard-library root: `std/../outside.pcy` is rejected
  with `import resolves outside the standard library root <path>`.
- The standard-library root is discovered once per compilation, in this order:
  1. `PERCY_STD_ROOT`, when set and non-empty after trimming ASCII whitespace;
     it must name a directory or the import fails with
     `standard library root <path> is not a directory`;
  2. the nearest `std` directory at or above the root source file's directory;
  3. `std`, `../lib/percy/std`, then `../share/percy/std` beside the compiler
     executable;
  4. `$HOME/.local/lib/percy/std`, then `$HOME/.local/share/percy/std`.
  If none exists, a standard-library import fails with
  `standard library root not found; set PERCY_STD_ROOT or install std beside
  the compiler`.
- Relative imports inside a standard-library module resolve against that
  module's directory and must stay inside the standard-library root. A
  standard-library module may import another module with the `std/` form.
- The canonical path of a standard-library module is its real file path, so a
  module is still loaded at most once and participates in cycles exactly like
  any other module. Diagnostics name that canonical path.
- Discovery is lazy: a program with no `std/` import never looks for a standard
  library and is unaffected by a missing one.

#### Package imports

- A path that begins with the component `pkg/` is a **package import** resolved
  through the current project's `vendor/` tree. The project root is the nearest
  directory at or above the root source's directory that contains a
  `purr.toml`.
- `pkg/<name>` loads `vendor/<name>/src/lib.pcy`. `pkg/<name>/<relative>` loads
  `vendor/<name>/src/<relative>`, which allows a package to expose more than its
  library root. `<name>` follows the manifest package-name rule.
- The package directory `vendor/<name>` is the module's containment root:
  relative imports inside a package must stay inside that package. A `pkg/`
  import may name another vendored package, and may be used from any module.
- `pkg/../...`, an empty name, or any path that cleans outside
  `vendor/<name>` is rejected. A missing `purr.toml`, a missing `vendor`
  directory, or a missing package file is a loader error naming the resolved
  path.
- Package imports load the real vendored files, so module deduplication, import
  cycles, visibility, name mangling, and diagnostics behave exactly like
  ordinary source modules.
- Resolving a package import does not itself read `purr.lock`; project
  `build`/`run` enforce the lockfile precondition before compiling when the
  manifest declares dependencies.

- A module is loaded at most once, keyed by its canonical path, so importing the
  same file through different relative paths loads it once.

### 22.5 Import cycles

Import cycles are **allowed**. Because the loader records a module before
loading its imports and because name resolution is order-independent, two
modules may import each other. Mutual recursion between modules is therefore
supported.

### 22.6 Multi-file compilation

- The compiler loads the root module, then its imports, and checks every module
  together.
- Declarations from every module are emitted into one C translation unit.
- To prevent private declarations in different modules from colliding in C,
  imported modules mangle top-level names with their module number: a
  root-module function `f` becomes `pcy_fn_f`, and the same name in imported
  module 1 becomes `pcy_fn_1_f`. Struct types use `pcy_s_1_F` and constructors
  `pcy_new_1_F`. Because a Percy identifier cannot begin with a digit, a
  mangled imported name can never collide with a root-module name, and distinct
  module numbers keep imported modules distinct. Local variables, parameters,
  and struct fields are not mangled.
- Single-file programs are unaffected: the root module has no prefix, so their
  generated C is unchanged.

### 22.7 Entry point

- An executable program must declare a zero-parameter, void-returning `main` in
  its **root module**. Imported modules are never entry points, even if they
  declare a `main`.
- A missing or malformed entry point is rejected at build time with a
  diagnostic; the compiler never invents a `main`.

### 22.8 Command line

`purr build <file.pcy> [-o <output>]` and `purr run <file.pcy>` are
unchanged in shape. `<file.pcy>` is the root module; imported modules are found
relative to it. Diagnostics name the file an error was found in, with a
line and column where the error is inside a source file.

### 22.9 Deferred module and I/O features

The following are **not** implemented and must not be assumed:

- Qualified or namespaced references to imported declarations; imported names
  are unqualified.
- Selective imports, aliases, and re-exporting.
- Search paths, package manifests, and dependency resolution beyond relative
  paths.
- Metadata, recursive operations, atomic replacement, and other filesystem
  operations beyond the built-ins in Section 18.8.
- A `byte[]`-returning capture variant, stdin redirection, environment control,
  process timeouts, and changing the current directory.

- Separate compilation or incremental builds; the whole program is reloaded and
  recompiled each time.
- Compiled module caching.

### 22.10 Provisional decisions recorded

1. A file is a module; a module is identified by its canonical path.
2. Import syntax is `import "relative/path";`, resolved relative to the
   importing file and restricted to the root source's directory. A `std/` path
   is instead resolved against the standard-library root described in
   Section 22.4.
3. Imports are transitive: public declarations form one shared namespace.
4. Default visibility is private; `public` exports a declaration.
5. Import cycles are allowed.
6. Imported modules mangle top-level C names with their module number.
7. The entry point must be in the root module.
8. `read_file` is fatal on failure; `try_read_file` returns a recoverable
   `ReadFileResult`.
9. The whole program is loaded and compiled together, with no caching.
10. File and directory built-ins return predeclared `FileResult` or
    `ListDirectoryResult` values, inject their implicit prelude module only when
    a corresponding call is present, and use Go-compatible error text.
11. `try_list_directory` returns sorted entry names only; `try_remove` is never
    recursive.
12. `try_run` executes directly, inherits the environment, working directory,
    and standard descriptors, and reports normal or signal exit statuses as
    `RunResult.Ok`; only a start failure is `Failed`.
13. `try_current_directory` returns the kernel's absolute current-directory
    path, ignores `$PWD`, and has no `chdir` counterpart.
14. `try_getenv` returns `EnvResult.Set` for present variables (including an
    empty value) and `EnvResult.Unset` otherwise; it has no setter and leaves
    the environment unchanged.
15. `try_run_capture` uses `try_run` execution semantics with `/dev/null` stdin
    and separate stdout/stderr strings, capped at 16 MiB per stream; NUL and
    over-limit results are `Failed`.
16. `try_file_info` follows symlinks for kind/size/executable, reports the link
    itself through `is_symlink`, treats dangling links as `Ok` with false facts,
    and uses `lstat`/`stat` path errors. PATH lookup must require
    `is_file && executable`.
17. `try_create_temp_directory` uses non-empty `$TMPDIR` or `/tmp` with no
    fallback, validates a 64-byte ASCII prefix before filesystem access, creates
    atomically with `mkdtemp` and mode `0700`, returns an absolute path, and
    reports missing or unusable bases with Go-compatible text. The runtime
    registers no cleanup hook.

---

## 23. Enums and tagged unions (provisional)

This section records how a Percy value can hold one of several explicitly
declared alternatives. It is **provisional**: the feature is the first working
design and may evolve.

### 23.1 Enums

An enum names a fixed set of alternatives:

```text
enum TokenKind {
    Identifier,
    Integer,
    StringLiteral,
    EndOfFile
}
```

- A case is written with a comma between cases; a trailing comma is not allowed.
  An enum must have at least one case. (The reference *parser* accepts
  `enum E {}` with no cases and the reference *checker* then rejects it, so this
  sentence is enforced one phase later than it is written; the discrepancy is
  recorded in Section 17.4.)
- A value of the enum type is one of its cases. A case reference is written
  `EnumName.CaseName` and has the enum type.
- Enum types match exactly. A `TokenKind` is not an `int`, and there is no
  implicit conversion between an enum and an integer in either direction.
- Two enum values may be compared with `==` and `!=`, which compare the cases
  they denote. Relational operators are not defined for enums.
- A case name must be unique within its enum.

### 23.2 Tagged unions

A tagged union holds exactly one of its variants, and each variant may carry
fields:

```text
union Expression {
    IntegerLiteral { int value; }
    Name { string nickname; }
    Binary { Expression left; Expression right; }
    Missing
}
```

- A variant with fields is written `VariantName { type name; ... }`; a variant
  with no fields is just `VariantName`. Variants are self-delimiting, so no
  separator is needed between them. A union must have at least one variant.
  (The reference *parser* accepts `union U {}` with no variants and the reference
  *checker* then rejects it, so this sentence is enforced one phase later than it
  is written; the discrepancy is recorded in Section 17.4.)
- A variant name must be unique within its union, and a field name must be
  unique within its variant.
- A union value is a **reference** to a GC-managed object, like a struct value.
  Copying a union value copies the reference.

### 23.3 Construction

- A payload-less variant used as a value is written `TypeName.VariantName` — for
  example `Expression.Missing`. It has the union type.
- A variant with fields is constructed with named field initializers:
  `TypeName.VariantName { field = value, ... }`. Every field of the variant must
  be initialized exactly once, and each value must have the field's declared
  type. There is no positional form and no trailing comma.
- Using a payload variant without braces, or constructing a payload-less variant
  with braces, is an error.

### 23.4 Matching: safe variant inspection

`match` is the only way to reach a variant's fields:

```text
match (expression) {
    IntegerLiteral(value) {
        print(value);
    }
    Binary(left, right) {
        print("binary");
    }
    Missing {
        print("missing");
    }
}
```

- The scrutinee must be an enum or union value; otherwise it is an error.
- Each arm names a variant and may bind its fields to fresh locals in
  parentheses, in field order, with the fields' declared types. The bindings are
  visible only inside the arm body.
- A match must have exactly one arm for every variant of the scrutinee's type,
  so it is **exhaustive**. A missing arm, a duplicate arm, an unknown variant,
  and a binding count that does not match the variant's field count are errors.
  There is no wildcard arm in this revision.
- Inside an arm, only that variant's fields are bound, so reading a field that
  belongs to a different variant is impossible: the language provides no other
  way to read a payload.
- There is no `.field` access on an enum or union value. Attempting it is an
  error that points at `match`.
- The scrutinee is evaluated once.

### 23.5 Recursive and mutually recursive types

Because a union value is a reference, a variant field may be of the union's own
type (`Expression left;`) or of another struct or union type, including types
declared later or in another module. Recursive and mutually recursive types are
therefore supported and require no manual memory management.

### 23.6 Zero values and uninitialized values

- A new union object is allocated and its tag set by its constructor, so every
  constructed union value is well defined.
- Where a union value is zero-initialized (for example an unassigned array
  element), its reference is null. Matching a null union reference is a fatal,
  deterministic runtime error ("match on a null union reference"), never
  undefined behavior.
- An enum is a value type. A zero-initialized enum (for example an unassigned
  array element) is the case with tag 0, which is the first case declared.
- An uninitialized local variable of any type is not diagnosed in this revision
  (Section 18.4).

### 23.7 Equality, printing, and conversions

- Enums support `==` and `!=`; unions, like structs and arrays, do not.
- `print` does not accept enum or union values. Print the fields or the result
  of a `match` instead.
- There is no conversion between an enum and an integer, and no way to obtain a
  variant's tag as a value.

### 23.8 Visibility and modules

- An `enum` or `union` declaration may be marked `public` or `private`, with the
  same rules as structs: the default is private (module-local) and `public`
  makes it visible to other modules (Section 22).
- A type's variants are visible wherever the type is; variants are not
  separately visible. A private enum or union referenced from another module is
  a private-access error.

### 23.9 C representation

- An enum is a C `int64_t` typedef, `pcy_e_<Module>Name`, together with one
  integer constant per case, `pcy_ec_<Module>Enum_Case`, numbered in declaration
  order.
- A union is a C struct, `pcy_s_<Module>Name`, holding an `int64_t` tag member
  and every variant's fields as separate, variant-prefixed members
  (`pcy_v_<Variant>_<field>`). A flat layout is used rather than a C `union` so
  that reading a field is never undefined behavior; only the active variant's
  members are read, always after the tag is checked.
- Each variant has a constructor, `pcy_new_<Module>Union_Variant`, which
  allocates through the GC, sets the tag, and then sets the fields.
- A match compiles to an `if`/`else if` chain on the tag, not a C `switch`: a
  C switch would make a user `break` inside an arm exit the match instead of the
  enclosing loop. The tag is compared against the union's variant constants or
  the enum's case constants. Composite and imported types are mangled by module
  number like other top-level names (Section 22.6).

### 23.10 Deferred

The following are **not** implemented and must not be assumed:

- `match` as an expression, and a wildcard or default arm.
- Converting an enum to or from an integer, and iterating an enum's cases.
- Comparing unions structurally, and hashing or ordering variants.
- Variant payloads declared with anonymous struct types, tuples, or generics.
- A `switch` statement (unrelated to `match`).
- Exhaustiveness warnings when a type gains a variant in another module are
  errors rather than warnings, because matches are checked exhaustively.

### 23.11 Provisional decisions recorded

1. Enums are value types (`int64_t` tags); unions are GC-managed references.
2. Variant construction uses named fields, `Type.Variant { field = value }`, and
   a payload-less variant is written `Type.Variant`.
3. `match` is a statement and must be exhaustive, with no wildcard arm.
4. Payload fields are reachable only through `match` bindings; there is no
   field access on a union.
5. Matching a null union reference is a fatal runtime error.
6. Enums are comparable with `==`/`!=`; unions are not comparable, printable, or
   convertible to integers.
7. Union values use a flat C struct rather than a C `union`, trading memory for
   well-defined behavior.

---

## 24. Maps (provisional)

This section records the implemented string-keyed map. It is **provisional**:
the feature is the first working design and may evolve.

### 24.1 Type

- A map type is written `map[Key]Value`. The key type must be `string`; any
  other key type is an error.
- The value type may be any type except `void`: the primitive types, `string`,
  enums, structs, unions, arrays, and other maps. A `void` value type is an
  error.
- Map types match exactly. `map[string]int` and `map[string]float` are different
  types, and there are no implicit conversions between them.
- A map value is a **reference** to a GC-managed hash table, like a struct or a
  union. Assigning one map to another copies the reference.

### 24.2 Creation

`new map[Key]Value` creates an empty map:

```text
map[string]int counts = new map[string]int;
```

A freshly created map has length 0. A null map reference is never produced by
creation; where a map is zero-initialized (for example an unassigned array
element), its reference is null, and every map operation on a null reference is
a fatal runtime error.

### 24.3 Assignment: the only way to create an entry

```text
counts["total"] = 1;      // inserts a new entry
counts["total"] = 2;      // updates the existing entry, length unchanged
```

- `map[key] = value` inserts the entry when the key is absent and updates it when
  the key is present. The value type must match the map's value type exactly.
- This is the **only** operation that creates an entry.
- The map expression must be a mutable l-value, exactly as for an array element.

### 24.4 Reading and missing keys

```text
int total = counts["total"];   // fatal when "total" is absent
```

- `map[key]` reads the stored value and requires the key to be present. A
  missing key is a **fatal runtime error** ("map has no entry for key ..."), not
  a fabricated or uninitialized value. This is the deliberate consequence of the
  language having no optional or result type.
- A program checks membership before reading when a key may be absent.
- Compound assignment (`+=`, `-=`) and increment/decrement on a map entry are
  read-modify-writes, so they require the key to be present, just like a read.
- The map expression and the key expression are each evaluated exactly once.

### 24.5 Membership, length, and removal

- `has(map, key) -> bool` reports whether the key is present. It never fails for
  an absent key.
- `length(map) -> int` returns the number of entries.
- `remove(map, key) -> bool` deletes the entry when the key is present and
  returns `true`; when the key is absent it changes nothing and returns `false`.
  Removing the only entry leaves an empty map of length 0, and a later `has`
  reports false for the removed key. The remaining entries keep their values and
  remain reachable; iteration order is not specified. Removing from a null map
  reference is a fatal runtime error with the text
  `remove on a null map reference`.
- `for (string key in map)` iterates over the map's keys. The collection is
  evaluated once, and the keys are a snapshot: entries added or removed during
  the loop do not change the keys the loop visits. Iteration order is **not
  specified**. The loop variable is the map's key type, which is currently
  `string`. Reading `map[key]` inside the loop uses the ordinary missing-key
  rule, so a key removed earlier in the same loop is a fatal runtime error if
  read. Iterating a null map reference is a fatal error with the text
  `map iteration on a null map reference`.

### 24.6 Keys and equality

- Keys are compared by string **content**, not by pointer identity, so two
  distinct strings with identical contents address the same entry.
- A key may be the empty string; it is an ordinary key.
- Map keys and values are **retained, not copied**: the map stores a reference
  to the key string and copies the value's bytes. Percy strings are immutable
  and garbage collected, so a stored key can never be mutated and stays alive as
  long as the map reaches it.
- Maps cannot be compared with `==` or `!=`; map equality is not supported.
- Maps cannot be printed.

### 24.7 Aliasing

Maps are references, so assignment and function passing copy the reference. A
mutation through one name is visible through every name that refers to the same
map, and a map stored in a struct field or array element is shared the same way.

### 24.8 Runtime representation

- A map is a C `pcy_map` value: an entry count, a capacity, a value size, and
  garbage-collected arrays of keys, hashes, and value bytes.
- The runtime uses **open addressing with linear probing** over a power-of-two
  table. Keys are hashed with FNV-1a over their bytes. Removal rebuilds the same
  table from its surviving entries, so the first empty slot still proves a key
  is absent and no tombstone state exists.
- The table grows when inserting one more entry would exceed a three-quarters
  load factor, doubling its capacity and rehashing every existing entry, so no
  entry is lost. Removal does not shrink the table.
- Values are stored inline as exactly `value_size` bytes each, where the size is
  the value type's C size. The compiler passes `sizeof(ValueCType)`, so no
  unsafe type punning is used and pointer-containing values (strings, structs,
  unions, arrays, nested maps) are traced correctly by the collector.
- Allocation sizes are checked for overflow; a negative or zero value size, an
  allocation that would overflow, or a table that is too large is a fatal
  runtime error.
- No manual memory management is required from Percy programs.

### 24.9 Deferred

The following are **not** implemented and must not be assumed:

- Clearing a map, or copying a map.
- Non-string keys.
- Ordered iteration, stable ordering, or any ordering guarantee.
- Optional or result types, and therefore recoverable missing-key handling.
- Map equality, hashing, or printing.
- Any performance guarantee beyond the implemented hashing scheme, and no
  benchmark establishes a bound.

### 24.10 Provisional decisions recorded

1. Keys are `string` only; the key type is still written in the type for clarity
   and future extension.
2. `new map[K]V` creates an empty map, mirroring `new T[n]` for arrays.
3. `map[key] = value` is the only operation that creates an entry.
4. Reading a missing key is a fatal runtime error; `has` is the membership test.
5. Maps are GC-managed references with shared mutation.
6. Values are stored inline by size, so any non-`void` value type is supported
   without type punning.
7. Keys are retained by reference; the byte contents are never copied and never
   mutated.
8. Growth doubles capacity and rehashes all entries; there is no shrinking.
9. `remove(map, key)` rebuilds the table from its surviving entries and returns
   whether it deleted one. It preserves entry values and leaves capacity
   unchanged; iteration order remains unspecified.
10. Map iteration visits a snapshot of keys through `for (string key in map)`.
    The key order is unspecified, keys are retained rather than copied, and
    adding or removing entries during the loop does not change the visited set.

---

## 25. Percy-written lexer (experimental)

This section records a component that is written in Percy itself and runs under
the Go bootstrap compiler. It is **not** the production front end: `purr build`
and `purr run` continue to use the Go lexer in `lexer/`, and Sections 3–8
remain the normative description of lexical structure. The section exists so that
the artifact, its deliberate differences, and its known limits are documented
rather than assumed.

### 25.1 Location and role

The sources are:

- `selfhost/lexer/tokens.pcy` — the token vocabulary: the `TokenKind` enum, the
  `Token` struct, the `LexResult` union, and the mapping from a kind to its name.
- `selfhost/lexer/lexer.pcy` — the scanner and the public `lex` function.
- `selfhost/lexer/main.pcy` — a driver program that reads a file and prints
  tokens.

`selfhost/lexer/README.md` describes how to build and run them. This is the first
component of the eventual self-hosting compiler (Section 15); the parser, the
checker, and the code generator are still written only in Go.

### 25.2 Fidelity to the reference lexer

The Percy lexer reproduces the reference behavior described in Sections 3–8: the
same token kinds, the same token text, the same one-based line and column
positions, the same first-error behavior, and the same messages. A differential
test in `cmd/purr` compiles the Percy lexer and compares it against the Go
lexer over a corpus of hundreds of inputs; the corpus, the comparison rules, and
the results are recorded in `selfhost/lexer/README.md`.

### 25.3 Token storage

A lexing pass stores its tokens in a `Token[]` whose length is
`length(source) + 1`, together with a separate count of populated entries. The
bound is exact: every token other than `EOF` consumes at least one source byte,
so a source of *n* bytes produces at most *n* such tokens, and the single `EOF`
token needs one more slot. Only the populated prefix is ever read, so no
uninitialized token is observed, and no slot is written twice.

### 25.4 Documented differences from the reference lexer

- **Positions are counted in bytes.** The reference lexer scans a `[]rune` and
  counts columns in code points (Section 3); the Percy lexer scans bytes,
  because Percy strings are byte sequences with byte length, byte indexing, and
  byte ranges (Section 20.6). For ASCII input the two agree exactly. For input
  containing bytes at or above 128, the column numbers after those bytes differ,
  and the "unexpected character" message names a byte (`'\xc3'`) where the
  reference names a decoded code point.
- **Embedded NUL bytes.** A Percy string cannot contain a NUL byte
  (Section 20.1), so a source file containing one is truncated at that byte by
  `read_file`; the reference lexer would continue past it.
- **Fixed driver input and output.** The lexer driver still reads the fixed
  relative path `input.txt` and reports a lexical error on standard output,
  although the language now provides `argv()`, `eprint(...)`, and `exit(...)`
  (Section 18.8). Those driver capabilities are separate from the lexer itself.

None of these differences changes the language: they are properties of this
experimental implementation, and the reference lexer remains authoritative.

### 25.5 Performance

`length` and string indexing are constant-time, because the representation
stores the byte length next to the bytes (Section 20.6), so the scanner's work
grows **linearly** with the input size. Measured on the development machine by
running the compiled driver (which prints every token) with process start-up
subtracted, and the Go reference lexer on the same input:

| Source | Tokens | Go lexer | Percy lexer |
| --- | --- | --- | --- |
| 1 KB | 253 | 0.08 ms | 0.3 ms |
| 4 KB | 995 | 0.3 ms | 2.4 ms |
| 16 KB | 3963 | 1.2 ms | 7.6 ms |
| 64 KB | 15821 | 5.6 ms | 31 ms |
| 256 KB | 63281 | 22 ms | 116 ms |

A fourfold input increases the Percy lexer's time by a factor of about four,
which is linear within measurement noise. Scanning itself is now the smaller
part of the cost: a run that only lexes and prints the token count takes about
249 ms at 1 MB, while printing every token takes about 461 ms, so the driver's
output accounts for nearly half of the time on large inputs. The remaining
costs per token are its allocation (the token, the scan result, and the lexeme)
and the collector's work over them; all are linear in the number of tokens.

For comparison, the previous NUL-terminated representation, whose `length` and
indexing each scanned the whole string, took about 379 ms for 64 KB and 7.6 s
for 256 KB on the same machine, growing by a factor of about 13 to 20 for each
fourfold input. The length-carrying representation is therefore about 14 times
faster at 64 KB and about 65 times faster at 256 KB, and it removes the
quadratic term rather than merely reducing it.

### 25.6 Deferred

The following are **not** implemented and must not be assumed:

- Any part of the compiler other than the lexer: there is no Percy-written
  parser, checker, or code generator.
- Parsing, or any check that the tokens form a valid program: the driver reports
  tokens and lexical errors only.
- Command-line arguments, standard error, and program-selected exit statuses.
- Code-point (UTF-8) aware positions and messages.

---

## 26. Percy-written parser (experimental)

This section records a second component written in Percy itself, alongside the
lexer of Section 25. It is **not** the production front end: `purr build` and
`purr run` continue to use the Go parser in `parser/`, and Section 17 remains
the normative description of the grammar. The section exists so that the
artifact, its design decisions, and its known limits are documented rather than
assumed.

### 26.1 Location and role

The sources are:

- `selfhost/parser/ast.pcy` — the abstract syntax tree types and the position
  helpers that compute each node's position.
- `selfhost/parser/parser.pcy` — the parser and the public `parse` function.
- `selfhost/parser/printer.pcy` — the canonical rendering of the tree.
- `selfhost/parse.pcy` — the driver, which reads a file, lexes it with the
  Percy-written lexer, parses the tokens, and prints the result.

The driver is `selfhost/parse.pcy` rather than a file inside `selfhost/parser/`
because imports must resolve inside the directory of the file being compiled
(Section 22.4), so a driver that uses both the lexer and the parser has to sit
above both directories. `selfhost/parser/README.md` describes how to build and
run it. The parser parses one token stream and performs no module resolution,
exactly like the reference parser.

### 26.2 Fidelity to the reference parser

The Percy parser accepts the grammar of Section 17, applies the precedence and
associativity of Section 17.3, and produces the same tree as the Go reference
parser: the same node kinds, the same fields, the same positions, the same
fail-fast diagnostics, and the same messages. A differential test in
`cmd/purr` compiles the parser and compares its rendering of the tree against
the reference implementation's rendering of the same source, over a corpus that
includes every grammar production, every precedence boundary, deeply nested
constructs, malformed input, every fixture, and the self-hosted sources;
`selfhost/parser/README.md` records the corpus and the results.

### 26.3 The abstract syntax tree

- The tree mirrors `parser/ast.go`: declarations, types, statements, and
  expressions, with a position for every node. It carries no semantic
  information and resolves no names.
- A node that needs a lexeme keeps the lexer's token, which already carries the
  kind, the text, and the position, so no lexeme or position is stored twice. A
  node's position is computed from the token that begins it, by the same rules
  the reference AST uses.
- **Absence is explicit.** Percy has no null value: a local declared without an
  initializer is undefined rather than empty, and no literal denotes "no object".
  The optional parts of the grammar — an else branch, a variable initializer, a
  return value, a for-loop clause, a function's return type — are modelled as
  unions with an `Absent` case and a `Present` case, so a `match` must handle
  absence and no code path can forget it. A null or optional type in the language
  would be an alternative and is **deferred** (Section 16).
- Failure is a value: every step that can fail returns a result carrying either
  the value or a `ParseError`, and the first error wins, as in Section 17.4.

### 26.4 Documented differences

The parser introduces no difference of its own. Because the driver lexes with the
Percy-written lexer, the differences recorded in Section 25.4 appear here too: a
column after a byte at or above 128 can differ from the reference lexer's
code-point column, and an error message that quotes such a byte names the byte.
The differential test therefore requires exact equality for input whose bytes are
all ASCII, and compares the AST shape and error positions for other input.

### 26.5 Performance

Parsing is roughly linear in the input size. Each AST list is allocated with a
capacity derived from the extent of the enclosing delimited group — the tokens up
to the first unmatched closing delimiter — rather than from the size of the file,
so a small list inside a large file does not allocate space proportional to the
whole file. Measured on the development machine, including the cost of rendering
the tree and starting the process, parsing takes about 15 ms for 11 KB, 111 ms for
109 KB, and 423 ms for 436 KB of generated declarations.

### 26.6 Deferred

The following are **not** implemented and must not be assumed:

- A Percy-written semantic checker, code generator, or compiler driver. This
  section covers the parser and its tree only.
- Module resolution, import loading, and multi-file parsing.
- Recovery from a syntax error: the parser reports the first error and stops.
- A null or optional type in the language, which would replace the explicit
  `Absent`/`Present` unions of Section 26.3.

---

## 27. Percy-written semantic checker (experimental)

This section records a third component written in Percy itself, alongside the
lexer of Section 25 and the parser of Section 26. It is **not** the production
front end: `purr build` and `purr run` continue to use the Go checker in
`checker/`, and Sections 18 and 22–24 remain the normative description of the
rules. The section exists so that the artifact, its design decisions, and its
known limits are documented rather than assumed.

### 27.1 Location and role

The sources are:

- `selfhost/checker/model.pcy` — the data model: types, variant and struct
  definitions, and the optional wrappers.
- `selfhost/checker/state.pcy` — symbols, scopes, functions, the checker state,
  name and type resolution, and diagnostics.
- `selfhost/checker/expr.pcy` — expression checking.
- `selfhost/checker/stmt.pcy` — statement checking and the conservative
  control-flow analysis.
- `selfhost/checker/checker.pcy` — the five passes and the public entry points.
- `selfhost/check.pcy` — the driver.

`selfhost/checker/README.md` describes how to build and run it. The checker driver
still checks exactly the two modules it is given — `input.txt` as the root and
`input2.txt` as an import — so that cross-module checking can be exercised without
a loader. The Percy-written loader under `selfhost/loader` discovers imports and
feeds the checker directly through `selfhost/loadunit.pcy`. Root paths may be
relative: `resolve_root` resolves a relative spelling against the kernel's
current-directory query the way the reference's `canonicalPath` does with
`filepath.Abs`, so the loader language parity with the reference is complete
(Sections 22.2 and 22.4).

### 27.2 API

```percy
public fn check_modules(Module[] modules, int module_count) -> CheckResult
public fn check_program(Module module) -> CheckResult
```

`Module` is the parser's `parser.Module` plus the sizes of the annotation tables,
which come from the parser's result. `CheckResult` is `Success`, carrying a
summary of the modules, named types, functions, and checked bodies together with
a `SemanticModel`, or `Failure`, carrying `ErrorKind`, file, position, and
message. Checking is fail-fast: the first error is returned, as in the reference.
The checker keeps no state between calls.

### 27.2.1 The semantic result

A successful check produces a `SemanticModel`: the facts a later phase needs so
that it can generate code without repeating name resolution or type checking. It
mirrors the reference checker's `Result`, which associates each fact with an AST
node:

| Fact | Reference | Percy |
| --- | --- | --- |
| An expression's type | `ExpressionTypes` (by node) | `ExprInfo.type` at the node's id |
| A variant reference | `VariantRefs` (by node) | `ExprInfo.variant` |
| A resolved name | `Symbols` (by identifier node) | `ExprInfo.symbol`, which also carries the callee's signature and built-in |
| A declared type reference's type | `TypeRefs` (by node) | `ModuleModel.type_refs` at the node's id |
| A named declaration's type | `TypeDecls` (by node) | `ModuleModel.types`, keyed by name |
| A function declaration's signature | `FunctionDecls` (by node) | `ModuleModel.functions`, keyed by name |
| Types and functions visible to the root module | `Types`, `Functions` | `visible_types`, `visible_functions` |
| The built-ins | `Builtins` | `builtins` |

A declaration is keyed by name rather than by node because duplicate names in one
module are rejected, so a name identifies a declaration exactly as its node does;
this is the same lookup the checker itself uses (Section 27.3). An absent entry
means the same thing as an absent map entry in the reference: the node was not
annotated, which is why an expression that is never checked, such as the type
name in a qualified variant reference, has no type.

### 27.2.2 Node identity

Associating a fact with a node requires a key that survives nesting, repetition,
and multiple modules. The reference uses the node's address, which Percy cannot
compare or hash. Three alternatives were considered:

- **Annotate the AST nodes with a stable integer id**, assigned by the parser at
  construction: chosen. A consumer reads the id from the node it is already
  walking and indexes the model, with no ordering assumption and no dependence on
  source coordinates.
- **Key by source position**, possibly with a kind: rejected, because several
  nodes share a position — a member access and its receiver start at the same
  column, as do a call and its callee — and positions are not semantic identity.
- **Parallel arrays in traversal order**: rejected, because it would couple a
  consumer to the checker's internal visit order, so any change to that order
  would silently misassociate facts.

Ids are assigned per module and are unique within one parse: the parser reports
how many it assigned, and the checker sizes its tables exactly. A node's id is
therefore meaningful together with its module, which a per-module generator
naturally has.

### 27.3 Types, symbols, and scopes

- Named types carry an integer id and are compared by it; array and map types are
  compared through their parts. The reference interns composite types and compares
  every type by pointer, which yields the same answers: composite types are equal
  exactly when their parts are, and named types are equal exactly when they are
  the same declaration.
- Absence is a value: an absent type is the `None` kind, and an absent payload or
  parent is the `Absent` case of an optional union. Percy cannot construct a
  struct value recursively, so optional payloads are unions rather than
  placeholder objects.
- Scopes are the reference's: a scope is a name table plus an optional enclosing
  scope, a declaration is refused when the name is already declared in that same
  scope, and a lookup walks outward, which is what allows shadowing.
- A declaration is resolved by its module and name rather than by AST node
  identity, which Percy cannot key a map by; duplicate detection makes the pair
  exact.

### 27.4 Rules implemented

The checker performs the reference's five passes in the reference's order —
collect declarations, resolve struct fields, resolve union variant fields,
resolve function signatures, check bodies — each walking the modules and each
module's declarations in source order, and reports the first error. Every rule of
Sections 18 and 22–24 that the reference enforces is implemented with the same
diagnostic at the same position, including declaration and duplicate detection,
name and type resolution, private-access detection, `void` where a value type is
required, non-`string` map keys, function signatures and calls, struct literals
and field access, enum and union variant references and construction, `match`
exhaustiveness and bindings, scoping and shadowing, assignment and compound
assignment, every unary and binary operator, arrays, maps, strings, the built-ins,
conditions, `return`, and the conservative return-path analysis.

The reference's guards against a nil node (a nil declaration, identifier, field,
parameter, or arm, an unsupported node kind, or a function without a body) are not
implemented, because a tree produced by the parser can contain neither a nil node
nor a missing block, so those branches are unreachable for the reference as well.

### 27.5 Differential testing

A differential test in `cmd/purr` compiles the checker and compares its
rendering — the outcome, the first error's category, position, and message, and
the declaration counts on success — against the reference implementation's
rendering of the same input, over a corpus that includes every construct, every
operator and assignment matrix, every collection operation, malformed input,
cross-module cases, every fixture, and the self-hosted sources.
`selfhost/checker/README.md` records the corpus and the results.

### 27.6 Deferred

- **Code generation.** The semantic result of Section 27.2.1 carries every fact
  the reference generator reads. The first layer of a Percy-written generator —
  naming, the C type mapping, escaping, and output accumulation — and the emitters
  that consume this result are described in Section 28. The contract they rely on is
  documented in `selfhost/checker/README.md`.
- Command-line arguments, standard error, and a program-selected exit status
  (Section 16).
- Recovery from an error: the parser and the checker both report the first error
  and stop.

---

## 28. Percy-written C generator (experimental)

Section 19 describes the compilation model, and Section 27 describes the
Percy-written checker that resolves a program. This section describes the
Percy-written code generator: the layer that turns resolved names and types into
C text and the bounded accumulation it writes into, the declaration emitter, the
expression emitter, the string literal pool, the statement and function-body
emitter, and the translation unit assembly. The Percy-written module loader under
`selfhost/loader` supplies the module set, accepting absolute and relative root
paths with the reference's `filepath.Abs`-shaped resolution; its README records
the exact parity and the remaining exclusions.

### 28.1 Location and role

The sources are:

- `selfhost/codegen/names.pcy` — name mangling, the C type mapping, and
  string-literal escaping, mirroring `codegen/names.go` and `codegen/cstring.go`.
- `selfhost/codegen/output.pcy` — bounded output accumulation and finalization.
- `selfhost/codegen/errors.pcy` — the failure type every stage reports.
- `selfhost/codegen/declarations.pcy` — the declaration emitter.
- `selfhost/codegen/expressions.pcy` — the core expression emitter.
- `selfhost/codegen/literals.pcy` — the string literal pool.
- `selfhost/codegen/statements.pcy` — the statement and function-body emitter.
- `selfhost/codegen/unit.pcy` — the entry point rule and the translation unit
  assembly.
- `selfhost/codegen.pcy` — the helper probe driver.
- `selfhost/declarations.pcy` — the declaration driver.
- `selfhost/expressions.pcy` — the expression driver.
- `selfhost/functions.pcy` — the function driver.
- `selfhost/unit.pcy` — the unit driver.

`selfhost/codegen/README.md` describes how to build and run each driver, the
directive interface the helper probe exposes, and the measured costs. The pool has
no driver of its own: it is exercised through the expression driver, which prints
the declarations its renderings produced.

Five drivers exist because the layers are reached differently. The helper probe
reads directive lines from the fixed relative path `input.txt` and prints one
result line per directive, so that every helper is reachable without a program to
walk. The declaration driver reads the two module paths the checker's driver
reads, runs the same front end, and prints the declaration section. The expression
driver reads the same two modules and prints the rendering of every expression in
their function bodies, one line per expression node. The function driver reads the
same two modules and prints the pooled declarations and the function definitions
those bodies produced. None is the finished compiler stage, which will emit a whole
translation unit for a program.

### 28.2 API

`names.pcy` exposes the reserved prefixes and standalone generated names, the
derived name forms, `c_type`, and `c_string_literal`:

- `c_type(type) -> CTypeResult` where `CTypeResult` is `Ok { text }` or
  `Failed { message }`. The absent type has no C representation and maps to
  `Failed`; the message carries no position, because it is the caller that knows
  where the type was written.
- `c_string_literal(literal) -> CStringLiteral` where `CStringLiteral` is
  `{ escaped, length }`. It has no failure case: the reference decoder reports an
  error for an unsupported escape, but the lexer rejects every unsupported escape
  before the parser or the generator sees the token, so decoding cannot fail. The
  helper decodes with the parser's `decode_string`, which is exported for it, so
  that the two decodings cannot drift.

- `header_file_name()` and `alloc_function()` are the two runtime interface names
  the declaration sections mention: the header they include and the allocation the
  generated constructors call.

`output.pcy` exposes `new_output`, `output_write`, `output_indent`, `output_line`,
each returning `OutputResult`, and `output_text`.

Nothing in this layer inspects a program, resolves a name, or infers a type: every
helper maps a name, a module, a resolved type, or a literal token to C text. The
declaration emitter's own API is in Section 28.6, and the core expression
emitter's in Section 28.7.

### 28.3 C type mapping and name mangling

The mapping and the mangling are the ones in Section 19.1 and Section 19.7,
derived from the reference generator rather than restated from the language:
primitives map to `int64_t`, `double`, `bool`, `const pcy_string *`, and `void`;
a struct or union maps to a pointer to `pcy_s_<module><Name>`; an enum maps to the
typedef `pcy_e_<module><Name>`; and an array or a map maps to `pcy_array *` or
`pcy_map *`. The root module is unmangled and an imported module is qualified by
its id, which cannot collide with a root-module name because a Percy identifier
cannot begin with a digit.

### 28.4 String literal escaping

A literal token is decoded and its bytes are re-encoded for C: quote, backslash,
newline, tab, carriage return, and question mark become their escape; printable
ASCII is emitted verbatim; every other byte becomes a three-digit octal escape,
which cannot merge with a following digit. The reported length is the number of
decoded bytes, excluding the terminator C appends.

### 28.5 Output accumulation

Percy strings are immutable, so appending to a growing buffer costs the size of
the output per append. Output is therefore accumulated as a bounded array of
chunks — one chunk per completed line — and finalized by joining the chunks in
halves, which copies the text once per level of recursion. The caller sizes the
chunk array, and capacity is tested before any state changes, so a line that does
not fit is rejected whole rather than half recorded: `OutputResult.Overflow`
means the write did not happen and the caller must abandon generation.

`selfhost/codegen/README.md` records the measurements: balanced joining grows
linearly, where joining left to right grows quadratically.

### 28.6 The declaration emitter

`selfhost/codegen/declarations.pcy` emits the sections the reference generator
writes before any function body, in its order and with its spacing: the
generated-file comment and runtime include, forward typedefs, enum declarations,
union tag constants, function prototypes, struct definitions, union definitions,
struct constructors, and union constructors. `selfhost/declarations.pcy` is its
driver: it reads two modules, runs the Percy front end, and prints the section.

The API is `emit_declarations(model)`, which sizes the output exactly, and
`emit_declarations_with_capacity(model, capacity)`, which emits into a chosen
size so that a capacity known to be too small can be supplied and its failure
observed. A result is either the section with its line and capacity counts, or a
failure carrying a position and a message. A declaration the checker did not
record is a failure, never a declaration: the emitter never turns a missing
annotation into plausible output, and an emission that cannot be completed
produces no section at all.

Every name comes from Section 28.3 and every type from the semantic model of
Section 27.2.1. The emitter resolves no name, infers no type, and reads no source
text.

**Capacity.** The output accumulator of Section 28.5 is bounded, so the number of
lines the section will need must be known before it is written. The emitter runs
the same traversal twice: a dry run counts the lines through the same calls that
write them, and the real run is given exactly that many chunks. The count is exact
because one emitted line is one chunk — a line ends with a newline, and a newline
completes exactly one chunk — and because every section rule, including whether a
section is followed by a blank line, is decided by the same line counter the dry
run advances.

### 28.7 The core expression emitter

`selfhost/codegen/expressions.pcy` renders the expressions the reference generator
handles with a recursive walk and parentheses: integer, floating-point, boolean, and
string literals; identifiers; unary `-`, `!`, `++`, and `--`; binary `+`, `-`, `*`,
`/`, `%`, `<`, `<=`, `>`, `>=`, `==`, `!=`, `&&`, and `||`; calls; member access and
qualified variant references; struct and variant literals; array and map creation;
indexing; and assignment. Every unary and binary operation is parenthesized, so the generated C never
depends on C's precedence matching Percy's. A string literal renders as a reference to
its pooled object, described in Section 28.8.

A literal is emitted as its source spelling, exactly as the reference emits it, so
no rounding, no exponent form, and no change of precision can be introduced by
generation; the language defines no exponent notation and no form that C would
spell differently. An identifier is emitted as a variable name and needs no lookup,
because the checker rejects a name that is not a local variable or parameter in
expression position.

Three binary operators are string operations: `+` concatenates and `==` and `!=`
compare content, through the runtime helpers, because a Percy string is a
length-carrying pointer. The left operand's resolved type decides that, and it is
the only semantic fact the emitter reads, which mirrors the reference exactly.

The API is `emit_expression(context, expression)`, where the context carries the
semantic model and the index of the module the expression belongs to: the index
selects the module's annotations, and the module's id, which the model carries, is
what names are mangled by. A result is the rendering or a failure, and a failure is
propagated from the expression that contains it, exactly as the reference reports a
child's error from its parent, so a partly rendered expression is never returned.

**Calls** are resolved through the checker's annotations rather than from source
text: the callee's symbol names the function it resolved to, and its built-in field
distinguishes a built-in from a user function. A user call becomes
`<mangled name>(<arguments>)`, with the name mangled by the module that declared the
resolved function. The built-ins are expanded: `print` and `eprint` become comma
expressions of the runtime helpers for each argument's type, separated by the
space helper and terminated by the newline helper, which has type void and is the
built-in's own type; `length` becomes the array, map, or string length helper
chosen by the argument's type; `push` becomes the append helper with the value
materialized as a compound literal of the array's C element type, so the helper
receives a stable address and copies it; and `has`, `remove`, `substring`,
`read_file`, `argv`, and `exit` are one runtime call each. The parser's
`$iter_items` call renders as its argument for an array and as the map-keys
helper for a map. Every prelude built-in is a call to its
non-static generated helper, which builds the result union from the runtime's
success flag and payload or message. Arguments
are rendered left to right and the first failure among them stops the call, so a call
is never emitted with a hole where an argument failed. The built-ins whose argument
is a container choose their length or membership helper from the argument's type, and
their argument can be constructed in the same expression because `new` is rendered.

**Member access** renders as `<receiver>->pcy_f_<field>`, unless the checker recorded
the member as a qualified variant reference, in which case an enum case renders as its
tag constant and a payload-less union variant renders as a call to its constructor.
**Struct and variant literals** render as calls to the generated constructors, with
their values reordered into field declaration order, which is also the order their
string literals are pooled in. **Array creation** renders as a runtime allocation
whose element size is the element type's C size, and an array literal as one
runtime call carrying a C compound literal of its values, which the runtime copies
into a fresh array. An array slice is one runtime call that copies the requested
range into a fresh array. **Map creation** as an empty map
whose values are stored inline at the value type's size. **Indexing** renders as a
runtime accessor: a string index yields a byte value, and an array or map index
dereferences the accessor's pointer, which is a C l-value, so a target and index are
evaluated once whether the index is read or written.

**Assignment** renders a plain map-entry target through the runtime setter, which
inserts or updates the entry and passes the value by address through a compound
literal; every other plain assignment and every numeric compound assignment keeps
the reference's parenthesized C form. A string `+=` becomes the runtime append applied
to the address of the target, so an index target is evaluated once. Increment and
decrement are ordinary unary expressions over the same l-value forms and need no
separate path.

An expression is a fragment, not a line, so it is returned as a string rather than
written through the output accumulator of Section 28.5. Rendering a node
concatenates its children's text, which is the reference's own shape: for a chain
of depth *d* it copies about *d* squared characters in total. Matching the
reference byte for byte means inheriting that cost, and the differential suite
measures it rather than hiding it.

### 28.8 The string literal pool

`selfhost/codegen/literals.pcy` holds the string literals a translation unit uses.
A literal is interned where it is rendered, so the entries are in first-use order,
and two literals that share a C spelling share one object, which is exactly the
reference's rule. The order is the reference's rendering order, which is source
order for every construct except a struct or variant literal: the reference renders
those values in field declaration order rather than source order, so a literal
written last there can be the first pooled entry.

The pool names its objects `pcy_literal_<n>`, one-based, using the helper of
Section 28.3, and expression emission refers to one as `(&pcy_literal_<n>)`.
`literal_pool_text` returns the declarations, each line built from the escaped form
of Section 28.4:

	static const pcy_string pcy_literal_<n> = { <length>, "<escaped>" };

with one blank line after them, and the empty string for a program with no
literals. In a generated file they belong after the constructors and before the
function bodies, which is where the reference writes them; `literal_pool_lines`
reports how many lines they occupy, so a caller that writes them into an output of
its own can size that output exactly.

The pool is bounded and the caller sizes it. A sound bound is the number of
expression nodes in the modules being generated, because every literal is an
expression node and the parser reports how many it assigned; the expression driver
sums each module's count. A literal that does not fit is reported at the literal,
and the entries that did fit are the reference's entries in order: a pool that
cannot hold every literal would refer to objects that were never declared, so the
caller must abandon generation.

Two states cannot arise and are therefore not tested: a missing entry, because
resolving a literal interns it, and an overflow of the declarations' own output,
because that output is sized from the pool.

### 28.9 The statement and function emitter

`selfhost/codegen/statements.pcy` renders the body of every function.
`emit_function_bodies(model, pool)` returns the whole body section - one definition
per function declaration, in module and source order, each followed by a blank line
- or a failure, which means no bodies were produced. The string literals the bodies
use are interned into the pool the caller supplies, in the order the reference
interns them.

The statements are a block, a local declaration, an expression statement, `if` with
its `else` and `else if` forms, `while`, `for`, `break`, `continue`, `return`, and
`match`. Braces, indentation, blank lines, and parentheses are the reference's.
`break;` and `continue;` are emitted as the language's own statements. A `match`
becomes an `if`/`else if` chain on the tag so a `break` inside an arm still targets
the enclosing loop; the final `else` fails through the runtime, which the checker's
exhaustiveness rule makes unreachable.

A condition keeps the parentheses of a compound expression and gains them when it
is a bare identifier or a literal, which is the reference's rule; a condition that is
an assignment keeps an extra layer of parentheses, because C's `-Wparentheses` warns
about an assignment used as a condition without them.

A `match` evaluates its scrutinee once into a temporary named `pcy_match_<n>`,
numbered across the whole unit in emission order, checks a union scrutinee for null
before reading its tag, and turns each arm into an `if`/`else if` branch that binds
the variant's fields, casts each unused binding to void, and emits the arm's
statements; the final `else` is the defensive invalid-tag failure.

A statement whose expression the expression emitter cannot render is reported with
that expression's failure and produces no bodies, so an incomplete body can never be
reported as rendered. The body section is not a translation unit: a
unit is the declaration sections of Section 28.6, then the pool of Section 28.8,
then these bodies, then the entry point, which is deferred.

**Capacity.** A body's line count is only known once it has been rendered, so the
module renders twice: a dry run counts the lines through the same calls that write
them, and the real run is given exactly that many chunks. The two runs are the same
traversal with the same rules, and the match temporaries are numbered identically
because the counter starts at zero in each run.

### 28.10 The translation unit

`selfhost/codegen/unit.pcy` renders a complete C translation unit:
`emit_translation_unit(model)` returns `Success { text; lines }` or a failure, and a
failure means no unit was produced.

The sections are the reference's, in its order and with its blank lines: the
generated-file comment, the `#include` of the runtime header, and a blank line,
followed by the declaration sections of Section 28.6; the pooled literal
declarations of Section 28.8, with one blank line after them or nothing at all for a
program with no literals; one definition per function from Section 28.9, each
followed by a blank line; and the C entry point, which calls the runtime
initialization, saves `argc`/`argv` for `argv()`, then calls the root module's
`pcy_fn_main` and returns 0.

**The entry point rule** runs before anything is emitted, exactly as the reference
runs it, so a program with both an invalid entry point and an expression the emitter
cannot render reports the entry point, and a rejected program produces no C. The rule
requires a zero-parameter, void-returning `main` in the root module, which is the
module at index zero; an imported module's `main` is never an entry point, and the
compiler never invents one. The failures are, with the root module's path as their
file: `program has no entry point: define fn main() in the root module` at 1:1,
`entry point main must take no parameters`, `entry point main must not return a
value, but returns <type>`, and `entry point main was not checked`. The entry point
rule is the only failure that carries a file; every other failure belongs to the
module being emitted and reports its position alone, as in the reference.

**The pool's dependency on the bodies** is why the bodies are rendered before the
text is assembled even though the pool precedes them in the file: a literal is
interned where it is rendered. The unit emitter renders the bodies exactly once and
concatenates the parts once each; rendering them again to discover the pool would
render every expression twice and intern every literal twice.

### 28.11 Differential testing

The differential tests in `cmd/purr` compare the Percy-written generator with
the reference. The helper test compares values the reference produced rather than a
copy of its logic: for every literal of the corpus the harness reads the pooled
declaration out of the reference's own output and compares both the escaped text
and the byte length, and every predicted name and complex C type spelling is
required to appear in reference C for a program that uses it.

The declaration test compares the section itself, byte for byte. The reference
emits a whole translation unit, so the harness separates the section
structurally: it ends at whichever comes first of a pooled literal declaration and
a function definition, neither of which can be confused with a constructor or
depends on a literal being present. Programs the reference rejects for its
entry-point rule, which this phase does not implement, are verified by deriving
the section instead: prepending an empty `main` adds exactly one prototype line
and nothing else.

The expression test compares renderings node by node. The driver prints one line
per expression node in emission order, and the harness walks the reference AST in
that same order and pairs the two lists, so a wrong node, order, position, or kind
cannot pass. A rendering is compared when the reference's own output contains it in
an extractable position, which for this phase is a print argument: the balanced
parenthesized text after a print helper's opening parenthesis, in emission order.
Every expression kind is implemented, so the emitter's failure message no longer
describes a remaining kind.

The pool is compared as well: the reference writes the declarations between the
declaration sections and the first function body, and the harness compares exactly
those lines, together with the expression lines that produced them. The function
harness compares whole definitions: the pool and the bodies the probe rendered
against the same two regions of the reference's own output, byte for byte. The unit
harness compares the complete translation unit, one comparison per program covering
the header, the declaration sections, the pool, the bodies, and the entry point at
once. The call harness compares whole units for programs whose expressions are calls
and, because such a program can now print, compiles, links, and runs both generated
programs and compares what they write, their standard error, and their exit status. A
program the entry point rule rejects is compared through its error, so it is never
counted as a unit comparison. The fixture harness hands every top-level fixture under
`tests/` to the Percy backend: each fixture must match the reference's unit and
produce its expected output when compiled and run.

`selfhost/codegen/README.md` records the corpora and the results.

### 28.12 Deferred

- **Writing and building the unit.** The unit driver prints the complete C to
  standard output; nothing writes a file, invokes a C compiler, or sets a process
  exit status, because the self-hosted runtime offers none of those.
- Driver integration of process launch and the file-writing and directory
  operations; the self-hosted driver does not use them.

Percy is not self-hosting. The lexer, the parser, the checker, the module loader,
and the generator's helper, declaration, expression, literal-pool, statement, and
unit layers are written in Percy, and every expression kind the language has is now
emitted; but production
integration, the pipeline that writes and compiles the output, and the production
compiler are Go. The Go compiler must therefore remain
the bootstrap reference until the Percy-written compiler can compile its own source
through a Percy-written pipeline and reproduce the same behavior.


---

## 29. Percy-written `purr` (experimental; frozen under the `purr` name in 9.9)

`purr.pcy`, `purr/cli.pcy`, `purr/build.pcy`, `purr/new.pcy`, and
`purr/project.pcy` are the toolchain written in Percy. After the 9.9 freeze the
binary built from `purr.pcy` takes over the `purr` name, and the Go CLI at
`./cmd/purr` is frozen as the bootstrap and testing reference; the harnesses
still label pipeline-specific test builds `purr-pcy`, while the binary's own
help and diagnostics always name the program `purr`. Building the Percy `purr`
still requires the Go bootstrap. The sidecar supports `help`, `new`, `build`,
and `run`, including current-directory binary project mode. Library project
builds remain deferred.

`build` links the Percy-written loader, lexer, parser, checker, and generator
in process, discovers `CC` or `cc`/`gcc`/`clang` with PATH rules matching Go's
`exec.LookPath` (relative PATH results are rejected as Go's `ErrDot`), reads
`pkg-config bdw-gc` flags, writes the generated C and embedded runtime to a
private temp tree, invokes the C compiler, and validates the output.

`run` builds into a `purr-run.` temporary directory, executes the program with
inherited standard streams, propagates its status, and cleans up
non-recursively.

`new` accepts the 9.7 argument grammar. `-h` and `--help` are recognized
anywhere in the `new` argument list, print the dedicated project-scaffolding help
to stdout, and exit 0 without touching the filesystem; every other argument is
ignored when help is requested. The help text is:

```text
Percy project scaffolding

Usage:
  purr new [--lib] <name>

Options:
  --lib    Create a library project instead of a binary
  -h, --help
```

Without help, `new` still requires exactly one name, accepts `--lib` once, and
reports usage errors on stderr with exit 2.

### 29.1 Project mode

Project mode activates only for `purr build` or `purr run` with no source
argument, no `-o`/`--output` option, and a `purr.toml` in the **current
directory**. There is no parent-directory search. The manifest is parsed with
the strict subset parser in `purr/manifest.pcy`, and exactly one of
`src/main.pcy` (binary) or `src/lib.pcy` (library) must exist.

For a binary project named by the manifest:

- `purr build` writes `target/<name>`, creates `target` with mode `0755`
  (subject to the umask) when absent, and prints `built target/<name>`.
- If `target` exists and is not a directory, the build fails with
  `purr build: target is not a directory`; the existing path is untouched.
- `purr run` builds the same target and executes it with inherited standard
  streams, propagating the child's status. The built target remains.
- A failed build removes a partial output that this invocation created and
  removes a `target` directory that this invocation created once it is empty.
  A pre-existing target, its contents, and a pre-existing output are never
  removed.

A library project is deferred: `purr build` reports
`purr build: library builds are not implemented yet` and `purr run` reports
`purr run: library projects cannot be run`; neither creates `target`.

Project-discovery failures use the command prefix and exit 1:

- a manifest read or parse failure reports the runtime or parser message after
  `purr build: ` or `purr run: `;
- both source files report `project has both src/main.pcy and src/lib.pcy`;
- neither source reports `project has neither src/main.pcy nor src/lib.pcy`.

Without `purr.toml`, the existing `missing source file` usage error and status 2
are preserved. An explicit source argument, or any output option without a
source, retains source-mode parsing and never enters project mode.

The sidecar intentionally differs from the Go CLI in four tool-behavior details:

- combined compiler output is captured stdout followed by captured stderr,
  without a separator; real GCC and Clang put diagnostics on stderr only;
- a compiler killed by a signal reports `exit status <128+n>` rather than Go's
  `signal: <name>`;
- the private temp directory is named `purr-build.<suffix>` rather than
  `purr-build-<digits>`;
- cleanup is non-recursive and reports leftovers as
  `note: could not remove ...` lines instead of Go's silent `RemoveAll`.

The compiler is executed through a fixed `/bin/sh` `cd` plus `exec` wrapper so
its working directory matches Go's build-tree `command.Dir`; the compiler
argument vector is unchanged. These differences do not change the language.

### 29.2 `purr test`

`purr test [--native] [--list] [pattern]...` runs a project's tests with the
native backend. It requires a `purr.toml` in the current directory and accepts
both binary and library projects; the library project's own entry point is
irrelevant because each test is a standalone program.

- Tests are the top-level `.pcy` files in `tests/`, run in bytewise filename
  order. Subdirectories are not searched, and a non-`.pcy` entry is ignored.
  A project without a `tests` directory prints `no tests found` and exits 0.
- Positional patterns select by file name. A pattern without `*` or `?` is a
  substring test; one containing either character is a glob over the whole
  name (`*` any run, `?` any single byte). Several include patterns are an OR;
  a pattern with a leading `!` excludes matches instead, and exclusions win.
  No include patterns selects everything. `--list` prints the selected names
  one per line without compiling, or `no tests found` when the selection is
  empty, and exits 0.
- A test whose source contains a line comment whose text starts with
  `purr:skip` is skipped: the rest of that line, trimmed, is its reason. The
  marker is recognized only as `// purr:skip`, `// purr:skip <reason>`, or with
  a tab separator; a skipped test is never compiled or run. `--list` appends
  ` (skip)` or ` (skip: <reason>)` to its name, and a run prints
  `skip  <file>` with the reason in parentheses.
- Each non-skipped test is an ordinary Percy program with a
  zero-parameter, void-returning `main`. It is compiled with the in-process
  native backend into a private `purr-test` temporary directory, run with
  `/dev/null` stdin and captured stdout/stderr, and counted as passed exactly
  when it exits with status 0.
- The report is on standard output. A passing test prints `ok    <file>`; its
  captured output is discarded. A failing test prints `FAIL  <file> (status
  <n>)`, followed by `stdout:` and `stderr:` sections when the test wrote
  either. A compile failure prints `FAIL  <file> (build)` and the compiler
  diagnostics. A launch failure uses `(run)`.
- The command ends with
  `<n> test(s): <passed> passed, <failed> failed, <skipped> skipped` and a
  final `ok` or `FAILED` verdict. It exits 0 when no test failed, even when
  tests were skipped, and 1 otherwise. `-h`/`--help` prints the dedicated help
  text; an unknown option or a bare `!` is a usage error with exit 2.
- Every executable and the private directory are removed before returning.
  Cleanup failures are reported as non-fatal `note: could not remove ...`
  lines on standard error, as are build warnings.
- Test files are ordinary modules rooted at `tests/`, so their imports obey the
  normal resolution-root rule: they can import other files under `tests/` and
  standard-library modules, but a test cannot currently reach `../src/lib.pcy`.
  A project-wide resolution root for tooling is deferred.

`std/test.pcy` is the assertion helper for these programs. It is MIT-licensed
and provides `assert(condition, message)`, `assert_equal_int(actual, expected,
message)`, `assert_equal_string(...)`, `assert_equal_bool(...)`, and
`fail(message)`. A failed assertion writes `assertion failed: <message>` (and
the expected/actual values for the typed helpers) to standard error and exits
with status 1.

### 29.3 `purr fmt`

`purr fmt <path>... [--check]` formats one or more paths in place. A file is
formatted as given, regardless of extension; a directory contributes every
`.pcy` file beneath it in sorted depth-first order. Symbolic links are not
followed, so a walk cannot cycle. The source is first validated with the
Percy-written lexer and parser; an invalid file is reported and left
byte-for-byte unchanged. Formatting itself is token based, so line comments
survive even though they are absent from the AST.

The canonical shape is:

- four spaces per indentation level, with braces always opening an indented
  line and closing on their own line;
- one statement or declaration per line, except that semicolons in a `for`
  header stay on one line;
- one space around binary operators and assignment, no space inside `(`,
  `[`, `]`, or `)`, no space before `,` or `;`, and one space after a comma
  that stays on a line;
- a comma at statement level (enum cases, struct-literal fields, multi-line
  array literals) ends its line;
- `if (`/`while (`/`for (`/`match (` keep the language's space before `(`,
  while calls and declarations do not;
- at most one blank line is kept between constructs, trailing spaces are
  removed, and the file ends with exactly one newline;
- `//` comments are emitted as whole lines at the current indentation. A
  trailing comment that shared a line with code is moved to the following
  line.

Array and struct literals are expanded vertically rather than wrapped or kept
inline, and long expressions are not line-wrapped. The formatter is
idempotent: formatting canonical text again produces identical bytes.

Without `--check`, each selected file is rewritten only when the result
differs from the input, and success is silent. With `--check`, nothing is
written: each file that would change is printed on its own line and the
command exits 1 when any file differs, or exits 0 silently when every file is
canonical. Paths are processed in argument order; a directory with no `.pcy`
files contributes nothing and is a success. A missing input path, an
unreadable file, a parse error, or a write error reports a diagnostic and
exits 1. `-h`/`--help` prints the dedicated help text; an unknown option or no
path is a usage error with exit 2.

Line wrapping, atomic replacement, and a `.pcy`-only filter for directly named
files remain **deferred**.

### 29.4 `purr.toml`

The project manifest is a strict, line-oriented subset of TOML. The parser is
`purr/manifest.pcy`; its original API, `parse_manifest(text)`, returns the
package name and version, and the additive `parse_full_manifest(text)` also
returns the `[dependencies]` entries in file order.

The accepted shape is:

```toml
[package]
name = "demo"
version = "1.0.0"

[dependencies]
serde = "1.2.3"
utility = "0.1.0"
```

- `[package]` must be the first table, exactly once, and must contain exactly
  one `name` and one `version` key. The package name follows the project-name
  rule: 1–64 bytes, starts with a lowercase letter, contains only lowercase
  letters, digits, `_`, and `-`, and does not end in `-` or `_`.
- A version is exactly `MAJOR.MINOR.PATCH`, each part one to nine decimal digits
  without a leading zero.
- `[dependencies]` is optional and may appear at most once after `[package]`.
  Each entry is `name = "<range>"`; the name follows the package-name rule, and
  ranges keep file order. A duplicate name is an error.
- A dependency range is one of: an exact `MAJOR.MINOR.PATCH`; `^1.2.3` (caret:
  compatible major, or compatible minor below 1.0); `~1.2.3` (patch-compatible
  within the minor); `=`, `>`, `>=`, `<`, or `<=` followed by a version; `*`;
  or several such comparators separated by spaces, all of which must hold.
  Version parts have the same one-to-nine-digit, no-leading-zero rule as a
  package version.
- Blank lines and `#` comments are accepted. Values are double-quoted strings
  with the escapes described in Section 6.3. Leading whitespace before a table
  header or key is rejected.
- Any other table or key is an error with a `purr.toml:<line>:<column>:`
  position. A manifest without `[package]`, or with a missing `name` or
  `version`, is an error.
- `parse_manifest` accepts a manifest containing `[dependencies]` and validates
  it; `[dependencies]` does not change its `(name, version)` result. The
  dependency list is additive so existing `build`, `run`, `new`, and `test`
  callers keep working.

Dependency resolution, lockfiles, fetching, and installation are described in
Sections 29.5 and 29.6.

### 29.5 `purr lock`

`purr lock [--check]` resolves dependencies from a local vendor store and writes
a deterministic `purr.lock`. The format is versioned:

```toml
lock_version = 2

[package]
name = "demo"
version = "1.0.0"

[[package]]
name = "alpha"
version = "0.1.0"

[[package]]
name = "zeta"
version = "9.9.9"
```

Resolution is local and offline:

- A dependency `name = "version"` must be vendored at
  `vendor/<name>/purr.toml`. That manifest's `[package]` name must equal
  `<name>` and its version must equal the requested version, or resolution
  fails with a diagnostic naming both sides.
- The vendored manifest's own `[dependencies]` are resolved recursively, so the
  lockfile contains direct and transitive packages. A package reached through
  several paths is recorded once when every path requests the same version; two
  different versions for one name are a conflict.
- Dependency cycles are rejected with the path, for example
  `dependency cycle: a -> b -> a`.
- All `[[package]]` entries are sorted bytewise by name, so the file is stable
  regardless of manifest or traversal order. The root package stays in
  `[package]` and is not repeated.
- Without `--check`, the command writes `purr.lock` and prints
  `locked <n> packages`.
- With `--check`, nothing is written. A missing or different lockfile prints
  `purr lock: purr.lock is out of date` and exits 1; an up-to-date file exits 0
  silently.
- A manifest read or parse error is reported as
  `purr lock: purr.toml:<line>:<column>: ...` and exits 1. `-h`/`--help` prints
  the dedicated help text; an unknown argument is a usage error with exit 2.

The vendor store is populated by `purr install` (Section 29.6). Fetching from a
registry and publication are described in Sections 29.7 and 29.8; integrity
hashes beyond `CHECKSUM` remain deferred.

### 29.6 `purr install`

`purr install [--check]` copies verified dependency packages from a local source
store into `vendor/`, then writes `purr.lock`.

- The source store is `PERCY_PACKAGE_SOURCE` when set and non-empty, otherwise
  `packages/` in the current project. A versioned package lives at
  `<source>/<name>/<version>/purr.toml`; a single-version package may also live
  at `<source>/<name>/purr.toml`, as `vendor/` does.
- Resolution selects the highest available version satisfying every range
  discovered for a package, then repeats until the selection is stable. A
  package reached by several paths must share one version; incompatible ranges
  fail with `no version of <name> satisfies the requested ranges`. Cycles are
  rejected.
- Each source package must contain a `CHECKSUM` file with eight lowercase hex
  digits. The digest is FNV-1a 32-bit over every regular file under the package
  root except `CHECKSUM`, in bytewise relative-path order: for each file, the
  relative path bytes, a NUL, the file bytes, and a NUL. Symlinks are rejected.
- Resolution against the source is transitive, exact in the selected version,
  and range-aware, with the diamond, conflict, and cycle rules described above.
- A package is installed by copying its tree into `vendor/<name>`, omitting
  `CHECKSUM`. An existing vendor package is skipped only when its recomputed
  digest matches; a mismatched vendor tree is removed and replaced, because
  `vendor/` is managed by the tool. A failed copy removes the partial target.
- On success the command writes `purr.lock` from the resolved set and prints
  `installed <n> packages`, or `up to date` when every package already matched.
- `--check` writes nothing: it verifies that every resolved package is present
  in `vendor/` with the source digest, and exits 1 after the first mismatch.
- `-h`/`--help` prints the dedicated help text; an unknown argument is a usage
  error with exit 2.

Project `build` and `run` now **consume** the lockfile: when `purr.toml`
declares dependencies, the manifest must have an up-to-date `purr.lock` and every
resolved package must still resolve from `vendor/`. A missing lockfile fails
with `purr.lock is missing; run purr lock`; a stale one fails with
`purr.lock is out of date; run purr lock`. Projects without dependencies are
unaffected.

Programs use installed dependencies with package imports:
`import "pkg/<name>";` loads `vendor/<name>/src/lib.pcy`, and
`import "pkg/<name>/<relative>";` loads `vendor/<name>/src/<relative>`.
Cross-package imports and relative imports inside a package are supported
(Section 22.4).

Fetching is described in Section 29.7 and publication in Section 29.8.

### 29.7 `purr fetch`

`purr fetch [--check]` resolves the project's ranges against a local registry
index and copies the selected versions into the package cache used by
`purr install`.

- The registry is `PERCY_REGISTRY` when set and non-empty, otherwise
  `registry/` in the current project. Its layout is the versioned source layout:
  `<registry>/<name>/<version>/purr.toml`, package files, and `CHECKSUM`.
- Resolution selects the highest version satisfying every range, exactly as
  `purr install` does against a source store. The registry is read-only.
- Each selected package is verified with its `CHECKSUM`, then copied to
  `PERCY_PACKAGE_SOURCE` (default `packages/`) at
  `<source>/<name>/<version>/`. The cache copy omits the registry's `CHECKSUM`
  and writes a fresh `CHECKSUM` containing the verified digest, so
  `purr install` can verify the cache independently.
- An existing cache entry is skipped only when its digest matches; a mismatched
  entry is removed and replaced. A failed copy removes the partial target.
- Success prints `fetched <n> packages`, or `up to date` when every package was
  already cached.
- `--check` writes nothing: it verifies that every resolved package is cached
  with the registry digest and a matching `CHECKSUM`, and exits 1 on the first
  mismatch.
- `-h`/`--help` prints the dedicated help text; an unknown argument is a usage
  error with exit 2.

This is an offline registry flow: the “index” is the registry directory tree and
the “archive” is the package directory.

When `PERCY_REGISTRY` starts with `http://`, the same command runs against a
network registry (Section 29.8). `https://` reports that TLS transport is not
implemented. The HTTP flow reads `GET <registry>/index`, a text list of
`<name> <version>` lines, ignores blank lines and lines starting with `#`,
downloads each package as a text bundle with `GET
<registry>/package/<name>/<version>`, verifies the bundle's declared
name/version and its bundled `CHECKSUM`, then extracts it into the cache and
re-verifies the extracted tree. `--check` remains non-writing.

### 29.8 `purr publish` and the HTTP registry

`purr publish <name> <version>` uploads one local package version to the
registry at `PERCY_REGISTRY` (`http://` only) with the bearer token from
`PERCY_REGISTRY_TOKEN`.

- The local package is `<PERCY_PACKAGE_SOURCE>/<name>/<version>` (source store
  default `packages/`). Its `purr.toml` must declare exactly `<name>` and
  `<version>`; the manifest is parsed with the full manifest rules.
- The directory is encoded as a text bundle and sent with
  `PUT <registry>/package/<name>/<version>` and headers `Authorization: Bearer
  <token>` and `Content-Type: application/vnd.percy.bundle`.
- A missing registry URL, a non-`http://` URL, or a missing token is an error
  with exit 1 before any upload. A `401` or `403` response reports
  `purr publish: registry rejected the token`; any other non-2xx response
  reports the status and the response body. Success prints
  `published <name> <version>` and exits 0.
- `-h`/`--help` prints the dedicated help text; a malformed argument list is a
  usage error with exit 2.

A **bundle** is a deterministic text encoding of one package directory:

```text
purr-bundle=1
name=<name>
version=<version>
file=<relative/path>
length=<byte length>
data=<lowercase hex of the file bytes>
...
```

`file` records are ordered by the directory walk, which `try_list_directory`
returns sorted. Paths are relative and slash-separated; empty, absolute,
`.` and `..` components are rejected. File bytes are hex-encoded so the bundle
is NUL-free text. Parsing validates the header, the name and version, each
path, decimal length, hex data, and that the decoded length matches the
declared length; a violation is reported as `bundle:<line>: <reason>`. Bundles
are source-only: a file containing NUL cannot be represented.

The registry is intentionally simple: `GET /index` lists packages, `GET
/PUT /package/<name>/<version>` read and write bundles, and a bearer token
guards writes. The `purr` tool does not ship a registry server; running one is
outside this slice. HTTPS, redirects, chunked request bodies, streaming, and
authentication beyond the bearer token are **deferred**.

### 29.9 `purr doc`

`purr doc` lexes and parses sources with the Percy-written lexer and parser
and generates Markdown for their **public** declarations. Private and default
declarations are omitted. Sections are emitted in the fixed order
**Functions**, **Structs**, **Enums**, **Unions**, with declarations in source
order.

There are two modes:

- `purr doc <file.pcy>` with no `-o` prints one module to standard output.
  The title is the file's base name.
- `purr doc <path> [-o <output-dir>]` treats `path` as a project. A directory
  contributes every `.pcy` file beneath it, recursively, in sorted depth-first
  order; symbolic links are skipped. A file contributes one module. The title
  of each module is its path relative to the target (or its base name for a
  file target). Without `-o`, a directory writes into `<path>/docs`; `-o`
  (or `--output`) selects another output directory and is required to write a
  file target to disk.
- The output mirrors source-relative paths with `.md` in place of `.pcy`
  (`src/util/text.pcy` becomes `src/util/text.md`). `<output>/index.md` lists
  every module:
  `# Documentation`, a blank line, then one `- [<relative>](<markdown>)` link
  per module in the same sorted order. Missing output directories, including
  parents, are created.
- Success prints `documented <n> module(s)`. An empty selection prints
  `no sources found` and exits 0 without creating the output directory.

Each declaration becomes a `###` heading, an optional description, and a
fenced `percy` block:

- Functions render one signature line without the body:
  `public fn name(Type name, ...) -> Return`.
- Structs render braces and one `type name;` field per line.
- Enums render one case per line with commas between cases.
- Unions render one variant per line; a variant with fields uses
  `Variant { type name; ... }`.
- Array types render as `Element[]`; map types as `map[Key]Value`.

A description is the contiguous run of `//` lines immediately above the
declaration (the `public` line), in source order, with the leading `//` and one
following space removed. A blank line between a comment and the declaration
breaks the association. Comments elsewhere are not documentation.

Output is deterministic. Standard-output mode ends with exactly one newline,
which `print` adds; written files end with exactly one newline. A module with
no public declarations prints the title and `No public declarations.` Errors
use the command's own prefix:

- a syntax error prints `purr doc: <file>:<line>:<column>: <message>` and
  exits 1;
- an unreadable input or output path prints `purr doc: <message>` and exits 1;
- a missing input path prints `purr doc: <path>: no such file or directory`
  and exits 1;
- `-h`/`--help` prints the dedicated help text and exits 0;
- an unknown option, no input, more than one input, or `-o` without a value is
  a usage error with exit 2.

HTML output, cross-references, private or per-member documentation, `///`
doc syntax, and Markdown escaping beyond the plain text above are
**deferred**.

### 29.10 `purr` diagnostics

The Percy-written `purr build` and `purr run` render loader and checker
errors as a position header followed by a source excerpt:

```text
checker.pcy:2:17: undefined name "missing"
  |
2 |     int value = missing;
  |                 ^
  = note: the name is not visible at this point
  = help: declare it before use, or mark the other module's declaration public
```

- The first line keeps the Go reference's `<file>:<line>:<column>: <message>`
  header so scripts and the frozen Go pipeline agree on positions.
- The excerpt prints the one source line, a gutter sized to the line number,
  and an underline of the error's span (`^` repeated for the span length,
  clamped to the line).
- The checker now carries an optional suggestion and an optional related
  span in addition to the position. An undefined identifier or function
  suggests the closest visible name within a small edit distance (two edits,
  or one for names shorter than four bytes); ties break bytewise, so the
  answer never depends on map iteration order. The help line then reads
  `replace the highlighted span with "<name>"` and the underline covers the
  whole identifier.
- A duplicate top-level function or type carries a related span for its
  earlier declaration. The renderer appends a second excerpt with its own
  underline and `previous declaration of "<name>"` note. A call with the wrong
  number of arguments to a user-defined function carries the same second
  excerpt for the function's declaration with a
  `function "<name>" is declared here` note; built-in arity errors keep the
  single span because they have no user declaration.
- Other errors keep kind-level static notes and advice. Checker errors carry
  the note/help pairs; lexer, parser, and loader errors carry no advice.
  Suggestions are advice and replacement text, not automated edits.
- The renderer reads the offending file from disk. If it cannot be read, the
  line is past the end, or there is no position, only the header is printed.
  A trailing CR is removed from the excerpt; tabs count as one byte when
  positioning the caret.
- Native-backend lowering failures that carry a `file:line:column: message`
  header are recognized and rendered the same way. A missing entry point adds
  a note and a `fn main()` suggestion; an unsupported-construct lowering
  message adds a note and rewrite advice; other lowering failures show the
  header and excerpt without invented advice.
- Scene validation, selection, and assembly failures happen after checking
  and carry no source position. They render as
  `native backend error during <stage>: <message>` followed by a note that the
  program passed checking and a help line asking for a report.
- Errors raised before a source tree exists (missing or unreadable files,
  invalid output paths) keep their existing single-line text.

The Go CLI remains frozen at the one-line form; the richer block belongs to
the Percy toolchain. Automated fixes, multi-span diagnostics, and
cross-reference notes are **deferred**.

### 29.11 `purr self` and the installer

`purr self build [--output <path>]` compiles `purr.pcy` from the current
checkout with the running native compiler. The default output is `purr.self`.

`purr self install [--prefix <path>]`:

- requires `purr.pcy` and `selfhost/` in the current checkout;
- chooses the prefix from `--prefix`, then `PERCY_PREFIX`, then `$HOME/.local`;
- builds the native toolchain directly to `<prefix>/bin/purr`;
- copies `std/*` into `<prefix>/lib/percy/std`;
- runs the installed binary to rebuild `purr.pcy` once as a bootstrap check,
  and fails if that rebuild does not succeed;
- prints the installed binary and standard-library paths.

`tools/install.sh` is the one-line installer wrapper. If `PURR_BOOTSTRAP` or
`purr` on `PATH` names an existing compiler it is used directly. Otherwise the
wrapper derives `<os>_<arch>` from `uname`, verifies the checked-in native seed
at `bootstrap/seeds/<os>_<arch>/purr_seed` against that directory's
`seed.toml`, and runs it: no Go and no C compiler are involved in the first
build. When the platform directory does not match, or the seed is missing or
fails its digest, the wrapper compiles the checked-in C seed with `CC` and uses
that as the bootstrap; the C seed builds the compiler on another host, but the
native backend still targets x86-64 ELF, so only Linux x86-64 produces runnable
programs today (`PLATFORMS.md`). It refuses to run outside a checkout, then
executes `purr self install`. After that step every rebuild and install is
performed by the Percy-native compiler; Go is not used.
`PERCY_NATIVE_SEED_DIR` overrides the selected platform directory.

The native seed for Linux x86-64 is
`bootstrap/seeds/linux_amd64/purr_seed`, a static ELF written by the native
backend from `purr.pcy`; `bootstrap/seeds/linux_amd64/seed.toml` is its
versioned index entry:

```toml
seed_version=1
platform=linux/amd64
file=purr_seed
sha256=<64 lowercase hex digits>
```

The `bootstrap/seeds/<os>_<arch>/` layout is the seed matrix: the installer and
`tools/update_native_seed.sh` select the directory from `uname`, and only
`linux_amd64` is populated until the AArch64 backend exists. The ELF identity,
machine, segment bases, page size, and header size live in
`selfhost/native/platform.pcy`, as are the syscall numbers used by the runtime's
heap, print, exit, file, directory, process, polling, and randomness shells.
The native selector is a target dispatcher in
`selfhost/native/selector.pcy`; the x86-64 architecture module
`selfhost/native/x86_64.pcy` owns scene lowering, frame layout,
instruction-to-sequence lowering, and the byte encoders, built on the
architecture-neutral `selfhost/native/buffer.pcy`. The network and clock constants live in the
std-visible `std/platform.pcy`.

`TestNativeBootstrapSeedMatchesSource` regenerates the ELF with the native
backend and fails when it drifts, `TestNativeBootstrapSeedManifest` checks the
digest and ELF identity, and `TestInstallerUsesNativeSeedWithoutGoOrC` installs
from a PATH that contains only basic shell utilities (no `go`, no `cc`, with
`CC=/nonexistent`) and then builds and runs a program with the installed
binary.

The C seed remains the portable fallback. `bootstrap/purr_seed.c` is the
generated C for `purr.pcy`, generated by the Percy-written compiler and
byte-identical to the Go reference's generated C, and `bootstrap/seed.toml` is
its versioned index entry:

```toml
seed_version=1
file=purr_seed.c
sha256=<64 lowercase hex digits>
```

`purr self update --index <path>` verifies a local seed index: it parses
`seed.toml`, checks the artifact's SHA-256 with the pure-Percy
`std/sha256.pcy`, and writes the seed and manifest into the checkout's
`bootstrap/` directory. `file://` and `http://` indexes are accepted; HTTP
indexes are fetched with `std/http.pcy` and the artifact URL is resolved
relative to the index directory. `https://` reports that TLS is not
implemented. An unchanged seed prints `seed up to date`. Seed updates cover the
C artifact; the native seed is regenerated locally.

`tools/build_seed.sh` compiles the C seed once together with the MIT C runtime
and Boehm GC. `tools/update_seed.sh` is the shell equivalent for the installer
and uses `sha256sum`; setting `PERCY_SEED_INDEX` makes `tools/install.sh` update
the local C seed before bootstrapping. `TestBootstrapSeedMatchesSource` fails if
the C seed drifts from the compiler source, `TestBootstrapSeedManifest` checks
the index entry, `TestPurrPcySelfUpdate` covers local updates and bad checksums,
and `TestBootstrapSeedBuildsToolchain` compiles and runs the C seed. Neither
seed makes user programs depend on C.

Regenerate both seeds after changing the compiler or toolchain sources:

```sh
/tmp/purr-bootstrap build selfhost/driver.pcy -o /tmp/driver-c
/tmp/driver-c "$PWD/purr.pcy" > bootstrap/purr_seed.c
hash=$(sha256sum bootstrap/purr_seed.c | cut -d' ' -f1)
printf 'seed_version=1\nfile=purr_seed.c\nsha256=%s\n' "$hash" > bootstrap/seed.toml

# native seed for the current platform, from the repository root
sh tools/update_native_seed.sh
```

A Go-free and C-free verification mode is `tools/verify.sh`. It installs the
toolchain from the native seed (or from an existing `PURR_BOOTSTRAP`/`purr`)
into a temporary prefix, then checks fifteen things. Every top-level fixture and
`tests/modules` is built, run, and compared with its `.expected` file. Every
`tests/checker/*.pcy` case, with an optional `<name>.import.pcy` second module,
is checked by the Percy-written checker driver against its rendered `ok` line or
diagnostic; `TestCheckerCorpusMatchesReference` checks the same cases with the
Go reference and requires byte-identical output. Every
`tests/parser/*.pcy` case is parsed by the Percy-written parser driver and
compared with its canonical rendering or diagnostic expectation; the Go test
`TestParserCorpusMatchesReference` parses the same cases with the reference and
requires byte-identical output. Every `tests/loader/<name>/` tree is loaded by
`selfhost/load.pcy`; absolute canonical paths are compared through a `%LOADER%`
placeholder, and `TestLoaderCorpusMatchesReference` checks the same trees with
the reference loader. Every `tests/codegen/*.pcy` program is emitted as a whole
C unit by `selfhost/loadunit.pcy`, and `TestCodegenCorpusMatchesReference`
generates the same unit with the reference loader, checker, and generator.
Every `tests/expressions/*.pcy` program is walked by
`selfhost/expressions.pcy` into one `expr`/`fail` line per expression node plus
the literal pool; `TestExpressionsCorpusMatchesReference` rebuilds the expected
lines with `referenceExpressions`, checks every line’s kind and position and
every compared rendering, and compares the pool with the reference.
Every `tests/loader-env/<name>/` case is copied outside the repository, its
`env` file supplies environment overrides (with `%ROOT%` for the copy), and the
loader resolves `PERCY_STD_ROOT`, the per-user `HOME/.local` installation, a
non-directory root, and a missing root; `TestLoaderEnvironmentCorpusMatchesReference`
loads the same copies with the reference loader. Every
`tests/codegen-directives/*.txt` file is run through
`selfhost/codegen.pcy`: the name-mangling and C-type directives are pinned
against the reference-verified case tables, and every escape line is recomputed
with the reference generator by
`TestCodegenDirectiveCorpusMatchesReference`. Every
`tests/unit-errors/*.pcy` program, with an optional `<name>.import.pcy`,
is rejected by `selfhost/unit.pcy` with one checked-in `error Generate ...` line;
`TestUnitErrorCorpusMatchesReference` renders the same rejection with the Go
generator. Every `tests/functions/*.pcy` program, with an optional
`<name>.import.pcy`, is emitted by `selfhost/functions.pcy` as its literal pool
and function bodies;
`TestFunctionsCorpusMatchesReference` reconstructs the same output from the
reference generator’s pool and definitions. The corpus’s expression, call,
cross-module call, control, and struct cases exercise the expression and call
emitters directly. Every `tests/semantics/*.pcy` and `tests/declarations/*.pcy` case is rendered by
`selfhost/semantics.pcy` and `selfhost/declarations.pcy`; the corresponding Go
tests render the same cases with the reference and require byte-identical
output. Every `tests/native/bad/*.pcy` diagnostic is checked in as a
`%BAD%`-placeholder expectation and compared with the native lowering failure.
Every
`tests/native/*.pcy` program is built and run and compared with checked-in
`<name>.expected`, optional `<name>.status`, optional `<name>.stderr`, and
optional one-argument-per-line `<name>.args`. The `help`, `new` plus project
`run`, `test`, `doc`, and `fmt` commands are compared with checked-in outputs
under `tests/cli/`. Finally `purr.pcy` is rebuilt twice to check that the native
compiler reproduces itself byte for byte. Only a POSIX shell and basic file
utilities are needed; Go and a C compiler are not used.
`tools/update_native_expectations.sh` regenerates the native corpus
expectations, `tools/update_parser_expectations.sh` regenerates the parser
cases, `tools/update_checker_expectations.sh` regenerates the checker cases,
`tools/update_loader_expectations.sh` the loader trees,
`tools/update_loader_env_expectations.sh` the loader-environment cases,
`tools/update_model_expectations.sh` the model and declaration cases,
`tools/update_codegen_expectations.sh` the codegen units,
`tools/update_codegen_directive_expectations.sh` the directive files,
`tools/update_unit_error_expectations.sh` the unit rejections,
`tools/update_function_expectations.sh` the function bodies,
`tools/update_expression_expectations.sh` the expression cases, and
`tools/update_native_bad_expectations.sh` the native diagnostics; the Go corpus
tests still compare every program with the C reference, every parser case with
the reference parser, every checker case with the reference checker, the loader
trees with the reference loader, the codegen units and function bodies with the
reference generator, the expression lines with `referenceExpressions`, and the
model and declaration cases with the reference model and declarations. `TestGoFreeVerificationInCleanCopy` copies just the
shipped compiler, standard library, seeds, tools, and fixtures into a clean
directory and runs the script with a PATH that contains no `go` and no C
compiler; `TestNativeSeedReleaseFlow` performs the seed-driven release flow
(install, `new`, project `run`, project `test`, and a byte-identical
`self build`) the same way. Tests that need a shipped toolchain without
comparing against the Go reference start from the native seed; explicit
Go-vs-Percy parity and reference oracle tests keep the Go pipeline.
`tools/ci.sh` makes the Go-free gate the primary acceptance path and then runs
the Go reference suite when Go is available. `.github/workflows/verify.yml` runs
the same two jobs: a Go-free job with a PATH restricted to shell utilities, and
a reference job with `go vet`, `gofmt`, and `go test ./...` under Boehm GC.
`PLATFORMS.md` records the supported matrix and the AArch64/per-platform-seed
plan.

A downloadable seed registry and the network update protocol are **deferred**.

---

## 30. Native backend foundations (experimental)

Phase 10.0 approved the native toolchain's design in
`proposals/zero-dependency-toolchain.md`: a typed-IR, stack-first,
direct-ELF64 backend with `<runtime>`-only unsafe operations, a non-moving
conservative mark-sweep first collector, and an exact `%g` in the native
runtime. Implementation proceeds in that proposal's staged order, and Section
29's toolchain remains the production pipeline until the native path proves
itself; nothing here replaces the C backend while it is still the verified
oracle.

### 30.1 The typed scene

`selfhost/native/ir.pcy` defines the backend's input representation, one
`NativeScene` per program:

- **Shapes.** `int` is a signed 64-bit value, `float64` is IEEE 754 binary64,
  `bool` is one unsigned byte, and every `ref` carries a string, struct,
  union, array, or map reference as an 8-byte pointer; `void` carries no
  value. Sizes and alignments follow the proposal's layout table and are
  enforced by `type_size` and `type_alignment`: 8/8 for `int`, `float64`, and
  `ref`, 1/1 for `bool`.
- **Bindings.** Every function carries a binding table: parameter bindings
  first, then temporaries in creation order. Instructions name bindings by
  index into that table, which makes the scene three-address and
  index-addressed, deterministic to walk for the renderer, the layout pass,
  and the selector alike.
- **Labels.** Branch and label instructions name per-function label indices;
  the builder keeps the label count exact as `Label` instructions are
  appended.
- **Calls.** A call names its callee by scene function index. Forward calls
  are legal: `check_scene` runs once, after every function exists, and checks
  agreement between argument bindings and callee parameters, and between a
  typed call's target and the callee's result.
- **Data.** Static blobs are ordered, named, raw byte payloads;
  `ConstRefData` binds a reference to a blob address. The object layouts the
  runtime defines arrive with the runtime phase; the scene carries the raw
  material.
- **Validation.** `check_scene` is the whole-scene gate: per function it
  rejects shapeless parameters or bindings, label references without
  definitions, and any instruction whose index ranges, operand shapes, or
  call agreement are wrong, with one deterministic message naming function,
  instruction, and role. No instruction form exists that the gate does not
  reach; every later instruction kind grows the gate with it.

### 30.2 What Phase 10.1 did not build

There is no lowering from the checked program, no float operations or
conversions, no field access, allocation, bounds checks, or tag switches, no
runtime-module intrinsics, no x86-64 selector, and no ELF writer. The
instruction union stays open and the renderer's pinned text protects the
scene's shape while the next slices land. The gate pass and its failure texts,
the renderer's spellings, and the both-pipeline probe agreement are recorded in
`selfhost/native/README.md`.

### 30.3 The skeleton slice (Phase 10.2)

`selfhost/native/selector.pcy` and `selfhost/native/elf.pcy` lower the scene
subset the skeleton needs, so a scene has a native executable without any C
compiler, libc, or libgc:

- **The raw instructions.** The scene grows two backend-internal forms:
  `RawLoad64` reads one 8-byte slot at a reference-or-int address plus a
  small constant offset, and `RawSyscall` makes one raw Linux syscall with
  up to six register arguments. The scene does not police who may produce
  them — the producer is the backend itself — and the checker's
  runtime-module gate remains the only user-facing boundary: language source
  can never directly call raw forms, and no user program's lowering reaches
  them.
- **The frame and the convention.** Prologue is `push rbp; mov rbp, rsp;
  sub rsp, 8·locals`; parameter k is read in the caller's argument area at
  `rbp+16+8k`; locals sit at `rbp-8` downward; results return in rax; calls
  push argument slots in reverse declaration order, then call, then pop.
  This is exactly the proposal's first internal stack convention. Frames
  must fit the slice's one-byte displacement form — fourteen parameters and
  fourteen locals; a larger frame fails `select_scene` with a deterministic
  message.
- **The program's opening paragraph.** The entry label calls the scene's
  entry function and exits with status 0 through the `exit_group` syscall.
  argv is not read in this slice.
- **The data section.** One string object per blob: an 8-byte length, an
  8-byte pointer, the payload bytes, and padding to eight, all 8-aligned.
  Patching happens in place inside mutable byte buffers: every call's e8
  displacement, every RIP-relative data reference, and every payload pointer
  slot is one in-place write; previously recorded fixups keep their
  positions.
- **The ELF layout.** A static ELF64 `ET_EXEC` with exactly the two program
  headers: read-and-executable text covering the ELF header bytes, the
  program headers, and the code at `0x400000`, and read-and-writable data
  page-aligned at `0xf00000`; the entry point is the program's opening
  paragraph. There are no section headers, no dynamic section, no
  interpreter, and no relocations after layout.
- **The not-yet gate.** Every instruction the selector cannot encode yet —
  the arithmetic, comparisons, branches, labels, and everything else the
  later slices own — fails `select_scene` with one deterministic message
  naming the function and the instruction. The message texts are scene
  position texts the failure corpus pins.

The acceptance rung for this slice, per the proposal's Section 8, is the
skeleton's execution test: write the ELF with no C compiler, execute it with
an empty `PATH`, read back no interpreter and no dynamic section from
`readelf -ld`, confirm the output and status match the C pipeline's program
with the same source, and confirm repeated productions and both pipelines'
productions are byte-identical. The scene stayed truthful about the gap: the
probe builds the scene by hand, and no language source lowers into it yet,
which is the next slices' work.

### 30.4 Scalar arithmetic and control flow (Phase 10.3)

The selector now encodes every instruction form the scene union carries, so
an allocation-free scalar program lowers into one runnable static executable
with no C compiler, libc, or libgc:

- **Integer arithmetic.** `add`, `subtract`, and `multiply` fold two stack
  slots through rax and store the full 64-bit result; `negate` negates
  through rax. Reading happens strictly before the store, so a target that
  aliases an operand is correct.
- **Defined division.** `whole_divide` and `whole_remainder` guard the SPEC
  19.x rules Phase 8.1 fixed: a zero divisor jumps to the program's shared
  failure paragraph, which writes the C runtime's exact fatal text
  `purr: integer division by zero` to standard error and terminates with
  status 1 through `exit_group`; a minus-one divisor takes the wrap path —
  `neg` for the quotient, which preserves `INT64_MIN / -1 = INT64_MIN`
  exactly, and zero for the remainder — so `idiv` can never trap. The
  paragraph and its private message blob exist only when some guard reach
  emitted one.
- **Comparisons.** `equal` and `less_than` compare through rax and
  materialize the one-bit result through a setCC followed by a
  zero-extension, storing a normalized 0/1 in all eight bytes. A `branch`
  reads its condition as one byte (`cmp byte [rbp+d], 0`), so a bool slot's
  unused upper bytes never steer control flow.
- **Control flow.** `label` records its position as an absolute code-buffer
  index; `jump` and `branch` record forward-jump fixups (rel32 after the
  one-byte `e9` or two-byte `0f 85` opcode) patched after the emitting
  function's labels are all defined.
- **The snapshot rule.** `push_instruction` now copies the argument array of
  every pushed `Call`, `CallVoid`, and `RawSyscall`, so the stored scene is
  an immutable snapshot: a builder that reuses one argument array across
  several calls keeps each instruction's own arguments, and no later write
  can retroactively change an instruction already pushed.

The acceptance rung for this slice is step 2's: a corpus of
non-allocating programs compares output, status, and standard error with the
C pipeline. The probe's arithmetic scene — a loop calling a helper through
defined divide, remainder, and add, then two conditional prints — is pinned
byte for byte in its rendering; its executable prints the same lines with
the same status as the C pipeline's build of the mirrored source, and the
divide-failure scene's executable matches the C pipeline's fatal text,
stream, and status 1 exactly. Repeated productions and both pipelines'
productions remain byte-identical for hello, arithmetic, and divide-failure
kinds alike. What remains unimplemented here is unchanged from Section 30.2:
no lowering from the checked program, no float operations, no field access,
allocation, bounds checks, or tag switches, no stack-alignment refinement,
and no register allocation.

### 30.5 The lowering (Phase 10.4)

`selfhost/native/lower.pcy` lowers a checked program into a `NativeScene`,
closing the first half of the proposal's verification ladder step 2: real
language source goes in, a static native executable comes out, with no C
compiler, libc, or libgc anywhere.

- **The input.** The lowering reads the Percy-written checker's
  `SemanticModel`: it never resolves a name, infers a type, or re-reads
  source text. It consumes exactly one module — an import, or the
  checker's injected prelude module, fails with its message — and walks that
  module's declarations with the annotations the checker recorded on node
  ids, including the resolved function a call callee carries.
- **The subset.** Functions with `int`, `bool`, and `string` parameters and
  `int`, `bool`, or `void` results; `int`, `bool`, and `string` literals and
  locals; `+ - * / %` and unary `-`; `== <` with `!= > <= >=` lowered
  through them; `! && ||`, with `&&` and `||` short-circuiting exactly as
  the C pipelines' generated C does; `=` `+=` `-=` `++` `--`; `if`, `while`,
  `for`, and `return`; calls to module functions; and the `print` built-in
  with exactly one string argument plus `exit`. Anything else struct,
  array, map, enum, and union values and declarations, float and byte
  values, bitwise and shift operators, byte/string conversions, indexing,
  field access, struct and variant literals, `new`, `match`, every other
  built-in — fails the whole run with one deterministic message naming the
  construct and its position, spelled `<path>:<line>:<column>: <message>`,
  and no partially lowered scene is ever returned.
- **Order.** Function shells register in declaration order; the print
  helper registers after them when, and only when, some call resolved to
  the `print` built-in (a user function named `print` shadows it, so such
  programs never get the helper); bodies lower in declaration order. A
  function's bindings are its parameters first, then locals and temporaries
  in walk order; string literals pool by decoded bytes exactly as the C
  generator pools its literals. The helper is named `"$print"`, which no
  user name can collide with, and holds the runtime-shaped write routine
  the 10.2 probe's hand-built scenes carried. `exit` lowers to the
  backend's own raw `exit_group` syscall with the lowered status argument.
- **The compiled shape.** The scene emits one `Instruction` per construct
  it already carries — no new instruction forms were needed: the boolean
  operators and the derived comparisons materialize through the branch
  forms (`!`, `!=`, `<=`, and `>=` branch on their flipped condition and
  store a constant on the decided side), `&&` and `||` evaluate the right
  operand only when the first did not decide, assignments lower to the
  value's binding plus one `Copy` (compound forms through a fold temporary),
  and prefix/postfix `++`/`--` keep their value positions. Declarations
  without an initializer create their binding and initialize it with
  nothing, exactly like the C generator's plain declarations. The selector's
  defensive epilogue covers function ends the statements do not return from.
- **The limits.** The slice's frame still carries at most fourteen
  parameters and fourteen locals, so a lowered function allocates every
  temporary its expressions need into that one frame; larger programs fail
  with the selector's message until a later slice reworks the frame layout.
  Uninitialized-location reads stay as underspecified as the C pipeline's
  are; the corpus never reads one, and the reference's same-name
  self-shadowing-initializer quirk (the C generator's scoping collides on
  such an initializer) keeps the corpus from lowering that construct.
- **The acceptance rung.** `tests/native/*.pcy` — fifteen targeted
  programs covering arithmetic, defined division and its fatal path,
  comparisons and boolean operators with their short-circuit side effects,
  both increment positions, literal bases and ranges, scoping, string
  escapes and pooling, recursion, loops and empty loop clauses, for loops,
  an `exit` status, and uninitialized declarations that are assigned before
  use — all lower, and each executable's output, standard error, and status
  match the C pipeline's `purr run` of the same source, each with an empty
  `PATH`, every production byte-identical in repeat, and the two pipelines'
  productions byte-identical. `tests/native/bad/*.pcy` pins one message per
  unsupported construct and per load, lex, parse, and check failure, with
  status 1 and empty standard error. The pool render — blob pooling, the
  `"$print"` helper, and the binding order — is pinned byte for byte.

What remains unimplemented from earlier sections is unchanged: no float
operations, no field access, allocation, bounds checks, or tag switches, no
bitwise and shift operators, no stack-alignment refinement, and no register
allocation. The production sidecar still does not depend on this module.

### 30.6 The float slice (Phase 10.5)

Ladder rung 2's remaining form family is in: float values lower, select,
and run, with no new host-language decisions beyond what the C pipelines
already fix (IEEE 754 binary64, with every double's operator behavior
carried by the C toolchain).

- **The encoder.** `selfhost/native/floats.pcy` does what the C pipeline's
  C compiler does: a literal's decimal text becomes the exact binary64 bit
  pattern. It runs in pure integer Percy — 16-bit limbs (every product
  stays inside the signed 64-bit range, so the defined arithmetic carries
  no undefined behavior), exact x10 scaling, exact bit shifts, and exactly
  one rounding: the significand keeps 53 bits against a guard bit and a
  sticky, round-to-nearest-even, with the exponent field walking the
  subnormal edge downward and saturating to infinity upward, exactly as
  the C toolchain's text conversion does. For E >= 0 the exact value is an
  integer whose top bits are read directly; for E < 0 the value is a
  division whose ratio is steered into [1, 2) with exact doublings, then
  52 shift-compare-subtract steps draw the fractional bits, one more step
  the guard, and the leftover remainder the sticky. The precision bound:
  literals with more than seventeen significant digits fail
  deterministically ("float literals with more than 17 significant digits
  are not supported yet") — seventeen covers every double's round-trip
  precision, and longer runs upgrade with the runtime.
- **The forms.** Nine instruction forms: `ConstFloat` carries the bit
  pattern; `AddFloat SubtractFloat MultiplyFloat DivideFloat` hold the
  IEEE arithmetic (division deliberately unguarded — a zero divisor
  produces infinity or NaN exactly as the C pipelines' generated division
  of doubles does); `EqualFloat GreaterFloat LessOrEqualFloat` hold the
  ordered-equality set from which the lowering derives `!= > <= >=`
  correctly under unordered values (unordered comparisons answer false for
  every ordered form, and `!=` derives through the bool negation so
  unordered yields true, both matching the generated C); `NegateFloat` is
  the sign flip. The selector encodes them through xmm0 — movsd through
  divsd with the load-fold-store shape, `equalf` pairing `sete` with
  `setnp` and ANDing (an unordered compare also sets ZF, so the parity
  flag carries the ordered test), `greaterf` and `less_or_equalf` on
  `seta` and `setae` whose carry reading makes unordered values false on
  their own, and the sign flip's mask loaded with `movsd` rather than an
  aligned `xorpd` memory operand. Float results return in xmm0 and float
  call targets read it back; everything else in the convention is
  unchanged.
- **The lowering.** Float literals encode through the encoder; `constf`
  constants carry it. Arithmetic and comparison operators dispatch by the
  left operand's shape (the checker guarantees one operand type), the
  derived comparisons map exactly as the scalar ones do apart from their
  unordered rules, `+=`, `-=`, and both `++` positions fold through float
  forms (postfix keeps the previous value exactly as the int forms do),
  and unary minus lowers to `NegateFloat`. `print` of a float still fails
  deterministically — float printing belongs to the runtime slice, which
  owns the `%g` implementation. The binder's shapes carry `float64`
  end to end, and the checker's validation gates each form (all-float
  operands with a float target; comparisons against bool targets).
- **The acceptance rung.** The encoder's differential drives ~1,240 cases
  — fixed edges covering exact dyadic halves, halfway ties at powers of
  two (including the tie the round-to-even rule keeps low), thirds and the
  decimal classics, the round-trip edge, the smallest subnormal, the
  maximal normal boundary, and the saturations — plus a seeded random
  corpus, against the `strconv` oracle through the probe's `float` mode,
  with zero disagreement. The corpus grows `tests/native/floats.pcy` and
  `tests/native/floatfns.pcy` — arithmetic through functions, recursion
  via calls, NaN's unordered behavior (including `-(0.0)`, infinity, and
  the smallest-subnormal division that rounds to zero), both increment
  positions, compound assignment, and the tie's rounding — and both match
  the C pipeline's output, status, and standard error byte for byte with
  an empty `PATH`. The float scene's `constf`/SSE2 rendering is pinned
  byte for byte, the failure corpus gained the precision-bound and
  float-print messages, and both pipelines' productions stay byte
  identical.

What remains unimplemented is unchanged from Section 30.5: no float or
int conversions, no float printing, no field access, allocation, bounds
checks, or tag switches, no bitwise and shift operators, no
stack-alignment refinement, and no register allocation. The production
sidecar still does not depend on this module.

### 30.7 The runtime foundations (Phase 10.6)

The backend received the runtime foundations of proposal Section 9 step 3's
road to a mark-sweep collector: mutable scene data, one object-header ABI,
a bump allocator, and the integer and bool print helpers. The oracle for
every byte they touch is still the C pipeline's behavior (Section 19.10
records the ABI's substance).

- **The instruction forms.** The scene grows three backend-internal forms:
  `GetStatic` reads one 8-byte slot at a raw offset inside a scene blob and
  `SetStatic` writes one, which is how the allocator's heap cursor lives in
  mutable scene data — the language has no globals, so the state is
  backend-owned — and `FailOOM` jumps to the shared out-of-memory paragraph.
  `check_scene` bounds both static forms against the blob's whole mapped
  size (`blob_total`) with messages pinned alongside the others.
- **The header ABI.** Every data blob is one runtime object: an 8-byte
  header word carrying the whole object size (8-aligned, three low bits
  reserved zero), an 8-byte length, an 8-byte payload pointer, and the
  payload. The string literals are rebuilt on it — the print helpers read
  length at raw offset 8 and the payload pointer at 16 — and the selector's
  private failure messages are objects of the same shape. The pointer slot
  is patched in place the moment its blob starts, replacing the deferred
  pointer-fixup list.
- **The allocator.** `selfhost/native/runtime.pcy` holds the runtime
  shells: the `$heap` blob — two 8-byte words on a payload whose starting
  bytes are the all-ones pattern, the negative value -1, so "unmapped" is
  the one test `cursor < 0` — plus `$map`, which maps 256 MiB
  (PROT_READ|PROT_WRITE, MAP_PRIVATE|MAP_ANONYMOUS) through a raw `mmap`
  once, lazily, and `$alloc`, which rounds the request to eight, advances
  the cursor past the object header the caller writes, and guards a
  negative size, a wrapped cursor, and a cursor past the limit with the
  same `FailOOM`. Every lowered program registers the allocator, and no
  source construct reaches `$alloc` yet; the probe's `elf-oom` scene makes
  one call the user side cannot.
- **The failure text.** The out-of-memory paragraph is the division
  failure's sibling: write(2) the C runtime's exact `purr: out of memory`
  to standard error, then `exit_group(1)`, byte for byte the
  `pcy_rt_fail("out of memory")` spelling. Each paragraph's private message
  object and its jumps are emitted only when some failure reaches it.
- **The print helpers.** The print-kind prescan folds the argument kinds of
  every call resolving to the print built-in, and the lowering registers
  one helper per kind: `$print` (the string helper, unchanged except for
  the header offsets), `$print_int` with the recursive `$digits` — digits
  render over a negative magnitude, the minus sign goes through the
  one-byte `$write1` helper, and the shared `$print_newline` ends the call
  — and `$print_bool`, which branches on the one-byte condition and hands
  "true" or "false" to `$print`. print is supported with exactly one
  string, int, or bool argument; every other type still fails with its own
  message.
- **The acceptance rung.** The print corpus (`printint.pcy`,
  `printbool.pcy`, `negatives.pcy`, `mixed.pcy` — zero, negatives,
  wrap-to-INT64_MIN, formatted bools, and mixed kinds) joins
  `tests/native/*.pcy`; every program's native executable output, standard
  error, and status match `purr run` of the same source with an empty
  `PATH`, deterministically in repeat, and the two pipelines' ELFs are
  byte-identical. `elf-oom` halts with the exact failure text at status 1,
  the integer and bool print scenes' renderings are pinned byte for byte,
  and the three new validation messages are pinned in both pipelines.

What remains unimplemented is unchanged from Section 30.6: no float
printing or value conversions, no user-side allocation, no string
length/equality, no field access, bounds checks, or tag switches, no
bitwise and shift operators, no stack-alignment refinement, no register
allocation, and no mark-sweep collector — the flat region is this slice's
whole heap. The production sidecar still does not depend on this module.

### 30.8 The collector (Phase 10.7)

The backend received the proposal Section 7.1's approved first collector:
non-moving conservative mark-sweep over the header ABI Section 19.10
records, written in Percy as scene shells in `selfhost/native/runtime.pcy`.

- **The block world.** All blocks live in one mapped region behind
  size-only 8-byte header words: the header value is the whole block size,
  8-aligned, with the three low bits reserved-zero in every writer. A
  `$alloc(request)` request names the bytes that follow the header, the
  whole size rounds up to eight with a 16-byte minimum, and the returned
  address yields its ledger byte certified.
- **The mark ledger.** Mark state lives beside the heap in one byte per
  8-byte heap word, mapped with the heap at `$map` time: 1 certifies "a
  block header starts at this word", 2 adds "and the block is marked
  live", and 0 means free space. Allocation writes 1 through one shared
  shell (`$byte_set1`) and release writes 0 (`$byte_set0`), so every
  ledger write outside the sweep names a byte the allocator already owns.
- **Conservative scanning.** `$map` captures the stack pointer once; a
  collection walks every 8-byte slot from the current pointer (floored to
  a word) to that capture. A slot value below the base or at/above the
  limit is refused; a value inside maps to its ledger word, and only when
  the ledger certifies a header does the scanner set the byte to 2. A
  stale stack value or an interior pointer can therefore never write into
  payload data: false matches retain nothing and touch nothing.
- **The sweep.** One size-led walk from the block base to the allocation
  cursor visits every block once: ledger 2 demotes to 1 (survivor), 1
  hands the block to `$free_block`, 0 (released already) is skipped during
  the construction pass and both in the re-shared one. The free-list
  builder walks in address order, so a disposal whose address equals the
  last list run's end extends that run's header instead of producing a
  new list node, which is how the 256 MiB region reassembles into large
  holes after strings churn.
- **Allocation.** `$search` takes first fit through the free list —
  unlinking the head or the predecessor, splitting the tail into a fresh
  list node when the remainder still fits a block and re-stamping the
  taken header — and `$bump` serves the untouched cursor while it has
  room. `$alloc` = search, bump, then one full collection (scan, sweep),
  then search and bump again, then the exact `purr: out of memory` halt at
  status 1 the C runtime's `pcy_rt_fail` spelling words.
- **The language surface.** String concatenation (`+`, `+=`) lower to
  `$string_concat`, the one user-reachable allocation; content equality
  (`==`, `!=`) lower to `$string_equal`; the `length` built-in lowers to
  `$string_length`. The output is byte-identical with the C pipeline for
  every program the corpus carries, with an empty `PATH`, in repeat, and
  the two pipelines' ELFs are byte-identical for hello, arith, divzero,
  oom, and gc scene kinds.
- **The acceptance rung.** `gcstress.pcy` grows one string by doubling,
  `concat.pcy`, `equal.pcy`, and `lengthgc.pcy` cover mixed pooling and
  comparisons; the probe's `elf-gc` pushes 600 one-megabyte allocations
  through the collector's path and still exits 0. Everything else remains
  with the C oracle; the production sidecar still does not depend on this
  module.

What remains unimplemented after the later sections (30.10–30.14): no
int/float value conversions, no maps, union/enum construction or `match`, no
field access on unions, and no register allocation. The mark ledger's cost and
multi-module lowering stay open on the way to the native compiler stage;
the frame cap is raised in Section 30.10, heap marking is transitive in
Section 30.11, and arrays land in Section 30.12.

### 30.9 Exact `%g` float printing (Phase 10.8)

`selfhost/native/runtime.pcy` now prints floats with the C pipeline's exact
`%g` spelling: six significant digits with round-half-even, fixed notation
when the decimal exponent is at least -4 and below the precision, scientific
notation otherwise, and the specified sign, zero, infinity, and NaN forms.
The formatter is written in Percy as scene shells over 16-bit-limb big
integers; it uses only the scene's integer, float-bits, raw-memory, and
syscall forms.

The first landing was incomplete and is repaired in this section's final
state:

- `$bn_copy_into` writes every source limb before sealing the destination's
  count. It previously stopped at the destination's old count, so a remainder
  that grew by a limb left a stale top limb behind.
- `$bn_pad` gives the digit numerator at least the divisor's limb count of
  capacity. The digit loop multiplies by ten and copies the remainder back;
  the remainder can be one limb wider than the object it replaces.
- `$print_float` calls the shared `$print_newline` tail on every return path,
  so a float print ends its line exactly as `print(int)`, `print(bool)`, and
  `print(string)` do.
- `$bn_bump` clears all six digit limbs on a roll; its roll loop previously
  stopped one limb short.

The acceptance rung is `tests/native/printfloat.pcy`: zero and negative zero,
fixed and scientific thresholds, six-digit fixed values with leading zeroes,
rounding boundaries, large and small magnitudes, infinities, NaN, and
rational values computed by division. The corpus runs through
`TestNativeProbeLowerCorpus`, which compares the native executable's output,
standard error, and status with the C pipeline's `purr run` byte for byte and
checks that a repeated production is byte-identical; the Percy-pipeline
variant checks the same through `purr-pcy`. The shared `$print_newline` shell
also moves the pinned integer-print scene, which is refreshed with the
verified rendering.

### 30.10 Wide frames (Phase 10.9)

The selector's frame capacity moves from fourteen parameters and fourteen
locals to 4096 of each; this supersedes the fourteen-slot statements in
Sections 30.3 and 30.4. Phase 10.33 raised the budget to 8192 of each (a
64 KiB frame) because the capture shell's builder exceeds the old limit when
the native backend compiles the compiler's own source. The small-frame encodings are unchanged: a
displacement that fits the signed byte form still emits the same `disp8`
bytes, and a frame or argument area that fits still uses `imm8`. The wider
forms are selected only when an offset needs them.

- `slot_disp_fits8` decides between the two ModRM spellings for every
  rbp-relative operand: `mov`, `cmp`, `idiv`, `movsd`, `ucomisd`, byte stores,
  and the implicit-constant guards all go through `push_slot_operand`.
- `frame_prologue`, `frame_epilogue`, and `release_arguments` choose
  `48 83 /imm8` while the byte count fits and `48 81 /imm32` beyond it.
- Parameters keep the caller-allocated argument area at rbp+16+8k, now with
  disp32 addressing when k is large; a call with many arguments pops the
  whole area through the imm32 form.

The acceptance rung adds `tests/native/bigframe.pcy` (sixty-four locals in a
use chain, so no C warning perturbs the stream), `tests/native/manyparams.pcy`
(twenty parameters, which exercises parameter disp32 and the imm32 argument
pop), and a regenerated `TestNativeProbeLowerFrameLimit` that writes 2049
declarations (4098 lowered locals) and expects the deterministic
`do not fit the slice's frame layout` message. The whole corpus runs through
`TestNativeProbeLowerCorpus` and its Percy-pipeline variant, comparing output,
standard error, and status with the C pipeline byte for byte. Stack-alignment
refinement, a System V interop convention, and register allocation remain
later slices; composite types, file I/O, and multi-module lowering remain the
next language-surface work.

### 30.11 Transitive heap marking (Phase 10.10)

The collector now traces pointers stored inside heap objects, not only the
conservative stack roots. This is the property arrays, structs, unions, and
maps depend on: an object reachable only through another object's payload
must stay live across a collection.

- `$mark_at` answers 1 when it marks a ledger-certified header that was not
  already marked, and 0 otherwise. `$scan_roots` ignores the answer;
  `$scan_heap` sums it so `$collect` can tell whether another pass is needed.
- `$scan_heap` walks every block from the heap base to the allocation cursor.
  For each marked block it scans every 8-byte word of the payload (the size
  header is skipped) and offers the word to `$mark_at`. The pass is
  conservative: a payload integer that happens to look like a heap address
  may retain a block, which is acceptable; a reachable block is never missed.
- `$collect` runs the stack root scan, repeats `$scan_heap` until a pass
  adds no marks, and only then sweeps. The first pass marks the inner block
  behind an outer object's payload; the second pass settles.
- `$ledger_at` reads a value's ledger byte without changing it, which is the
  probe's white-box view of the mark pass.

The acceptance rung is `TestNativeProbeGCGraph` and its `elf-gc-graph` scene.
The scene allocates an outer block, an inner block, and an unlinked block,
stores the inner address in the outer payload, marks only the outer explicitly
(never scanning the stack), runs `$scan_heap`, and reads both ledger bytes.
The expected output is `marked`, `unlinked`, `changed`, `settled`: the inner
block is 2 (marked), the unlinked block is 1 (allocated but unmarked), the
first pass reports one new mark, and the second reports zero. Disabling
`$scan_heap` flips the same scene to `missed`, `unlinked`, `nochange`,
`settled`, so the test is sensitive to the transitive edge rather than to a
stale conservative stack value. The existing `elf-gc` stress test still
pushes six hundred one-megabyte blocks through the collector and exits 0.

### 30.12 Arrays (Phase 10.11)

The native backend now supports arrays of int, bool, float, string, and
reference elements: `new T[n]`, `a[i]`, `a[i] = value`, compound `+=` and
`-=` on int and float elements, `length(a)`, array parameters, and array
returns. Byte arrays land in Section 30.13; string byte indexing remains
deferred.

The array object uses the runtime header ABI plus three words:

| Offset | Word |
| ---: | --- |
| 0 | whole object size, written by `$alloc` |
| 8 | element count |
| 16 | element size in bytes |
| 24 | data buffer's **block base** |

The data buffer is a separate GC object: its own size header at base+0 and
its element bytes from base+8. Storing the base, not the first element,
keeps the collector's conservative pointer match on a certified header.
`$array_new` allocates the object and the buffer, zeroes every element (an
empty array still allocates one byte, as the C runtime does), and returns the
object. Elements are eight bytes for int, float, string, and reference
elements, and one byte for bool. Negative lengths, non-positive element
sizes, and products that cannot fit a signed 64-bit request fail with the C
runtime's exact texts:

- `array length cannot be negative`
- `array element size must be positive`
- `array allocation is too large`
- `array access on a null array reference`
- `length of a null array reference`
- `array index <i> is out of range for length <n>`

The failure writers are Percy shells: `$write_byte_fd`, `$write_blob_fd`,
`$write_digits_fd`, `$write_int_fd`, `$fail_blob`, and `$fail_bounds`. They
write `purr: ` plus the message and a newline to descriptor 2, then exit
with status 1, byte for byte the C runtime's `pcy_rt_fail`. The bounds text
interpolates the index and length through the decimal writer, so the exact
text is available without a libc formatter.

Lowering evaluates an element address once through `$array_at`: null check,
`0 <= index < length`, then `data base + 8 + index * element_size`. Loads and
stores choose the element shape: an 8-byte load for int/ref, a byte load
normalized to bool, and a raw 64-bit load plus the new `BitsFloat` scene form
for float. Stores invert that choice; bool materializes one 0/1 byte through
a branch, and a reference copies its address into an int binding first. The
scene's transitive heap scan marks the data buffer from the array's payload
and then marks reference elements from the buffer's payload.

The acceptance rung is `tests/native/arrays.pcy` (int, bool, float, string,
`length`, element stores, compound element assignment, concatenated string
elements), `tests/native/arrayfns.pcy` (array parameter and array return),
and `tests/native/arrayfail.pcy` (a runtime bounds failure whose standard
error and status match the C pipeline). All three run through
`TestNativeProbeLowerCorpus` and its Percy-pipeline variant. The old
"array values are not supported yet" failure fixture is gone; string
indexing still fails with `string indexing is not supported yet`. Structs
land in Section 30.14; after Section 30.13 the remaining composite work is
maps, unions, tag switches, and string byte indexing.

### 30.13 Byte values and byte arrays (Phase 10.12)

`byte` now lowers as a 0..255 value in an int scene slot: equality and
unsigned relational comparisons are ordinary int comparisons because the
value never exceeds 255, and `print(byte)` routes to the integer print helper
and therefore prints the unsigned decimal value. `byte[]` uses the array
layout with an element size of one: creation, indexing, element assignment,
`length`, parameters, and returns all work through the Phase 10.11 array
runtime. A byte load is one raw byte read into an int; a byte store writes
the low byte.

- `int_from_byte(value)` is the identity on the 0..255 slot.
- `byte_from_int(value)` takes `value % 256` and adds 256 when the truncating
  remainder is negative, producing the low eight bits without a bitwise
  operator.
- `string_to_bytes(value)` allocates an element-size-one array of the
  string's byte length and copies the string's payload.
- `bytes_to_string(value)` rejects a null array (`byte array is null`) and a
  non-unit element size (`byte array element size is not 1`), scans for the
  first NUL, and fails with
  `byte array contains a NUL byte at index <i>` before allocating a
  length-carrying string object and copying the bytes. The NUL index is
  formatted by the same decimal writer as the array bounds message.

The acceptance rung is `tests/native/bytes.pcy` — byte creation, indexing,
printing, unsigned comparison, `byte_from_int` truncation (including negative
inputs), `int_from_byte`, `string_to_bytes`, `bytes_to_string`, and byte
parameters/returns — and `tests/native/bytesnul.pcy`, whose NUL failure
matches the C pipeline's standard error and status byte for byte. Both run
through `TestNativeProbeLowerCorpus` and its Percy-pipeline variant. String
byte indexing (`text[i]` yielding an int) remains deferred; structs land in
Section 30.14, and maps, unions, tag switches, and multi-module lowering
remain the next language-surface work.

### 30.14 Struct layout, literals, and field access (Phase 10.13)

Struct values are references to heap objects. The object begins with the
eight-byte runtime header, then fields in declaration order, each aligned to
its type:

- `int`, `float`, `string`, `array`, `struct`, `union`, `map`, and `enum`
  fields occupy eight bytes and align to eight; `bool` and `byte` fields
  occupy one byte and align to one. The whole object size rounds up to eight.
- A struct literal allocates `struct_size - 8` through the allocator (the
  header is the allocator's), then writes every field at its offset. All
  fields are required, so every readable payload byte is initialized.
- A member read evaluates the receiver once, adds the field's constant
  offset, and loads through the field's shape: int/enum, byte, normalized
  bool, float through `BitsFloat`, or an eight-byte reference.
- A member assignment uses the same single receiver evaluation; `=` stores,
  `+=` appends for a string field through the runtime's string concatenation,
  and `+=`/`-=` fold an int or float; the folded value is stored back. Field
  assignment on other shapes fails with its message.
- Field access on a null struct reference is not checked, matching the C
  pipeline's documented deferred behavior.

Composite values now have a reference shape: struct, union, and map values
are eight-byte references, while enum values are their eight-byte tag in an
int slot. Operations on unions, enums, and maps (variant construction,
`match`, map access) remain unsupported; their values can already travel
through locals, parameters, returns, fields, and arrays. The collector's
transitive heap scan marks reference fields because it scans the whole struct
payload.

The acceptance rung is `tests/native/structs.pcy` — int, bool, float, and
string fields, member assignment and compound assignment, struct parameters,
struct returns, nested structs, and arrays of structs — and
`tests/native/structmixed.pcy` — byte and array fields, an out-of-order
literal, field mutation, and reference fields. Both run through
`TestNativeProbeLowerCorpus` and its Percy-pipeline variant. The old
"struct declarations are not supported yet" fixture is gone. Later sections
30.15–30.21 cover union/enum construction and `match`, multi-module lowering,
and maps; file/process built-ins and the native compiler stage remain.

### 30.15 Multi-module lowering and variadic `print` (Phase 10.14)

The native lowering now consumes a whole checked `SemanticModel`, not one
module:

- Function shells register for every module before any body lowers. The root
  module keeps its bare scene name (`main`, `area`, ...); an imported
  module's functions take an `m<module-id>_` prefix, so same-named private
  functions cannot collide.
- A call resolves through the checked `Function.module` field and the same
  key, so cross-module calls reach the imported module's scene function.
- Bodies lower module by module with `lowering.module` and `lowering.path`
  switched to the current module, which makes `type_refs`, expression
  annotations, struct layouts, and diagnostic paths use that module's tables.
- `import` declarations produce no code; the loader already resolved them.
- The entry point is still the root module's zero-parameter, void `main`.

`print` now accepts one or more arguments. Each printable kind has a raw
writer and a newline wrapper: `$print_string_raw`/`$print`,
`$print_int_raw`/`$print_int`, `$print_bool_raw`/`$print_bool`, and
`$print_float_raw`/`$print_float`. A one-argument call uses the wrapper,
preserving the existing single-value behavior. A multi-argument call lowers
each value through its raw writer with a space blob between values and one
`$print_newline` at the end, matching the C pipeline's separators and
trailing newline. `eprint` is covered separately in Section 30.19.

The acceptance rung is the real `tests/modules` tree — imported structs,
public/private functions, cross-module calls, and `print(label(), area(room))`
— through `TestNativeProbeLowerModules` and the Percy-pipeline corpus loop,
byte-identical to `purr run` and deterministic across repeated productions.
`tests/native/printmany.pcy` covers strings, ints, mixed bool/float values,
and bytes in one call. The old single-module and single-print-argument
fixtures are gone. Later sections cover union/enum construction and `match`
and maps; file/process built-ins, the native compiler stage, and the
zero-dependency cut remain.

### 30.16 Enums and `match` (Phase 10.15)

Enum declarations need no scene code: an enum value is its eight-byte tag in
an int slot, and a qualified case reference (`Color.Red`) is a `Member` node
whose `ExprInfo.variant` the checker resolved. The lowering emits the
variant's index as a constant. `match` on an enum evaluates the scrutinee
once, compares the tag against each arm's variant index, lowers the arm body,
and falls through to the defensive `match on an invalid variant tag` failure.
`tests/native/enums.pcy` covers case constants, equality, parameters/returns,
and enum struct fields through both pipelines.

### 30.17 Unions and `match` (Phase 10.16)

A union object is flat: the runtime header at 0, the active tag at 8, then
every variant's fields in declaration order from offset 16, each aligned by
its type, with the total rounded to eight. `union_size` and
`union_field_offset` compute the layout; construction allocates
`size - 8`, writes the tag first, then stores the payload fields at their
offsets. A payload-less variant is constructed by its bare reference.
`match` on a union null-checks the reference (`match on a null union
reference`), loads the tag at offset 8, compares each arm, binds the variant's
fields by loading them at their flat offsets, and lowers the arm body.
`tests/native/unions.pcy` covers payload and empty construction, payload
bindings, enum matches, and multi-argument printing through both pipelines.

### 30.18 String indexing and `substring` (Phase 10.17)

`text[i]` calls `$string_at`: a null string reads as empty, the index is
checked against the length word, and the payload byte is zero-extended to an
int. A failure prints `purr: string index <i> is out of range for length <n>`
to standard error and exits 1. `substring(text, start, end)` calls
`$substring`, checks `0 <= start <= end <= length` (null reads as empty),
allocates a fresh length-carrying string, and copies the byte range. A
failure prints `purr: substring range <s>..<e> is out of range for length <n>`.
`tests/native/stringops.pcy`, `stringindexfail.pcy`, and
`substringfail.pcy` cover the success and failure paths through both
pipelines.

### 30.19 `eprint` (Phase 10.18)

`eprint(...)` lowers through the runtime's descriptor writers to descriptor 2:
strings use `$write_blob_fd`, ints and bytes use `$write_int_fd`, bools choose
the `true`/`false` blob, floats use the same `%g` formatter as `print` with
the descriptor threaded through `$print_float_raw` and its writer chain, a
space blob separates values, and one newline ends the line. The space is
emitted before the following argument is evaluated, so side-effecting
arguments interleave exactly as the C pipeline's comma expression does.
`tests/native/eprint.pcy` covers mixed values including floats, multiple
lines, and evaluation order through both pipelines.

### 30.20 `argv()` (Phase 10.19)

When the prescan sees `argv()`, the scene gains a 16-byte args blob and the
selector's opening paragraph saves the initial stack's `argc` at payload+0
and `argv` pointer at payload+8 before calling the entry. `$argv` allocates a
fresh `string[argc]`, reads each C argument with `$c_strlen`, copies it into a
normal length-carrying string object, and stores the reference in the array.
`TestNativeProbeArgv` runs the C and native executables with the same
non-empty vector, including an empty argument and one containing spaces, and
compares the observable arguments; `tests/native/argv.pcy` covers the
no-argument corpus run.

### 30.21 Maps (Phase 10.20)

Maps are string-keyed tables with inline value bytes. The object is the
runtime header plus five words:

| Offset | Word |
| ---: | --- |
| 0 | whole object size |
| 8 | entry count (`length`) |
| 16 | entry capacity |
| 24 | value size in bytes |
| 32 | key buffer block base |
| 40 | value buffer block base |
| 48 | hash index block base |

The key and value buffers are separate GC objects; their payloads start at
base+8, are zeroed on allocation, and hold eight-byte string references and
`value_size`-byte values respectively. `value_size` is one for bool and byte
values and eight for every scalar, tag, reference, or composite value. Keys
are compared by string content; a null key normalizes to the empty string.

The packed entry table keeps insertion order for iteration, and a separate
open-addressed **hash index** answers lookups:

- `$map_hash` is FNV-1a over the key's bytes, using a 64-bit offset basis and
  prime and wrapping multiplication.
- The index has twice the entry capacity as 64-bit slots. A slot stores
  `entry_index + 1`, `0` means empty, and `-1` is a tombstone. `$map_find`
  masks the hash to a slot, compares the slot's entry key with
  `$string_equal` only on a hit, and linear-probes on collisions.
- `$map_index_insert` stores a new entry in the first empty or tombstoned
  slot. Growth doubles the key/value buffers and the index, copies the packed
  entries, publishes the new bases and capacity, then reinserts every live
  entry.
- `$map_remove` tombstones the removed key's slot, swap-removes the last
  packed entry, repoints the index entry for the moved key, clears the vacated
  key slot, zeroes the vacated value bytes, and decrements the length. Map
  iteration order is still unspecified but remains stable between mutations.
- `$map_keys` copies the packed keys, so iteration does not consult the
  index.

Old buffers stay in stack bindings while replacements are allocated and
filled, and the map object receives new bases before the copy, so the
collector always sees both the old and new graphs. Tombstones are reused by
later inserts and disappear on the next growth; the map does not shrink.

`tools/bench/map_lookup.pcy` builds 4,000 string keys and times 4,000 hits
and 4,000 misses with the monotonic clock. On the reference run the native
hash index took 4 ms and 5 ms where the previous linear packed table took
343 ms and 384 ms.

- `$map_new(value_size)` allocates the object and the initial eight-entry
  buffers; non-positive value sizes fail with `map value size must be
  positive`.
- `$map_at` rejects a null map (`map lookup on a null map reference`) and a
  missing key with `purr: map has no entry for key "<key>"`, then returns the
  value's address.
- `$map_has` rejects a null map (`has on a null map reference`); `$map_set`
  rejects one with `map assignment on a null map reference`; `$map_length`
  rejects one with `length of a null map reference`.

Lowering covers `new map[string]V`, `m[k]`, `m[k] = v`, compound `+=`/`-=` on
int and float values, string `+=` appends through the runtime's string
concatenation, `has(m, k)`, and `length(m)`. Map values of every supported
type travel through the same int-bits boundary: bool becomes 0/1, float its
raw bits, and references their addresses. The runtime buffers are scanned
transitively, so reference keys and values stay alive.

The acceptance rung is `tests/native/maps.pcy` — ten int entries across a
growth boundary, an updated key, string/bool/float values, compound float
assignment, `has`, and `length` — `tests/native/stringmap.pcy` for string
value appends, and `tests/native/mapmissing.pcy`, whose missing-key standard
error and status match the C pipeline byte for byte.
Both run through `TestNativeProbeLowerCorpus` and its Percy-pipeline variant.
What remains is the file/process built-in family, the native compiler stage,
and the zero-dependency cut.

### 30.22 Recoverable file built-ins (Phases 10.21–10.23)

The first recoverable file built-ins now lower natively, all through raw
Linux syscalls and the predeclared result unions:

- `try_current_directory()` calls `getcwd(2)` into a 64 KiB buffer and builds
  `CurrentDirectoryResult` (`Ok { path }` at 16, `Failed { message }` at 24,
  total 32). Failure reasons use the Go-compatible mapping; a deleted current
  directory reports `getwd: no such file or directory`.
- `try_read_file(path)` opens with `open(2)`, sizes with `fstat(2)`, reads to
  EOF, closes, and builds `ReadFileResult`. Failures are `open|stat|read
  <path>: <reason>` with the same lower-case reason mapping.
- `try_write_file(path, text)` and `try_write_bytes(path, bytes)` share one
  writer: create/truncate with mode 0644 (`open` flags 577), write all bytes,
  close, and build `FileResult` (`Ok` tag 0 with no payload; `Failed` message
  at 16). Failures are `open|write|close <path>: <reason>`, with the exact
  `write <path>: short write` for a zero-byte write.
- `$errno_reason` maps ENOENT, EACCES, EISDIR, ENOTDIR, ENAMETOOLONG, EMFILE,
  ENFILE, ELOOP, and ENOMEM to the C runtime's lower-case texts, falling back
  to `unknown error`.

The corpus gained `currentdir.pcy`, `readfile.pcy`, `writefile.pcy`,
`writebytes.pcy`, and `writefail.pcy`, plus `TestNativeProbeReadFile` for the
existing/empty/directory/missing read cases. The file built-ins are ordinary
Percy shells; no C runtime call is involved.

### 30.23 Bitwise and shift operators (Phase 10.24)

The scene gained `BitAnd`, `BitOr`, `BitXor`, `BitNot`, `ShiftLeft`, and
`ShiftRight`. The selector encodes `and`, `or`, `xor`, `not`, `shl`, and `sar`
with the same slot addressing as the other binary forms. The lowering checks
that every operand is an int, and a shift count is range-checked at runtime
through `$fail_shift`: a count outside 0..63 prints
`purr: shift count <n> is outside 0..63` to standard error and exits 1. Bool
`==`/`!=` lower through a branch table over the two normalized bool slots.
`tests/native/bits.pcy`, `shiftfail.pcy`, and `booleq.pcy` cover the forms and
the failure text through both pipelines.

### 30.24 Stack-top capture and the 512 MiB heap (Phase 10.25)

The collector's conservative scan originally used the stack pointer captured
at first mapping time. A later collection from a shallower frame could miss
caller roots, and the self-hosted compiler exposed exactly that failure. The
selector's opening paragraph now writes the initial `rsp` into a static
`stack_top_blob`, and `$map` uses that value as the scan's upper bound. Probe
scenes without the blob keep the old map-time capture.

The native heap grows from 256 MiB to 512 MiB (ledger 64 MiB) because the
native compiler stage's working set exceeds the original target when the
linear maps and the full scene are live. `elf-oom` still halts with the exact
`purr: out of memory` text because its 4 GiB request exceeds the limit.

### 30.25 Native stage fixpoint (Phase 10.26)

`TestNativeProbeNativeFixpoint` proves the native stage is real:

1. The C-pipeline probe lowers `selfhost/native.pcy` into a native stage 2.
2. Stage 2, run with `PATH=/nonexistent`, lowers the same source into stage 3.
3. Stage 2 and stage 3 ELFs are **byte-identical** (1,833,192 bytes in the
   measured run); stage 3 also reproduces stage 4.
4. Stage 2 lowers `tests/native/arith.pcy`; that ELF is byte-identical to the
   C-pipeline probe's, and it runs with the expected `large`/`negged` output
   and status.

`selfhost/native.pcy` is the native backend's own probe: it imports the
loader, checker, semantic model, lowering, selector, ELF writer, and runtime.
The fixpoint therefore means the native backend can compile its own compiler
tooling to a native executable, not merely the C-emitting driver. The native
driver also compiles every fixture and `tests/modules` to C byte-identically
to the Go reference and runs them through the POSIX wrapper. The same
fixpoint test lowers `selfhost/driver.pcy` through stage 2: the resulting
driver ELF is byte-identical to the C-pipeline probe's, and that native-stage
driver emits byte-identical C to the Go-built stage 1 for `fizzbuzz.pcy`.

### 30.26 Environment lookup (Phase 10.27)

The native `try_getenv` reads the process environment from the `envp` vector
saved off the initial stack, since there is no libc `getenv` in that runtime.
The shell walks `envp` entry by entry, comparing the first `length(name)` bytes
of each `NAME=value` entry with the name and requiring the next byte to be the
`=` separator. An entry whose loaded pointer is null ends the walk. Empty
names and names containing `=` return `Unset` before the walk, matching the C
runtime's `getenv` guard. A match copies the value bytes into a fresh
GC-managed string and returns `EnvResult.Set`; no match returns
`EnvResult.Unset`.

What remains is file info, temp directories, listing, create/remove, process
launch/capture, then the production `purr build`/`run` native path and the
zero-dependency cut.

### 30.27 Directory creation and removal (Phase 10.28)

The native `try_create_directory` copies the path into a NUL-terminated buffer,
calls `mkdir(0755)`, and builds `FileResult`: `Ok` on success, or `Failed` with
`mkdir <path>: <reason>` from the shared errno table. `try_remove` calls
`lstat`, chooses `rmdir` for a directory and `unlink` otherwise, and reports
`remove <path>: <reason>` on either lstat or removal failure. The errno table
gained `file exists` (EEXIST) and `directory not empty` (ENOTEMPTY) so those
failures match the C runtime's text.

### 30.28 Directory listing (Phase 10.29)

The native `try_list_directory` opens the path with `O_DIRECTORY`, runs two
`getdents64` passes (count, then fill), closes the descriptor, insertion-sorts
the names bytewise, and builds `ListDirectoryResult.Ok { entries }`. The
`.`/`..` entries are skipped by a helper that checks the exact name bytes. A
failed open reports `open <path>: <reason>`; a failed read reports
`readdirent <path>: <reason>`.

### 30.29 File information (Phase 10.30)

The native `try_file_info` classifies the path with `lstat`, follows a symlink
with `stat`, and reports `Ok { is_file, is_directory, is_symlink, executable,
size }` using the same `S_IFMT` tests as the C runtime. A missing or
`ENOTDIR` path is `Missing`; a dangling link is `Ok` with only `is_symlink`
set. `executable` comes from `access(X_OK)`. Other failures are `lstat
<path>: <reason>` or `stat <path>: <reason>`.

### 30.30 Temporary directories (Phase 10.31)

The native `try_create_temp_directory` validates the prefix against the C
runtime's 1..64-byte `[A-Za-z0-9._-]` rule (rejecting `..`), resolves the base
from a non-empty `$TMPDIR` made absolute against the current directory, or
`/tmp`, joins `base/prefix.XXXXXX`, fills the six suffix bytes with
`getrandom`, and calls `mkdir(0700)` with the umask cleared, retrying on
`EEXIST`. `OK { path }` carries the created path; failures use `mkdir
<template>: <reason>`, or `stat <base>: <reason>` when the base itself is
missing.

### 30.31 Process launch (Phase 10.32)

The native `try_run` builds a NUL-terminated `argv` (`program` as `argv[0]`,
the argument array after it), forks, and `execve`s with the inherited `envp`.
A close-on-exec pipe carries the child's errno when `execve` fails, so the
parent reports `fork/exec <program>: <reason>` instead of mistaking the child's
127 exit for a normal status. The parent waits and maps a normal exit to
`Ok { status }` and signal termination to `Ok { status = 128 + signal }`.
### 30.32 Captured process launch (Phase 10.33)

The native `try_run_capture` shares `try_run`'s argv construction and direct
`execve` semantics but wires the child's stdin to `/dev/null`, its stdout and
stderr to separate pipes, and its start failures to a third pipe. The parent
multiplexes the three read ends with `poll`, appending each stream into a
16 MiB buffer, enforcing the `16777216`-byte limit, and rejecting NUL bytes
with their offsets. It reaps the child, maps the exit/signal status, and
builds `CapturedRunResult.Ok { status, stdout, stderr }`; every failure is
`Failed { message }` with the same `run`/`fork/exec`/`wait` text as `try_run`.

What remains is the production `purr build`/`run` native path and the
zero-dependency cut.

### 30.34 Production native build path (Phase 10.34)

The native lowering now covers the runtime intrinsics (`raw_load8`/
`raw_load64`, `raw_store8`/`raw_store64`, `raw_copy`, `raw_zero`,
`address_of`, and `syscall`), so a program that imports the reserved
`runtime/pcy` helpers lowers end to end. The string runtime normalizes a null
string to empty in `length`, equality, and concatenation, matching the C
runtime's `pcy_rt_string_value`, and compound `+=` on string array elements
and `++`/`--` on map entries are lowered.

The Percy `purr` now uses the native path by default for `build` and `run`:
`build_native` loads and checks the program, lowers it to a `NativeScene`,
selects it, assembles the ELF, and writes it with `runtime_write_executable` (mode
`0755`). No C compiler, libgc, assembler, or linker is invoked, and the C
runtime/codegen imports are gone from `purr/build.pcy`. `--native` is still
accepted as a no-op for compatibility. The path is validated by
`TestPurrPcyNativeBuild` (executable mode, fixture output parity with the C
pipeline, and `run --native`) and by `TestRuntimeIoWriterBothPipelines` (the
reserved runtime module and writer through both pipelines). The Go C pipeline
remains the frozen reference and bootstrap; the C-only fake-compiler, CC/GC
discovery, pkg-config, and compiler-diagnostic parity cases are retired, and
the help text states the native backend.

### 30.35 Zero-dependency verification (Phase 10.35)

`TestPercyPurrZeroDependency` runs the shipped Percy `purr` in the
zero-dependency rung of `proposals/zero-dependency-toolchain.md` Section 8:
the child environment contains only `PATH` (a directory holding the single
`purr` executable), `CC=/nonexistent`, `TMPDIR`, and `HOME`. With no Go, C
compiler, assembler, linker, pkg-config, or libgc reachable, it builds and
runs all nine fixture programs and `tests/modules/`, checks each output with
`readelf -d` for no `NEEDED` entries and no interpreter, builds `purr.pcy`
into a native stage B, and has stage B rebuild `purr.pcy` into a byte-identical
stage C. The host still bootstraps the `purr` under test with the frozen Go
tool; every step the test runs uses only the copied `purr` and the produced
static executables.

### 30.36 Sixteen-byte stack alignment (Phase 10.36)

The selector follows the System V AMD64 stack contract. A callee's prologue is
`push rbp; mov rbp, rsp; sub rsp, frame_size`, where `frame_size` rounds the
eight-byte local slots up to a multiple of sixteen, so `rsp` is 16-byte aligned
after the prologue. A caller pads an odd argument count with one eight-byte
slot below the arguments before the call and releases it after; the pad sits
below the arguments, so a parameter's `[rbp+16+8k]` position never shifts.
`_start` enters at the kernel's aligned `rsp` and calls the entry function
without arguments.

The white-box `elf-align` scene captures `rsp` in functions with zero, one,
and two locals, calls them with even and odd argument counts, and exits with
the sum of the captured low nibbles. `TestNativeProbeAlign` runs it: a correct
selector exits 0, while disabling the frame rounding or the odd-argument pad
produces status 8.

### 30.37 Native fatal read_file (Phase 10.37)

The native backend lowers the fatal `read_file` builtin through a `$read_file`
shell that mirrors the C runtime's `fopen`/`fseek`/`ftell`/`fread` path. It
opens the path, rejects a directory with `read_file: cannot determine the size
of '<path>': Invalid argument` and another non-regular file with `...: Illegal
seek` (the C runtime reaches these through fseek), enforces the 256 MiB limit
with the plain `read_file: file is larger than the maximum supported size`,
reads to the stat size, adjusts the length to the bytes actually read,
NUL-terminates the result, and closes the descriptor. Failures route through
`$fail_blob` (the `purr: ` prefix on standard error and status 1) with the
libc-cased `strerror` reasons, so the fatal text matches the C pipeline. The
recoverable `try_read_file` keeps the lower-case Go-compatible reasons.

`TestNativeProbeReadFileFatal` compares both pipelines over a regular file, an
empty file, a directory, a missing path, and a sparse file above the limit;
`tests/native/readfilefatal.pcy` covers the success-then-fatal sequence in the
lower corpus.

### 30.38 Straight-line register cache (Phase 10.38)

The selector keeps its stack-slot ABI but adds a first register-allocation
slice: a per-function cache of the binding whose current value sits in `rax`.
`load_rax` skips the slot load when the cache already holds that binding, and
`store_rax` records the binding after a full-word store. The cache survives
only straight-line code: labels, jumps, branches, calls, byte and xmm stores,
and raw memory writes (which may alias a slot) invalidate it, and each function
starts with no cached binding. `RawSyscall` and `Call` argument loads update the
cache so the following number/argument loads stay correct.

This is not a general allocator: locals still live in `[rbp-8k]`, and no
callee-saved register is allocated across a call. It removes a meaningful share
of `mov` traffic in straight-line code; measured on the native compiler itself,
the produced ELF fell from 2,550,576 to 2,284,336 bytes (about 10.4%).
`TestNativeProbe` (corpus, fixpoint, alignment, fatal read) and the full suite
verify behavior, and the native stage fixpoint remains byte-identical.

### 30.39 Loop control across the pipelines (Phase 10.39)

`break;` and `continue;` are lexed as keywords, parsed as statements, checked
only inside a loop (`InvalidLoopControl` otherwise), and emitted by the Go
generator, the Percy generator, and the native lowering. In the native
selector a function tracks the innermost loop's break and continue labels;
`continue` targets the condition in a `while` and the increment in a `for`.

Adding loop control exposed a match-codegen bug: a `match` compiled to a C
`switch`, so a user `break` inside an arm exited the match instead of the
enclosing loop. Both C generators now emit an `if`/`else if` chain on the tag,
with the final `else` as the defensive invalid-tag failure, which keeps break
and continue pointing at the loop. `tests/break_continue.pcy` covers both
statements and both inside a match arm; the checker differential corpus carries
the outside-loop errors, and the native corpus carries `loopcontrol.pcy`.

### 30.40 Growable arrays across the pipelines (Phase 10.40)

`push(array, value)` appends one element and returns the new length. The array
object gained a capacity word after its data pointer, so the length, element
size, and data fields keep their offsets; growth doubles the capacity, allocates
a fresh GC-managed buffer, copies the live payload, and leaves the old buffer to
the collector. Every reference to the array therefore observes the append.

The Go generator emits `pcy_rt_array_push(array, &(T){value})`: the element is
materialized as a compound literal of the array's C element type, so the helper
receives a stable address and copies exactly the right number of bytes; one
literal covers int, float, bool, byte, string, enum, struct, union, array, and
map elements. The Percy generator emits the same call from the semantic model.
The native lowering computes the element word through the value's shape, takes
the low byte for one-byte elements and the full word for eight-byte ones, and
calls the `$array_push` shell, which performs the same growth and stores through
the array object's capacity word. `tests/append.pcy`, `tests/native/push.pcy`,
and the checker, unit, and native corpora cover the element kinds, growth
across repeated appends, and the checker's non-array and wrong-element errors.

### 30.41 Selector instruction peepholes (Phase 10.81)

The selector keeps the stack-slot ABI but now emits shorter sequences for four
common forms:

- `ConstInt` with a value in the signed 32-bit range stores directly with
  `mov qword [rbp+disp], imm32`; zero uses `xor eax, eax` plus the normal slot
  store, which is shorter and keeps `rax` cached. Larger values keep the
  `movabs` path.
- `Copy` with the same target and source emits nothing.
- `RawLoad64`, `RawLoad8`, `RawStore64`, and `RawStore8` omit the zero
  displacement byte when their offset is zero, using the short `[reg]` forms.

Measured against the previous selector on the native compiler itself, the
generated ELF fell from 2,918,000 to 2,697,016 bytes (7.6%), and the compiled
map benchmark binary fell from 75,696 to 67,504 bytes (10.8%). Self-build wall
time is unchanged within run-to-run noise. The native corpus, self-build
determinism check, fixpoint, and full suite verify behavior.

Full register allocation, callee-saved allocation across calls, inlining, and
bounds-check elimination remain **deferred**.
