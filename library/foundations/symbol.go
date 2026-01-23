package foundations

import "fmt"

type Symbol struct {
	Field0 SymbolInner
}

type SymbolVariant struct {
	Field0 string
	Field1 string
}

type SymbolElem struct {
	Text string
}

type PackedSymbol struct{}

// Internal helper type corresponding to Rust's Modified struct.
type modifiedSymbol struct {
	variants   []Variant
	modifiers  ModifierSet
	deprecated bool
}

func (r PackedSymbol) PlainText(text string) {}

func (r Symbol) Single(value interface{}) Symbol {
	s, _ := value.(string)
	return Symbol{Field0: SymbolInnerSingle{V: s}}
}

func (r Symbol) List(list []Variant) Symbol {
	return Symbol{Field0: SymbolInnerComplex{V: list}}
}

func (r Symbol) RuntimeChar(c rune) Symbol {
	v := Variant{Field0: ModifierSet{}, Field1: string(c)}
	return Symbol{Field0: SymbolInnerModified{V: &modifiedSymbol{
		variants:   []Variant{v},
		modifiers:  ModifierSet{},
		deprecated: false,
	}}}
}

func (r Symbol) Runtime(list []Variant) Symbol {
	return Symbol{Field0: SymbolInnerModified{V: &modifiedSymbol{
		variants:   list,
		modifiers:  ModifierSet{},
		deprecated: false,
	}}}
}

func (r Symbol) Get() string {
	switch v := r.Field0.(type) {
	case SymbolInnerSingle:
		return v.V
	case SymbolInnerComplex:
		return symbolBestMatch(ModifierSet{}, v.V)
	case SymbolInnerModified:
		return symbolBestMatch(v.V.modifiers, v.V.variants)
	}
	return ""
}

func (r Symbol) Func() (Func, error) {
	value := r.Get()
	_ = value
	return Func{}, fmt.Errorf("symbol is not callable")
}

func (r *Symbol) Modified(sink ImplDeprecationSink, modifier string) (Symbol, error) {
	result := *r
	// If Complex, convert to Modified first
	if complex, ok := result.Field0.(SymbolInnerComplex); ok {
		result.Field0 = SymbolInnerModified{V: &modifiedSymbol{
			variants:   complex.V,
			modifiers:  ModifierSet{},
			deprecated: false,
		}}
	}
	if mod, ok := result.Field0.(SymbolInnerModified); ok {
		m := *mod.V
		m.modifiers.InsertRaw(modifier)
		// Check if any variant matches the new modifiers
		match := symbolBestMatch(m.modifiers, m.variants)
		if match != "" {
			// Check for deprecation warning
			dep := symbolBestMatchDeprecation(m.modifiers, m.variants)
			if !m.deprecated && dep != nil && *dep != "" {
				m.deprecated = true
				sink.Emit(*dep, nil)
			}
			result.Field0 = SymbolInnerModified{V: &m}
			return result, nil
		}
	}
	return Symbol{}, fmt.Errorf("unknown symbol modifier")
}

func (r Symbol) Variants() ImplIterator {
	return ImplIterator{}
}

func (r Symbol) Modifiers() ImplIterator {
	return ImplIterator{}
}

func (r Symbol) Construct(span Span, variants []Spanned) (Symbol, error) {
	if len(variants) == 0 {
		return Symbol{}, fmt.Errorf("expected at least one variant")
	}

	seen := make(map[string]int)

	for i, spanned := range variants {
		sv, ok := spanned.V.(SymbolVariant)
		if !ok {
			continue
		}

		// Validate that the value is exactly one grapheme cluster
		if sv.Field1 == "" {
			return Symbol{}, fmt.Errorf("invalid variant value: variant value must be exactly one grapheme cluster")
		}

		if sv.Field0 != "" {
			// Collect and validate modifiers
			modifiers := symbolSplitDot(sv.Field0)
			for _, mod := range modifiers {
				if !IsIdent(mod) {
					return Symbol{}, fmt.Errorf("invalid symbol modifier: %s", mod)
				}
			}

			// Sort modifiers to canonicalize
			sorted := make([]string, len(modifiers))
			copy(sorted, modifiers)
			symbolSortStrings(sorted)

			// Check for duplicate modifiers within the variant
			for j := 1; j < len(sorted); j++ {
				if sorted[j-1] == sorted[j] {
					return Symbol{}, fmt.Errorf("duplicate modifier within variant: %s", sorted[j])
				}
			}

			// Check for duplicate modifier sets across variants
			key := symbolJoinSorted(sorted)
			if _, exists := seen[key]; exists {
				return Symbol{}, fmt.Errorf("duplicate variant: %s", sv.Field0)
			}
			seen[key] = i
		} else {
			// Default variant (no modifiers)
			if _, exists := seen[""]; exists {
				return Symbol{}, fmt.Errorf("duplicate default variant")
			}
			seen[""] = i
		}
	}

	// Build the variant list
	list := make([]Variant, 0, len(variants))
	for _, spanned := range variants {
		sv, ok := spanned.V.(SymbolVariant)
		if !ok {
			continue
		}
		list = append(list, Variant{
			Field0: ModifierSetFromRawDotted(sv.Field0),
			Field1: sv.Field1,
		})
	}
	return r.Runtime(list), nil
}

func (r Symbol) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r Symbol) Scope() Scope {
	return Scope{}
}

func (r Symbol) Repr() string {
	switch v := r.Field0.(type) {
	case SymbolInnerSingle:
		return fmt.Sprintf("symbol(%q)", v.V)
	case SymbolInnerComplex:
		return fmt.Sprintf("symbol%s", symbolReprVariants(v.V, ModifierSet{}))
	case SymbolInnerModified:
		return fmt.Sprintf("symbol%s", symbolReprVariants(v.V.variants, v.V.modifiers))
	}
	return "symbol()"
}

func (r SymbolElem) New(text string) SymbolElem {
	return SymbolElem{Text: text}
}

func (r SymbolElem) Packed(text ImplInto) Content {
	elem := SymbolElem{Text: ""}
	return elem.Pack()
}

func (r SymbolElem) Repr() string {
	return fmt.Sprintf("[%s]", r.Text)
}

// symbolBestMatch finds the variant whose modifier set contains all applied
// modifiers with the minimum number of extra modifiers.
func symbolBestMatch(applied ModifierSet, variants []Variant) string {
	var bestValue string
	bestExtra := -1
	for _, v := range variants {
		if !applied.IsSubsetOf(v.Field0) {
			continue
		}
		extra := v.Field0.Len() - applied.Len()
		if bestExtra < 0 || extra < bestExtra {
			bestExtra = extra
			bestValue = v.Field1
		}
	}
	return bestValue
}

// symbolBestMatchDeprecation finds the deprecation message for the best matching
// variant, if any.
func symbolBestMatchDeprecation(applied ModifierSet, variants []Variant) *string {
	var bestDep *string
	bestExtra := -1
	found := false
	for _, v := range variants {
		if !applied.IsSubsetOf(v.Field0) {
			continue
		}
		extra := v.Field0.Len() - applied.Len()
		if bestExtra < 0 || extra < bestExtra {
			bestExtra = extra
			bestDep = v.Field2
			found = true
		}
	}
	if !found {
		return nil
	}
	return bestDep
}

// symbolReprVariants produces a repr string for the variants, filtering by applied modifiers.
func symbolReprVariants(variants []Variant, applied ModifierSet) string {
	var items []string
	for _, v := range variants {
		if !applied.IsSubsetOf(v.Field0) {
			continue
		}
		trimmed := v.Field0.Without(applied)
		if trimmed.IsEmpty() {
			items = append(items, fmt.Sprintf("%q", v.Field1))
		} else {
			items = append(items, fmt.Sprintf("(%q, %q)", trimmed.String(), v.Field1))
		}
	}
	return PrettyArrayLike(items, false)
}

func symbolSplitDot(s string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	parts = append(parts, s[start:])
	return parts
}

func symbolSortStrings(ss []string) {
	for i := 1; i < len(ss); i++ {
		for j := i; j > 0 && ss[j] < ss[j-1]; j-- {
			ss[j], ss[j-1] = ss[j-1], ss[j]
		}
	}
}

func symbolJoinSorted(ss []string) string {
	result := ""
	for i, s := range ss {
		if i > 0 {
			result += "."
		}
		result += s
	}
	return result
}
