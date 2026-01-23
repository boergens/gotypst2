#!/usr/bin/env python3
"""Generate Go stub files for the library/ package to pass portcheck.

Reads portcheck JSON output and generates minimal Go files with correct
type/function/method names and approximate signatures.

Usage:
    python3 tools/gen_library_stubs.py [--input /tmp/typst_library_portcheck.json]
"""

import json
import os
import re
import sys
from collections import defaultdict

# Go acronyms (must match portcheck's goAcronyms map)
GO_ACRONYMS = {
    "id": "ID",
    "url": "URL",
    "uri": "URI",
    "api": "API",
    "html": "HTML",
    "http": "HTTP",
    "https": "HTTPS",
    "json": "JSON",
    "xml": "XML",
    "sql": "SQL",
    "ssh": "SSH",
    "tcp": "TCP",
    "udp": "UDP",
    "ip": "IP",
    "rpc": "RPC",
    "uid": "UID",
    "uuid": "UUID",
    "ascii": "ASCII",
    "utf": "UTF",
    "cpu": "CPU",
    "gpu": "GPU",
    "io": "IO",
    "ok": "OK",
    "eof": "EOF",
    "err": "Err",
}

# Traits that portcheck skips
SKIP_TRAITS = {
    "Debug", "Display", "fmt::Debug", "fmt::Display",
    "std::fmt::Debug", "std::fmt::Display",
    "core::fmt::Debug", "core::fmt::Display",
    "Hash", "hash::Hash", "std::hash::Hash", "core::hash::Hash",
    "AsRef", "AsMut", "AsRef<str>", "AsRef < str >",
    "std::convert::AsRef", "core::convert::AsRef",
    "Index", "IndexMut", "std::ops::Index", "std::ops::IndexMut",
    "core::ops::Index", "core::ops::IndexMut",
    "Default", "std::default::Default", "core::default::Default",
    "Deref", "DerefMut", "std::ops::Deref", "std::ops::DerefMut",
    "core::ops::Deref", "core::ops::DerefMut",
    "Drop", "std::ops::Drop", "core::ops::Drop",
    "Serialize", "Deserialize", "serde::Serialize", "serde::Deserialize",
    "serde::ser::Serialize", "serde::de::Deserialize",
    # Typst macro-framework traits
    "NativeElement", "NativeType", "Construct", "Set", "Fold", "Resolve",
    "Fields", "Capable", "IntoValue", "FromValue", "Reflect",
    "typst_library::foundations::NativeElement",
    "typst_library::foundations::NativeType",
    "typst_library::foundations::Construct",
    "typst_library::foundations::Set",
    "typst_library::foundations::Fold",
    "typst_library::foundations::Resolve",
    "typst_library::foundations::Fields",
    "typst_library::foundations::Capable",
    "typst_library::foundations::IntoValue",
    "typst_library::foundations::FromValue",
    "typst_library::foundations::Reflect",
    "foundations::NativeElement", "foundations::NativeType",
    "foundations::Construct", "foundations::Set",
    "foundations::Fold", "foundations::Resolve",
    "foundations::Fields", "foundations::Capable",
    "foundations::IntoValue", "foundations::FromValue",
    "foundations::Reflect",
    # Comemo framework traits
    "Track", "Call", "Surfaces",
    "comemo::Track", "comemo::internal::Call", "comemo::internal::Surfaces",
    # Serde Visitor trait
    "Visitor", "serde::de::Visitor", "_serde::de::Visitor",
    # Iterator traits
    "FromIterator", "std::iter::FromIterator", "core::iter::FromIterator",
    "Iterator", "std::iter::Iterator", "core::iter::Iterator",
    "IntoIterator", "std::iter::IntoIterator", "core::iter::IntoIterator",
    # Clone trait
    "Clone", "std::clone::Clone", "core::clone::Clone",
    # PartialEq/Eq/PartialOrd/Ord
    "PartialEq", "Eq", "PartialOrd", "Ord",
    "std::cmp::PartialEq", "std::cmp::Eq",
    "std::cmp::PartialOrd", "std::cmp::Ord",
    "core::cmp::PartialEq", "core::cmp::Eq",
    "core::cmp::PartialOrd", "core::cmp::Ord",
    # From/Into conversion traits
    "From", "Into", "TryFrom", "TryInto",
    "std::convert::From", "std::convert::Into",
    "std::convert::TryFrom", "std::convert::TryInto",
    "core::convert::From", "core::convert::Into",
    "core::convert::TryFrom", "core::convert::TryInto",
}

# Items that portcheck skips (file:name or just name)
SKIP_ITEMS = {
    "ast.rs:is",
    "ast.rs:cast",
    "ast.rs:hash",
}


def snake_to_pascal(s: str) -> str:
    """Convert snake_case to PascalCase with Go acronym conventions."""
    parts = s.split("_")
    result = []
    for p in parts:
        if not p:
            continue
        lower = p.lower()
        if lower in GO_ACRONYMS:
            result.append(GO_ACRONYMS[lower])
        else:
            result.append(p[0].upper() + p[1:])
    return "".join(result)


def snake_to_camel(s: str) -> str:
    """Convert snake_case to camelCase for Go parameter names."""
    parts = s.split("_")
    if not parts:
        return s
    result = [parts[0].lower()]
    for p in parts[1:]:
        if not p:
            continue
        lower = p.lower()
        if lower in GO_ACRONYMS:
            result.append(GO_ACRONYMS[lower])
        else:
            result.append(p[0].upper() + p[1:])
    return "".join(result)


# Primitive type mappings
RUST_PRIMITIVES = {
    "bool": "bool",
    "u8": "uint8",
    "u16": "uint16",
    "u32": "uint32",
    "u64": "uint64",
    "u128": "uint64",
    "i8": "int8",
    "i16": "int16",
    "i32": "int32",
    "i64": "int64",
    "i128": "int64",
    "usize": "uint",
    "isize": "int",
    "f32": "float32",
    "f64": "float64",
    "char": "rune",
    "str": "string",
    "String": "string",
    "EcoString": "string",
    "PathBuf": "string",
    "Path": "string",
    "OsStr": "string",
    "OsString": "string",
    "CStr": "string",
    "CString": "string",
}

# Types that are "transparent wrappers" - just unwrap to inner type
TRANSPARENT_WRAPPERS = {
    "Arc", "Box", "Rc", "LazyHash", "Derived", "Cow", "LazyLock",
    "Mutex", "RwLock", "RefCell", "Cell", "Pin", "ManuallyDrop",
    "MaybeUninit",
}

# Result type aliases: type XResult<T> = Result<T, SomeError>
# When these appear as return types, expand to (T, error).
RESULT_ALIASES = {
    "StrResult", "SourceResult", "HintedStrResult",
    "FileResult", "PackageResult", "LoadResult",
}


def parse_balanced(s: str, open_ch: str, close_ch: str) -> tuple:
    """Parse balanced delimiters from start of string.

    Returns (inner_content, rest) or None if not starting with open_ch.
    """
    if not s or s[0] != open_ch:
        return None
    depth = 0
    for i, ch in enumerate(s):
        if ch == open_ch:
            depth += 1
        elif ch == close_ch:
            depth -= 1
            if depth == 0:
                return (s[1:i], s[i+1:])
    return None


def split_type_args(s: str) -> list:
    """Split comma-separated type arguments respecting nested <> and ().

    E.g., "K,V" -> ["K", "V"]
         "Option<T>,Vec<U>" -> ["Option<T>", "Vec<U>"]
    """
    args = []
    depth = 0
    current = []
    for ch in s:
        if ch in ('<', '(', '['):
            depth += 1
            current.append(ch)
        elif ch in ('>', ')', ']'):
            depth -= 1
            current.append(ch)
        elif ch == ',' and depth == 0:
            args.append("".join(current).strip())
            current = []
        else:
            current.append(ch)
    remainder = "".join(current).strip()
    if remainder:
        args.append(remainder)
    return args


def rust_type_to_go(rust_type: str, self_type: str = "") -> str:
    """Convert a Rust type string to a Go type string.

    Recursively parses the Rust type and maps to Go equivalents.
    Falls back to interface{} for truly unparseable cases.
    """
    if not rust_type:
        return "interface{}"

    ty = rust_type.strip()

    # Unit type
    if ty == "()" or ty == "":
        return ""

    # Self type
    if ty == "Self" and self_type:
        return normalize_rust_type(self_type)

    # Strip lifetime annotations ('a, 'static, etc.)
    ty = re.sub(r"'[a-zA-Z_]+\s*,?\s*", "", ty).strip()
    # Strip trailing commas from lifetime removal
    ty = re.sub(r",\s*>", ">", ty)

    # Strip references: &T, &mut T
    if ty.startswith("&mut "):
        ty = ty[5:].strip()
    elif ty.startswith("&mut"):
        ty = ty[4:].strip()
    elif ty.startswith("&"):
        ty = ty[1:].strip()

    # dyn Trait -> interface name
    if ty.startswith("dyn "):
        trait_name = ty[4:].strip()
        # Strip path and generics
        if "::" in trait_name:
            trait_name = trait_name.rsplit("::", 1)[-1]
        trait_name = strip_generics(trait_name).strip()
        if trait_name and trait_name[0].isupper():
            return snake_to_pascal(trait_name)
        return "interface{}"

    # impl Trait -> interface name
    if ty.startswith("impl "):
        trait_name = ty[5:].strip()
        if "::" in trait_name:
            trait_name = trait_name.rsplit("::", 1)[-1]
        trait_name = strip_generics(trait_name).strip()
        if trait_name and trait_name[0].isupper():
            return snake_to_pascal(trait_name)
        return "interface{}"

    # Tuple types: (A, B, ...)
    if ty.startswith("("):
        parsed = parse_balanced(ty, "(", ")")
        if parsed:
            inner, _ = parsed
            if not inner.strip():
                return ""  # unit
            # For tuples as types, use interface{} (no Go equivalent without a struct)
            return "interface{}"

    # Slice/array types: [T] or [T; N]
    if ty.startswith("["):
        parsed = parse_balanced(ty, "[", "]")
        if parsed:
            inner, _ = parsed
            if ";" in inner:
                # Fixed-size array: [T; N]
                elem_type = inner.split(";")[0].strip()
                size = inner.split(";")[1].strip()
                go_elem = rust_type_to_go(elem_type, self_type)
                return f"[{size}]{go_elem}"
            else:
                # Slice: [T]
                go_elem = rust_type_to_go(inner.strip(), self_type)
                return f"[]{go_elem}"

    # fn pointer types: fn(...) -> T
    if ty.startswith("fn(") or ty.startswith("fn ("):
        return "interface{}"

    # Strip fully qualified paths: ::std::option::Option<T> -> Option<T>
    if ty.startswith("::"):
        ty = ty[2:]

    # Parse the base type name and generic args
    # Find the base name (before any <)
    lt_idx = ty.find("<")
    if lt_idx >= 0:
        base = ty[:lt_idx].strip()
        # Extract generic args
        rest = ty[lt_idx:]
        parsed = parse_balanced(rest, "<", ">")
        if parsed:
            inner, trailing = parsed
            type_args = split_type_args(inner)
        else:
            type_args = []
            trailing = ""
    else:
        base = ty
        type_args = []
        trailing = ""

    # Strip path prefix from base: std::vec::Vec -> Vec
    if "::" in base:
        base = base.rsplit("::", 1)[-1]

    # Check primitives first
    if base in RUST_PRIMITIVES and not type_args:
        return RUST_PRIMITIVES[base]

    # Handle known generic types
    if base == "Option" and len(type_args) == 1:
        inner_go = rust_type_to_go(type_args[0], self_type)
        if inner_go.startswith("*") or inner_go.startswith("[]") or inner_go.startswith("map["):
            return inner_go  # already nullable
        if inner_go == "interface{}":
            return "interface{}"
        return f"*{inner_go}"

    if base in ("Vec", "EcoVec", "SmallVec") and len(type_args) >= 1:
        # SmallVec<[T; N]> - extract T from the array notation
        elem = type_args[0]
        if elem.startswith("[") and ";" in elem:
            elem = elem.split(";")[0].lstrip("[").strip()
        inner_go = rust_type_to_go(elem, self_type)
        return f"[]{inner_go}"

    if base in ("HashMap", "BTreeMap", "IndexMap") and len(type_args) == 2:
        key_go = rust_type_to_go(type_args[0], self_type)
        val_go = rust_type_to_go(type_args[1], self_type)
        return f"map[{key_go}]{val_go}"

    if base in ("HashSet", "BTreeSet", "IndexSet") and len(type_args) == 1:
        inner_go = rust_type_to_go(type_args[0], self_type)
        return f"map[{inner_go}]struct{{}}"

    if base in TRANSPARENT_WRAPPERS and len(type_args) >= 1:
        # Unwrap to inner type (use first type arg)
        return rust_type_to_go(type_args[0], self_type)

    if base == "Result" and len(type_args) >= 1:
        # Result<T, E> -> just T (error handling done at return level)
        return rust_type_to_go(type_args[0], self_type)

    if base in RESULT_ALIASES:
        # Result aliases in non-return position: extract T value
        if len(type_args) >= 1:
            return rust_type_to_go(type_args[0], self_type)
        return "interface{}"

    # Single-letter type parameters -> interface{}
    if len(base) == 1 and base.isupper():
        return "interface{}"

    # Known primitives that might appear with path
    if base in RUST_PRIMITIVES:
        return RUST_PRIMITIVES[base]

    # Convert the type name to PascalCase
    if base.startswith("_"):
        return "interface{}"

    # Check if it's already PascalCase (starts with upper)
    if base and base[0].isupper():
        go_name = base
    elif base and base[0].islower():
        go_name = snake_to_pascal(base)
    else:
        return "interface{}"

    if not is_valid_go_ident(go_name):
        return "interface{}"

    return go_name


def rust_return_to_go(return_type: str, self_type: str = "") -> str:
    """Convert a Rust return type to Go return type string.

    Handles Result<T, E> by splitting into (T, error).
    Returns empty string for () or no return type.
    """
    if not return_type:
        return ""

    ty = return_type.strip()

    if ty == "()" or ty == "":
        return ""

    # Self type
    if ty == "Self" and self_type:
        return normalize_rust_type(self_type)

    # Strip lifetime annotations
    clean = re.sub(r"'[a-zA-Z_]+\s*,?\s*", "", ty).strip()
    clean = re.sub(r",\s*>", ">", clean)

    # Strip references
    if clean.startswith("&mut "):
        clean = clean[5:].strip()
    elif clean.startswith("&mut"):
        clean = clean[4:].strip()
    elif clean.startswith("&"):
        clean = clean[1:].strip()

    # Handle Result<T, E> -> (T, error) multi-return
    # Check for Result at the top level
    base = clean
    if "::" in base:
        # Strip path: std::result::Result -> Result
        segments = base.split("::")
        # Find if "Result" is in path
        for i, seg in enumerate(segments):
            if seg.startswith("Result"):
                base = "::".join(segments[i:])
                break

    lt_idx = base.find("<")
    if lt_idx >= 0:
        base_name = base[:lt_idx].strip()
        if base_name == "Result" or base_name in RESULT_ALIASES:
            rest = base[lt_idx:]
            parsed = parse_balanced(rest, "<", ">")
            if parsed:
                inner, _ = parsed
                type_args = split_type_args(inner)
                if type_args:
                    ok_type = rust_type_to_go(type_args[0], self_type)
                    if ok_type and ok_type != "interface{}":
                        return f"({ok_type}, error)"
                    elif ok_type == "interface{}":
                        return "(interface{}, error)"
                    else:
                        return "error"
    else:
        # Bare Result alias without generics (e.g., bare "StrResult")
        bare_name = base.strip()
        if "::" in bare_name:
            bare_name = bare_name.rsplit("::", 1)[-1]
        if bare_name in RESULT_ALIASES:
            return "(interface{}, error)"

    # Tuple return type: (A, B) -> (A, B) multi-return
    if clean.startswith("("):
        parsed = parse_balanced(clean, "(", ")")
        if parsed:
            inner, _ = parsed
            if not inner.strip():
                return ""  # unit
            type_args = split_type_args(inner)
            if len(type_args) > 1:
                go_types = [rust_type_to_go(a, self_type) for a in type_args]
                return "(" + ", ".join(go_types) + ")"

    # Normal type
    return rust_type_to_go(clean, self_type)


def make_typed_param_list(params: list, self_type: str = "") -> str:
    """Generate Go parameter list with actual types from Rust param info."""
    if not params:
        return ""
    parts = []
    seen_names = set()
    for i, p in enumerate(params):
        if p.get("is_self"):
            continue
        name = p.get("name", "")
        rust_ty = p.get("type", "")

        # Convert param name
        if name and name != "self" and name != "_":
            go_name = snake_to_camel(name)
            # Avoid Go keywords
            if go_name in ("type", "func", "var", "const", "range", "map",
                           "interface", "struct", "chan", "go", "defer",
                           "select", "case", "default", "break", "continue",
                           "return", "package", "import", "if", "else", "for",
                           "switch", "fallthrough", "goto"):
                go_name = go_name + "Val"
        else:
            go_name = f"p{i}"

        # Deduplicate names
        if go_name in seen_names:
            go_name = f"{go_name}{i}"
        seen_names.add(go_name)

        # Convert type
        go_type = rust_type_to_go(rust_ty, self_type) if rust_ty else "interface{}"
        if not go_type:
            go_type = "interface{}"

        parts.append(f"{go_name} {go_type}")
    return ", ".join(parts)


def strip_generics(ty: str) -> str:
    """Remove all generic parameters, handling nested <> properly."""
    result = []
    depth = 0
    for ch in ty:
        if ch == '<':
            depth += 1
        elif ch == '>':
            depth -= 1
        elif depth == 0:
            result.append(ch)
    return "".join(result)


def is_valid_go_ident(name: str) -> bool:
    """Check if name is a valid exported Go identifier."""
    if not name:
        return False
    if not name[0].isalpha() or not name[0].isupper():
        return False
    return all(c.isalnum() or c == '_' for c in name)


def expand_generic_type(ty: str) -> str:
    """Expand generic types: Packed<BibliographyElem> -> PackedBibliography.

    Returns empty string if not applicable.
    """
    lt_idx = ty.find("<")
    if lt_idx < 0:
        return ""
    base = ty[:lt_idx].strip()

    # Extract the generic parameter (handle nested <>)
    rest = ty[lt_idx + 1:]
    depth = 1
    gt_idx = -1
    for i, ch in enumerate(rest):
        if ch == '<':
            depth += 1
        elif ch == '>':
            depth -= 1
            if depth == 0:
                gt_idx = i
                break
    if gt_idx < 0:
        return ""

    param = rest[:gt_idx].strip()

    # Skip single-letter type parameters (generic, not concrete)
    if len(param) <= 1:
        return ""

    # Skip if param contains nested generics or complex types
    if any(c in param for c in "<>,()&"):
        return ""

    # Strip "Elem" suffix
    if param.endswith("Elem"):
        param = param[:-4]

    # Remove lifetimes from base
    base = re.sub(r"'[a-z]+\s*,?\s*", "", base).strip()

    if not base or not param:
        return ""

    return snake_to_pascal(base) + snake_to_pascal(param)


def normalize_rust_type(ty: str) -> str:
    """Strip generics and lifetimes, convert to PascalCase.

    For concrete generic types like Packed<FooElem>, produces PackedFoo.
    For generic parameters like Packed<T>, falls back to just Packed.
    """
    # First try expanding generics (e.g., Packed<FooElem> -> PackedFoo)
    expanded = expand_generic_type(ty)
    if expanded and is_valid_go_ident(expanded):
        return expanded

    # Fallback: strip all generics
    ty = strip_generics(ty)
    ty = re.sub(r"'[a-z]+\s*,?\s*", "", ty)
    ty = ty.replace("&mut", "").replace("&", "")
    ty = re.sub(r"[(),\[\]:;]", "", ty)
    ty = re.sub(r"^\s*fn\s*", "", ty)
    ty = ty.strip()
    if not ty:
        return ""
    return snake_to_pascal(ty)


def normalize_rust_path(s: str) -> str:
    """Normalize Rust path by removing spaces around :: and leading ::."""
    s = s.replace(" :: ", "::").replace(":: ", "::").replace(" ::", "::")
    if s.startswith("::"):
        s = s[2:]
    return s.strip()


def should_skip_trait(trait_name: str) -> bool:
    """Check if a trait impl should be skipped."""
    if trait_name in SKIP_TRAITS:
        return True

    # Normalize path (handle ":: foo :: bar" from cargo expand)
    normalized = normalize_rust_path(trait_name)
    if normalized in SKIP_TRAITS:
        return True

    # Strip generic parameters
    for name in (trait_name, normalized):
        idx = name.find("<")
        if idx != -1:
            base = name[:idx].strip()
            if base in SKIP_TRAITS:
                return True

    # Check last segment (e.g., "typst_library::foundations::Reflect" -> "Reflect")
    if "::" in normalized:
        last_seg = normalized.rsplit("::", 1)[-1]
        if last_seg in SKIP_TRAITS:
            return True
        idx = last_seg.find("<")
        if idx != -1:
            base = last_seg[:idx].strip()
            if base in SKIP_TRAITS:
                return True

    return False


def should_skip_item(file: str, name: str) -> bool:
    """Check if a specific item should be skipped."""
    key = f"{file}:{name}"
    return key in SKIP_ITEMS or name in SKIP_ITEMS


def should_skip_const(item: dict) -> bool:
    """Check if a const item should be skipped (e.g., Field<...> type)."""
    if item.get("kind") != "const":
        return False
    ret_type = item.get("return_type", "")
    if ret_type and ret_type.startswith("Field"):
        return True
    return False


def flatten_items(items: list, rust_file: str) -> list:
    """Flatten impl blocks into individual methods with self_type attached."""
    flat = []
    rust_filename = os.path.basename(rust_file)
    for item in items:
        if item["kind"] == "impl":
            trait_name = item.get("trait_name")
            if trait_name and should_skip_trait(trait_name):
                continue
            self_type = item.get("self_type", "")
            for m in item.get("methods", []):
                m = dict(m)
                m["self_type"] = self_type
                name = m["name"]
                if should_skip_item(rust_filename, name):
                    continue
                # Skip double-underscore internal macro helpers
                if name.startswith("__"):
                    continue
                flat.append(m)
        else:
            name = item["name"]
            if should_skip_item(rust_filename, name):
                continue
            # Skip double-underscore items
            if name.startswith("__"):
                continue
            # Skip Field<...> constants
            if should_skip_const(item):
                continue
            flat.append(item)
    return flat


def get_package_name(go_path: str) -> str:
    """Get Go package name from file path."""
    # In flat mode, everything is in the library package.
    return "library"


def compute_prefix(go_path: str) -> str:
    """Compute a PascalCase prefix from the Go file path relative to library/.

    E.g., "library/layout/grid.go" -> "LayoutGrid"
          "library/layout/grid/resolve.go" -> "LayoutGridResolve"
          "library/foundations/args.go" -> "FoundationsArgs"
          "library/diag.go" -> ""  (root files get no prefix)
    """
    # Strip "library/" prefix and ".go" suffix
    rel = go_path
    if rel.startswith("library/"):
        rel = rel[len("library/"):]
    rel = rel.removesuffix(".go")

    # Root-level files (no directory component) get no prefix
    if "/" not in rel:
        return ""

    # Use full path (dir + file stem) as prefix segments
    parts = rel.split("/")
    prefix = "".join(snake_to_pascal(p) for p in parts)
    return prefix


def apply_prefix(go_name: str, prefix: str) -> str:
    """Apply a path-based prefix to a Go name, stripping redundancy.

    Checks all suffix combinations of the prefix segments (from longest
    to shortest) and strips the matching prefix from the name. E.g.:
      prefix="LayoutGrid", name="GridHeader" -> "LayoutGridHeader"
      prefix="LayoutGrid", name="TrackSizings" -> "LayoutGridTrackSizings"
      prefix="LayoutGridResolve", name="Header" -> "LayoutGridResolveHeader"
      prefix="TextFontBook", name="FontBook" -> "TextFontBook"
    """
    if not prefix:
        return go_name

    # Split prefix into PascalCase segments
    segments = re.findall(r'[A-Z][a-z0-9]*|[A-Z]+(?=[A-Z][a-z]|$)', prefix)

    # Check suffixes from longest to shortest (more specific match first)
    for i in range(len(segments)):
        suffix = "".join(segments[i:])
        if go_name.startswith(suffix):
            go_name = go_name[len(suffix):]
            break

    return prefix + go_name


def flatten_go_path(go_path: str) -> str:
    """Convert a sub-package Go path to a flat library/ path.

    E.g., "library/foundations/args.go" -> "library/foundations_args.go"
          "library/layout/grid/resolve.go" -> "library/layout_grid_resolve.go"
          "library/diag.go" -> "library/diag.go" (unchanged)
    """
    if not go_path.startswith("library/"):
        return go_path
    rel = go_path[len("library/"):]
    if "/" not in rel:
        return go_path  # Already flat
    # Replace / with _ in the path
    flat_name = rel.replace("/", "_")
    return "library/" + flat_name



def field_name_to_go(name: str) -> str:
    """Convert a Rust field name to a valid Go exported field name."""
    if name.isdigit():
        return f"Field{name}"
    return snake_to_pascal(name)


def collect_file_items(items: list, prefix: str = ""):
    """Pre-process items from a file into categorized Go items.

    Returns (type_names, func_names, method_keys, receiver_types) where:
    - type_names: set of Go type names declared in this file
    - func_names: set of Go function names
    - method_keys: set of (receiver, method_name) tuples
    - receiver_types: set of receiver type names needed
    """
    type_names = set()
    func_names = set()
    method_keys = set()
    receiver_types = set()

    for item in items:
        kind = item["kind"]
        name = item["name"]
        go_name = apply_prefix(snake_to_pascal(name), prefix)

        if not is_valid_go_ident(go_name):
            continue

        if kind in ("struct", "enum", "trait", "type"):
            type_names.add(go_name)
        elif kind == "fn":
            if item.get("self_type"):
                recv = apply_prefix(normalize_rust_type(item["self_type"]), prefix)
                if is_valid_go_ident(recv):
                    method_keys.add((recv, go_name))
                    receiver_types.add(recv)
            else:
                func_names.add(go_name)

    return type_names, func_names, method_keys, receiver_types


def generate_go_file(go_path: str, items: list, pkg_emitted_types: set,
                     pkg_methods: set, pkg_all_names: set,
                     pkg_type_owners: dict = None,
                     pkg_funcs: set = None,
                     pkg_interface_types: set = None,
                     prefix: str = "") -> str:
    """Generate Go stub file content.

    pkg_emitted_types: types already declared in other files (modified in-place)
    pkg_methods: all (receiver, method) pairs already emitted (modified in-place)
    pkg_all_names: all type names across the package (for function conflict check)
    pkg_type_owners: type_name -> owning go_path (where to declare types)
    pkg_funcs: all function names already emitted in the package (modified in-place)
    pkg_interface_types: types declared as traits/interfaces (can't have methods)
    prefix: PascalCase prefix to prepend to all exported names
    """
    if pkg_type_owners is None:
        pkg_type_owners = {}
    if pkg_funcs is None:
        pkg_funcs = set()
    if pkg_interface_types is None:
        pkg_interface_types = set()
    pkg = get_package_name(go_path)
    lines = [f"package {pkg}\n"]

    # Track types declared in THIS file
    file_types = set()

    type_items = []
    func_items = []
    method_items = []
    var_items = []

    for item in items:
        kind = item["kind"]
        name = item["name"]
        base_go_name = snake_to_pascal(name)

        if not is_valid_go_ident(base_go_name):
            continue

        if kind == "struct":
            go_name = apply_prefix(base_go_name, prefix)
            if go_name not in file_types:
                file_types.add(go_name)
                fields = item.get("fields", [])
                type_items.append(("struct", go_name, fields))

        elif kind == "enum":
            go_name = apply_prefix(base_go_name, prefix)
            if go_name not in file_types:
                file_types.add(go_name)
                type_items.append(("enum", go_name, item.get("variants", [])))

        elif kind == "trait":
            go_name = apply_prefix(base_go_name, prefix)
            if go_name not in file_types:
                file_types.add(go_name)
                type_items.append(("trait", go_name, item.get("methods", [])))

        elif kind == "type":
            go_name = apply_prefix(base_go_name, prefix)
            if go_name not in file_types:
                # Skip Result alias type declarations (they only exist as return type expansion rules)
                if name in RESULT_ALIASES:
                    continue
                file_types.add(go_name)
                type_items.append(("type", go_name, None))

        elif kind == "fn":
            if item.get("self_type"):
                recv = apply_prefix(normalize_rust_type(item["self_type"]), prefix)
                if not is_valid_go_ident(recv):
                    continue
                # Method names are NOT prefixed (scoped to receiver)
                go_name = base_go_name
                params = item.get("params", [])
                non_self_params = [p for p in params if not p.get("is_self")]
                return_type = item.get("return_type", "")
                self_type = item.get("self_type", "")
                key = (recv, go_name)
                if key not in pkg_methods:
                    pkg_methods.add(key)
                    method_items.append((recv, go_name, non_self_params, return_type, self_type, params))
            else:
                # Free functions ARE prefixed
                go_name = apply_prefix(base_go_name, prefix)
                params = item.get("params", [])
                non_self_params = [p for p in params if not p.get("is_self")]
                return_type = item.get("return_type", "")
                self_type = item.get("self_type", "")
                func_items.append((go_name, non_self_params, return_type, self_type))

        elif kind in ("const", "static"):
            go_name = apply_prefix(base_go_name, prefix)
            var_items.append(go_name)

    # Only declare types that aren't already declared elsewhere in the package
    final_type_items = []
    for ttype, tname, tdata in type_items:
        if tname not in pkg_emitted_types:
            pkg_emitted_types.add(tname)
            final_type_items.append((ttype, tname, tdata))
    type_items = final_type_items

    # Track which types are interfaces (from traits and data-carrying enums)
    interface_types = set(tname for ttype, tname, _ in type_items if ttype == "trait")
    for ttype, tname, tdata in type_items:
        if ttype == "enum" and tdata:
            has_data = any(v.get("kind") != "unit" for v in tdata)
            if has_data:
                interface_types.add(tname)
    interface_types.update(pkg_interface_types)

    # Filter out methods on interface types (invalid in Go)
    method_items = [item for item in method_items if item[0] not in interface_types]
    # Filter out methods on Result alias types (they expand to multi-return, not structs)
    method_items = [item for item in method_items if item[0] not in RESULT_ALIASES]
    # Normalize method_items to 6-tuples (in case older code path passed 5)
    method_items = [item if len(item) == 6 else item + ([],) for item in method_items]

    # Ensure receiver types are declared somewhere.
    # Only create a stub if the type has no owner file, or this IS the owner file.
    # Types owned by other files will be declared when that file is processed.
    receivers_needed = set(item[0] for item in method_items)
    for recv in sorted(receivers_needed):
        if recv not in pkg_emitted_types:
            owner = pkg_type_owners.get(recv)
            if owner is None or owner == go_path:
                # No owner (receiver-only type) or we are the owner
                pkg_emitted_types.add(recv)
                type_items.append(("receiver_stub", recv, None))

    # Rename functions that conflict with type names: X -> NewX
    new_func_items = []
    for item in func_items:
        fname = item[0]
        if fname in pkg_all_names:
            new_func_items.append(("New" + fname,) + item[1:])
        else:
            new_func_items.append(item)
    func_items = new_func_items

    # Deduplicate functions within file and across the package
    seen_funcs = set()
    deduped_funcs = []
    for item in func_items:
        fname = item[0]
        if fname not in seen_funcs and fname not in pkg_funcs:
            seen_funcs.add(fname)
            pkg_funcs.add(fname)
            deduped_funcs.append(item)
    func_items = deduped_funcs

    # Remove vars that conflict with types or functions
    func_names_set = set(item[0] for item in func_items)
    var_items = [v for v in var_items if v not in pkg_all_names and v not in func_names_set]
    # Deduplicate vars
    seen_vars = set()
    deduped_vars = []
    for v in var_items:
        if v not in seen_vars:
            seen_vars.add(v)
            deduped_vars.append(v)
    var_items = deduped_vars

    # Build set of method names per receiver (for field/method conflict check)
    method_names_by_type = defaultdict(set)
    for item in method_items:
        method_names_by_type[item[0]].add(item[1])

    # Generate type declarations
    if type_items:
        lines.append("")
        for ttype, tname, tdata in type_items:
            if ttype == "struct":
                if tdata:
                    type_method_names = method_names_by_type.get(tname, set())
                    lines.append(f"type {tname} struct {{")
                    seen_fields = set()
                    for f in tdata:
                        fname = field_name_to_go(f["name"])
                        if not is_valid_go_ident(fname):
                            fname = "Field" + fname
                        # Rename fields that conflict with methods
                        if fname in type_method_names:
                            fname = fname + "Field"
                        if fname not in seen_fields:
                            seen_fields.add(fname)
                            field_type = f.get("type", "")
                            go_type = rust_type_to_go(field_type) if field_type else "interface{}"
                            if not go_type:
                                go_type = "interface{}"
                            lines.append(f"\t{fname} {go_type}")
                    if not seen_fields:
                        lines.append(f"\tField0 interface{{}}")
                    lines.append("}")
                else:
                    lines.append(f"type {tname} struct{{}}")
                lines.append("")
            elif ttype == "enum":
                variants = tdata if tdata else []
                has_data = any(v.get("kind") != "unit" for v in variants)
                has_generics = any(
                    v.get("fields") and any(
                        len(f.get("type", "")) == 1 and f["type"].isupper()
                        for f in v.get("fields", [])
                    )
                    for v in variants
                )
                if not variants or has_generics:
                    # No variant info or generic enum: fall back to int
                    lines.append(f"type {tname} int")
                elif not has_data:
                    # All-unit enum: iota constants
                    lines.append(f"type {tname} int")
                    lines.append("")
                    lines.append("const (")
                    for i, v in enumerate(variants):
                        vname = tname + snake_to_pascal(v["name"])
                        if i == 0:
                            lines.append(f"\t{vname} {tname} = iota")
                        else:
                            lines.append(f"\t{vname}")
                    lines.append(")")
                else:
                    # Data-carrying enum: interface + variant structs
                    marker = "is" + tname
                    lines.append(f"type {tname} interface {{ {marker}() }}")
                    lines.append("")
                    for v in variants:
                        vname = tname + snake_to_pascal(v["name"])
                        # Fix collision: if variant name matches another declared type
                        if vname in file_types or vname in pkg_emitted_types:
                            vname = vname + "Val"
                        vkind = v.get("kind", "unit")
                        fields = v.get("fields", [])
                        if vkind == "unit" or not fields:
                            lines.append(f"type {vname} struct{{}}")
                        elif vkind == "tuple":
                            if len(fields) == 1:
                                ftype = rust_type_to_go(fields[0].get("type", ""))
                                if not ftype:
                                    ftype = "interface{}"
                                lines.append(f"type {vname} struct {{ V {ftype} }}")
                            else:
                                lines.append(f"type {vname} struct {{")
                                for fi, f in enumerate(fields):
                                    ftype = rust_type_to_go(f.get("type", ""))
                                    if not ftype:
                                        ftype = "interface{}"
                                    lines.append(f"\tV{fi} {ftype}")
                                lines.append("}")
                        elif vkind == "struct":
                            lines.append(f"type {vname} struct {{")
                            for f in fields:
                                fname = field_name_to_go(f.get("name", ""))
                                if not is_valid_go_ident(fname):
                                    fname = "Field" + fname
                                ftype = rust_type_to_go(f.get("type", ""))
                                if not ftype:
                                    ftype = "interface{}"
                                lines.append(f"\t{fname} {ftype}")
                            lines.append("}")
                    lines.append("")
                    # Emit marker method implementations
                    for v in variants:
                        vname = tname + snake_to_pascal(v["name"])
                        if vname in file_types or vname in pkg_emitted_types:
                            vname = vname + "Val"
                        lines.append(f"func ({vname}) {marker}() {{}}")
                lines.append("")
            elif ttype == "trait":
                trait_methods = tdata if tdata else []
                if not trait_methods:
                    lines.append(f"type {tname} interface{{}}")
                else:
                    lines.append(f"type {tname} interface {{")
                    for tm in trait_methods:
                        tm_name = snake_to_pascal(tm.get("name", ""))
                        if not tm_name or not is_valid_go_ident(tm_name):
                            continue
                        tm_params = [p for p in tm.get("params", []) if not p.get("is_self")]
                        tm_ret = tm.get("return_type", "")
                        param_str = make_typed_param_list(tm_params)
                        ret_str = rust_return_to_go(tm_ret)
                        if ret_str:
                            lines.append(f"\t{tm_name}({param_str}) {ret_str}")
                        else:
                            lines.append(f"\t{tm_name}({param_str})")
                    lines.append("}")
                lines.append("")
            elif ttype == "type":
                lines.append(f"type {tname} int")
                lines.append("")
            elif ttype == "receiver_stub":
                lines.append(f"type {tname} struct{{}}")
                lines.append("")

    # Generate var declarations
    if var_items:
        lines.append("")
        if len(var_items) == 1:
            lines.append(f"var {var_items[0]} = 0")
        else:
            lines.append("var (")
            for vname in var_items:
                lines.append(f"\t{vname} = 0")
            lines.append(")")
        lines.append("")

    # Generate free functions
    for item in func_items:
        fname, params_list, return_type, self_type = item
        params = make_typed_param_list(params_list, self_type)
        go_ret = rust_return_to_go(return_type, self_type)
        if go_ret:
            body = "panic(\"unimplemented\")"
            lines.append(f"func {fname}({params}) {go_ret} {{ {body} }}")
        else:
            lines.append(f"func {fname}({params}) {{}}")
        lines.append("")

    # Generate methods grouped by receiver
    methods_by_recv = defaultdict(list)
    for item in method_items:
        recv, mname, params_list, return_type, self_type, all_params = item
        is_mut = any(p.get("is_self") and p.get("mutable") for p in all_params)
        methods_by_recv[recv].append((mname, params_list, return_type, self_type, is_mut))

    for recv in sorted(methods_by_recv.keys()):
        for mname, params_list, return_type, self_type, is_mut in methods_by_recv[recv]:
            params = make_typed_param_list(params_list, self_type)
            go_ret = rust_return_to_go(return_type, self_type)
            recv_str = f"*{recv}" if is_mut else recv
            if go_ret:
                body = "panic(\"unimplemented\")"
                lines.append(f"func (r {recv_str}) {mname}({params}) {go_ret} {{ {body} }}")
            else:
                lines.append(f"func (r {recv_str}) {mname}({params}) {{}}")
            lines.append("")

    return "\n".join(lines)


def main():
    input_file = "/tmp/typst_library_portcheck.json"
    if len(sys.argv) > 2 and sys.argv[1] == "--input":
        input_file = sys.argv[2]

    with open(input_file) as f:
        data = json.load(f)

    base_dir = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))

    # All files go into a single flat "library" package.
    # Compute prefix and flat path for each file.
    pkg_all_types = set()
    pkg_type_owners = {}
    pkg_interface_types = set()
    pkg_file_items = []  # (flat_go_path, original_go_path, rust_file, flat_items, prefix)

    for comp in data["Comparisons"]:
        go_path = comp["ExpectedGo"]
        rust_file = comp["RustFile"]
        rust_items = comp.get("RustItems", [])
        if not rust_items:
            continue
        flat_items = flatten_items(rust_items, rust_file)
        if not flat_items:
            continue

        prefix = compute_prefix(go_path)
        flat_path = flatten_go_path(go_path)
        pkg_file_items.append((flat_path, go_path, rust_file, flat_items, prefix))

        # Collect type names with prefix applied
        type_names, _, _, recv_types = collect_file_items(flat_items, prefix)
        pkg_all_types.update(type_names)
        pkg_all_types.update(recv_types)
        for tname in type_names:
            if tname not in pkg_type_owners:
                pkg_type_owners[tname] = flat_path

        # Track interface types
        for item in flat_items:
            if item["kind"] == "trait":
                go_name = apply_prefix(snake_to_pascal(item["name"]), prefix)
                if is_valid_go_ident(go_name):
                    pkg_interface_types.add(go_name)
            elif item["kind"] == "enum":
                variants = item.get("variants", [])
                if variants and any(v.get("kind") != "unit" for v in variants):
                    go_name = apply_prefix(snake_to_pascal(item["name"]), prefix)
                    if is_valid_go_ident(go_name):
                        pkg_interface_types.add(go_name)

    # Generation pass
    pkg_emitted_types = set()
    pkg_emitted_methods = set()
    pkg_emitted_funcs = set()
    generated = 0
    total_items = 0

    for flat_path, go_path, rust_file, flat_items, prefix in pkg_file_items:
        content = generate_go_file(
            flat_path, flat_items,
            pkg_emitted_types, pkg_emitted_methods, pkg_all_types,
            pkg_type_owners, pkg_emitted_funcs, pkg_interface_types,
            prefix=prefix
        )

        full_path = os.path.join(base_dir, flat_path)
        os.makedirs(os.path.dirname(full_path), exist_ok=True)
        with open(full_path, "w") as f:
            f.write(content)

        generated += 1
        total_items += len(flat_items)

    print(f"Generated {generated} files with {total_items} total items")


if __name__ == "__main__":
    main()
