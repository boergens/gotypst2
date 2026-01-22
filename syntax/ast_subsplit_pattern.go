package syntax

import (
	"path/filepath"
	"strings"
)

// Pattern is a binding pattern.
type Pattern interface {
	patternMarker()
}

// patternFromNode converts a SyntaxNode to a Pattern.
func patternFromNode(node *SyntaxNode) Pattern {
	switch node.Kind() {
	case kindUnderscore:
		return PatternPlaceholder{AstUnderscore{node}}
	case kindParenthesized:
		return PatternParenthesized{AstParenthesized{node}}
	case kindDestructuring:
		return PatternDestructuring{AstDestructuring{node}}
	}
	// Try to convert to an expression
	if expr, ok := exprFromNode(node); ok {
		return PatternNormal{expr}
	}
	return patternInvalid{}
}

// patternInvalid is an invalid pattern (used internally).
type patternInvalid struct{}

func (patternInvalid) patternMarker() {}

// patternBindings returns all identifiers bound by a pattern.
func patternBindings(p Pattern) []AstIdent {
	var bindings []AstIdent
	switch pat := p.(type) {
	case PatternNormal:
		if ident, ok := pat.Expr.(AstIdent); ok {
			bindings = append(bindings, ident)
		}
	case PatternParenthesized:
		// Recursively get bindings from inner pattern
		inner := pat.Parenthesized.Pattern()
		bindings = append(bindings, patternBindings(inner)...)
	case PatternDestructuring:
		bindings = append(bindings, pat.Destructuring.Bindings()...)
	}
	return bindings
}

// PatternNormal is a normal expression pattern.
type PatternNormal struct{ Expr Expr }

func (PatternNormal) patternMarker() {}

// PatternPlaceholder is a placeholder pattern: `_`.
type PatternPlaceholder struct{ Underscore AstUnderscore }

func (PatternPlaceholder) patternMarker() {}

// PatternParenthesized is a parenthesized pattern.
type PatternParenthesized struct{ Parenthesized AstParenthesized }

func (PatternParenthesized) patternMarker() {}

// PatternDestructuring is a destructuring pattern.
type PatternDestructuring struct{ Destructuring AstDestructuring }

func (PatternDestructuring) patternMarker() {}

// Underscore is the `_` placeholder.
type AstUnderscore struct{ node *SyntaxNode }

func (u AstUnderscore) ToUntyped() *SyntaxNode { return u.node }
func (u AstUnderscore) AstSpan() Span          { return u.node.Span() }

// FromUntyped converts an untyped node to Underscore.
func (AstUnderscore) FromUntyped(node *SyntaxNode) (AstUnderscore, bool) {
	if node.Kind() == kindUnderscore {
		return AstUnderscore{node}, true
	}
	return AstUnderscore{}, false
}

// Destructuring is a destructuring pattern: `(x, _, ..y)`.
type AstDestructuring struct{ node *SyntaxNode }

func (d AstDestructuring) ToUntyped() *SyntaxNode { return d.node }
func (d AstDestructuring) AstSpan() Span          { return d.node.Span() }

// FromUntyped converts an untyped node to Destructuring.
func (AstDestructuring) FromUntyped(node *SyntaxNode) (AstDestructuring, bool) {
	if node.Kind() == kindDestructuring {
		return AstDestructuring{node}, true
	}
	return AstDestructuring{}, false
}

// Items returns the destructuring items.
func (d AstDestructuring) Items() []DestructuringItem {
	var items []DestructuringItem
	for _, child := range d.node.Children() {
		if named, ok := (AstNamed{}).FromUntyped(child); ok {
			items = append(items, DestructuringItemNamed{named})
		} else if spread, ok := (AstSpread{}).FromUntyped(child); ok {
			items = append(items, DestructuringItemSpread{spread})
		} else {
			pat := patternFromNode(child)
			if _, ok := pat.(patternInvalid); !ok {
				items = append(items, DestructuringItemPattern{pat})
			}
		}
	}
	return items
}

// Bindings returns all identifiers bound by this destructuring.
func (d AstDestructuring) Bindings() []AstIdent {
	var bindings []AstIdent
	for _, item := range d.Items() {
		switch it := item.(type) {
		case DestructuringItemPattern:
			bindings = append(bindings, patternBindings(it.Pattern)...)
		case DestructuringItemNamed:
			// For named items like `x: y`, the binding is the pattern part
			bindings = append(bindings, patternBindings(it.Named.Pattern())...)
		case DestructuringItemSpread:
			if ident, ok := it.Spread.SinkIdent(); ok {
				bindings = append(bindings, ident)
			}
		}
	}
	return bindings
}

// DestructuringItem is an item in a destructuring pattern.
type DestructuringItem interface {
	destructuringItemMarker()
}

// DestructuringItemPattern is a sub-pattern item.
type DestructuringItemPattern struct{ Pattern Pattern }

func (DestructuringItemPattern) destructuringItemMarker() {}

// DestructuringItemNamed is a named/renamed item.
type DestructuringItemNamed struct{ Named AstNamed }

func (DestructuringItemNamed) destructuringItemMarker() {}

// DestructuringItemSpread is a sink item.
type DestructuringItemSpread struct{ Spread AstSpread }

func (DestructuringItemSpread) destructuringItemMarker() {}

// ModuleImport is a module import: `import "utils.typ": a, b, c`.
type AstModuleImport struct{ node *SyntaxNode }

func (m AstModuleImport) ToUntyped() *SyntaxNode { return m.node }
func (m AstModuleImport) AstSpan() Span          { return m.node.Span() }
func (m AstModuleImport) exprMarker()            {}
func (m AstModuleImport) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to ModuleImport.
func (AstModuleImport) FromUntyped(node *SyntaxNode) (AstModuleImport, bool) {
	if node.Kind() == kindModuleImport {
		return AstModuleImport{node}, true
	}
	return AstModuleImport{}, false
}

// Source returns the module path expression.
func (m AstModuleImport) Source() Expr {
	return castFirstExpr(m.node)
}

// Imports returns what to import from the module.
func (m AstModuleImport) Imports() (Imports, bool) {
	// Check for wildcard
	for _, child := range m.node.Children() {
		if child.Kind() == kindStar {
			return ImportsWildcard{}, true
		}
	}
	// Check for import items
	if items, ok := tryCastFirst(m.node, (AstImportItems{}).FromUntyped); ok {
		return ImportsItems{items}, true
	}
	return nil, false
}

// NewName returns the renamed identifier (from `import ... as name`).
func (m AstModuleImport) NewName() (AstIdent, bool) {
	// The new name comes after the `as` keyword
	foundAs := false
	for _, child := range m.node.Children() {
		if child.Kind() == kindAs {
			foundAs = true
			continue
		}
		if foundAs {
			return AstIdent{}.FromUntyped(child)
		}
	}
	return AstIdent{}, false
}

// BareImportError represents an error when getting the bare name.
type BareImportError int

const (
	BareImportDynamic      BareImportError = iota // No static name resolvable
	BareImportPathInvalid                         // Invalid path/stem
	BareImportPackageInvalid                      // Invalid package spec
)

// BareName returns a statically-known name for the import.
func (m AstModuleImport) BareName() (string, BareImportError) {
	// If renamed, use the new name
	if name, ok := m.NewName(); ok {
		return name.Get(), -1
	}

	// Try to extract from source
	source := m.Source()
	if str, ok := source.(AstStr); ok {
		path := str.Get()

		// Check if it's a package reference
		if strings.HasPrefix(path, "@") {
			// Package: @preview/package:version -> package
			parts := strings.SplitN(path, "/", 2)
			if len(parts) >= 2 {
				nameAndVersion := parts[1]
				colonIdx := strings.LastIndex(nameAndVersion, ":")
				if colonIdx != -1 {
					return nameAndVersion[:colonIdx], -1
				}
			}
			return "", BareImportPackageInvalid
		}

		// File path: get the stem
		base := filepath.Base(path)
		ext := filepath.Ext(base)
		stem := strings.TrimSuffix(base, ext)
		if stem == "" {
			return "", BareImportPathInvalid
		}
		return stem, -1
	}

	return "", BareImportDynamic
}

// Imports represents what to import from a module.
type Imports interface {
	importsMarker()
}

// ImportsWildcard is a wildcard import: `*`.
type ImportsWildcard struct{}

func (ImportsWildcard) importsMarker() {}

// ImportsItems is a list of specific imports.
type ImportsItems struct{ Items AstImportItems }

func (ImportsItems) importsMarker() {}

// ImportItems is items to import from a module: `a, b, c`.
type AstImportItems struct{ node *SyntaxNode }

func (i AstImportItems) ToUntyped() *SyntaxNode { return i.node }
func (i AstImportItems) AstSpan() Span          { return i.node.Span() }

// FromUntyped converts an untyped node to ImportItems.
func (AstImportItems) FromUntyped(node *SyntaxNode) (AstImportItems, bool) {
	if node.Kind() == kindImportItems {
		return AstImportItems{node}, true
	}
	return AstImportItems{}, false
}

// Iter returns the import items.
func (i AstImportItems) Iter() []ImportItem {
	var items []ImportItem
	for _, child := range i.node.Children() {
		if renamed, ok := (AstRenamedImportItem{}).FromUntyped(child); ok {
			items = append(items, ImportItemRenamed{renamed})
		} else if path, ok := (AstImportItemPath{}).FromUntyped(child); ok {
			items = append(items, ImportItemSimple{path})
		}
	}
	return items
}

// ImportItem is an item in an import list.
type ImportItem interface {
	importItemMarker()
	// Path returns the path to the imported item.
	Path() AstImportItemPath
	// OriginalName returns the original name.
	OriginalName() AstIdent
	// BoundName returns the name bound in the local scope.
	BoundName() AstIdent
}

// ImportItemSimple is a simple import (not renamed).
type ImportItemSimple struct{ ItemPath AstImportItemPath }

func (ImportItemSimple) importItemMarker() {}

func (i ImportItemSimple) Path() AstImportItemPath { return i.ItemPath }
func (i ImportItemSimple) OriginalName() AstIdent  { return i.ItemPath.Name() }
func (i ImportItemSimple) BoundName() AstIdent     { return i.ItemPath.Name() }

// ImportItemRenamed is a renamed import: `a as b`.
type ImportItemRenamed struct{ Renamed AstRenamedImportItem }

func (ImportItemRenamed) importItemMarker() {}

func (i ImportItemRenamed) Path() AstImportItemPath { return i.Renamed.Path() }
func (i ImportItemRenamed) OriginalName() AstIdent  { return i.Renamed.OriginalName() }
func (i ImportItemRenamed) BoundName() AstIdent     { return i.Renamed.NewName() }

// ImportItemPath is a path to an imported name: `a.b.c`.
type AstImportItemPath struct{ node *SyntaxNode }

func (p AstImportItemPath) ToUntyped() *SyntaxNode { return p.node }
func (p AstImportItemPath) AstSpan() Span          { return p.node.Span() }

// FromUntyped converts an untyped node to ImportItemPath.
func (AstImportItemPath) FromUntyped(node *SyntaxNode) (AstImportItemPath, bool) {
	if node.Kind() == kindImportItemPath {
		return AstImportItemPath{node}, true
	}
	return AstImportItemPath{}, false
}

// Iter returns the path components.
func (p AstImportItemPath) Iter() []AstIdent {
	var idents []AstIdent
	for _, child := range p.node.Children() {
		if ident, ok := (AstIdent{}).FromUntyped(child); ok {
			idents = append(idents, ident)
		}
	}
	return idents
}

// Name returns the last segment of the path.
func (p AstImportItemPath) Name() AstIdent {
	return castLast(p.node, (AstIdent{}).FromUntyped)
}

// RenamedImportItem is a renamed import item: `a as d`.
type AstRenamedImportItem struct{ node *SyntaxNode }

func (r AstRenamedImportItem) ToUntyped() *SyntaxNode { return r.node }
func (r AstRenamedImportItem) AstSpan() Span          { return r.node.Span() }

// FromUntyped converts an untyped node to RenamedImportItem.
func (AstRenamedImportItem) FromUntyped(node *SyntaxNode) (AstRenamedImportItem, bool) {
	if node.Kind() == kindRenamedImportItem {
		return AstRenamedImportItem{node}, true
	}
	return AstRenamedImportItem{}, false
}

// Path returns the original path.
func (r AstRenamedImportItem) Path() AstImportItemPath {
	return castFirst(r.node, (AstImportItemPath{}).FromUntyped)
}

// OriginalName returns the original name (last segment of path).
func (r AstRenamedImportItem) OriginalName() AstIdent {
	return r.Path().Name()
}

// NewName returns the new name.
func (r AstRenamedImportItem) NewName() AstIdent {
	return castLast(r.node, (AstIdent{}).FromUntyped)
}

// ModuleInclude is a module include: `include "chapter1.typ"`.
type AstModuleInclude struct{ node *SyntaxNode }

func (m AstModuleInclude) ToUntyped() *SyntaxNode { return m.node }
func (m AstModuleInclude) AstSpan() Span          { return m.node.Span() }
func (m AstModuleInclude) exprMarker()            {}
func (m AstModuleInclude) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to ModuleInclude.
func (AstModuleInclude) FromUntyped(node *SyntaxNode) (AstModuleInclude, bool) {
	if node.Kind() == kindModuleInclude {
		return AstModuleInclude{node}, true
	}
	return AstModuleInclude{}, false
}

// Source returns the source expression.
func (m AstModuleInclude) Source() Expr {
	return castFirstExpr(m.node)
}
