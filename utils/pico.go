package utils

import (
	"fmt"
	"sort"
	"sync"
)

// Marker for bitcode-encoded PicoStr.
const picoMarker uint64 = 1 << 63

// Global runtime string interner.
var (
	internerMu      sync.RWMutex
	internerSeen    = make(map[string]PicoStr)
	internerStrings []string
)

// PicoStr is an interned string representation that is cheap to copy and hash,
// but more expensive to access.
//
// This type takes up 8 bytes and is copyable and null-optimized (i.e.
// a zero PicoStr is invalid/empty).
//
// Supports compile-time string interning via PicoStr.Constant in two flavors:
// - Strings of length at most 12 containing only chars from 'a'-'z', '1'-'4',
//   and '-' are stored inline in the number
// - Other strings can be interned the same way, but must first be added to
//   the exceptions list.
//
// No such restrictions apply at runtime (via PicoStr.Intern).
type PicoStr uint64

// Intern interns a string at runtime (Rust-style method).
func (PicoStr) Intern(s string) PicoStr {
	return PicoStrIntern(s)
}

// PicoStrIntern interns a string at runtime.
func PicoStrIntern(s string) PicoStr {
	// Try to use bitcode or exception representations.
	if ps, ok := PicoStrTryConstant(s); ok {
		return ps
	}

	// Try to find an existing entry that we can reuse.
	internerMu.Lock()
	defer internerMu.Unlock()

	if ps, ok := internerSeen[s]; ok {
		return ps
	}

	// Create a new entry by storing the string.
	num := uint64(len(picoExceptionsList) + len(internerStrings) + 1)
	ps := PicoStr(num)

	// Store a copy of the string
	sCopy := string([]byte(s))
	internerSeen[sCopy] = ps
	internerStrings = append(internerStrings, sCopy)

	return ps
}

// Get tries to create a PicoStr, but doesn't intern it if it doesn't exist yet (Rust-style method).
func (PicoStr) Get(s string) (PicoStr, bool) {
	return PicoStrGet(s)
}

// PicoStrGet tries to create a PicoStr, but doesn't intern it if it doesn't exist yet.
// This is useful to try to compare against one or multiple PicoStr without
// interning needlessly.
//
// Will always return (ps, true) if the string can be represented inline.
func PicoStrGet(s string) (PicoStr, bool) {
	// Try to use bitcode or exception representations.
	if ps, ok := PicoStrTryConstant(s); ok {
		return ps, true
	}

	// Try to find an existing entry.
	internerMu.RLock()
	defer internerMu.RUnlock()

	if ps, ok := internerSeen[s]; ok {
		return ps, true
	}

	return 0, false
}

// Constant creates a PicoStr from a string that must be representable
// either via bitcode or as an exception (Rust-style method).
func (PicoStr) Constant(s string) PicoStr {
	return PicoStrConstant(s)
}

// PicoStrConstant creates a PicoStr from a string that must be representable
// either via bitcode or as an exception.
// Panics if the string cannot be represented.
func PicoStrConstant(s string) PicoStr {
	if ps, ok := PicoStrTryConstant(s); ok {
		return ps
	}
	panic(fmt.Sprintf("failed to create constant PicoStr for %q: string too long or contains invalid characters", s))
}

// TryConstant tries to intern a string statically (Rust-style method).
func (PicoStr) TryConstant(s string) (PicoStr, bool) {
	return PicoStrTryConstant(s)
}

// PicoStrTryConstant tries to intern a string statically.
func PicoStrTryConstant(s string) (PicoStr, bool) {
	// Try to encode with bitcode.
	if value, ok := picoEncode(s); ok {
		// Store representation marker in high bit.
		return PicoStr(value | picoMarker), true
	}

	// If that fails, try to use the exception list.
	if idx, ok := picoExceptionGet(s); ok {
		// Offset by one to make it non-zero.
		return PicoStr(idx + 1), true
	}

	return 0, false
}

// Resolve returns the string that this PicoStr represents.
func (p PicoStr) Resolve() ResolvedPicoStr {
	value := uint64(p)

	// If high bit is set, this is a bitcode-encoded string.
	if value&picoMarker != 0 {
		return picoDecode(value &^ picoMarker)
	}

	index := int(value - 1)
	if index < len(picoExceptionsList) {
		return ResolvedPicoStr{Inner: ResolvedPicoStrInner{Static: picoExceptionsList[index]}}
	}

	runtimeIdx := index - len(picoExceptionsList)
	internerMu.RLock()
	defer internerMu.RUnlock()

	if runtimeIdx < len(internerStrings) {
		return ResolvedPicoStr{Inner: ResolvedPicoStrInner{Static: internerStrings[runtimeIdx]}}
	}

	return ResolvedPicoStr{}
}

// String returns the string representation.
func (p PicoStr) String() string {
	return p.Resolve().AsStr()
}

// IsZero returns true if this is an invalid/empty PicoStr.
func (p PicoStr) IsZero() bool {
	return p == 0
}

// ResolvedPicoStrInner represents the internal storage of a resolved PicoStr.
type ResolvedPicoStrInner struct {
	Inline [12]byte
	Length uint8
	Static string
}

// ResolvedPicoStr is the resolved string from a PicoStr.
type ResolvedPicoStr struct {
	Inner ResolvedPicoStrInner
}

// AsStr returns the underlying string.
func (r ResolvedPicoStr) AsStr() string {
	if r.Inner.Static != "" {
		return r.Inner.Static
	}
	return string(r.Inner.Inline[:r.Inner.Length])
}

// Borrow returns a reference to the underlying string.
func (r *ResolvedPicoStr) Borrow() string {
	return r.AsStr()
}

// Eq compares two ResolvedPicoStr values.
func (r ResolvedPicoStr) Eq(other ResolvedPicoStr) bool {
	return r.AsStr() == other.AsStr()
}

// Cmp compares two ResolvedPicoStr values lexicographically.
func (r ResolvedPicoStr) Cmp(other ResolvedPicoStr) int {
	s1, s2 := r.AsStr(), other.AsStr()
	if s1 < s2 {
		return -1
	}
	if s1 > s2 {
		return 1
	}
	return 0
}

// PartialCmp compares two ResolvedPicoStr values.
func (r ResolvedPicoStr) PartialCmp(other ResolvedPicoStr) *int {
	result := r.Cmp(other)
	return &result
}

// String implements fmt.Stringer.
func (r ResolvedPicoStr) String() string {
	return r.AsStr()
}

// EncodingError represents a failure during compile-time interning.
type EncodingError int

const (
	// EncodingErrorTooLong indicates the string is too long for bitcode encoding.
	EncodingErrorTooLong EncodingError = iota
	// EncodingErrorBadChar indicates the string contains an unsupported character.
	EncodingErrorBadChar
)

// Message returns a human-readable message for the encoding error.
func (e EncodingError) Message() string {
	switch e {
	case EncodingErrorTooLong:
		return "the maximum auto-internible string length is 12"
	case EncodingErrorBadChar:
		return "can only auto-intern the chars 'a'-'z', '1'-'4', and '-'"
	default:
		return "unknown encoding error"
	}
}

// Error implements the error interface.
func (e EncodingError) Error() string {
	return e.Message()
}

// Encode tries to encode a string as a 64-bit integer.
func PicoBitcodeEncode(s string) (uint64, error) {
	if value, ok := picoEncode(s); ok {
		return value, nil
	}
	if len(s) > 12 {
		return 0, EncodingErrorTooLong
	}
	return 0, EncodingErrorBadChar
}

// Decode decodes the string from a 64-bit integer.
func PicoBitcodeDecode(value uint64) ResolvedPicoStr {
	return picoDecode(value)
}

// Encode is an alias for PicoBitcodeEncode (Rust-style method).
func (EncodingError) Encode(s string) (uint64, error) {
	return PicoBitcodeEncode(s)
}

// Decode is an alias for PicoBitcodeDecode (Rust-style method).
func (EncodingError) Decode(value uint64) ResolvedPicoStr {
	return PicoBitcodeDecode(value)
}

// LIST provides access to the exception list.
var LIST = picoExceptionsList

// LIST is the list of exception strings for compile-time interning.
var PicoExceptionsList = picoExceptionsList

// PicoExceptionGet tries to find the index of an exception if it exists.
func PicoExceptionGet(s string) (int, bool) {
	return picoExceptionGet(s)
}

// Bitcode encoding/decoding
// A 5-bit encoding for strings with length up to 12 that are restricted to a
// specific charset: a-z, 1-4, and -.

// picoDecodeTable maps from encodings to their bytes.
var picoDecodeTable = [32]byte{
	0, 'a', 'b', 'c', 'd', 'e', 'f', 'g',
	'h', 'i', 'j', 'k', 'l', 'm', 'n', 'o',
	'p', 'q', 'r', 's', 't', 'u', 'v', 'w',
	'x', 'y', 'z', '-', '1', '2', '3', '4',
}

// picoEncodeTable maps from bytes to their encodings.
var picoEncodeTable = func() [256]byte {
	var table [256]byte
	for i, b := range picoDecodeTable {
		if b != 0 {
			table[b] = byte(i)
		}
	}
	return table
}()

// picoEncode tries to encode a string as a 64-bit integer.
func picoEncode(s string) (uint64, bool) {
	if len(s) > 12 {
		return 0, false
	}

	bytes := []byte(s)
	var num uint64

	for i := len(bytes) - 1; i >= 0; i-- {
		b := bytes[i]
		v := picoEncodeTable[b]
		if v == 0 && b != 0 {
			// Character not in encoding table
			return 0, false
		}
		num <<= 5
		num |= uint64(v)
	}

	return num, true
}

// picoDecode decodes the string from a 64-bit integer.
func picoDecode(value uint64) ResolvedPicoStr {
	var r ResolvedPicoStr

	for value != 0 {
		v := value & 0b11111
		r.Inner.Inline[r.Inner.Length] = picoDecodeTable[v]
		r.Inner.Length++
		value >>= 5
	}

	return r
}

// Exception list - compile-time interned strings that cannot be encoded with bitcode.
// Must be sorted.
var picoExceptionsList = []string{
	"accept-charset",
	"allowfullscreen",
	"aria-activedescendant",
	"aria-autocomplete",
	"aria-colcount",
	"aria-colindex",
	"aria-controls",
	"aria-describedby",
	"aria-disabled",
	"aria-dropeffect",
	"aria-errormessage",
	"aria-expanded",
	"aria-haspopup",
	"aria-keyshortcuts",
	"aria-labelledby",
	"aria-multiline",
	"aria-multiselectable",
	"aria-orientation",
	"aria-placeholder",
	"aria-posinset",
	"aria-readonly",
	"aria-relevant",
	"aria-required",
	"aria-roledescription",
	"aria-rowcount",
	"aria-rowindex",
	"aria-selected",
	"aria-valuemax",
	"aria-valuemin",
	"aria-valuenow",
	"aria-valuetext",
	"autocapitalize",
	"cjk-latin-spacing",
	"contenteditable",
	"discretionary-ligatures",
	"fetchpriority",
	"formnovalidate",
	"h5",
	"h6",
	"historical-ligatures",
	"number-clearance",
	"number-margin",
	"numbering-scope",
	"onbeforeprint",
	"onbeforeunload",
	"onlanguagechange",
	"onmessageerror",
	"onrejectionhandled",
	"onunhandledrejection",
	"page-numbering",
	"par-line-marker",
	"popovertarget",
	"popovertargetaction",
	"referrerpolicy",
	"shadowrootclonable",
	"shadowrootcustomelementregistry",
	"shadowrootdelegatesfocus",
	"shadowrootmode",
	"shadowrootserializable",
	"transparentize",
	"writingsuggestions",
}

// picoExceptionGet tries to find the index of an exception if it exists.
func picoExceptionGet(s string) (int, bool) {
	idx := sort.SearchStrings(picoExceptionsList, s)
	if idx < len(picoExceptionsList) && picoExceptionsList[idx] == s {
		return idx, true
	}
	return 0, false
}
