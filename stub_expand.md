# Stub Expansion Instructions

You have been assigned a bead to expand a stub file in the `library/` module. This document explains what to do.

## Your Task

Implement the function bodies in the assigned Go stub file based on the corresponding Rust source file. The stubs already have correct type signatures, parameter names, and return types — your job is to replace `panic("unimplemented")` with real Go logic.

## Finding the Rust Source

The Rust reference is at `typst-reference/crates/typst-library/src/`. The mapping is direct:

| Go stub | Rust source |
|---------|-------------|
| `library/diag.go` | `typst-reference/crates/typst-library/src/diag.rs` |
| `library/foundations/args.go` | `typst-reference/crates/typst-library/src/foundations/args.rs` |
| `library/layout/grid/resolve.go` | `typst-reference/crates/typst-library/src/layout/grid/resolve.rs` |

Replace `.go` with `.rs` and `library/` with `typst-reference/crates/typst-library/src/`.

## What to Do

1. Read the Rust source file to understand the logic.
2. Implement function bodies — replace `panic("unimplemented")` with equivalent Go logic.
3. Refine any remaining `interface{}` types where you can determine the correct concrete type from the Rust source.
4. Follow the naming conventions in `CLAUDE.md` (PascalCase, acronym rules, etc.).

## Rules

### DO NOT change any other files

You may ONLY modify the single stub file assigned to you. Do not touch any other file in the repo, even if it seems helpful. This applies even in unsupervised/accept-edits mode. If you believe another file needs changes, stop and ask the user.

### DO NOT change the outward-facing interface

The function names, method receivers, exported type names, parameter types, and return types are already correct. Do not rename them. You may:
- Replace `interface{}` with a concrete type if you can determine the correct one from the Rust source
- Add unexported helper functions/types within the same file
- Adjust value vs pointer receivers if needed for mutability

You may NOT:
- Rename exported functions, methods, types, or constants
- Remove exported items
- Change parameter or return types that are already concrete (not `interface{}`)
- Add new exported items that weren't in the stub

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

## Handling Rust Patterns

The stub signatures already translate most Rust types to Go (`Option<T>` → `*T`, `Vec<T>` → `[]T`, `Result<T,E>` → `(T, error)`, etc.). When implementing bodies, use these patterns:

| Rust | Go equivalent |
|------|---------------|
| `enum` with variants | Interface with variant structs, or iota constants for simple enums |
| `match` | `switch` statement |
| `unwrap()` / `expect()` | Check error, panic if unrecoverable |
| `clone()` | Copy the value (Go copies by value for structs) |
| `?` operator | `if err != nil { return ..., err }` |
| `iter().map().collect()` | `for` loop building a slice |
| `impl Trait for Type` | Type satisfies interface (no explicit declaration needed) |
| Closures `\|x\| expr` | `func(x T) R { return expr }` |
| `Arc::new(x)` | Just `x` (shared ownership isn't needed in most Go translations) |

## When You're Stuck

If a function depends heavily on types/interfaces from other files that are still stubs, implement what you can and leave `panic("unimplemented")` for functions that are impossible without the dependency. Note which functions are blocked and why.

If anything is unclear, just ask the user. We'll be around to answer questions.

Do NOT attempt to fix other files to unblock yourself.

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
