package model

import (
	"fmt"
	"strings"
)

type Numbering interface{ isNumbering() }

type NumberingPatternVariant struct{ V NumberingPattern }
type NumberingFunc struct{ V Func }

func (NumberingPatternVariant) isNumbering() {}
func (NumberingFunc) isNumbering()           {}

type NumberingPattern struct {
	PiecesField []numberingPiece
	Suffix      string
	Trimmed     bool
}

type numberingPiece struct {
	Prefix string
	Kind   NumberingKind
}

type NumberingKind int

const (
	NumberingKindArabic NumberingKind = iota
	NumberingKindLowerLatin
	NumberingKindUpperLatin
	NumberingKindLowerRoman
	NumberingKindUpperRoman
	NumberingKindLowerGreek
	NumberingKindUpperGreek
	NumberingKindSymbol
	NumberingKindHebrew
	NumberingKindLowerSimplifiedChinese
	NumberingKindUpperSimplifiedChinese
	NumberingKindLowerTraditionalChinese
	NumberingKindUpperTraditionalChinese
	NumberingKindHiraganaAiueo
	NumberingKindHiraganaIroha
	NumberingKindKatakanaAiueo
	NumberingKindKatakanaIroha
	NumberingKindKoreanJamo
	NumberingKindKoreanSyllable
	NumberingKindEasternArabic
	NumberingKindEasternArabicPersian
	NumberingKindDevanagariNumber
	NumberingKindBengaliNumber
	NumberingKindBengaliLetter
	NumberingKindCircledNumber
	NumberingKindDoubleCircledNumber
)

func NewNumbering(engine Engine, context Tracked, numbering Numbering, numbers []uint64) (Value, error) {
	switch v := numbering.(type) {
	case NumberingPatternVariant:
		result := v.V.Apply(numbers)
		return ValueStr{V: result}, nil
	case NumberingFunc:
		args := make([]Value, len(numbers))
		for i, n := range numbers {
			args[i] = ValueInt{V: int64(n)}
		}
		return v.V.Call(engine, context, args)
	default:
		return nil, fmt.Errorf("invalid numbering type")
	}
}

func (r NumberingKind) FromChar(c rune) *NumberingKind {
	var kind NumberingKind
	switch c {
	case '1':
		kind = NumberingKindArabic
	case 'a':
		kind = NumberingKindLowerLatin
	case 'A':
		kind = NumberingKindUpperLatin
	case 'i':
		kind = NumberingKindLowerRoman
	case 'I':
		kind = NumberingKindUpperRoman
	case 'α':
		kind = NumberingKindLowerGreek
	case 'Α':
		kind = NumberingKindUpperGreek
	case '*':
		kind = NumberingKindSymbol
	case 'א':
		kind = NumberingKindHebrew
	case '一':
		kind = NumberingKindLowerSimplifiedChinese
	case '壹':
		kind = NumberingKindUpperSimplifiedChinese
	case 'あ':
		kind = NumberingKindHiraganaAiueo
	case 'い':
		kind = NumberingKindHiraganaIroha
	case 'ア':
		kind = NumberingKindKatakanaAiueo
	case 'イ':
		kind = NumberingKindKatakanaIroha
	case 'ㄱ':
		kind = NumberingKindKoreanJamo
	case '가':
		kind = NumberingKindKoreanSyllable
	case '\u0661':
		kind = NumberingKindEasternArabic
	case '\u06F1':
		kind = NumberingKindEasternArabicPersian
	case '\u0967':
		kind = NumberingKindDevanagariNumber
	case '\u09E7':
		kind = NumberingKindBengaliNumber
	case '\u0995':
		kind = NumberingKindBengaliLetter
	case '①':
		kind = NumberingKindCircledNumber
	case '⓵':
		kind = NumberingKindDoubleCircledNumber
	default:
		return nil
	}
	return &kind
}

func (r NumberingKind) ToChar() rune {
	switch r {
	case NumberingKindArabic:
		return '1'
	case NumberingKindLowerLatin:
		return 'a'
	case NumberingKindUpperLatin:
		return 'A'
	case NumberingKindLowerRoman:
		return 'i'
	case NumberingKindUpperRoman:
		return 'I'
	case NumberingKindLowerGreek:
		return 'α'
	case NumberingKindUpperGreek:
		return 'Α'
	case NumberingKindSymbol:
		return '*'
	case NumberingKindHebrew:
		return 'א'
	case NumberingKindLowerSimplifiedChinese, NumberingKindLowerTraditionalChinese:
		return '一'
	case NumberingKindUpperSimplifiedChinese, NumberingKindUpperTraditionalChinese:
		return '壹'
	case NumberingKindHiraganaAiueo:
		return 'あ'
	case NumberingKindHiraganaIroha:
		return 'い'
	case NumberingKindKatakanaAiueo:
		return 'ア'
	case NumberingKindKatakanaIroha:
		return 'イ'
	case NumberingKindKoreanJamo:
		return 'ㄱ'
	case NumberingKindKoreanSyllable:
		return '가'
	case NumberingKindEasternArabic:
		return '\u0661'
	case NumberingKindEasternArabicPersian:
		return '\u06F1'
	case NumberingKindDevanagariNumber:
		return '\u0967'
	case NumberingKindBengaliNumber:
		return '\u09E7'
	case NumberingKindBengaliLetter:
		return '\u0995'
	case NumberingKindCircledNumber:
		return '①'
	case NumberingKindDoubleCircledNumber:
		return '⓵'
	default:
		return '1'
	}
}

func (r NumberingKind) Apply(n uint64) string {
	switch r {
	case NumberingKindArabic:
		return numeric([]rune{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9'}, n)
	case NumberingKindLowerRoman:
		return additive([]additiveEntry{
			{"m̅", 1000000}, {"d̅", 500000}, {"c̅", 100000}, {"l̅", 50000},
			{"x̅", 10000}, {"v̅", 5000}, {"i̅v̅", 4000},
			{"m", 1000}, {"cm", 900}, {"d", 500}, {"cd", 400},
			{"c", 100}, {"xc", 90}, {"l", 50}, {"xl", 40},
			{"x", 10}, {"ix", 9}, {"v", 5}, {"iv", 4}, {"i", 1}, {"n", 0},
		}, n)
	case NumberingKindUpperRoman:
		return additive([]additiveEntry{
			{"M̅", 1000000}, {"D̅", 500000}, {"C̅", 100000}, {"L̅", 50000},
			{"X̅", 10000}, {"V̅", 5000}, {"I̅V̅", 4000},
			{"M", 1000}, {"CM", 900}, {"D", 500}, {"CD", 400},
			{"C", 100}, {"XC", 90}, {"L", 50}, {"XL", 40},
			{"X", 10}, {"IX", 9}, {"V", 5}, {"IV", 4}, {"I", 1}, {"N", 0},
		}, n)
	case NumberingKindLowerGreek:
		return additive([]additiveEntry{
			{"͵θ", 9000}, {"͵η", 8000}, {"͵ζ", 7000}, {"͵ϛ", 6000},
			{"͵ε", 5000}, {"͵δ", 4000}, {"͵γ", 3000}, {"͵β", 2000}, {"͵α", 1000},
			{"ϡ", 900}, {"ω", 800}, {"ψ", 700}, {"χ", 600}, {"φ", 500},
			{"υ", 400}, {"τ", 300}, {"σ", 200}, {"ρ", 100},
			{"ϟ", 90}, {"π", 80}, {"ο", 70}, {"ξ", 60}, {"ν", 50},
			{"μ", 40}, {"λ", 30}, {"κ", 20}, {"ι", 10},
			{"θ", 9}, {"η", 8}, {"ζ", 7}, {"ϛ", 6}, {"ε", 5},
			{"δ", 4}, {"γ", 3}, {"β", 2}, {"α", 1}, {"𐆊", 0},
		}, n)
	case NumberingKindUpperGreek:
		return additive([]additiveEntry{
			{"͵Θ", 9000}, {"͵Η", 8000}, {"͵Ζ", 7000}, {"͵Ϛ", 6000},
			{"͵Ε", 5000}, {"͵Δ", 4000}, {"͵Γ", 3000}, {"͵Β", 2000}, {"͵Α", 1000},
			{"Ϡ", 900}, {"Ω", 800}, {"Ψ", 700}, {"Χ", 600}, {"Φ", 500},
			{"Υ", 400}, {"Τ", 300}, {"Σ", 200}, {"Ρ", 100},
			{"Ϟ", 90}, {"Π", 80}, {"Ο", 70}, {"Ξ", 60}, {"Ν", 50},
			{"Μ", 40}, {"Λ", 30}, {"Κ", 20}, {"Ι", 10},
			{"Θ", 9}, {"Η", 8}, {"Ζ", 7}, {"Ϛ", 6}, {"Ε", 5},
			{"Δ", 4}, {"Γ", 3}, {"Β", 2}, {"Α", 1}, {"𐆊", 0},
		}, n)
	case NumberingKindHebrew:
		return additive([]additiveEntry{
			{"ת", 400}, {"ש", 300}, {"ר", 200}, {"ק", 100},
			{"צ", 90}, {"פ", 80}, {"ע", 70}, {"ס", 60}, {"נ", 50},
			{"מ", 40}, {"ל", 30}, {"כ", 20},
			{"יט", 19}, {"יח", 18}, {"יז", 17}, {"טז", 16}, {"טו", 15},
			{"י", 10}, {"ט", 9}, {"ח", 8}, {"ז", 7}, {"ו", 6},
			{"ה", 5}, {"ד", 4}, {"ג", 3}, {"ב", 2}, {"א", 1}, {"-", 0},
		}, n)
	case NumberingKindLowerLatin:
		return alphabetic([]rune{
			'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm',
			'n', 'o', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z',
		}, n)
	case NumberingKindUpperLatin:
		return alphabetic([]rune{
			'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M',
			'N', 'O', 'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z',
		}, n)
	case NumberingKindHiraganaAiueo:
		return alphabetic([]rune{
			'あ', 'い', 'う', 'え', 'お', 'か', 'き', 'く', 'け', 'こ',
			'さ', 'し', 'す', 'せ', 'そ', 'た', 'ち', 'つ', 'て', 'と',
			'な', 'に', 'ぬ', 'ね', 'の', 'は', 'ひ', 'ふ', 'へ', 'ほ',
			'ま', 'み', 'む', 'め', 'も', 'や', 'ゆ', 'よ',
			'ら', 'り', 'る', 'れ', 'ろ', 'わ', 'を', 'ん',
		}, n)
	case NumberingKindHiraganaIroha:
		return alphabetic([]rune{
			'い', 'ろ', 'は', 'に', 'ほ', 'へ', 'と', 'ち', 'り', 'ぬ', 'る',
			'を', 'わ', 'か', 'よ', 'た', 'れ', 'そ', 'つ', 'ね', 'な', 'ら',
			'む', 'う', 'ゐ', 'の', 'お', 'く', 'や', 'ま', 'け', 'ふ', 'こ',
			'え', 'て', 'あ', 'さ', 'き', 'ゆ', 'め', 'み', 'し', 'ゑ', 'ひ',
			'も', 'せ', 'す',
		}, n)
	case NumberingKindKatakanaAiueo:
		return alphabetic([]rune{
			'ア', 'イ', 'ウ', 'エ', 'オ', 'カ', 'キ', 'ク', 'ケ', 'コ',
			'サ', 'シ', 'ス', 'セ', 'ソ', 'タ', 'チ', 'ツ', 'テ', 'ト',
			'ナ', 'ニ', 'ヌ', 'ネ', 'ノ', 'ハ', 'ヒ', 'フ', 'ヘ', 'ホ',
			'マ', 'ミ', 'ム', 'メ', 'モ', 'ヤ', 'ユ', 'ヨ',
			'ラ', 'リ', 'ル', 'レ', 'ロ', 'ワ', 'ヲ', 'ン',
		}, n)
	case NumberingKindKatakanaIroha:
		return alphabetic([]rune{
			'イ', 'ロ', 'ハ', 'ニ', 'ホ', 'ヘ', 'ト', 'チ', 'リ', 'ヌ', 'ル',
			'ヲ', 'ワ', 'カ', 'ヨ', 'タ', 'レ', 'ソ', 'ツ', 'ネ', 'ナ', 'ラ',
			'ム', 'ウ', 'ヰ', 'ノ', 'オ', 'ク', 'ヤ', 'マ', 'ケ', 'フ', 'コ',
			'エ', 'テ', 'ア', 'サ', 'キ', 'ユ', 'メ', 'ミ', 'シ', 'ヱ', 'ヒ',
			'モ', 'セ', 'ス',
		}, n)
	case NumberingKindKoreanJamo:
		return alphabetic([]rune{
			'ㄱ', 'ㄴ', 'ㄷ', 'ㄹ', 'ㅁ', 'ㅂ', 'ㅅ', 'ㅇ', 'ㅈ', 'ㅊ', 'ㅋ',
			'ㅌ', 'ㅍ', 'ㅎ',
		}, n)
	case NumberingKindKoreanSyllable:
		return alphabetic([]rune{
			'가', '나', '다', '라', '마', '바', '사', '아', '자', '차', '카',
			'타', '파', '하',
		}, n)
	case NumberingKindBengaliLetter:
		return alphabetic([]rune{
			'ক', 'খ', 'গ', 'ঘ', 'ঙ', 'চ', 'ছ', 'জ', 'ঝ', 'ঞ', 'ট', 'ঠ', 'ড', 'ঢ',
			'ণ', 'ত', 'থ', 'দ', 'ধ', 'ন', 'প', 'ফ', 'ব', 'ভ', 'ম', 'য', 'র', 'ল',
			'শ', 'ষ', 'স', 'হ',
		}, n)
	case NumberingKindCircledNumber:
		return fixed([]rune{
			'⓪', '①', '②', '③', '④', '⑤', '⑥', '⑦', '⑧', '⑨', '⑩', '⑪', '⑫', '⑬',
			'⑭', '⑮', '⑯', '⑰', '⑱', '⑲', '⑳', '㉑', '㉒', '㉓', '㉔', '㉕',
			'㉖', '㉗', '㉘', '㉙', '㉚', '㉛', '㉜', '㉝', '㉞', '㉟', '㊱',
			'㊲', '㊳', '㊴', '㊵', '㊶', '㊷', '㊸', '㊹', '㊺', '㊻', '㊼',
			'㊽', '㊾', '㊿',
		}, n)
	case NumberingKindDoubleCircledNumber:
		return fixed([]rune{'0', '⓵', '⓶', '⓷', '⓸', '⓹', '⓺', '⓻', '⓼', '⓽', '⓾'}, n)
	case NumberingKindLowerSimplifiedChinese, NumberingKindLowerTraditionalChinese:
		return fmt.Sprintf("%d", n) // Chinese numbering requires external library
	case NumberingKindUpperSimplifiedChinese, NumberingKindUpperTraditionalChinese:
		return fmt.Sprintf("%d", n) // Chinese numbering requires external library
	case NumberingKindEasternArabic:
		return numeric([]rune{'٠', '١', '٢', '٣', '٤', '٥', '٦', '٧', '٨', '٩'}, n)
	case NumberingKindEasternArabicPersian:
		return numeric([]rune{'۰', '۱', '۲', '۳', '۴', '۵', '۶', '۷', '۸', '۹'}, n)
	case NumberingKindDevanagariNumber:
		return numeric([]rune{'०', '१', '२', '३', '४', '५', '६', '७', '८', '९'}, n)
	case NumberingKindBengaliNumber:
		return numeric([]rune{'০', '১', '২', '৩', '৪', '৫', '৬', '৭', '৮', '৯'}, n)
	case NumberingKindSymbol:
		return symbolic([]rune{'*', '†', '‡', '§', '¶', '‖'}, n)
	default:
		return fmt.Sprintf("%d", n)
	}
}

func (r NumberingPattern) Apply(numbers []uint64) string {
	var buf strings.Builder
	numIdx := 0

	for i, piece := range r.PiecesField {
		if numIdx >= len(numbers) {
			break
		}
		if i > 0 || !r.Trimmed {
			buf.WriteString(piece.Prefix)
		}
		buf.WriteString(piece.Kind.Apply(numbers[numIdx]))
		numIdx++
	}

	// If there are remaining numbers, repeat the last piece.
	if len(r.PiecesField) > 0 && numIdx < len(numbers) {
		last := r.PiecesField[len(r.PiecesField)-1]
		for numIdx < len(numbers) {
			if last.Prefix == "" {
				buf.WriteString(r.Suffix)
			} else {
				buf.WriteString(last.Prefix)
			}
			buf.WriteString(last.Kind.Apply(numbers[numIdx]))
			numIdx++
		}
	}

	if !r.Trimmed {
		buf.WriteString(r.Suffix)
	}

	return buf.String()
}

func (r NumberingPattern) ApplyKth(k uint, number uint64) string {
	var buf strings.Builder
	if len(r.PiecesField) > 0 {
		buf.WriteString(r.PiecesField[0].Prefix)
	}

	// Find the k-th piece, cycling from the last if k >= len.
	idx := int(k)
	if idx < len(r.PiecesField) {
		buf.WriteString(r.PiecesField[idx].Kind.Apply(number))
	} else if len(r.PiecesField) > 0 {
		last := r.PiecesField[len(r.PiecesField)-1]
		buf.WriteString(last.Kind.Apply(number))
	}

	buf.WriteString(r.Suffix)
	return buf.String()
}

func (r NumberingPattern) Pieces() uint {
	return uint(len(r.PiecesField))
}

func (r NumberingPattern) FromStr(pattern string) (NumberingPattern, error) {
	var pieces []numberingPiece
	handled := 0
	runes := []rune(pattern)

	for i, c := range runes {
		kind := NumberingKind(0).FromChar(c)
		if kind == nil {
			continue
		}
		prefix := string(runes[handled:i])
		pieces = append(pieces, numberingPiece{Prefix: prefix, Kind: *kind})
		handled = i + 1
	}

	suffix := string(runes[handled:])
	if len(pieces) == 0 {
		return NumberingPattern{}, fmt.Errorf("invalid numbering pattern")
	}

	return NumberingPattern{
		PiecesField: pieces,
		Suffix:      suffix,
		Trimmed:     false,
	}, nil
}

// Helper types and functions for numbering.

type additiveEntry struct {
	symbol string
	weight uint64
}

func additive(symbols []additiveEntry, n uint64) string {
	if n == 0 {
		if len(symbols) > 0 && symbols[len(symbols)-1].weight == 0 {
			return symbols[len(symbols)-1].symbol
		}
		return "0"
	}

	var buf strings.Builder
	for _, entry := range symbols {
		if entry.weight == 0 || entry.weight > n {
			continue
		}
		reps := n / entry.weight
		for j := uint64(0); j < reps; j++ {
			buf.WriteString(entry.symbol)
		}
		n -= entry.weight * reps
		if n == 0 {
			return buf.String()
		}
	}
	return buf.String()
}

func alphabetic(symbols []rune, n uint64) string {
	nDigits := uint64(len(symbols))
	if n == 0 {
		return "-"
	}
	var chars []rune
	for n != 0 {
		n--
		chars = append(chars, symbols[n%nDigits])
		n /= nDigits
	}
	// Reverse
	for i, j := 0, len(chars)-1; i < j; i, j = i+1, j-1 {
		chars[i], chars[j] = chars[j], chars[i]
	}
	return string(chars)
}

func fixed(symbols []rune, n uint64) string {
	nDigits := uint64(len(symbols))
	if n < nDigits {
		return string(symbols[n])
	}
	return fmt.Sprintf("%d", n)
}

func numeric(symbols []rune, n uint64) string {
	nDigits := uint64(len(symbols))
	if n == 0 {
		return string(symbols[0])
	}
	var chars []rune
	for n != 0 {
		chars = append(chars, symbols[n%nDigits])
		n /= nDigits
	}
	// Reverse
	for i, j := 0, len(chars)-1; i < j; i, j = i+1, j-1 {
		chars[i], chars[j] = chars[j], chars[i]
	}
	return string(chars)
}

func symbolic(symbols []rune, n uint64) string {
	nDigits := uint64(len(symbols))
	if n == 0 {
		return "-"
	}
	sym := symbols[(n-1)%nDigits]
	reps := (n + nDigits - 1) / nDigits
	return strings.Repeat(string(sym), int(reps))
}
