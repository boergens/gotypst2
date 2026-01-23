package ir


type MathItem interface { isMathItem() }

type MathItemComponent struct { V MathComponent }
type MathItemSpacing struct {
	V0 Abs
	V1 bool
}
type MathItemSpace struct{}
type MathItemLinebreak struct{}
type MathItemAlign struct{}
type MathItemTag struct { V Tag }

func (MathItemComponent) isMathItem() {}
func (MathItemSpacing) isMathItem() {}
func (MathItemSpace) isMathItem() {}
func (MathItemLinebreak) isMathItem() {}
func (MathItemAlign) isMathItem() {}
func (MathItemTag) isMathItem() {}

type MathComponent struct {
	Kind MathKind
	Props MathProperties
	Styles StyleChain
}

type MathKind interface { isMathKind() }

type MathKindGroup struct { V GroupItem }
type MathKindRadical struct { V BumpBox }
type MathKindFenced struct { V BumpBox }
type MathKindFraction struct { V BumpBox }
type MathKindSkewedFraction struct { V BumpBox }
type MathKindTable struct { V BumpBox }
type MathKindScripts struct { V BumpBox }
type MathKindAccent struct { V BumpBox }
type MathKindCancel struct { V BumpBox }
type MathKindLine struct { V BumpBox }
type MathKindPrimes struct { V BumpBox }
type MathKindText struct { V TextItem }
type MathKindGlyph struct { V BumpBox }
type MathKindBox struct { V BoxItem }
type MathKindExternal struct { V ExternalItem }

func (MathKindGroup) isMathKind() {}
func (MathKindRadical) isMathKind() {}
func (MathKindFenced) isMathKind() {}
func (MathKindFraction) isMathKind() {}
func (MathKindSkewedFraction) isMathKind() {}
func (MathKindTable) isMathKind() {}
func (MathKindScripts) isMathKind() {}
func (MathKindAccent) isMathKind() {}
func (MathKindCancel) isMathKind() {}
func (MathKindLine) isMathKind() {}
func (MathKindPrimes) isMathKind() {}
func (MathKindText) isMathKind() {}
func (MathKindGlyph) isMathKind() {}
func (MathKindBox) isMathKind() {}
func (MathKindExternal) isMathKind() {}

type MathProperties struct {
	Limits Limits
	Class MathClass
	Size MathSize
	Ignorant bool
	Spaced bool
	Lspace *Em
	Rspace *Em
	Span Span
}

type GroupItem struct {
	Items BumpBox
}

type RadicalItem struct {
	Radicand MathItem
	Index *MathItem
	Sqrt MathItem
}

type FencedItem struct {
	Open *MathItem
	Close *MathItem
	Body MathItem
	Balanced bool
}

type FractionItem struct {
	Numerator MathItem
	Denominator MathItem
	Line bool
	Padding Em
}

type SkewedFractionItem struct {
	Numerator MathItem
	Denominator MathItem
	Slash MathItem
}

type TableItem struct {
	Cells BumpBox
	Gap Axes
	Augment *Augment
	Align FixedAlignment
	Alternator LeftRightAlternator
}

type ScriptsItem struct {
	Base MathItem
	Top *MathItem
	Bottom *MathItem
	TopLeft *MathItem
	BottomLeft *MathItem
	TopRight *MathItem
	BottomRight *MathItem
}

type AccentItem struct {
	Base MathItem
	Accent MathItem
	Position Position
	ExactFrameWidth bool
}

type CancelItem struct {
	Base MathItem
	Length Rel
	Stroke FixedStroke
	Cross bool
	InvertFirstLine bool
	Angle Smart
}

type LineItem struct {
	Base MathItem
	Position Position
}

type PrimesItem struct {
	Prime MathItem
	Count uint
}

type TextItem struct {
	Text interface{}
}

type GlyphItem struct {
	Text string
	Stretch Stretch
	MidStretched *bool
	Flac bool
}

type BoxItem struct {
	Elem interface{}
}

type ExternalItem struct {
	Content interface{}
}

type Stretch struct {
	Field0 Axes
}

type StretchInfo struct {
	Target Rel
	Buffer *Rel
	ShortFall Em
	RelativeTo *Abs
	FontSize *Abs
}

type Position int

const (
	PositionAbove Position = iota
	PositionBelow
)

func (r MathProperties) Default(styles StyleChain) MathProperties {
	return MathProperties{
		Limits:   LimitsNever,
		Class:    MathClassNormal,
		Size:     EquationElemSize(styles),
		Ignorant: false,
		Spaced:   false,
		Lspace:   nil,
		Rspace:   nil,
		Span:     SpanDetached(),
	}
}

func (r *Stretch) Resolve(axis Axis) *StretchInfo {
	info := r.Field0.Get(axis)
	if info == nil {
		return nil
	}
	si := info.(*StretchInfo)
	if si.Buffer != nil {
		if si.RelativeTo != nil {
			si.Target = *si.Buffer
		} else {
			si.Target = RelMul(si.Target, *si.Buffer)
		}
	}
	return si
}

func (r *StretchInfo) MulAssign(rhs StretchInfo) {
	if r.Buffer != nil {
		r.Target = RelMul(r.Target, *r.Buffer)
	}
	target := rhs.Target
	r.Buffer = &target
	r.ShortFall = rhs.ShortFall
}
