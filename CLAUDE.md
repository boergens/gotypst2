# gotypst2

Go port of the Typst compiler, starting with the syntax crate.

## Protected Modules (Do Not Modify Without Consent)

**IMPORTANT:** The following modules are considered stable and should NOT be modified without explicit user consent, even in accept-edits mode:

- `utils/` - The typst-utils port (100% API coverage, 100% signature match)
- `tools/portcheck/` - The Rust→Go API validation tool

If changes to these modules are needed, always ask the user first and explain why.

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
│   ├── parser.go     # Recursive descent parser
│   ├── ast.go        # AST node interface and AstMarkup type
│   ├── ast_subsplit_code.go      # Code expressions (Array, Dict, Binary, etc.)
│   ├── ast_subsplit_control.go   # Control flow (Let, If, For, While, etc.)
│   ├── ast_subsplit_expr.go      # Expr interface and helpers
│   ├── ast_subsplit_literal.go   # Literals (Int, Float, Str, Bool, etc.)
│   ├── ast_subsplit_markup.go    # Markup nodes (Text, Strong, Emph, etc.)
│   ├── ast_subsplit_math.go      # Math nodes (Equation, MathFrac, etc.)
│   └── ast_subsplit_pattern.go   # Patterns and imports
├── utils/            # Go port of typst-utils crate
│   ├── utils.go      # Core utilities (MathClass, GroupByKey, Numeric, etc.)
│   ├── bitset.go     # BitSet, SmallBitSet
│   ├── hash.go       # Hash128, LazyHash, ManuallyHash, HashLock
│   ├── pico.go       # PicoStr, ResolvedPicoStr (interned strings)
│   ├── scalar.go     # Scalar (f64 with Eq/Hash)
│   ├── version.go    # TypstVersion, Version(), DisplayCommit()
│   ├── deferred.go   # Deferred (lazy goroutine execution)
│   ├── duration.go   # FormatDuration
│   ├── listset.go    # ListSet
│   ├── protected.go  # Protected
│   ├── round.go      # RoundWithPrecision, RoundIntWithPrecision
│   ├── fat.go        # Fat pointer utilities
│   └── macros.go     # Singleton helper (Rust macro equivalents)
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
- `Default` (Go uses zero values)
- `Deref`, `DerefMut` (Go doesn't have operator overloading)
- `Serialize`, `Deserialize` (Serde traits - use `encoding/json` if needed)

### Skipped Rust Items

Some Rust-specific patterns don't translate to Go and are skipped by portcheck:
- `fn is<T>()` - Use Go type assertions instead
- `fn cast<T>()` - Use Go type assertions instead
- `fn hash()` - Hash trait method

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

### AST Type Naming (avoiding SyntaxKind conflicts)

Go doesn't allow a type and a const with the same name in the same package. Since `kind.go` defines SyntaxKind constants like `Markup`, `Text`, `Space`, etc., the AST wrapper types must use different names.

**Solution:** Use `Ast` prefix for AST node types:
```go
// kind.go has:
const Markup SyntaxKind = ...

// ast.go uses:
type AstMarkup struct{ node *SyntaxNode }
```

**Kind constant aliases:** At the top of `ast.go`, we define private aliases that capture the SyntaxKind values:
```go
const (
    kindMarkup = Markup  // Captures value before any shadowing
    kindText   = Text
    // ...
)
```

These `kind*` aliases are used throughout the AST code for comparisons like `node.Kind() == kindMarkup`.

**Types that need Ast prefix:** All types that would conflict with SyntaxKind constants:
- Markup → AstMarkup
- Text → AstText
- Ident → AstIdent
- etc.

**Types that DON'T need prefix:** Types not in conflict (no SyntaxKind constant):
- Expr (interface)
- Pattern (interface)
- ArrayItem, DictItem, Arg, Param (enum-like interfaces)
- UnOp, BinOp, Assoc (operator types in ast_subsplit_code.go)

### Splitting Large Files (subsplit convention)

Large Rust files (like `ast.rs`) can be split across multiple Go files using the `_subsplit_` naming convention. The portcheck tool automatically combines these files when validating:

```
syntax/
├── ast.go                    # Main file (required)
├── ast_subsplit_expr.go      # Split file for Expr types
├── ast_subsplit_pattern.go   # Split file for Pattern types
└── ast_subsplit_import.go    # Split file for import types
```

**Naming convention:**
- Main file: `<name>.go` (e.g., `ast.go`)
- Split files: `<name>_subsplit_<description>.go` (e.g., `ast_subsplit_expr.go`)

The `_subsplit_` prefix is intentionally verbose to avoid collisions with legitimate file names. All items from the main file and its subsplit files are combined when checking against the corresponding Rust file.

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

### Ported Files (continued)
- ✅ ast.go - Typed AST nodes (split across ast.go and ast_subsplit_*.go files)

### Ported Files (typst-utils)
- ✅ utils.go - Core utilities (MathClass, GroupByKey, Numeric interface, slice helpers)
- ✅ bitset.go - BitSet, SmallBitSet
- ✅ hash.go - Hash128, LazyHash, ManuallyHash, HashLock (uses github.com/dchest/siphash)
- ✅ pico.go - PicoStr, ResolvedPicoStr (interned strings with bitcode encoding)
- ✅ scalar.go - Scalar (f64 with Eq/Hash support)
- ✅ version.go - TypstVersion, Version(), DisplayCommit()
- ✅ deferred.go - Deferred (lazy goroutine execution)
- ✅ duration.go - FormatDuration (human-readable duration formatting)
- ✅ listset.go - ListSet (set backed by sorted/unsorted slice)
- ✅ protected.go - Protected (value wrapper requiring access justification)
- ✅ round.go - RoundWithPrecision, RoundIntWithPrecision
- ✅ fat.go - Fat pointer utilities (adapted for Go interfaces)
- ✅ macros.go - Singleton helper (Rust singleton!/sub_impl!/assign_impl! equivalents)

### Remaining Files (typst-syntax)
- ⬚ highlight.go - Syntax highlighting
- ⬚ reparser.go - Incremental reparsing

### Current API Coverage

**typst-syntax:**
Run `go run ./tools/portcheck -crate typst-syntax` to see current port status.
- API Coverage: 98.3%
- Signature Match: 100%

**typst-utils:**
Run `go run ./tools/portcheck -crate typst-utils` to see current port status.
- API Coverage: 100%
- Signature Match: 100%

## Dependencies

- Go 1.21+
- Rust toolchain (for rustapi tool)
- github.com/dchest/siphash v1.2.3 (for 128-bit SipHash in utils/hash.go)
