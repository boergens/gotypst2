package model


type Numbering interface { isNumbering() }

type NumberingPattern struct { V NumberingPattern }
type NumberingFunc struct { V Func }

func (NumberingPattern) isNumbering() {}
func (NumberingFunc) isNumbering() {}

type NumberingPattern struct {
	PiecesField []interface{}
	Suffix string
	Trimmed bool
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

func NewNumbering(engine Engine, context Tracked, numbering Numbering, numbers []uint64) (Value, error) { panic("unimplemented") }

func (r NumberingKind) FromChar(c rune) *NumberingKind { panic("unimplemented") }

func (r NumberingKind) ToChar() rune { panic("unimplemented") }

func (r NumberingKind) Apply(n uint64) string { panic("unimplemented") }

func (r NumberingPattern) Apply(numbers []uint64) string { panic("unimplemented") }

func (r NumberingPattern) ApplyKth(k uint, number uint64) string { panic("unimplemented") }

func (r NumberingPattern) Pieces() uint { panic("unimplemented") }

func (r NumberingPattern) FromStr(pattern string) (NumberingPattern, error) { panic("unimplemented") }
