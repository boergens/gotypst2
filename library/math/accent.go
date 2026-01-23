package math

import "unicode/utf8"

type AccentElem struct {
	Base    Content
	Accent  Accent
	Size    Settable
	Dotless Settable
}

type Accent struct {
	Field0 rune
}

// ACCENTSHORTFALL is how much the accent can be shorter than the base (Em(0.5) in Rust).
var ACCENTSHORTFALL = Em(0.5)

// accentEntry represents a combining accent character and its alternative names.
type accentEntry struct {
	Char  rune
	Names []string
}

// accents is the table of known combining accents.
var accents = []accentEntry{
	{'\u0300', []string{"`"}},
	{'\u0301', []string{"´"}},
	{'\u0302', []string{"^", "ˆ"}},
	{'\u0303', []string{"~", "∼", "˜"}},
	{'\u0304', []string{"¯"}},
	{'\u0305', []string{"-", "–", "‾", "−"}},
	{'\u0306', []string{"˘"}},
	{'\u0307', []string{".", "˙", "⋅"}},
	{'\u0308', []string{"¨"}},
	{'\u20db', []string{}},
	{'\u20dc', []string{}},
	{'\u030a', []string{"∘", "○"}},
	{'\u030b', []string{"˝"}},
	{'\u030c', []string{"ˇ"}},
	{'\u20d6', []string{"←"}},
	{'\u20d7', []string{"→", "⟶"}},
	{'\u20e1', []string{"↔", "↔\ufe0e", "⟷"}},
	{'\u20d0', []string{"↼"}},
	{'\u20d1', []string{"⇀"}},
}

// accentFuncs is a lazily-populated map of accent -> NativeFuncData.
var accentFuncs = func() map[rune]*NativeFuncData {
	m := make(map[rune]*NativeFuncData, len(accents))
	for _, entry := range accents {
		m[entry.Char] = createAccentFuncData(entry.Char)
	}
	return m
}()

// GetAccentFunc gets the accent function corresponding to a symbol value, if any.
func GetAccentFunc(value string) *Func {
	accent := (Accent{}).Combining(value)
	if accent == nil {
		return nil
	}
	data, ok := accentFuncs[accent.Field0]
	if !ok {
		return nil
	}
	f := Func{Inner: data}
	return &f
}

// Normalize tries to select the appropriate combining accent for a string,
// falling back to the string's lone character if there is no corresponding one.
// Returns nil if there isn't one and the string has more than one character.
func (r Accent) Normalize(s string) *Accent {
	if a := r.Combining(s); a != nil {
		return a
	}
	// Try to parse as a single rune
	c, size := utf8.DecodeRuneInString(s)
	if c != utf8.RuneError && size == len(s) {
		result := Accent{Field0: c}
		return &result
	}
	return nil
}

// Combining tries to select a well-known combining accent that matches the value.
func (r Accent) Combining(value string) *Accent {
	// Try to parse the value as a single rune for direct comparison
	c, size := utf8.DecodeRuneInString(value)
	var singleChar rune
	hasSingleChar := c != utf8.RuneError && size == len(value)
	if hasSingleChar {
		singleChar = c
	}

	for _, entry := range accents {
		if hasSingleChar && entry.Char == singleChar {
			result := Accent{Field0: entry.Char}
			return &result
		}
		for _, name := range entry.Names {
			if name == value {
				result := Accent{Field0: entry.Char}
				return &result
			}
		}
	}
	return nil
}

// IsBottom returns whether this accent is a bottom accent.
func (r Accent) IsBottom() bool {
	switch r.Field0 {
	case '⏟', '⎵', '⏝', '⏡':
		return true
	}
	// Check if the character has canonical combining class "Below" (CCC 220).
	return isCombiningBelow(r.Field0)
}

// isCombiningBelow checks if a rune has canonical combining class Below (220).
func isCombiningBelow(c rune) bool {
	// Common combining marks with CCC 220 (Below)
	switch {
	case c >= 0x0316 && c <= 0x0319: // various below marks
		return true
	case c >= 0x031C && c <= 0x0320: // various below marks
		return true
	case c >= 0x0323 && c <= 0x0326: // dot below, diaeresis below, ring below, comma below
		return true
	case c >= 0x0329 && c <= 0x0333: // vertical line below through macron below
		return true
	case c >= 0x0339 && c <= 0x033C: // right half ring below through seagull below
		return true
	case c == 0x0345: // combining greek ypogegrammeni (CCC 240 actually, but used below)
		return false
	case c >= 0x0347 && c <= 0x0349: // equals sign below through left angle below
		return true
	case c == 0x034D || c == 0x034E: // left right arrow below, upwards arrow below
		return true
	case c >= 0x0353 && c <= 0x0356: // x below through right arrowhead below
		return true
	case c == 0x0359 || c == 0x035A: // asterisk below, double ring below
		return true
	case c == 0x0327 || c == 0x0328: // cedilla, ogonek (CCC 202/232, not exactly 220)
		return false
	}
	return false
}

// New creates a new AccentElem with the given base and accent.
func (r AccentElem) New(base Content, accent Accent) AccentElem {
	return AccentElem{
		Base:   base,
		Accent: accent,
	}
}

// WithSize sets the size of the accent, relative to the width of the base.
func (r *AccentElem) WithSize(size Rel) AccentElem {
	r.Size = Settable{Value: size, IsSet: true}
	return *r
}

// WithDotless sets whether to remove the dot on top of lowercase i and j.
func (r *AccentElem) WithDotless(dotless bool) AccentElem {
	r.Dotless = Settable{Value: dotless, IsSet: true}
	return *r
}

// createAccentFuncData creates metadata for an accent wrapper function.
func createAccentFuncData(accent rune) *NativeFuncData {
	title := "Accent (" + string(accent) + ")"
	docs := "Adds the accent " + string(accent) + " on an expression."
	return &NativeFuncData{
		Function: NativeFuncPtr{
			Field0: func(engine *Engine, context Tracked, args *Args) (Value, error) {
				base, err := args.Expect("base")
				if err != nil {
					return nil, err
				}
				size, err := args.Named("size")
				if err != nil {
					return nil, err
				}
				dotlessVal, err := args.Named("dotless")
				if err != nil {
					return nil, err
				}
				elem := (AccentElem{}).New(base.(Content), Accent{Field0: accent})
				if size != nil {
					elem = (&elem).WithSize(size.(Rel))
				}
				if dotlessVal != nil {
					elem = (&elem).WithDotless(dotlessVal.(bool))
				}
				return elem.Pack().IntoValue(), nil
			},
		},
		Name:       "(..) => ..",
		Title:      title,
		Docs:       docs,
		Keywords:   []interface{}{},
		Contextual: false,
	}
}
