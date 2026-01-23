// portcheck - Verify Go port matches Rust API surface
//
// Usage: go run ./tools/portcheck [options]
//
// This tool enforces 1:1 mapping between Rust and Go files.
// It consumes JSON from the rustapi tool and compares against Go source.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// CrateMapping defines how Rust crates map to Go packages.
var CrateMapping = map[string]string{
	"typst-syntax":  "syntax",
	"typst-timing":  "timing",
	"typst-utils":   "utils",
	"typst-eval":    "eval",
	"typst-realize": "realize",
	"typst-layout":  "layout",
	"typst-library": "library",
	"typst-pdf":     "pdf",
	"typst-html":    "html",
	"typst-svg":     "svg",
	"typst-kit":     "kit",
	"typst-render":  "render",
}

// Rust API types (from rustapi JSON output)
type RustApiReport struct {
	Crates []RustCrate `json:"crates"`
}

type RustCrate struct {
	Name  string     `json:"name"`
	Files []RustFile `json:"files"`
}

type RustFile struct {
	Path  string     `json:"path"`
	Items []RustItem `json:"items"`
}

type RustItem struct {
	Kind       string        `json:"kind"`
	Name       string        `json:"name"`
	Visibility *string       `json:"visibility,omitempty"`
	Generics   []string      `json:"generics,omitempty"`
	Params     []RustParam   `json:"params,omitempty"`
	ReturnType *string       `json:"return_type,omitempty"`
	Fields     []RustField   `json:"fields,omitempty"`
	Variants   []RustVariant `json:"variants,omitempty"`
	Methods    []RustItem    `json:"methods,omitempty"`
	TraitName  *string       `json:"trait_name,omitempty"`
	SelfType   *string       `json:"self_type,omitempty"`
	Line       int           `json:"line"`
}

type RustParam struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Mutable bool   `json:"mutable,omitempty"`
	IsSelf  bool   `json:"is_self,omitempty"`
}

type RustField struct {
	Name       string  `json:"name"`
	Type       string  `json:"type"`
	Visibility *string `json:"visibility,omitempty"`
}

type RustVariant struct {
	Name   string      `json:"name"`
	Kind   string      `json:"kind"` // unit, tuple, struct
	Fields []RustField `json:"fields,omitempty"`
}

// Go API types
type GoItem struct {
	Kind       string
	Name       string
	Receiver   string // For methods
	Params     []GoParam
	Results    []GoParam
	Fields     []GoField
	Methods    []GoItem // For interfaces
	File       string
	Line       int
	IsExported bool
}

type GoParam struct {
	Name string
	Type string
}

type GoField struct {
	Name string
	Type string
}

// Comparison types
type FileComparison struct {
	RustFile      string
	ExpectedGo    string
	ActualGo      string
	GoExists      bool
	RustItems     []RustItem
	GoItems       []GoItem
	Missing       []MissingItem
	Extra         []string
	SignatureDiff []SignatureDiff
}

type MissingItem struct {
	Name      string
	Kind      string
	Signature string
}

type SignatureDiff struct {
	Name       string
	Kind       string
	RustSig    string
	GoSig      string
	Difference string
}

type Report struct {
	Summary     Summary
	Comparisons []FileComparison
}

type Summary struct {
	TotalRustFiles    int
	TotalGoFiles      int
	MappedFiles       int
	MissingGoFiles    int
	TotalRustItems    int
	TotalGoItems      int
	MissingItems      int
	ExtraItems        int
	SignatureMismatch int
	CompletionPct     float64
	SignatureMatchPct float64
}

func main() {
	rustDir := flag.String("rust", "typst-reference/crates", "Rust crates directory")
	goDir := flag.String("go", ".", "Go packages directory")
	outputFormat := flag.String("format", "text", "Output format: text, json")
	verbose := flag.Bool("v", false, "Verbose output")
	filterCrate := flag.String("crate", "", "Filter to specific crate")
	showMatched := flag.Bool("matched", false, "Show matched items too")
	rustApiJSON := flag.String("rustapi-json", "", "Load pre-computed rustapi JSON instead of running rustapi binary")
	flag.Parse()

	// Get Rust API (either from pre-computed JSON or by running rustapi)
	var rustApi *RustApiReport
	if *rustApiJSON != "" {
		rustApi = loadRustApiJSON(*rustApiJSON)
	} else {
		rustApi = getRustApi(*rustDir, *filterCrate)
	}
	if rustApi == nil {
		fmt.Fprintln(os.Stderr, "Failed to get Rust API")
		os.Exit(1)
	}

	// Build Go file index (for future use in smarter matching)
	_ = buildGoFileIndex(*goDir)

	report := &Report{}

	// Expanded mode is used when loading pre-computed JSON from cargo expand
	expandedMode := *rustApiJSON != ""

	// Process each Rust file
	for _, crate := range rustApi.Crates {
		// Check if lib.rs is the only source file (single-file crate)
		singleFileCrate := len(crate.Files) == 1 && strings.HasSuffix(crate.Files[0].Path, "lib.rs")
		for _, rustFile := range crate.Files {
			goPath := mapRustToGoPath(rustFile.Path, singleFileCrate, len(rustFile.Items), expandedMode)
			if goPath == "" {
				continue // Skip lib.rs in source mode for multi-file crates, mod.rs, etc.
			}

			comp := FileComparison{
				RustFile:   rustFile.Path,
				ExpectedGo: goPath,
				RustItems:  rustFile.Items,
			}
			report.Summary.TotalRustFiles++
			report.Summary.TotalRustItems += countItems(rustFile.Items, rustFile.Path)

			// Find corresponding Go file
			goFullPath := filepath.Join(*goDir, goPath)
			if _, err := os.Stat(goFullPath); err == nil {
				comp.GoExists = true
				comp.ActualGo = goPath
				comp.GoItems = parseGoFileWithSplits(goFullPath, *verbose)
				report.Summary.TotalGoFiles++
				report.Summary.TotalGoItems += len(comp.GoItems)
				report.Summary.MappedFiles++

				// Compare
				compareItems(&comp, *verbose)
				report.Summary.MissingItems += len(comp.Missing)
				report.Summary.ExtraItems += len(comp.Extra)
				report.Summary.SignatureMismatch += len(comp.SignatureDiff)
			} else {
				// Try alternate naming
				altPaths := alternateGoPaths(goPath)
				found := false
				for _, alt := range altPaths {
					altFull := filepath.Join(*goDir, alt)
					if _, err := os.Stat(altFull); err == nil {
						comp.GoExists = true
						comp.ActualGo = alt
						comp.GoItems = parseGoFileWithSplits(altFull, *verbose)
						report.Summary.TotalGoFiles++
						report.Summary.TotalGoItems += len(comp.GoItems)
						report.Summary.MappedFiles++
						compareItems(&comp, *verbose)
						report.Summary.MissingItems += len(comp.Missing)
						report.Summary.ExtraItems += len(comp.Extra)
						report.Summary.SignatureMismatch += len(comp.SignatureDiff)
						found = true
						break
					}
				}
				if !found {
					comp.GoExists = false
					report.Summary.MissingGoFiles++
					// All items are missing (except skipped ones)
					rustFileName := filepath.Base(rustFile.Path)
					for _, item := range flattenItems(rustFile.Items) {
						if !shouldSkipItem(rustFileName, item.Name) {
							comp.Missing = append(comp.Missing, MissingItem{
								Name:      item.Name,
								Kind:      item.Kind,
								Signature: formatRustSignature(item),
							})
						}
					}
					report.Summary.MissingItems += len(comp.Missing)
				}
			}

			report.Comparisons = append(report.Comparisons, comp)
		}
	}

	// Calculate percentages
	if report.Summary.TotalRustItems > 0 {
		matched := report.Summary.TotalRustItems - report.Summary.MissingItems
		report.Summary.CompletionPct = float64(matched) / float64(report.Summary.TotalRustItems) * 100
		if matched > 0 {
			sigMatched := matched - report.Summary.SignatureMismatch
			report.Summary.SignatureMatchPct = float64(sigMatched) / float64(matched) * 100
		}
	}

	// Output
	switch *outputFormat {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(report)
	default:
		printTextReport(report, *verbose, *showMatched)
	}
}

func getRustApi(rustDir, filterCrate string) *RustApiReport {
	// Find rustapi binary
	rustapiBin := "./tools/rustapi/target/release/rustapi"
	if _, err := os.Stat(rustapiBin); err != nil {
		// Try debug build
		rustapiBin = "./tools/rustapi/target/debug/rustapi"
		if _, err := os.Stat(rustapiBin); err != nil {
			fmt.Fprintln(os.Stderr, "rustapi not found. Run: cd tools/rustapi && cargo build --release")
			return nil
		}
	}

	args := []string{"--dir", rustDir, "--format", "json"}
	if filterCrate != "" {
		args = append(args, "--crate-filter", filterCrate)
	}

	cmd := exec.Command(rustapiBin, args...)
	output, err := cmd.Output()
	if err != nil {
		fmt.Fprintf(os.Stderr, "rustapi failed: %v\n", err)
		return nil
	}

	var report RustApiReport
	if err := json.Unmarshal(output, &report); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to parse rustapi output: %v\n", err)
		return nil
	}

	return &report
}

func loadRustApiJSON(path string) *RustApiReport {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read %s: %v\n", path, err)
		return nil
	}

	var report RustApiReport
	if err := json.Unmarshal(data, &report); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to parse %s: %v\n", path, err)
		return nil
	}

	return &report
}

func buildGoFileIndex(goDir string) map[string]string {
	index := make(map[string]string)
	filepath.Walk(goDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			if info != nil && info.IsDir() {
				name := info.Name()
				if name == "vendor" || name == ".git" || name == "typst-reference" || name == "tools" {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(goDir, path)
		index[rel] = path
		return nil
	})
	return index
}

func mapRustToGoPath(rustPath string, singleFileCrate bool, itemCount int, expandedMode bool) string {
	// typst-eval/src/call.rs -> eval/call.go
	parts := strings.Split(rustPath, "/")
	if len(parts) < 3 {
		return ""
	}

	crate := parts[0]
	goPkg, ok := CrateMapping[crate]
	if !ok {
		return ""
	}

	// Skip "src" directory
	rest := parts[2:]

	fileName := rest[len(rest)-1]
	// Skip mod.rs - it's typically just re-exports
	if fileName == "mod.rs" {
		return ""
	}
	// Map lib.rs to <pkg>/<pkg>.go:
	// - Always for single-file crates (e.g. typst-timing)
	// - For multi-file crates in expanded mode: when cargo-expand output has
	//   real top-level types (World, Library, etc.) that need Go equivalents
	// - For multi-file crates in source mode: skip (lib.rs is just re-exports)
	if fileName == "lib.rs" {
		if singleFileCrate || (expandedMode && itemCount > 0) {
			return filepath.Join(goPkg, goPkg+".go")
		}
		return ""
	}

	fileName = strings.TrimSuffix(fileName, ".rs") + ".go"
	rest[len(rest)-1] = fileName

	return filepath.Join(append([]string{goPkg}, rest...)...)
}

func alternateGoPaths(goPath string) []string {
	var alts []string
	dir := filepath.Dir(goPath)
	base := filepath.Base(goPath)
	name := strings.TrimSuffix(base, ".go")

	// Try types.go (common pattern)
	alts = append(alts, filepath.Join(dir, "types.go"))
	// Try doc.go
	alts = append(alts, filepath.Join(dir, "doc.go"))
	// Try singular/plural variations
	if strings.HasSuffix(name, "s") {
		alts = append(alts, filepath.Join(dir, name[:len(name)-1]+".go"))
	} else {
		alts = append(alts, filepath.Join(dir, name+"s.go"))
	}

	return alts
}

func countItems(items []RustItem, rustFile string) int {
	rustFileName := filepath.Base(rustFile)
	count := 0
	for _, item := range items {
		if item.Kind == "impl" {
			// Skip trait impls that don't need Go equivalents
			if item.TraitName != nil && shouldSkipTrait(*item.TraitName) {
				continue
			}
			for _, m := range item.Methods {
				if !shouldSkipItem(rustFileName, m.Name) {
					count++
				}
			}
		} else {
			if !shouldSkipItem(rustFileName, item.Name) && !shouldSkipConst(item) {
				count++
			}
		}
	}
	return count
}

// Rust traits that don't need Go equivalents (formatting, debugging, conversion, etc.)
var skipTraits = map[string]bool{
	// Debug/Display formatting
	"Debug":               true,
	"Display":             true,
	"fmt::Debug":          true,
	"fmt::Display":        true,
	"std::fmt::Debug":     true,
	"std::fmt::Display":   true,
	"core::fmt::Debug":    true,
	"core::fmt::Display":  true,
	// Hash trait
	"Hash":                true,
	"hash::Hash":          true,
	"std::hash::Hash":     true,
	"core::hash::Hash":    true,
	// AsRef/AsMut conversion traits
	"AsRef":               true,
	"AsMut":               true,
	"AsRef<str>":          true,
	"AsRef < str >":       true,
	"std::convert::AsRef": true,
	"core::convert::AsRef": true,
	// Index/IndexMut operator overloading (Go uses direct slice access)
	"Index":               true,
	"IndexMut":            true,
	"std::ops::Index":     true,
	"std::ops::IndexMut":  true,
	"core::ops::Index":    true,
	"core::ops::IndexMut": true,
	// Default trait (Go uses zero values)
	"Default":             true,
	"std::default::Default": true,
	"core::default::Default": true,
	// Deref/DerefMut traits (Go doesn't have operator overloading)
	"Deref":               true,
	"DerefMut":            true,
	"std::ops::Deref":     true,
	"std::ops::DerefMut":  true,
	"core::ops::Deref":    true,
	"core::ops::DerefMut": true,
	// Drop trait (Go uses explicit Close/End methods or defer)
	"Drop":                true,
	"std::ops::Drop":      true,
	"core::ops::Drop":     true,
	// Serde serialization traits
	"Serialize":           true,
	"Deserialize":         true,
	"serde::Serialize":    true,
	"serde::Deserialize":  true,
	"serde::ser::Serialize": true,
	"serde::de::Deserialize": true,
	// Typst macro-framework traits (generated by #[elem], #[ty], etc.)
	"NativeElement":       true,
	"NativeType":          true,
	"Construct":           true,
	"Set":                 true,
	"Fold":                true,
	"Resolve":             true,
	"Fields":              true,
	"Capable":             true,
	"IntoValue":           true,
	"FromValue":           true,
	"Reflect":             true,
	// Path-qualified versions from cargo expand output
	"typst_library::foundations::NativeElement": true,
	"typst_library::foundations::NativeType":    true,
	"typst_library::foundations::Construct":     true,
	"typst_library::foundations::Set":           true,
	"typst_library::foundations::Fold":          true,
	"typst_library::foundations::Resolve":       true,
	"typst_library::foundations::Fields":        true,
	"typst_library::foundations::Capable":       true,
	"typst_library::foundations::IntoValue":     true,
	"typst_library::foundations::FromValue":     true,
	"typst_library::foundations::Reflect":       true,
	"foundations::NativeElement":                true,
	"foundations::NativeType":                   true,
	"foundations::Construct":                    true,
	"foundations::Set":                          true,
	"foundations::Fold":                         true,
	"foundations::Resolve":                      true,
	"foundations::Fields":                       true,
	"foundations::Capable":                      true,
	"foundations::IntoValue":                    true,
	"foundations::FromValue":                    true,
	"foundations::Reflect":                      true,
	// Comemo framework traits (internal caching/memoization)
	"Track":               true,
	"Call":                 true,
	"Surfaces":            true,
	"comemo::Track":       true,
	"comemo::internal::Call": true,
	"comemo::internal::Surfaces": true,
	// Serde Visitor trait (deserialization internals)
	"Visitor":             true,
	"serde::de::Visitor":  true,
	"_serde::de::Visitor": true,
	// Iterator traits
	"FromIterator":        true,
	"std::iter::FromIterator": true,
	"core::iter::FromIterator": true,
	"Iterator":            true,
	"std::iter::Iterator": true,
	"core::iter::Iterator": true,
	"IntoIterator":        true,
	"std::iter::IntoIterator": true,
	"core::iter::IntoIterator": true,
	// Clone trait (Go uses value semantics)
	"Clone":               true,
	"std::clone::Clone":   true,
	"core::clone::Clone":  true,
	// PartialEq/Eq/PartialOrd/Ord (Go uses == and custom Compare)
	"PartialEq":           true,
	"Eq":                  true,
	"PartialOrd":          true,
	"Ord":                 true,
	"std::cmp::PartialEq": true,
	"std::cmp::Eq":        true,
	"std::cmp::PartialOrd": true,
	"std::cmp::Ord":       true,
	"core::cmp::PartialEq": true,
	"core::cmp::Eq":       true,
	"core::cmp::PartialOrd": true,
	"core::cmp::Ord":      true,
	// From/Into/TryFrom/TryInto conversion traits
	"From":                true,
	"Into":                true,
	"TryFrom":             true,
	"TryInto":             true,
	"std::convert::From":  true,
	"std::convert::Into":  true,
	"std::convert::TryFrom": true,
	"std::convert::TryInto": true,
	"core::convert::From": true,
	"core::convert::Into": true,
	"core::convert::TryFrom": true,
	"core::convert::TryInto": true,
}

// skipItems lists specific Rust items that don't need Go equivalents.
// Key format: "file:itemname" (e.g., "ast.rs:is") or just "itemname" for global skip.
var skipItems = map[string]bool{
	// Generic Rust functions replaced by Go type assertions
	"ast.rs:is":   true, // fn is<T>() - use type assertion in Go
	"ast.rs:cast": true, // fn cast<T>() - use type assertion in Go
	"ast.rs:hash": true, // Hash trait method on Expr
}

// shouldSkipItem checks if a specific item should be skipped.
func shouldSkipItem(file, name string) bool {
	// Check file-specific skip
	if skipItems[file+":"+name] {
		return true
	}
	// Check global skip
	if skipItems[name] {
		return true
	}
	// Skip double-underscore internal macro helpers (__construct, __set, etc.)
	if strings.HasPrefix(name, "__") {
		return true
	}
	return false
}

// shouldSkipConst checks if a const item should be skipped based on its type.
// For example, Field<...> type constants are internal macro-generated descriptors.
func shouldSkipConst(item RustItem) bool {
	if item.Kind != "const" {
		return false
	}
	if item.ReturnType != nil && strings.HasPrefix(*item.ReturnType, "Field") {
		return true
	}
	return false
}

// normalizePath normalizes a Rust path by removing spaces around :: and leading ::
// e.g., ":: typst_library :: foundations :: Reflect" -> "typst_library::foundations::Reflect"
func normalizePath(s string) string {
	// Replace " :: " with "::"
	s = strings.ReplaceAll(s, " :: ", "::")
	s = strings.ReplaceAll(s, ":: ", "::")
	s = strings.ReplaceAll(s, " ::", "::")
	// Strip leading ::
	s = strings.TrimPrefix(s, "::")
	return strings.TrimSpace(s)
}

// shouldSkipTrait checks if a trait should be skipped, handling generic parameters
// and path normalization for expanded output.
func shouldSkipTrait(traitName string) bool {
	// First check exact match
	if skipTraits[traitName] {
		return true
	}

	// Normalize path (handle ":: foo :: bar" from cargo expand)
	normalized := normalizePath(traitName)
	if skipTraits[normalized] {
		return true
	}

	// Strip generic parameters: "Index < Marker >" -> "Index"
	checkWithGenericsStripped := func(name string) bool {
		if idx := strings.Index(name, "<"); idx != -1 {
			baseName := strings.TrimSpace(name[:idx])
			if skipTraits[baseName] {
				return true
			}
		}
		return false
	}

	if checkWithGenericsStripped(traitName) {
		return true
	}
	if checkWithGenericsStripped(normalized) {
		return true
	}

	// Also check last segment (e.g., "typst_library::foundations::Reflect" -> "Reflect")
	if lastColon := strings.LastIndex(normalized, "::"); lastColon >= 0 {
		lastSeg := normalized[lastColon+2:]
		if skipTraits[lastSeg] {
			return true
		}
		if checkWithGenericsStripped(lastSeg) {
			return true
		}
	}

	return false
}

func flattenItems(items []RustItem) []RustItem {
	var flat []RustItem
	for _, item := range items {
		if item.Kind == "impl" {
			// Skip trait impls that don't need Go equivalents
			if item.TraitName != nil && shouldSkipTrait(*item.TraitName) {
				continue
			}
			for _, m := range item.Methods {
				m.SelfType = item.SelfType
				flat = append(flat, m)
			}
		} else {
			// Skip internal macro-generated constants (Field<...> type)
			if shouldSkipConst(item) {
				continue
			}
			flat = append(flat, item)
		}
	}
	return flat
}

// parseGoFileWithSplits parses the main Go file and any subsplit files matching the pattern.
// For example, if path is "syntax/ast.go", it will also parse "syntax/ast_subsplit_*.go" files.
// This allows large Rust files to be split across multiple Go files while avoiding
// accidental collisions with legitimately named files.
//
// Naming convention:
//   - Main file: ast.go
//   - Split files: ast_subsplit_expr.go, ast_subsplit_pattern.go, etc.
func parseGoFileWithSplits(path string, verbose bool) []GoItem {
	var allItems []GoItem

	// Parse the main file
	mainItems := parseGoFile(path, verbose)
	allItems = append(allItems, mainItems...)

	// Look for subsplit files: ast.go -> ast_subsplit_*.go
	dir := filepath.Dir(path)
	base := filepath.Base(path)
	name := strings.TrimSuffix(base, ".go")

	// Pattern for subsplit files: name_subsplit_*.go (e.g., ast_subsplit_expr.go)
	pattern := filepath.Join(dir, name+"_subsplit_*.go")
	matches, err := filepath.Glob(pattern)
	if err == nil {
		sort.Strings(matches) // Consistent ordering
		for _, match := range matches {
			// Skip test files (shouldn't match pattern, but be safe)
			if strings.HasSuffix(match, "_test.go") {
				continue
			}
			if verbose {
				fmt.Fprintf(os.Stderr, "  Including subsplit file: %s\n", match)
			}
			splitItems := parseGoFile(match, verbose)
			allItems = append(allItems, splitItems...)
		}
	}

	return allItems
}

func parseGoFile(path string, verbose bool) []GoItem {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		if verbose {
			fmt.Fprintf(os.Stderr, "Error parsing %s: %v\n", path, err)
		}
		return nil
	}

	var items []GoItem

	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if !d.Name.IsExported() {
				continue
			}
			item := GoItem{
				Kind:       "func",
				Name:       d.Name.Name,
				File:       path,
				Line:       fset.Position(d.Pos()).Line,
				IsExported: true,
			}
			if d.Recv != nil && len(d.Recv.List) > 0 {
				item.Receiver = typeToString(d.Recv.List[0].Type)
				item.Kind = "method"
			}
			if d.Type.Params != nil {
				for _, p := range d.Type.Params.List {
					typ := typeToString(p.Type)
					if len(p.Names) == 0 {
						item.Params = append(item.Params, GoParam{Type: typ})
					} else {
						for _, n := range p.Names {
							item.Params = append(item.Params, GoParam{Name: n.Name, Type: typ})
						}
					}
				}
			}
			if d.Type.Results != nil {
				for _, r := range d.Type.Results.List {
					typ := typeToString(r.Type)
					if len(r.Names) == 0 {
						item.Results = append(item.Results, GoParam{Type: typ})
					} else {
						for _, n := range r.Names {
							item.Results = append(item.Results, GoParam{Name: n.Name, Type: typ})
						}
					}
				}
			}
			items = append(items, item)

		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if !s.Name.IsExported() {
						continue
					}
					item := GoItem{
						Name:       s.Name.Name,
						File:       path,
						Line:       fset.Position(s.Pos()).Line,
						IsExported: true,
					}
					switch t := s.Type.(type) {
					case *ast.StructType:
						item.Kind = "struct"
						if t.Fields != nil {
							for _, f := range t.Fields.List {
								typ := typeToString(f.Type)
								if len(f.Names) == 0 {
									item.Fields = append(item.Fields, GoField{Type: typ})
								} else {
									for _, n := range f.Names {
										if n.IsExported() {
											item.Fields = append(item.Fields, GoField{Name: n.Name, Type: typ})
										}
									}
								}
							}
						}
					case *ast.InterfaceType:
						item.Kind = "interface"
						if t.Methods != nil {
							for _, m := range t.Methods.List {
								if len(m.Names) > 0 && m.Names[0].IsExported() {
									item.Methods = append(item.Methods, GoItem{
										Kind: "method",
										Name: m.Names[0].Name,
									})
								}
							}
						}
					default:
						item.Kind = "type"
					}
					items = append(items, item)

				case *ast.ValueSpec:
					for _, name := range s.Names {
						if !name.IsExported() {
							continue
						}
						kind := "var"
						if d.Tok == token.CONST {
							kind = "const"
						}
						items = append(items, GoItem{
							Kind:       kind,
							Name:       name.Name,
							File:       path,
							Line:       fset.Position(name.Pos()).Line,
							IsExported: true,
						})
					}
				}
			}
		}
	}

	return items
}

func typeToString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return "*" + typeToString(t.X)
	case *ast.ArrayType:
		if t.Len == nil {
			return "[]" + typeToString(t.Elt)
		}
		return "[...]" + typeToString(t.Elt)
	case *ast.MapType:
		return "map[" + typeToString(t.Key) + "]" + typeToString(t.Value)
	case *ast.SelectorExpr:
		return typeToString(t.X) + "." + t.Sel.Name
	case *ast.FuncType:
		return "func(...)"
	case *ast.InterfaceType:
		return "interface{}"
	case *ast.Ellipsis:
		return "..." + typeToString(t.Elt)
	default:
		return "?"
	}
}

func compareItems(comp *FileComparison, verbose bool) {
	// Build Go item index by normalized name
	goIndex := make(map[string]GoItem)
	goMethods := make(map[string][]GoItem) // receiver.method -> items

	// isTypeKind returns true for types (preferred over methods for name matching)
	isTypeKind := func(kind string) bool {
		return kind == "struct" || kind == "interface" || kind == "type"
	}

	for _, item := range comp.GoItems {
		// Index by exact name, but prefer types over methods
		if existing, ok := goIndex[item.Name]; !ok || (isTypeKind(item.Kind) && !isTypeKind(existing.Kind)) {
			goIndex[item.Name] = item
		}
		// Index by lowercase for case-insensitive matching
		lowerName := strings.ToLower(item.Name)
		if existing, ok := goIndex[lowerName]; !ok || (isTypeKind(item.Kind) && !isTypeKind(existing.Kind)) {
			goIndex[lowerName] = item
		}

		if item.Kind == "method" && item.Receiver != "" {
			recv := strings.TrimPrefix(item.Receiver, "*")
			key := recv + "." + item.Name
			goMethods[key] = append(goMethods[key], item)
			// Also index by lowercase
			keyLower := strings.ToLower(recv) + "." + strings.ToLower(item.Name)
			goMethods[keyLower] = append(goMethods[keyLower], item)
		}
	}

	// Track which Go items were matched
	matchedGo := make(map[string]bool)

	// Check each Rust item
	rustItems := flattenItems(comp.RustItems)
	for _, rustItem := range rustItems {
		// Get all possible Go names for this Rust item
		goNames := alternateGoNames(rustItem.Name)

		var goItem GoItem
		found := false

		// For methods, look up by receiver.method
		if rustItem.SelfType != nil {
			selfType := normalizeRustType(*rustItem.SelfType)
			// Try multiple receiver type variants: Type, AstType, expanded generic
			selfTypes := []string{selfType, "Ast" + selfType}
			if expanded := expandGenericType(*rustItem.SelfType); expanded != "" && expanded != selfType {
				selfTypes = append(selfTypes, expanded)
			}
			for _, st := range selfTypes {
				if found {
					break
				}
				for _, goName := range goNames {
					key := st + "." + goName
					if methods, ok := goMethods[key]; ok {
						goItem = methods[0]
						found = true
						matchedGo[goItem.Name] = true
						break
					}
					// Try lowercase key as fallback
					keyLower := strings.ToLower(st) + "." + strings.ToLower(goName)
					if methods, ok := goMethods[keyLower]; ok {
						goItem = methods[0]
						found = true
						matchedGo[goItem.Name] = true
						break
					}
				}
			}
		}

		// Try direct name lookup with all alternate names
		if !found {
			for _, goName := range goNames {
				if item, ok := goIndex[goName]; ok {
					// Only match if kinds are compatible
					if areKindsCompatible(rustItem.Kind, item.Kind) {
						goItem = item
						found = true
						matchedGo[goItem.Name] = true
						break
					}
				}
				// Try lowercase as fallback
				if item, ok := goIndex[strings.ToLower(goName)]; ok {
					if areKindsCompatible(rustItem.Kind, item.Kind) {
						goItem = item
						found = true
						matchedGo[goItem.Name] = true
						break
					}
				}
			}
		}

		if !found {
			// Skip items that don't need Go equivalents
			rustFileName := filepath.Base(comp.RustFile)
			if !shouldSkipItem(rustFileName, rustItem.Name) {
				comp.Missing = append(comp.Missing, MissingItem{
					Name:      rustItem.Name,
					Kind:      rustItem.Kind,
					Signature: formatRustSignature(rustItem),
				})
			}
		} else {
			// Check signature compatibility
			if diff := checkSignature(rustItem, goItem); diff != nil {
				comp.SignatureDiff = append(comp.SignatureDiff, *diff)
			}
		}
	}

	// Find extra Go items (not in Rust)
	for _, goItem := range comp.GoItems {
		if !matchedGo[goItem.Name] {
			comp.Extra = append(comp.Extra, goItem.Name)
		}
	}
}

func rustToGoName(name string) string {
	// snake_case -> PascalCase with Go acronym conventions
	return snakeToPascal(name)
}

// Common acronyms that should be all-caps in Go per Go naming conventions
var goAcronyms = map[string]string{
	"id":    "ID",
	"url":   "URL",
	"uri":   "URI",
	"api":   "API",
	"html":  "HTML",
	"http":  "HTTP",
	"https": "HTTPS",
	"json":  "JSON",
	"xml":   "XML",
	"sql":   "SQL",
	"ssh":   "SSH",
	"tcp":   "TCP",
	"udp":   "UDP",
	"ip":    "IP",
	"rpc":   "RPC",
	"uid":   "UID",
	"uuid":  "UUID",
	"ascii": "ASCII",
	"utf":   "UTF",
	"cpu":   "CPU",
	"gpu":   "GPU",
	"io":    "IO",
	"ok":    "OK",
	"eof":   "EOF",
	"err":   "Err", // Special case: Go uses "Err" not "ERR"
}

func snakeToPascal(s string) string {
	parts := strings.Split(s, "_")
	for i, p := range parts {
		if len(p) > 0 {
			lower := strings.ToLower(p)
			if acronym, ok := goAcronyms[lower]; ok {
				parts[i] = acronym
			} else {
				parts[i] = strings.ToUpper(p[:1]) + p[1:]
			}
		}
	}
	return strings.Join(parts, "")
}

// Generate alternate Go names to try for matching
func alternateGoNames(rustName string) []string {
	primary := snakeToPascal(rustName)
	names := []string{primary}

	// Also try without acronym expansion (in case Go code didn't follow convention)
	parts := strings.Split(rustName, "_")
	simple := ""
	for _, p := range parts {
		if len(p) > 0 {
			simple += strings.ToUpper(p[:1]) + p[1:]
		}
	}
	if simple != primary {
		names = append(names, simple)
	}

	// Try "New" + name (Go constructor pattern for fn that shares name with a type)
	names = append(names, "New"+primary)
	if simple != primary {
		names = append(names, "New"+simple)
	}

	return names
}

var genericRe = regexp.MustCompile(`<[^>]*>`)
var lifetimeRe = regexp.MustCompile(`'[a-z]+\s*,?\s*`)

func normalizeRustType(ty string) string {
	// Remove generics and lifetimes
	ty = genericRe.ReplaceAllString(ty, "")
	ty = lifetimeRe.ReplaceAllString(ty, "")
	ty = strings.TrimSpace(ty)
	return snakeToPascal(ty)
}

// expandGenericType tries to produce an expanded name for generic types.
// For example: "Packed<BibliographyElem>" -> "PackedBibliography"
// Returns empty string if expansion is not applicable.
func expandGenericType(ty string) string {
	// Find the first '<' and extract base + param
	ltIdx := strings.Index(ty, "<")
	if ltIdx < 0 {
		return ""
	}
	base := strings.TrimSpace(ty[:ltIdx])
	rest := ty[ltIdx+1:]

	// Find matching '>' (handle nested)
	depth := 1
	gtIdx := -1
	for i, ch := range rest {
		if ch == '<' {
			depth++
		} else if ch == '>' {
			depth--
			if depth == 0 {
				gtIdx = i
				break
			}
		}
	}
	if gtIdx < 0 {
		return ""
	}

	param := strings.TrimSpace(rest[:gtIdx])

	// Skip single-letter type parameters (generic, not concrete)
	if len(param) <= 1 {
		return ""
	}

	// Skip if param contains nested generics or complex types
	if strings.ContainsAny(param, "<>,()&") {
		return ""
	}

	// Strip common suffixes
	param = strings.TrimSuffix(param, "Elem")

	// Remove lifetimes from base
	base = lifetimeRe.ReplaceAllString(base, "")
	base = strings.TrimSpace(base)

	if base == "" || param == "" {
		return ""
	}

	// Convert both parts to PascalCase and concatenate
	return snakeToPascal(base) + snakeToPascal(param)
}

func formatRustSignature(item RustItem) string {
	switch item.Kind {
	case "fn":
		params := make([]string, 0, len(item.Params))
		for _, p := range item.Params {
			if p.IsSelf {
				params = append(params, p.Type)
			} else {
				params = append(params, fmt.Sprintf("%s: %s", p.Name, p.Type))
			}
		}
		ret := "()"
		if item.ReturnType != nil {
			ret = *item.ReturnType
		}
		return fmt.Sprintf("fn(%s) -> %s", strings.Join(params, ", "), ret)

	case "struct":
		if len(item.Fields) == 0 {
			return "struct {}"
		}
		fields := make([]string, 0, len(item.Fields))
		for _, f := range item.Fields {
			fields = append(fields, fmt.Sprintf("%s: %s", f.Name, f.Type))
		}
		return fmt.Sprintf("struct { %s }", strings.Join(fields, ", "))

	case "enum":
		variants := make([]string, 0, len(item.Variants))
		for _, v := range item.Variants {
			variants = append(variants, v.Name)
		}
		return fmt.Sprintf("enum { %s }", strings.Join(variants, ", "))

	case "trait":
		methods := make([]string, 0, len(item.Methods))
		for _, m := range item.Methods {
			methods = append(methods, m.Name)
		}
		return fmt.Sprintf("trait { %s }", strings.Join(methods, ", "))

	default:
		return item.Kind
	}
}

// areKindsCompatible checks if a Rust kind can reasonably match a Go kind.
// This is used during matching to avoid matching e.g., Rust fn to Go interface.
func areKindsCompatible(rustKind, goKind string) bool {
	switch rustKind {
	case "fn":
		return goKind == "func" || goKind == "method"
	case "struct":
		return goKind == "struct" || goKind == "type"
	case "enum":
		return goKind == "interface" || goKind == "struct" || goKind == "type"
	case "trait":
		return goKind == "interface"
	case "type":
		return goKind == "type" || goKind == "struct" || goKind == "interface"
	case "const", "static":
		return goKind == "const" || goKind == "var"
	}
	return true // Default: allow match
}

func checkSignature(rust RustItem, goItem GoItem) *SignatureDiff {
	// Check kind compatibility
	kindOk := false
	switch rust.Kind {
	case "fn":
		kindOk = goItem.Kind == "func" || goItem.Kind == "method"
	case "struct":
		// Go "type X underlying" is equivalent to Rust tuple struct "struct X(underlying)"
		kindOk = goItem.Kind == "struct" || goItem.Kind == "type"
	case "enum":
		// Enums map to interface + variants, or sum type pattern
		kindOk = goItem.Kind == "interface" || goItem.Kind == "struct" || goItem.Kind == "type"
	case "trait":
		kindOk = goItem.Kind == "interface"
	case "type":
		kindOk = goItem.Kind == "type" || goItem.Kind == "struct"
	case "const", "static":
		kindOk = goItem.Kind == "const" || goItem.Kind == "var"
	}

	if !kindOk {
		return &SignatureDiff{
			Name:       rust.Name,
			Kind:       rust.Kind,
			RustSig:    rust.Kind,
			GoSig:      goItem.Kind,
			Difference: fmt.Sprintf("kind mismatch: Rust %s vs Go %s", rust.Kind, goItem.Kind),
		}
	}

	// For functions, check parameter count (rough check)
	if rust.Kind == "fn" && (goItem.Kind == "func" || goItem.Kind == "method") {
		rustParamCount := 0
		for _, p := range rust.Params {
			if !p.IsSelf {
				rustParamCount++
			}
		}
		goParamCount := len(goItem.Params)

		// Allow some flexibility (Go might have different error handling, etc.)
		if abs(rustParamCount-goParamCount) > 2 {
			return &SignatureDiff{
				Name:       rust.Name,
				Kind:       rust.Kind,
				RustSig:    formatRustSignature(rust),
				GoSig:      formatGoSignature(goItem),
				Difference: fmt.Sprintf("param count: Rust %d vs Go %d", rustParamCount, goParamCount),
			}
		}
	}

	// For structs, check field count
	if rust.Kind == "struct" && goItem.Kind == "struct" {
		if len(rust.Fields) > 0 && len(goItem.Fields) == 0 {
			return &SignatureDiff{
				Name:       rust.Name,
				Kind:       rust.Kind,
				RustSig:    formatRustSignature(rust),
				GoSig:      formatGoSignature(goItem),
				Difference: fmt.Sprintf("fields: Rust has %d, Go has none", len(rust.Fields)),
			}
		}
	}

	return nil
}

func formatGoSignature(item GoItem) string {
	switch item.Kind {
	case "func", "method":
		params := make([]string, 0, len(item.Params))
		for _, p := range item.Params {
			if p.Name != "" {
				params = append(params, fmt.Sprintf("%s %s", p.Name, p.Type))
			} else {
				params = append(params, p.Type)
			}
		}
		results := make([]string, 0, len(item.Results))
		for _, r := range item.Results {
			results = append(results, r.Type)
		}
		ret := ""
		if len(results) > 0 {
			ret = " " + strings.Join(results, ", ")
			if len(results) > 1 {
				ret = " (" + strings.Join(results, ", ") + ")"
			}
		}
		recv := ""
		if item.Receiver != "" {
			recv = fmt.Sprintf("(%s) ", item.Receiver)
		}
		return fmt.Sprintf("func %s%s(%s)%s", recv, item.Name, strings.Join(params, ", "), ret)

	case "struct":
		if len(item.Fields) == 0 {
			return "struct {}"
		}
		fields := make([]string, 0, len(item.Fields))
		for _, f := range item.Fields {
			fields = append(fields, fmt.Sprintf("%s %s", f.Name, f.Type))
		}
		return fmt.Sprintf("struct { %s }", strings.Join(fields, "; "))

	case "interface":
		methods := make([]string, 0, len(item.Methods))
		for _, m := range item.Methods {
			methods = append(methods, m.Name)
		}
		return fmt.Sprintf("interface { %s }", strings.Join(methods, "; "))

	default:
		return item.Kind
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func printTextReport(report *Report, verbose, showMatched bool) {
	fmt.Println("╔══════════════════════════════════════════════════════════════════════════════╗")
	fmt.Println("║                     RUST → GO PORT COMPLIANCE REPORT                        ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Summary
	fmt.Println("┌─────────────────────────────────────────┐")
	fmt.Println("│              SUMMARY                    │")
	fmt.Println("├─────────────────────────────────────────┤")
	fmt.Printf("│ Rust files scanned:     %-14d │\n", report.Summary.TotalRustFiles)
	fmt.Printf("│ Go files found:         %-14d │\n", report.Summary.TotalGoFiles)
	fmt.Printf("│ Mapped file pairs:      %-14d │\n", report.Summary.MappedFiles)
	fmt.Printf("│ Missing Go files:       %-14d │\n", report.Summary.MissingGoFiles)
	fmt.Println("├─────────────────────────────────────────┤")
	fmt.Printf("│ Total Rust items:       %-14d │\n", report.Summary.TotalRustItems)
	fmt.Printf("│ Total Go items:         %-14d │\n", report.Summary.TotalGoItems)
	fmt.Printf("│ Missing items:          %-14d │\n", report.Summary.MissingItems)
	fmt.Printf("│ Extra Go items:         %-14d │\n", report.Summary.ExtraItems)
	fmt.Printf("│ Signature mismatches:   %-14d │\n", report.Summary.SignatureMismatch)
	fmt.Println("├─────────────────────────────────────────┤")
	fmt.Printf("│ API Coverage:           %-13.1f%% │\n", report.Summary.CompletionPct)
	fmt.Printf("│ Signature Match:        %-13.1f%% │\n", report.Summary.SignatureMatchPct)
	fmt.Println("└─────────────────────────────────────────┘")
	fmt.Println()

	// Missing Go files
	var missingFiles []FileComparison
	for _, comp := range report.Comparisons {
		if !comp.GoExists {
			missingFiles = append(missingFiles, comp)
		}
	}
	if len(missingFiles) > 0 {
		fmt.Println("❌ MISSING GO FILES")
		fmt.Println(strings.Repeat("─", 60))
		sort.Slice(missingFiles, func(i, j int) bool {
			return missingFiles[i].RustFile < missingFiles[j].RustFile
		})
		for _, comp := range missingFiles {
			fmt.Printf("   %s\n", comp.RustFile)
			fmt.Printf("   └─ expected: %s\n", comp.ExpectedGo)
			if verbose {
				for _, m := range comp.Missing {
					fmt.Printf("      • %s %s\n", m.Kind, m.Name)
				}
			}
		}
		fmt.Println()
	}

	// Files with missing items
	var filesWithMissing []FileComparison
	for _, comp := range report.Comparisons {
		if comp.GoExists && len(comp.Missing) > 0 {
			filesWithMissing = append(filesWithMissing, comp)
		}
	}
	if len(filesWithMissing) > 0 {
		fmt.Println("⚠️  MISSING ITEMS IN EXISTING FILES")
		fmt.Println(strings.Repeat("─", 60))
		sort.Slice(filesWithMissing, func(i, j int) bool {
			return filesWithMissing[i].RustFile < filesWithMissing[j].RustFile
		})
		for _, comp := range filesWithMissing {
			fmt.Printf("   %s → %s\n", comp.RustFile, comp.ActualGo)
			for _, m := range comp.Missing {
				fmt.Printf("   └─ %s %s\n", m.Kind, m.Name)
				if verbose {
					fmt.Printf("      %s\n", m.Signature)
				}
			}
		}
		fmt.Println()
	}

	// Signature mismatches
	var filesWithMismatch []FileComparison
	for _, comp := range report.Comparisons {
		if len(comp.SignatureDiff) > 0 {
			filesWithMismatch = append(filesWithMismatch, comp)
		}
	}
	if len(filesWithMismatch) > 0 {
		fmt.Println("🔧 SIGNATURE MISMATCHES")
		fmt.Println(strings.Repeat("─", 60))
		for _, comp := range filesWithMismatch {
			fmt.Printf("   %s\n", comp.RustFile)
			for _, diff := range comp.SignatureDiff {
				fmt.Printf("   └─ %s: %s\n", diff.Name, diff.Difference)
				if verbose {
					fmt.Printf("      Rust: %s\n", diff.RustSig)
					fmt.Printf("      Go:   %s\n", diff.GoSig)
				}
			}
		}
		fmt.Println()
	}

	// Extra Go items (if verbose)
	if verbose {
		var filesWithExtra []FileComparison
		for _, comp := range report.Comparisons {
			if len(comp.Extra) > 0 {
				filesWithExtra = append(filesWithExtra, comp)
			}
		}
		if len(filesWithExtra) > 0 {
			fmt.Println("➕ EXTRA GO ITEMS (not in Rust)")
			fmt.Println(strings.Repeat("─", 60))
			for _, comp := range filesWithExtra {
				fmt.Printf("   %s\n", comp.ActualGo)
				for _, extra := range comp.Extra {
					fmt.Printf("   └─ + %s\n", extra)
				}
			}
			fmt.Println()
		}
	}
}
