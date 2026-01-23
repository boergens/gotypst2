package library


type TextElem struct {
	Text string
}

type FontFamily struct {
	Name string
	CoversField *Covers
}

type Covers interface { isCovers() }

type CoversLatinInCjk struct{}
type CoversRegex struct { V Regex }

func (CoversLatinInCjk) isCovers() {}
func (CoversRegex) isCovers() {}

type FontList struct {
	Field0 []FontFamily
}

type TextSize struct {
	Field0 Length
}

type TopEdge interface { isTopEdge() }

type TopEdgeMetric struct { V TopEdgeMetric }
type TopEdgeLength struct { V Length }

func (TopEdgeMetric) isTopEdge() {}
func (TopEdgeLength) isTopEdge() {}

type TopEdgeMetric int

const (
	TopEdgeMetricAscender TopEdgeMetric = iota
	TopEdgeMetricCapHeight
	TopEdgeMetricXHeight
	TopEdgeMetricBaseline
	TopEdgeMetricBounds
)

type BottomEdge interface { isBottomEdge() }

type BottomEdgeMetric struct { V BottomEdgeMetric }
type BottomEdgeLength struct { V Length }

func (BottomEdgeMetric) isBottomEdge() {}
func (BottomEdgeLength) isBottomEdge() {}

type BottomEdgeMetric int

const (
	BottomEdgeMetricBaseline BottomEdgeMetric = iota
	BottomEdgeMetricDescender
	BottomEdgeMetricBounds
)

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

const (
	NumberTypeLining NumberType = iota
	NumberTypeOldStyle
)

type NumberWidth int

const (
	NumberWidthProportional NumberWidth = iota
	NumberWidthTabular
)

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
	RuntField *Ratio
	WidowField *Ratio
	OrphanField *Ratio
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

func (r FontFamily) New(string string) FontFamily { panic("unimplemented") }

func (r FontFamily) WithCoverage(string string, covers *Covers) FontFamily { panic("unimplemented") }

func (r FontFamily) AsStr() string { panic("unimplemented") }

func (r FontFamily) Covers() *Regex { panic("unimplemented") }

func (r FontList) New(fonts []FontFamily) (FontList, error) { panic("unimplemented") }

func (r PackedText) PlainText(text string) {}

func (r StylisticSets) IntoArray() Array { panic("unimplemented") }

func (r StylisticSets) Has(ss uint8) bool { panic("unimplemented") }

func (r StylisticSets) Sets() ImplIterator { panic("unimplemented") }

func (r TextElem) New(text string) TextElem { panic("unimplemented") }

func (r TextElem) Packed(text ImplInto) Content { panic("unimplemented") }

func (r TextElem) Repr() string { panic("unimplemented") }
