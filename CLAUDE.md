# gotypst2

Go port of the Typst compiler, starting with the syntax crate.

## Stub Expansion (library/ files)

If you are working on a `library/` stub file (any bead titled "Expand stub: ..."), these rules are **mandatory and override everything else in this document.**

### Mental Model

Every type you reference — `Engine`, `Spanned`, `Value`, `NativeFuncData`, all of them — is also a stub right now. That's expected. You are not writing code that will run today. You are writing the logic structure that will work once all stubs are filled in. Write your implementation as if every type already had its real methods and fields. Construct values, call methods, use fields — trust the signatures. **Don't go looking for type definitions in other files; they're all hollow too and seeing that will only confuse you.**

### Workflow

1. Read your stub file and the corresponding Rust source file. **That's it** — don't read other files.
2. Implement **ALL** function bodies — replace every `panic("unimplemented")` with equivalent Go logic.
3. Refine any remaining `interface{}` types where you can determine the correct concrete type from the Rust source.
4. `gofmt -e` your file, commit, push, close the bead.

**Be direct and efficient.** Read the stub, read the Rust source, implement. Don't explore the codebase looking at unrelated files, don't read other stub files "for reference," don't search for type definitions across the repo.

### Finding the Rust Source

The Rust reference is at `typst-reference/crates/typst-library/src/`. The mapping is direct:

| Go stub | Rust source |
|---------|-------------|
| `library/diag.go` | `typst-reference/crates/typst-library/src/diag.rs` |
| `library/foundations/args.go` | `typst-reference/crates/typst-library/src/foundations/args.rs` |
| `library/layout/grid/resolve.go` | `typst-reference/crates/typst-library/src/layout/grid/resolve.rs` |

Replace `.go` with `.rs` and `library/` with `typst-reference/crates/typst-library/src/`.

### Implement EVERYTHING

**Every function in your file must be implemented.** No function may be left as `panic("unimplemented")`.

- If a function returns a struct type that's still a stub elsewhere, return a zero value:
  ```go
  func (r Read) Data() NativeFuncData { return NativeFuncData{} }
  ```
- If a function's logic is truly impossible without unported infrastructure, use `fmt.Errorf("not yet implemented: ...")` for error returns.
- **Never** leave `panic("unimplemented")` — that's the marker for "no one has touched this yet."

The bar for "impossible" is very high. Most functions CAN be implemented even when surrounding types are stubs.

### Hard Rules

- **ONLY modify the single stub file assigned to you.** Do not touch any other file.
- **DO NOT read other Go files** in the repo. Your stub + the Rust source is all you need.
- Do not rename exported functions, methods, types, or constants.
- Do not remove exported items or add new exported ones.
- Do not change the interface/struct nature of a type.
- Do not change pointer vs value receivers (already set correctly from `&mut self`).
- Do not change parameter or return types that are already concrete.
- Do not run `go build ./...`, `go test ./...`, `go vet ./...`, or `go run ./tools/portcheck`.
- Do not modify `go.mod` or `go.sum`.
- You MAY add unexported helper functions/types within the same file.
- You MAY run `gofmt -e library/path/to/your_file.go > /dev/null` to check syntax.

### Generated Type Patterns

**Data-carrying enums** → interface + variant structs:
```go
type Value interface { isValue() }
type ValueNone struct{}
type ValueInt struct { V int64 }
func (ValueNone) isValue() {}
func (ValueInt) isValue() {}
```
- Tuple variants with 1 field: `V`. With N fields: `V0`, `V1`, ...
- Struct variants: original field names PascalCased.
- Match with `switch v := value.(type) { case ValueInt: ... }`
- Methods on the interface don't exist — use free functions or type switches.

**All-unit enums** → iota constants:
```go
type Dir int
const (
    DirLTR Dir = iota
    DirRTL
)
```

**Traits** → interfaces with method signatures:
```go
type DeprecationSink interface {
    Emit(message string, until *string)
}
```

**Result aliases** (`StrResult<T>`, `SourceResult<T>`, etc.) → `(T, error)` multi-return. Not emitted as Go types.

**Pointer receivers** → `&mut self` methods use `*Type` receiver.

### Rust→Go Pattern Reference

| Rust | Go |
|------|-----|
| `match` on data enum | `switch v := x.(type)` |
| `match` on unit enum | `switch x` |
| `?` operator | `if err != nil { return ..., err }` |
| `unwrap()` / `expect()` | check + panic |
| `clone()` | copy by value |
| `iter().map().collect()` | `for` loop building a slice |
| `Arc::new(x)` | just `x` |
| `Value::Int(42)` | `ValueInt{V: 42}` |
| `Self` in variant fields | the interface type |
| Closures `\|x\| expr` | `func(x T) R { return expr }` |

### When Done

```bash
git add library/path/to/your_file.go
git commit -m "Implement library/path/to/your_file.go"
git push
bd close <your-bead-id>
bd sync
```

---

## Protected Modules (Do Not Modify Without Consent)

The following modules are stable and should NOT be modified without explicit user consent:

- `syntax/` - typst-syntax port (100% coverage)
- `timing/` - typst-timing port (100% coverage)
- `utils/` - typst-utils port (100% coverage)
- `tools/portcheck/` - Rust→Go API validation tool

## Naming Conventions

| Rust | Go |
|------|-----|
| `snake_case` functions | `PascalCase` methods/functions |
| `SCREAMING_SNAKE_CASE` consts | `SCREAMINGSNAKECASE` vars |
| `Type::new()` | `NewType()` |
| `type.method()` | `type.Method()` |

Acronyms are all-caps: `is_id_start` → `IsIDStart`.

## Generating Library Stubs

```bash
# Quick workflow:
go run ./tools/portcheck -crate typst-library -format json > /tmp/typst_library_portcheck.json
python3 tools/gen_library_stubs.py --input /tmp/typst_library_portcheck.json

# Full workflow (with macro expansion):
cd typst-reference && cargo expand -p typst-library --lib > /tmp/typst-library-expanded.rs && cd ..
cd tools/rustapi && cargo build --release && cd ../..
./tools/rustapi/target/release/rustapi --file /tmp/typst-library-expanded.rs --crate-name typst-library --format json > /tmp/typst-library-api.json
go run ./tools/portcheck -crate typst-library -rustapi-json /tmp/typst-library-api.json -format json > /tmp/typst_library_portcheck.json
python3 tools/gen_library_stubs.py --input /tmp/typst_library_portcheck.json
```

## Dependencies

- Go 1.21+
- Python 3 (for gen_library_stubs.py)
- Rust toolchain (for rustapi tool)
- `cargo-expand` (for macro expansion)
- github.com/dchest/siphash v1.2.3
