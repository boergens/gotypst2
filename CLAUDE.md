# gotypst2

Go port of the Typst compiler. All current work is stub expansion — see `TODO.md`.

## Task: Expand Stubs

Pick a `[ ]` item from `TODO.md`, implement it, mark it `[x]`, commit, push. Then pick the next one and repeat until stopped.

## Mental Model

Every type you reference — `Engine`, `Spanned`, `Value`, `NativeFuncData`, all of them — is also a stub right now. That's expected. You are not writing code that will run today. You are writing the logic structure that will work once all stubs are filled in. Write your implementation as if every type already had its real methods and fields. Construct values, call methods, use fields — trust the signatures. **Don't go looking for type definitions in other files; they're all hollow too and seeing that will only confuse you.**

## Workflow

1. Read your stub file and the corresponding Rust source file. **That's it** — don't read other files.
2. Implement **ALL** function bodies — replace every `panic("unimplemented")` with equivalent Go logic.
3. Refine any remaining `interface{}` types where you can determine the correct concrete type from the Rust source.
4. `gofmt -e` your file, mark the TODO item `[x]`, commit, push. **Do this for each file before starting the next one — never batch multiple files into one commit.**

## Finding the Rust Source

The Rust reference is at `typst-reference/crates/typst-library/src/`. The mapping is direct:

| Go stub | Rust source |
|---------|-------------|
| `library/diag.go` | `typst-reference/crates/typst-library/src/diag.rs` |
| `library/foundations/args.go` | `typst-reference/crates/typst-library/src/foundations/args.rs` |
| `library/layout/grid/resolve.go` | `typst-reference/crates/typst-library/src/layout/grid/resolve.rs` |

Replace `.go` with `.rs` and `library/` with `typst-reference/crates/typst-library/src/`.

**The reference directory contains only `.rs` (Rust) files — never look for `.go` files there.**

## Rules

### ONLY modify the single stub file assigned to you

Do not touch any other file in the repo. This applies even in unsupervised/accept-edits mode.

### DO NOT change the outward-facing interface

The function names, method receivers, exported type names, parameter types, and return types are already correct. You may:
- Replace `interface{}` with a concrete type if you can determine the correct one from the Rust source
- Add unexported helper functions/types within the same file
- Add unexported methods to variant structs

You may NOT:
- Rename exported functions, methods, types, or constants
- Remove exported items or add new exported ones
- Change parameter or return types that are already concrete (not `interface{}`)
- Change the interface/struct nature of a type
- Add methods directly on interface types (use variant structs or free functions)
- Change pointer vs value receivers (already set correctly from `&mut self`)

### DO NOT run project-wide commands

Do not run `go build ./...`, `go test ./...`, `go vet ./...`, or `go run ./tools/portcheck`.

You MAY run `gofmt -e library/path/to/your_file.go > /dev/null` to check syntax.

### DO NOT modify go.mod, go.sum, or add tests

## Implement EVERYTHING

**Every function in your file must be implemented.** No function may be left as `panic("unimplemented")`.

- If a function returns a stub struct type, return a zero value:
  ```go
  func (r Read) Data() NativeFuncData { return NativeFuncData{} }
  ```
- If logic is truly impossible without unported infrastructure, use `fmt.Errorf("not yet implemented: ...")` for error returns.
- **Never** leave `panic("unimplemented")` — that's the marker for "no one has touched this yet."

The bar for "impossible" is very high. Most functions CAN be implemented even when surrounding types are stubs.

## Generated Type Patterns

**Data-carrying enums** → interface + variant structs:
```go
type Value interface { isValue() }
type ValueNone struct{}
type ValueInt struct { V int64 }
type ValueStr struct { V string }
func (ValueNone) isValue() {}
func (ValueInt) isValue() {}
func (ValueStr) isValue() {}
```
- Tuple variants with 1 field: `V`. With N fields: `V0`, `V1`, ...
- Struct variants: original field names PascalCased
- Match with `switch v := value.(type) { case ValueInt: ... }`
- Methods on the interface don't exist — use free functions or type switches
- Methods that return `Self` should return the interface type (construct variant structs)

**All-unit enums** → iota constants:
```go
type Dir int
const (
    DirLTR Dir = iota
    DirRTL
    DirTTB
    DirBTT
)
```
These CAN have methods directly on them (value receiver).

**Traits** → interfaces with method signatures:
```go
type DeprecationSink interface {
    Emit(message string, until *string)
}
```

**Result aliases** (`StrResult<T>`, `SourceResult<T>`, `HintedStrResult<T>`, etc.) → `(T, error)` multi-return. Not emitted as Go types.

**Pointer receivers** → `&mut self` methods use `*Type` receiver. Value receivers correspond to `&self` or `self`.

## Rust→Go Pattern Reference

| Rust | Go |
|------|-----|
| `match` on data enum | `switch v := x.(type)` |
| `match` on unit enum | `switch x` |
| `?` operator | `if err != nil { return ..., err }` |
| `unwrap()` / `expect()` | check + panic |
| `clone()` | copy by value |
| `iter().map().collect()` | `for` loop building a slice |
| `impl Trait for Type` | Type satisfies interface implicitly |
| Closures `\|x\| expr` | `func(x T) R { return expr }` |
| `Arc::new(x)` | just `x` |
| `Value::Int(42)` | `ValueInt{V: 42}` |
| `Self` in variant fields | the interface type |

## Common Patterns

- **`Self` in variant struct fields:** e.g., `SelectorOr { V []Self }` means `[]Selector`. Replace `Self` with the interface type.
- **Enum constructors:** `Value::Int(42)` → `ValueInt{V: 42}`.
- **Methods on interface types:** Implement as free functions or type switches on variant structs.

## Naming Conventions

| Rust | Go |
|------|-----|
| `snake_case` functions | `PascalCase` methods/functions |
| `SCREAMING_SNAKE_CASE` consts | `SCREAMINGSNAKECASE` vars |
| `Type::new()` | `NewType()` |
| `type.method()` | `type.Method()` |

Acronyms are all-caps: `is_id_start` → `IsIDStart`.

## Protected Modules (Do Not Modify)

- `syntax/` - typst-syntax port (100% coverage)
- `timing/` - typst-timing port (100% coverage)
- `utils/` - typst-utils port (100% coverage)
- `tools/portcheck/` - Rust→Go API validation tool

## When Done

```bash
git add library/path/to/your_file.go
git commit -m "Implement library/path/to/your_file.go"
git push
```

Your work is not complete until it is pushed.
