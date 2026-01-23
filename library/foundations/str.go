package foundations

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

type Str struct {
	Field0 string
}

type ToStr interface{ isToStr() }

type ToStrStr struct{ V Str }
type ToStrInt struct{ V int64 }

func (ToStrStr) isToStr() {}
func (ToStrInt) isToStr() {}

type Base interface{ isBase() }

type BaseDefault struct{}
type BaseUser struct{ V int64 }

func (BaseDefault) isBase() {}
func (BaseUser) isBase()    {}

type UnicodeNormalForm int

const (
	UnicodeNormalFormNfc UnicodeNormalForm = iota
	UnicodeNormalFormNfd
	UnicodeNormalFormNfkc
	UnicodeNormalFormNfkd
)

type Regex struct {
	Field0 *regexp.Regexp
}

type StrPattern interface{ isStrPattern() }

type StrPatternStr struct{ V Str }
type StrPatternRegex struct{ V Regex }

func (StrPatternStr) isStrPattern()   {}
func (StrPatternRegex) isStrPattern() {}

type StrSide int

const (
	StrSideStart StrSide = iota
	StrSideEnd
)

type Replacement interface{ isReplacement() }

type ReplacementStr struct{ V Str }
type ReplacementFunc struct{ V Func }

func (ReplacementStr) isReplacement()  {}
func (ReplacementFunc) isReplacement() {}

type Char struct{}

type EcoString struct{}

// --- Helper functions ---

// graphemeClusters splits a string into grapheme clusters.
// This is an approximation using rune boundaries; proper grapheme
// segmentation requires an external library.
func graphemeClusters(s string) []string {
	var clusters []string
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		_ = r
		clusters = append(clusters, s[:size])
		s = s[size:]
	}
	return clusters
}

// baseValue extracts the integer base value from a Base interface.
func baseValue(b Base) int64 {
	switch v := b.(type) {
	case BaseUser:
		return v.V
	default:
		return 10
	}
}

// locate resolves a byte index or returns an out of bounds error.
func (r Str) locate(index int64) (int, error) {
	result, err := r.locateOpt(index)
	if err != nil {
		return 0, err
	}
	if result == nil {
		return 0, fmt.Errorf("string index out of bounds (index: %d, len: %d)", index, r.Len())
	}
	return *result, nil
}

// locateOpt resolves an index, returning nil if out of bounds.
// index == len is considered in bounds.
func (r Str) locateOpt(index int64) (*int, error) {
	length := int64(r.Len())
	var wrapped int64
	if index >= 0 {
		wrapped = index
	} else {
		wrapped = length + index
		if wrapped < 0 {
			return nil, nil
		}
	}

	if wrapped < 0 || wrapped > length {
		return nil, nil
	}

	resolved := int(wrapped)
	if resolved > 0 && resolved < len(r.Field0) && !utf8.RuneStart(r.Field0[resolved]) {
		return nil, fmt.Errorf("string index %d is not a character boundary", index)
	}

	return &resolved, nil
}

// matchToDict converts a match start position and text to a Dict.
func matchToDict(start int, text string) Dict {
	d := Dict{}
	d.Insert(Str{Field0: "start"}, ValueInt{V: int64(start)})
	d.Insert(Str{Field0: "end"}, ValueInt{V: int64(start + len(text))})
	d.Insert(Str{Field0: "text"}, ValueStr{V: Str{Field0: text}})
	d.Insert(Str{Field0: "captures"}, ValueArray{V: Array{}})
	return d
}

// capturesToDict converts regexp submatches to a Dict.
func capturesToDict(re *regexp.Regexp, s string, match []int) Dict {
	d := Dict{}
	// match[0] and match[1] are the full match start/end
	fullStart := match[0]
	fullEnd := match[1]
	d.Insert(Str{Field0: "start"}, ValueInt{V: int64(fullStart)})
	d.Insert(Str{Field0: "end"}, ValueInt{V: int64(fullEnd)})
	d.Insert(Str{Field0: "text"}, ValueStr{V: Str{Field0: s[fullStart:fullEnd]}})

	// Captures are subgroups (skip the first which is the whole match)
	captures := Array{}
	for i := 2; i < len(match); i += 2 {
		if match[i] < 0 {
			captures.Push(ValueNone{})
		} else {
			captures.Push(ValueStr{V: Str{Field0: s[match[i]:match[i+1]]}})
		}
	}
	d.Insert(Str{Field0: "captures"}, ValueArray{V: captures})
	return d
}

// --- Char ---

func (r Char) Repr() string {
	return "'?'"
}

// --- EcoString ---

func (r EcoString) Repr() string {
	return `""`
}

// --- Regex ---

func (r Regex) New(re string) (Regex, error) {
	compiled, err := regexp.Compile(re)
	if err != nil {
		return Regex{}, fmt.Errorf("%v", err)
	}
	return Regex{Field0: compiled}, nil
}

func (r Regex) Construct(regex Spanned) (Regex, error) {
	str, ok := regex.V.(Str)
	if !ok {
		strVal, ok2 := regex.V.(ValueStr)
		if ok2 {
			str = strVal.V
		} else {
			return Regex{}, fmt.Errorf("expected string for regex constructor")
		}
	}
	result, err := r.New(str.Field0)
	if err != nil {
		return Regex{}, err
	}
	return result, nil
}

func (r Regex) Constructor() *NativeFuncData { return &NativeFuncData{} }

func (r Regex) Scope() Scope { return Scope{} }

func (r Regex) Repr() string {
	if r.Field0 == nil {
		return `regex("")`
	}
	// Format the pattern string with proper escaping
	pattern := r.Field0.String()
	repr := strRepr(pattern)
	return fmt.Sprintf("regex(%s)", repr)
}

// --- Str ---

func (r Str) New() Str {
	return Str{Field0: ""}
}

func (r Str) IsEmpty() bool {
	return len(r.Field0) == 0
}

func (r Str) Repeat(n uint) (Str, error) {
	if n > 0 && len(r.Field0) > 0 {
		// Check for overflow
		maxLen := int(^uint(0) >> 1)
		if int(n) > maxLen/len(r.Field0) {
			return Str{}, fmt.Errorf("cannot repeat this string %d times", n)
		}
	}
	return Str{Field0: strings.Repeat(r.Field0, int(n))}, nil
}

func (r Str) AsStr() string {
	return r.Field0
}

func (r Str) Construct(value ToStr, base Spanned) (Str, error) {
	switch v := value.(type) {
	case ToStrStr:
		// If base was explicitly provided (not default), error
		if b, ok := base.V.(Base); ok {
			if _, isUser := b.(BaseUser); isUser {
				return Str{}, fmt.Errorf("base is only supported for integers")
			}
		}
		return v.V, nil
	case ToStrInt:
		var b int64 = 10
		if baseVal, ok := base.V.(Base); ok {
			b = baseValue(baseVal)
		}
		if b == 1 && v.V > 0 {
			return Str{}, fmt.Errorf("base must be between 2 and 36")
		}
		if b < 2 || b > 36 {
			return Str{}, fmt.Errorf("base must be between 2 and 36")
		}
		return Str{Field0: FormatIntWithBase(v.V, b)}, nil
	default:
		return Str{}, fmt.Errorf("cannot convert value to string")
	}
}

func (r Str) Len() uint {
	return uint(len(r.Field0))
}

func (r Str) First(defaultVal *Str) (Str, error) {
	clusters := graphemeClusters(r.Field0)
	if len(clusters) > 0 {
		return Str{Field0: clusters[0]}, nil
	}
	if defaultVal != nil {
		return *defaultVal, nil
	}
	return Str{}, fmt.Errorf("string is empty")
}

func (r Str) Last(defaultVal *Str) (Str, error) {
	clusters := graphemeClusters(r.Field0)
	if len(clusters) > 0 {
		return Str{Field0: clusters[len(clusters)-1]}, nil
	}
	if defaultVal != nil {
		return *defaultVal, nil
	}
	return Str{}, fmt.Errorf("string is empty")
}

func (r Str) At(index int64, defaultVal *Value) (Value, error) {
	length := r.Len()
	resolved, err := r.locateOpt(index)
	if err != nil {
		return nil, err
	}
	if resolved != nil {
		// Get the grapheme cluster starting at this byte position
		remaining := r.Field0[*resolved:]
		if len(remaining) > 0 {
			_, size := utf8.DecodeRuneInString(remaining)
			cluster := remaining[:size]
			return ValueStr{V: Str{Field0: cluster}}, nil
		}
	}
	if defaultVal != nil {
		return *defaultVal, nil
	}
	return nil, fmt.Errorf("no default value was specified and string index out of bounds (index: %d, len: %d)", index, length)
}

func (r Str) Slice(start int64, end *int64, count *int64) (Str, error) {
	if end != nil && count != nil {
		return Str{}, fmt.Errorf("`end` and `count` are mutually exclusive")
	}

	startIdx, err := r.locate(start)
	if err != nil {
		return Str{}, err
	}

	var endIndex int64
	if end != nil {
		endIndex = *end
	} else if count != nil {
		endIndex = int64(startIdx) + *count
	} else {
		endIndex = int64(r.Len())
	}

	endIdx, err := r.locate(endIndex)
	if err != nil {
		return Str{}, err
	}

	if endIdx < startIdx {
		endIdx = startIdx
	}

	return Str{Field0: r.Field0[startIdx:endIdx]}, nil
}

func (r Str) Clusters() Array {
	clusters := graphemeClusters(r.Field0)
	arr := Array{}
	for _, c := range clusters {
		arr.Push(ValueStr{V: Str{Field0: c}})
	}
	return arr
}

func (r Str) Codepoints() Array {
	arr := Array{}
	for _, ch := range r.Field0 {
		arr.Push(ValueStr{V: Str{Field0: string(ch)}})
	}
	return arr
}

func (r Str) ToUnicode(character rune) uint32 {
	return uint32(character)
}

func (r Str) FromUnicode(value uint32) (Str, error) {
	if !utf8.ValidRune(rune(value)) {
		return Str{}, fmt.Errorf("%#x is not a valid codepoint", value)
	}
	return Str{Field0: string(rune(value))}, nil
}

func (r Str) Normalize(form UnicodeNormalForm) Str {
	// Unicode normalization requires golang.org/x/text/unicode/norm.
	// Returning the string unchanged as a best approximation until
	// that dependency is available.
	return r
}

func (r Str) Contains(pattern StrPattern) bool {
	switch p := pattern.(type) {
	case StrPatternStr:
		return strings.Contains(r.Field0, p.V.Field0)
	case StrPatternRegex:
		if p.V.Field0 == nil {
			return false
		}
		return p.V.Field0.MatchString(r.Field0)
	}
	return false
}

func (r Str) StartsWith(pattern StrPattern) bool {
	switch p := pattern.(type) {
	case StrPatternStr:
		return strings.HasPrefix(r.Field0, p.V.Field0)
	case StrPatternRegex:
		if p.V.Field0 == nil {
			return false
		}
		loc := p.V.Field0.FindStringIndex(r.Field0)
		return loc != nil && loc[0] == 0
	}
	return false
}

func (r Str) EndsWith(pattern StrPattern) bool {
	switch p := pattern.(type) {
	case StrPatternStr:
		return strings.HasSuffix(r.Field0, p.V.Field0)
	case StrPatternRegex:
		if p.V.Field0 == nil {
			return false
		}
		// Find all matches and check if any ends at the string's end
		matches := p.V.Field0.FindAllStringIndex(r.Field0, -1)
		for _, m := range matches {
			if m[1] == len(r.Field0) {
				return true
			}
		}
		return false
	}
	return false
}

func (r Str) Find(pattern StrPattern) *Str {
	switch p := pattern.(type) {
	case StrPatternStr:
		if strings.Contains(r.Field0, p.V.Field0) {
			result := p.V
			return &result
		}
		return nil
	case StrPatternRegex:
		if p.V.Field0 == nil {
			return nil
		}
		m := p.V.Field0.FindString(r.Field0)
		if m == "" && !p.V.Field0.MatchString(r.Field0) {
			return nil
		}
		result := Str{Field0: m}
		return &result
	}
	return nil
}

func (r Str) Position(pattern StrPattern) *uint {
	switch p := pattern.(type) {
	case StrPatternStr:
		idx := strings.Index(r.Field0, p.V.Field0)
		if idx < 0 {
			return nil
		}
		pos := uint(idx)
		return &pos
	case StrPatternRegex:
		if p.V.Field0 == nil {
			return nil
		}
		loc := p.V.Field0.FindStringIndex(r.Field0)
		if loc == nil {
			return nil
		}
		pos := uint(loc[0])
		return &pos
	}
	return nil
}

func (r Str) Match(pattern StrPattern) *Dict {
	switch p := pattern.(type) {
	case StrPatternStr:
		idx := strings.Index(r.Field0, p.V.Field0)
		if idx < 0 {
			return nil
		}
		d := matchToDict(idx, p.V.Field0)
		return &d
	case StrPatternRegex:
		if p.V.Field0 == nil {
			return nil
		}
		match := p.V.Field0.FindStringSubmatchIndex(r.Field0)
		if match == nil {
			return nil
		}
		d := capturesToDict(p.V.Field0, r.Field0, match)
		return &d
	}
	return nil
}

func (r Str) Matches(pattern StrPattern) Array {
	arr := Array{}
	switch p := pattern.(type) {
	case StrPatternStr:
		offset := 0
		s := r.Field0
		for {
			idx := strings.Index(s[offset:], p.V.Field0)
			if idx < 0 {
				break
			}
			absIdx := offset + idx
			d := matchToDict(absIdx, p.V.Field0)
			arr.Push(ValueDict{V: d})
			offset = absIdx + len(p.V.Field0)
			if len(p.V.Field0) == 0 {
				offset++
				if offset > len(s) {
					break
				}
			}
		}
	case StrPatternRegex:
		if p.V.Field0 == nil {
			return arr
		}
		allMatches := p.V.Field0.FindAllStringSubmatchIndex(r.Field0, -1)
		for _, match := range allMatches {
			d := capturesToDict(p.V.Field0, r.Field0, match)
			arr.Push(ValueDict{V: d})
		}
	}
	return arr
}

func (r Str) Replace(engine Engine, context Tracked, pattern StrPattern, replacement Replacement, count *uint) (Str, error) {
	var output strings.Builder
	output.Grow(len(r.Field0))

	lastMatch := 0
	maxCount := -1
	if count != nil {
		maxCount = int(*count)
	}

	handleMatch := func(start, end int, d Dict) error {
		output.WriteString(r.Field0[lastMatch:start])
		lastMatch = end

		switch rep := replacement.(type) {
		case ReplacementStr:
			output.WriteString(rep.V.Field0)
		case ReplacementFunc:
			result, err := rep.V.Call(engine, context, d)
			if err != nil {
				return err
			}
			if sv, ok := result.(ValueStr); ok {
				output.WriteString(sv.V.Field0)
			}
		}
		return nil
	}

	switch p := pattern.(type) {
	case StrPatternStr:
		n := 0
		offset := 0
		for {
			if maxCount >= 0 && n >= maxCount {
				break
			}
			idx := strings.Index(r.Field0[offset:], p.V.Field0)
			if idx < 0 {
				break
			}
			absIdx := offset + idx
			matchEnd := absIdx + len(p.V.Field0)
			d := matchToDict(absIdx, p.V.Field0)
			if err := handleMatch(absIdx, matchEnd, d); err != nil {
				return Str{}, err
			}
			offset = matchEnd
			if len(p.V.Field0) == 0 {
				offset++
				if offset > len(r.Field0) {
					break
				}
			}
			n++
		}
	case StrPatternRegex:
		if p.V.Field0 != nil {
			allMatches := p.V.Field0.FindAllStringSubmatchIndex(r.Field0, -1)
			n := 0
			for _, match := range allMatches {
				if maxCount >= 0 && n >= maxCount {
					break
				}
				d := capturesToDict(p.V.Field0, r.Field0, match)
				if err := handleMatch(match[0], match[1], d); err != nil {
					return Str{}, err
				}
				n++
			}
		}
	}

	output.WriteString(r.Field0[lastMatch:])
	return Str{Field0: output.String()}, nil
}

func (r Str) Trim(pattern *StrPattern, at *StrSide, repeat bool) Str {
	s := r.Field0

	trimStart := at == nil || (at != nil && *at == StrSideStart)
	trimEnd := at == nil || (at != nil && *at == StrSideEnd)

	if pattern == nil {
		// Trim whitespace
		if trimStart && trimEnd {
			return Str{Field0: strings.TrimSpace(s)}
		} else if trimStart {
			return Str{Field0: strings.TrimLeftFunc(s, func(r rune) bool {
				return r == ' ' || r == '\t' || r == '\n' || r == '\r'
			})}
		} else {
			return Str{Field0: strings.TrimRightFunc(s, func(r rune) bool {
				return r == ' ' || r == '\t' || r == '\n' || r == '\r'
			})}
		}
	}

	switch p := (*pattern).(type) {
	case StrPatternStr:
		pat := p.V.Field0
		if repeat {
			if trimStart {
				for strings.HasPrefix(s, pat) {
					s = s[len(pat):]
				}
			}
			if trimEnd {
				for strings.HasSuffix(s, pat) {
					s = s[:len(s)-len(pat)]
				}
			}
		} else {
			if trimStart {
				s = strings.TrimPrefix(s, pat)
			}
			if trimEnd {
				s = strings.TrimSuffix(s, pat)
			}
		}
	case StrPatternRegex:
		if p.V.Field0 != nil {
			re := p.V.Field0
			matches := re.FindAllStringIndex(s, -1)
			if len(matches) == 0 {
				return r
			}

			rangeStart := 0
			rangeEnd := len(s)

			if trimStart {
				// Trim consecutive matches from the start
				var last int
				for _, m := range matches {
					consecutive := last == m[0]
					atStart := m[0] == 0 || consecutive
					if atStart {
						rangeStart = m[1]
						if !repeat {
							break
						}
					} else {
						break
					}
					last = m[1]
				}
			}

			if trimEnd {
				// Trim consecutive matches from the end
				var lastEnd int = -1
				for i := len(matches) - 1; i >= 0; i-- {
					m := matches[i]
					if lastEnd == -1 || m[1] == lastEnd {
						if m[1] == len(s) || m[1] == lastEnd {
							rangeEnd = m[0]
							if !repeat {
								break
							}
						} else {
							break
						}
					} else {
						break
					}
					lastEnd = m[0]
				}
			}

			if rangeEnd < rangeStart {
				rangeEnd = rangeStart
			}
			s = s[rangeStart:rangeEnd]
		}
	}

	return Str{Field0: s}
}

func (r Str) Split(pattern *StrPattern) Array {
	arr := Array{}
	s := r.Field0

	if pattern == nil {
		// Split on whitespace
		parts := strings.Fields(s)
		for _, p := range parts {
			arr.Push(ValueStr{V: Str{Field0: p}})
		}
		return arr
	}

	switch p := (*pattern).(type) {
	case StrPatternStr:
		parts := strings.Split(s, p.V.Field0)
		for _, part := range parts {
			arr.Push(ValueStr{V: Str{Field0: part}})
		}
	case StrPatternRegex:
		if p.V.Field0 != nil {
			parts := p.V.Field0.Split(s, -1)
			for _, part := range parts {
				arr.Push(ValueStr{V: Str{Field0: part}})
			}
		} else {
			arr.Push(ValueStr{V: r})
		}
	}
	return arr
}

func (r Str) Rev() Str {
	clusters := graphemeClusters(r.Field0)
	var b strings.Builder
	b.Grow(len(r.Field0))
	for i := len(clusters) - 1; i >= 0; i-- {
		b.WriteString(clusters[i])
	}
	return Str{Field0: b.String()}
}

func (r Str) Constructor() *NativeFuncData { return &NativeFuncData{} }

func (r Str) Scope() Scope { return Scope{} }

func (r Str) Repr() string {
	return strRepr(r.Field0)
}

func (r *Str) Add(rhs Str) Output {
	result := Str{Field0: r.Field0 + rhs.Field0}
	return Output(result)
}

func (r *Str) AddAssign(rhs Str) {
	r.Field0 = r.Field0 + rhs.Field0
}

func (r Str) Borrow() string {
	return r.Field0
}

// strRepr formats a string with Typst-style escaping for Repr.
func strRepr(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	for _, c := range s {
		switch c {
		case '\x00':
			b.WriteString(`\u{0}`)
		case '\'':
			b.WriteByte('\'')
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteRune(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
