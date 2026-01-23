package ir

type MathItem int

type MathComponent struct {
	Kind   MathKind
	Props  MathProperties
	Styles StyleChain
}

type MathKind int

type MathProperties struct {
	Limits   Limits
	Class    MathClass
	Size     MathSize
	Ignorant bool
	Spaced   bool
	Lspace   *Em
	Rspace   *Em
	Span     Span
}

type GroupItem struct {
	Items BumpBox
}

type RadicalItem struct {
	Radicand MathItem
	Index    *MathItem
	Sqrt     MathItem
}

type FencedItem struct {
	Open     *MathItem
	Close    *MathItem
	Body     MathItem
	Balanced bool
}

type FractionItem struct {
	Numerator   MathItem
	Denominator MathItem
	Line        bool
	Padding     Em
}

type SkewedFractionItem struct {
	Numerator   MathItem
	Denominator MathItem
	Slash       MathItem
}

type TableItem struct {
	Cells      BumpBox
	Gap        Axes
	Augment    *Augment
	Align      FixedAlignment
	Alternator LeftRightAlternator
}

type ScriptsItem struct {
	Base        MathItem
	Top         *MathItem
	Bottom      *MathItem
	TopLeft     *MathItem
	BottomLeft  *MathItem
	TopRight    *MathItem
	BottomRight *MathItem
}

type AccentItem struct {
	Base            MathItem
	Accent          MathItem
	Position        Position
	ExactFrameWidth bool
}

type CancelItem struct {
	Base            MathItem
	Length          Rel
	Stroke          FixedStroke
	Cross           bool
	InvertFirstLine bool
	Angle           Smart
}

type LineItem struct {
	Base     MathItem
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
	Text         string
	Stretch      Stretch
	MidStretched *bool
	Flac         bool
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
	Target     Rel
	Buffer     *Rel
	ShortFall  Em
	RelativeTo *Abs
	FontSize   *Abs
}

type Position int

func (r MathItem) Span() Span { panic("unimplemented") }

func (r MathItem) Styles() *StyleChain { panic("unimplemented") }

func (r MathItem) MidStretched() *bool { panic("unimplemented") }

func (r MathItem) IsMultiline() bool { panic("unimplemented") }

func (r MathItem) AsSlice() []MathItem { panic("unimplemented") }

func (r MathItem) SetStretchRelativeTo(relativeTo Abs, axis Axis) {}

func (r MathItem) SetStretchFontSize(fontSize Abs, axis Axis) {}

func (r MathItem) SetFlac() {}

func (r MathProperties) Default(styles StyleChain) MathProperties { panic("unimplemented") }

func (r Stretch) Resolve(axis Axis) *StretchInfo { panic("unimplemented") }

func (r StretchInfo) MulAssign(rhs StretchInfo) {}
