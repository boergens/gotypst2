# Stub Expansion Instructions

You have been assigned a bead to expand a stub file in the `library/` module. This document explains what to do.

## Your Task

Implement the function bodies in the assigned Go stub file based on the corresponding Rust source file. The stubs already have correct type signatures, parameter names, and return types — your job is to replace `panic("unimplemented")` with real Go logic.

**Important mental model:** Every type you reference — `Engine`, `Spanned`, `Value`, `NativeFuncData`, all of them — is also a stub right now. That's expected. You are not writing code that will run today. You are writing the logic structure that will work once all stubs are filled in. Write your implementation as if every type already had its real methods and fields. Construct values, call methods, use fields — trust the signatures. Don't go looking for type definitions in other files; they're all hollow too and seeing that will only confuse you.

## Finding the Rust Source

The Rust reference is at `typst-reference/crates/typst-library/src/`. The mapping is direct:

| Go stub | Rust source |
|---------|-------------|
| `library/diag.go` | `typst-reference/crates/typst-library/src/diag.rs` |
| `library/foundations/args.go` | `typst-reference/crates/typst-library/src/foundations/args.rs` |
| `library/layout/grid/resolve.go` | `typst-reference/crates/typst-library/src/layout/grid/resolve.rs` |

Replace `.go` with `.rs` and `library/` with `typst-reference/crates/typst-library/src/`.

## What to Do

1. Read your stub file and the corresponding Rust source file. That's it — don't read other files unless you truly need a type definition you can't infer from context.
2. Implement **ALL** function bodies — replace every `panic("unimplemented")` with equivalent Go logic. No function should be left unimplemented.
3. Refine any remaining `interface{}` types where you can determine the correct concrete type from the Rust source.
4. Follow the naming conventions in `CLAUDE.md` (PascalCase, acronym rules, etc.).

**Be direct and efficient.** Read the stub, read the Rust source, implement. Don't explore the codebase looking at unrelated files, don't read other stub files "for reference," don't search for type definitions across the repo. The types in your stub's signature are already correct — trust them and write the implementation.

## Rules

### DO NOT change any other files

You may ONLY modify the single stub file assigned to you. Do not touch any other file in the repo, even if it seems helpful. This applies even in unsupervised/accept-edits mode. If you believe another file needs changes, stop and ask the user.

### DO NOT change the outward-facing interface

The function names, method receivers, exported type names, parameter types, and return types are already correct. Do not rename them. You may:
- Replace `interface{}` with a concrete type if you can determine the correct one from the Rust source
- Add unexported helper functions/types within the same file
- Add unexported methods to variant structs (e.g., helper methods that don't need to be exported)

You may NOT:
- Rename exported functions, methods, types, or constants
- Remove exported items
- Change parameter or return types that are already concrete (not `interface{}`)
- Add new exported items that weren't in the stub
- Change the interface/struct nature of a type (e.g., don't convert a `type Value interface` to a struct)
- Add methods directly on interface types (add them on variant structs or as free functions instead)
- Change pointer vs value receivers (these are already set correctly based on `&mut self`)

### DO NOT run project-wide or module-wide commands

Do not run:
- `go build ./...`
- `go test ./...`
- `go vet ./...`
- `go run ./tools/portcheck`
- Any command that operates on the whole module

### You MAY run a syntax check on your specific file

This is acceptable:
```bash
gofmt -e library/path/to/your_file.go > /dev/null
```

Or to check just that file compiles in isolation (syntax only):
```bash
go build ./library/path/to/your_package/
```

Only if the package is self-contained enough. When in doubt, just use `gofmt -e`.

### DO NOT modify go.mod or go.sum

If you need a new dependency, stop and ask the user.

### DO NOT add tests

Your job is implementation only. Tests will be handled separately.

## Generated Type Patterns

The stub generator produces specific Go patterns for different Rust type categories. Understanding these is essential for correct implementation.

### Data-Carrying Enums (interface + variant structs)

Rust enums with data become a Go interface with a private marker method, plus a struct per variant:

```rust
// Rust:
pub enum Value {
    None,
    Int(i64),
    Str(EcoString),
}
```

```go
// Generated Go:
type Value interface { isValue() }

type ValueNone struct{}
type ValueInt struct { V int64 }
type ValueStr struct { V string }

func (ValueNone) isValue() {}
func (ValueInt) isValue() {}
func (ValueStr) isValue() {}
```

**Variant field naming:**
- Tuple variants with 1 field: `V`
- Tuple variants with N fields: `V0`, `V1`, `V2`, ...
- Struct variants: original field names PascalCased

**Important:** Methods are NOT generated on the interface type itself. If the Rust source has methods on the enum, they should be implemented as either:
- Functions that accept the interface: `func ValueRepr(v Value) string`
- Methods on each variant struct individually (if behavior differs per variant)
- A type switch inside a helper

**Matching on variants** uses type switches:
```go
// Rust: match value { Value::Int(n) => ..., Value::Str(s) => ... }
// Go:
switch v := value.(type) {
case ValueInt:
    // use v.V
case ValueStr:
    // use v.V
}
```

### All-Unit Enums (iota constants)

Rust enums with no data become `int` types with iota constants:

```rust
// Rust:
pub enum Dir { LTR, RTL, TTB, BTT }
```

```go
// Generated Go:
type Dir int

const (
    DirLTR Dir = iota
    DirRTL
    DirTTB
    DirBTT
)
```

These CAN have methods directly on them (value receiver).

### Traits (interfaces with methods)

Rust traits become Go interfaces with the trait's method signatures:

```rust
// Rust:
pub trait DeprecationSink {
    fn emit(&self, message: &str, until: Option<&str>);
}
```

```go
// Generated Go:
type DeprecationSink interface {
    Emit(message string, until *string)
}
```

### Result Aliases

`StrResult<T>`, `SourceResult<T>`, `HintedStrResult<T>`, `FileResult<T>`, `PackageResult<T>`, and `LoadResult<T>` are all Rust type aliases for `Result<T, SomeError>`. They expand to Go multi-return `(T, error)`:

```rust
// Rust:
fn cast(&self) -> StrResult<Value> { ... }
```

```go
// Generated Go:
func (r Foo) Cast() (Value, error) { panic("unimplemented") }
```

These Result alias types are NOT emitted as Go types — they exist only as return type expansion rules. When implementing, use standard Go error returns.

### Pointer Receivers (&mut self)

Rust methods taking `&mut self` generate pointer receivers in Go:

```rust
// Rust:
fn hint(&mut self, hint: impl Into<EcoString>) { ... }
```

```go
// Generated Go:
func (r *SourceDiagnostic) Hint(hint ImplInto) {}
```

Value receivers (`r Type`) correspond to `&self` or `self` in Rust.

## Handling Rust Patterns

The stub signatures already translate most Rust types to Go (`Option<T>` → `*T`, `Vec<T>` → `[]T`, `Result<T,E>` → `(T, error)`, etc.). When implementing bodies, use these patterns:

| Rust | Go equivalent |
|------|---------------|
| `enum` with data variants | Interface + variant structs (see above) |
| `enum` with unit variants only | `type X int` + iota constants (see above) |
| `match` on enum | `switch v := x.(type)` for data enums, `switch x` for unit enums |
| `unwrap()` / `expect()` | Check error, panic if unrecoverable |
| `clone()` | Copy the value (Go copies by value for structs) |
| `?` operator | `if err != nil { return ..., err }` |
| `iter().map().collect()` | `for` loop building a slice |
| `impl Trait for Type` | Type satisfies interface (no explicit declaration needed) |
| Closures `\|x\| expr` | `func(x T) R { return expr }` |
| `Arc::new(x)` | Just `x` (shared ownership isn't needed in most Go translations) |
| `StrResult<T>` / `SourceResult<T>` | `(T, error)` multi-return |
| `Self` in enum methods | The interface type (construct variant structs as return values) |

## Implement EVERYTHING

**Every function in your file must be implemented.** Do not leave any function as `panic("unimplemented")`.

If a function returns a struct type that's still a stub elsewhere, return a zero value of that type. For example:
```go
// Even if NativeFuncData is still a stub struct, implement it:
func (r Read) Data() NativeFuncData { return NativeFuncData{} }
```

If a function's logic is complex and depends on unported infrastructure, write the best approximation you can:
- Return zero values for types you can't fully construct
- Use `fmt.Errorf("not yet implemented: ...")` for error returns if the logic is truly impossible
- But **never** use `panic("unimplemented")` — that's the marker for "no one has touched this yet"

The bar for "impossible" is very high. Most functions CAN be implemented even when surrounding types are stubs — you just return constructed values. Only error-returning functions where you genuinely cannot determine what to return should use the `fmt.Errorf` fallback.

## Common Patterns

- **`Self` type in variant struct fields:** Some struct variants reference `Self` (e.g., `SelectorOr { V []Self }`). This means the interface type (e.g., `[]Selector`). The `Self` in generated stubs is a placeholder — replace it with the correct interface type when implementing.

- **Enum constructors:** Rust's `Value::Int(42)` becomes `ValueInt{V: 42}` in Go. Construct variant structs directly.

- **Methods on interface types:** If the Rust source has methods on an enum that's now a Go interface, implement them as free functions or use type switches on the variant structs.

Do NOT attempt to fix other files to unblock yourself. Do NOT read other files "for reference" — your stub + the Rust source is all you need.

## When You're Done

1. Stage and commit your changes with a descriptive message:
   ```bash
   git add library/path/to/your_file.go
   git commit -m "Implement library/path/to/your_file.go"
   ```
2. Push your work to the remote:
   ```bash
   git push
   ```
3. Mark your bead as closed:
   ```bash
   bd close <your-bead-id>
   bd sync
   ```

**Your work is not complete until it is pushed.** Do not stop at just editing the file — always commit and push so your implementation is preserved and visible to others.

## Picking Up the Next Bead

After finishing a bead, check `bd ready` for available work. **Prefer beads where you already have context** — for example:

- If you just implemented `foundations/float.go`, pick up `foundations/int.go` or `foundations/decimal.go` next (same subpackage, similar patterns, you've already read the relevant Rust source)
- If you read types from `diag.rs` while implementing another file, pick up `diag.go` next
- Files in the same directory share types and imports — staying in the same subpackage minimizes ramp-up time

Only move to a different subpackage when there's nothing related left to do.
