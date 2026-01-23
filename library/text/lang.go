package text

import (
	"fmt"
	"strings"
)

// translations maps language codes to their translation file contents.
// In the full implementation, these would be populated from embedded translation files.
var translations = map[string]string{}

type Locale struct {
	Lang   Lang
	Region *Region
}

type Lang struct {
	Field0 [3]uint8
	Field1 uint8
}

type Region struct {
	Field0 [2]uint8
}

type WritingScript struct {
	Field0 [4]uint8
	Field1 uint8
}

type LocalName interface {
	LocalName(lang Lang, region *Region) string
	LocalNameIn(styles StyleChain) string
}

func LocalizedStr(lang Lang, region *Region, key string) string {
	bundle := parseLanguageBundle(lang, region)
	if str, ok := bundle[key]; ok {
		return str
	}
	bundle = parseLanguageBundle(lang, nil)
	if str, ok := bundle[key]; ok {
		return str
	}
	englishLang := Lang{Field0: [3]uint8{'e', 'n', ' '}, Field1: 2}
	bundle = parseLanguageBundle(englishLang, nil)
	if str, ok := bundle[key]; ok {
		return str
	}
	return ""
}

func (r Lang) AsStr() string {
	return string(r.Field0[:r.Field1])
}

func (r Lang) Dir() Dir {
	switch r.AsStr() {
	case "ar", "dv", "fa", "he", "ks", "pa", "ps", "sd", "ug", "ur", "yi":
		return DirRTL
	default:
		return DirLTR
	}
}

func (r Lang) FromStr(iso string) (Lang, error) {
	l := len(iso)
	if (l == 2 || l == 3) && isASCII(iso) {
		var bytes [3]uint8
		copy(bytes[:], []byte(iso))
		for i := 0; i < l; i++ {
			if bytes[i] >= 'A' && bytes[i] <= 'Z' {
				bytes[i] += 'a' - 'A'
			}
		}
		for i := l; i < 3; i++ {
			bytes[i] = ' '
		}
		return Lang{Field0: bytes, Field1: uint8(l)}, nil
	}
	return Lang{}, fmt.Errorf("expected two or three letter language code (ISO 639-1/2/3)")
}

func (r Locale) New(lang Lang, region *Region) Locale {
	return Locale{Lang: lang, Region: region}
}

func (r Locale) GetIn(styles StyleChain) Locale {
	// In Rust: Locale::new(styles.get(TextElem::lang), styles.get(TextElem::region))
	// TextElem properties will be available once that type is implemented.
	return Locale{}
}

func (r Locale) Rfc3066() string {
	buf := r.Lang.AsStr()
	if r.Region != nil {
		buf += "-" + r.Region.AsStr()
	}
	return buf
}

func (r Region) AsStr() string {
	return string(r.Field0[:])
}

func (r Region) FromStr(iso string) (Region, error) {
	if len(iso) == 2 && isASCII(iso) {
		var bytes [2]uint8
		copy(bytes[:], []byte(iso))
		for i := range bytes {
			if bytes[i] >= 'a' && bytes[i] <= 'z' {
				bytes[i] -= 'a' - 'A'
			}
		}
		return Region{Field0: bytes}, nil
	}
	return Region{}, fmt.Errorf("expected two letter region code (ISO 3166-1 alpha-2)")
}

func (r WritingScript) AsStr() string {
	return string(r.Field0[:r.Field1])
}

func (r WritingScript) AsBytes() [4]uint8 {
	return r.Field0
}

func (r WritingScript) FromStr(iso string) (WritingScript, error) {
	l := len(iso)
	if (l == 3 || l == 4) && isASCII(iso) {
		var bytes [4]uint8
		copy(bytes[:], []byte(iso))
		for i := 0; i < l; i++ {
			if bytes[i] >= 'A' && bytes[i] <= 'Z' {
				bytes[i] += 'a' - 'A'
			}
		}
		for i := l; i < 4; i++ {
			bytes[i] = ' '
		}
		return WritingScript{Field0: bytes, Field1: uint8(l)}, nil
	}
	return WritingScript{}, fmt.Errorf("expected three or four letter script code (ISO 15924 or 'math')")
}

// isASCII checks if a string contains only ASCII characters.
func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > 127 {
			return false
		}
	}
	return true
}

// langStr converts a language and optional region to a lookup key string.
func langStr(lang Lang, region *Region) string {
	s := lang.AsStr()
	if region != nil {
		s += "-" + region.AsStr()
	}
	return s
}

// parseLanguageBundle parses the translation file for a given language and region.
func parseLanguageBundle(lang Lang, region *Region) map[string]string {
	key := langStr(lang, region)
	content, ok := translations[key]
	if !ok {
		return map[string]string{}
	}
	bundle := map[string]string{}
	lines := strings.Split(strings.TrimSpace(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		k, v := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		if v == "" {
			continue
		}
		bundle[k] = v
	}
	return bundle
}
