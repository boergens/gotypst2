package library

type TextElem struct {
	Text string
}

type FontFamily struct {
	Name        string
	CoversField *Covers
}

type Covers int

type FontList struct {
	Field0 []FontFamily
}

type TextSize struct {
	Field0 Length
}

type TopEdge int

type TopEdgeMetric int

type BottomEdge int

type BottomEdgeMetric int

type TextDir struct {
	Field0 Smart
}

type Alternates struct {
	Field0 uint32
}

type StylisticSets struct {
	Field0 uint32
}

type NumberType int

type NumberWidth int

type FontFeatures struct {
	Field0 []interface{}
}

type ItalicToggle struct {
	Field0 bool
}

type WeightDelta struct {
	Field0 int64
}

type Costs struct {
	HyphenationField *Ratio
	RuntField        *Ratio
	WidowField       *Ratio
	OrphanField      *Ratio
}

type PackedText struct{}

func Variant(styles StyleChain) FontVariant { panic("unimplemented") }

func NewFeatures(styles StyleChain) []Feature { panic("unimplemented") }

func Language(styles StyleChain) Language { panic("unimplemented") }

func IsDefaultIgnorable(c rune) bool { panic("unimplemented") }

func (r Costs) Hyphenation() Ratio { panic("unimplemented") }

func (r Costs) Runt() Ratio { panic("unimplemented") }

func (r Costs) Widow() Ratio { panic("unimplemented") }

func (r Costs) Orphan() Ratio { panic("unimplemented") }

func (r Covers) AsRegex() Regex { panic("unimplemented") }

func (r FontFamily) New(string string) FontFamily { panic("unimplemented") }

func (r FontFamily) WithCoverage(string string, covers *Covers) FontFamily { panic("unimplemented") }

func (r FontFamily) AsStr() string { panic("unimplemented") }

func (r FontFamily) Covers() *Regex { panic("unimplemented") }

func (r FontList) New(fonts []FontFamily) StrResult { panic("unimplemented") }

func (r PackedText) PlainText(text string) {}

func (r StylisticSets) IntoArray() Array { panic("unimplemented") }

func (r StylisticSets) Has(ss uint8) bool { panic("unimplemented") }

func (r StylisticSets) Sets() ImplIterator { panic("unimplemented") }

func (r TextElem) New(text string) TextElem { panic("unimplemented") }

func (r TextElem) Packed(text ImplInto) Content { panic("unimplemented") }

func (r TextElem) Repr() string { panic("unimplemented") }
