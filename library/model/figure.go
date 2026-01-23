package model


type FigureElem struct {
	Body Content
	Alt Settable
	Placement Settable
	ScopeField Settable
	Caption Settable
	Kind Settable
	Supplement Settable
	Numbering Settable
	Gap Settable
	Outlined Settable
	Counter *Counter
	Locale *Locale
}

type FigureCaption struct {
	Position Settable
	Separator Settable
	Body Content
	Kind *FigureKind
	Supplement *Content
	Numbering *Numbering
	Counter *Counter
	FigureLocation *Location
}

type FigureKind interface { isFigureKind() }

type FigureKindElem struct { V Element }
type FigureKindName struct { V string }

func (FigureKindElem) isFigureKind() {}
func (FigureKindName) isFigureKind() {}

type Figurable interface{}

type PackedFigure struct{}

type PackedFigureCaption struct{}

func (r FigureCaption) New(body Content) FigureCaption { panic("unimplemented") }

func (r *FigureCaption) WithPosition(position OuterVAlignment) FigureCaption { panic("unimplemented") }

func (r *FigureCaption) WithSeparator(separator Smart) FigureCaption { panic("unimplemented") }

func (r *FigureCaption) WithKind(kind FigureKind) FigureCaption { panic("unimplemented") }

func (r *FigureCaption) WithSupplement(supplement *Content) FigureCaption { panic("unimplemented") }

func (r *FigureCaption) WithNumbering(numbering *Numbering) FigureCaption { panic("unimplemented") }

func (r *FigureCaption) WithCounter(counter *Counter) FigureCaption { panic("unimplemented") }

func (r *FigureCaption) WithFigureLocation(figureLocation *Location) FigureCaption { panic("unimplemented") }

func (r FigureElem) New(body Content) FigureElem { panic("unimplemented") }

func (r *FigureElem) WithAlt(alt *string) FigureElem { panic("unimplemented") }

func (r *FigureElem) WithPlacement(placement *Smart) FigureElem { panic("unimplemented") }

func (r *FigureElem) WithScope(scope PlacementScope) FigureElem { panic("unimplemented") }

func (r *FigureElem) WithCaption(caption *Packed) FigureElem { panic("unimplemented") }

func (r *FigureElem) WithKind(kind Smart) FigureElem { panic("unimplemented") }

func (r *FigureElem) WithSupplement(supplement Smart) FigureElem { panic("unimplemented") }

func (r *FigureElem) WithNumbering(numbering *Numbering) FigureElem { panic("unimplemented") }

func (r *FigureElem) WithGap(gap Length) FigureElem { panic("unimplemented") }

func (r *FigureElem) WithOutlined(outlined bool) FigureElem { panic("unimplemented") }

func (r *FigureElem) WithCounter(counter *Counter) FigureElem { panic("unimplemented") }

func (r *FigureElem) WithLocale(locale Locale) FigureElem { panic("unimplemented") }

func (r FigureElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r FigureElem) Scope() Scope { panic("unimplemented") }

func (r FigureElem) ResolveSeparator(styles StyleChain) Content { panic("unimplemented") }

func (r *PackedFigure) Synthesize(engine Engine, styles StyleChain) error { panic("unimplemented") }

func (r PackedFigure) ShowSet(p0 StyleChain) Styles { panic("unimplemented") }

func (r PackedFigure) Update() *CounterUpdate { panic("unimplemented") }

func (r PackedFigure) Supplement() Content { panic("unimplemented") }

func (r PackedFigure) Counter() Counter { panic("unimplemented") }

func (r PackedFigure) Numbering() *Numbering { panic("unimplemented") }

func (r PackedFigure) Outlined() bool { panic("unimplemented") }

func (r PackedFigure) Prefix(numbers Content) Content { panic("unimplemented") }

func (r PackedFigure) Body() Content { panic("unimplemented") }

func (r PackedFigureCaption) Realize(engine Engine, styles StyleChain) (Content, error) { panic("unimplemented") }

func (r *PackedFigureCaption) Synthesize(p0 Engine, styles StyleChain) error { panic("unimplemented") }
