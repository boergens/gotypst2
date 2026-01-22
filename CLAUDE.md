# gotypst2

Go port of the Typst compiler, starting with the syntax crate.

## Project Structure

```
.
├── syntax/           # Go port of typst-syntax crate
│   ├── kind.go       # SyntaxKind enum (token/node types)
│   ├── set.go        # SyntaxSet bitset for syntax kinds
│   ├── span.go       # Span and Spanned types for source locations
│   ├── lines.go      # Text buffer with line/column conversion
│   ├── source.go     # Source file management
│   ├── node.go       # SyntaxNode, LinkedNode, SyntaxError types
│   ├── lexer.go      # Lexer and Scanner for tokenization
│   ├── path.go       # VirtualPath, RootedPath, FileId interning
│   ├── package.go    # PackageSpec, PackageVersion, manifest types
│   └── parser.go     # Recursive descent parser
├── tools/
│   ├── portcheck/    # Go tool to validate port compliance
│   └── rustapi/      # Rust tool to extract API surface as JSON
└── typst-reference/  # Rust reference implementation (submodule or copy)
```

## Development Workflow

### Running the Port Checker

```bash
# Check all crates
go run ./tools/portcheck

# Check specific crate
go run ./tools/portcheck -crate typst-syntax

# Verbose output
go run ./tools/portcheck -crate typst-syntax -v
```

### Building the Rust API Extractor

```bash
cd tools/rustapi
cargo build --release
```

The rustapi tool parses Rust source files using `syn` and outputs JSON describing the public API surface.

## Porting Guidelines

### Naming Conventions

| Rust | Go |
|------|-----|
| `snake_case` functions | `PascalCase` methods/functions |
| `SCREAMING_SNAKE_CASE` consts | `SCREAMINGSNAKECASE` vars |
| `Type::new()` | `(Type) New()` or `NewType()` |
| `type.method()` | `type.Method()` |

**Acronym handling:** Go convention uses all-caps for acronyms (e.g., `is_id_start` → `IsIDStart`, not `IsIdStart`). The portcheck tool handles this automatically for common acronyms like ID, URL, HTTP, JSON, etc.

### Struct Fields

Export struct fields that correspond to Rust public fields so portcheck can validate them:
```go
// Rust: pub struct Foo(u64)
// Go:
type Foo struct {
    Bits uint64  // Exported for portcheck
}
```

### Skipped Rust Traits

The following Rust traits don't need Go equivalents and are automatically skipped by portcheck:
- `Debug`, `Display` (use `fmt.Stringer` if needed)
- `Hash` (Go has built-in map key support)
- `AsRef`, `AsMut` (Go uses explicit conversion)
- `Index`, `IndexMut` (Go uses direct slice access instead of operator overloading)

### Pattern for "Constructor" Methods

Rust associated functions like `Span::from_range()` become methods on the zero value:
```go
// Rust: impl Span { pub fn from_range(...) -> Span }
// Go:
func (Span) FromRange(id FileId, start, end int) Span {
    // ...
}

// Usage: span := Span{}.FromRange(id, 0, 10)
```

## Current Progress

Run `go run ./tools/portcheck -crate typst-syntax` to see current port status.

### Ported Files (typst-syntax)
- ✅ kind.go - SyntaxKind enum
- ✅ set.go - SyntaxSet bitset
- ✅ span.go - Span and Spanned types
- ✅ lines.go - Text buffer
- ✅ source.go - Source file management
- ✅ node.go - SyntaxNode, LinkedNode, SyntaxError
- ✅ lexer.go - Lexer, Scanner, tokenization
- ✅ path.go - VirtualPath, RootedPath, FileId interning
- ✅ package.go - PackageSpec, PackageVersion, PackageManifest
- ✅ parser.go - Recursive descent parser (markup, math, full code expression parsing)

### Remaining Files
- ⬚ ast.go - Typed AST nodes
- ⬚ highlight.go - Syntax highlighting
- ⬚ reparser.go - Incremental reparsing

### Current API Coverage
Run `go run ./tools/portcheck -crate typst-syntax` to see current port status.
- API Coverage: ~54%
- Signature Match: 100%

## Dependencies

- Go 1.21+
- Rust toolchain (for rustapi tool)
