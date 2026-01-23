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

func (r FigureCaption) New(body Content) FigureCaption {
	return FigureCaption{Body: body}
}

func (r *FigureCaption) WithPosition(position OuterVAlignment) FigureCaption {
	r.Position = Settable{Value: position, IsSet: true}
	return *r
}

func (r *FigureCaption) WithSeparator(separator Smart) FigureCaption {
	r.Separator = Settable{Value: separator, IsSet: true}
	return *r
}

func (r *FigureCaption) WithKind(kind FigureKind) FigureCaption {
	r.Kind = &kind
	return *r
}

func (r *FigureCaption) WithSupplement(supplement *Content) FigureCaption {
	r.Supplement = supplement
	return *r
}

func (r *FigureCaption) WithNumbering(numbering *Numbering) FigureCaption {
	r.Numbering = numbering
	return *r
}

func (r *FigureCaption) WithCounter(counter *Counter) FigureCaption {
	r.Counter = counter
	return *r
}

func (r *FigureCaption) WithFigureLocation(figureLocation *Location) FigureCaption {
	r.FigureLocation = figureLocation
	return *r
}

func (r FigureElem) New(body Content) FigureElem {
	return FigureElem{Body: body}
}

func (r *FigureElem) WithAlt(alt *string) FigureElem {
	r.Alt = Settable{Value: alt, IsSet: true}
	return *r
}

func (r *FigureElem) WithPlacement(placement *Smart) FigureElem {
	r.Placement = Settable{Value: placement, IsSet: true}
	return *r
}

func (r *FigureElem) WithScope(scope PlacementScope) FigureElem {
	r.ScopeField = Settable{Value: scope, IsSet: true}
	return *r
}

func (r *FigureElem) WithCaption(caption *Packed) FigureElem {
	r.Caption = Settable{Value: caption, IsSet: true}
	return *r
}

func (r *FigureElem) WithKind(kind Smart) FigureElem {
	r.Kind = Settable{Value: kind, IsSet: true}
	return *r
}

func (r *FigureElem) WithSupplement(supplement Smart) FigureElem {
	r.Supplement = Settable{Value: supplement, IsSet: true}
	return *r
}

func (r *FigureElem) WithNumbering(numbering *Numbering) FigureElem {
	r.Numbering = Settable{Value: numbering, IsSet: true}
	return *r
}

func (r *FigureElem) WithGap(gap Length) FigureElem {
	r.Gap = Settable{Value: gap, IsSet: true}
	return *r
}

func (r *FigureElem) WithOutlined(outlined bool) FigureElem {
	r.Outlined = Settable{Value: outlined, IsSet: true}
	return *r
}

func (r *FigureElem) WithCounter(counter *Counter) FigureElem {
	r.Counter = counter
	return *r
}

func (r *FigureElem) WithLocale(locale Locale) FigureElem {
	r.Locale = &locale
	return *r
}

func (r FigureElem) Constructor() *NativeFuncData {
	return nil
}

func (r FigureElem) Scope() Scope {
	return Scope{}
}

func (r FigureElem) ResolveSeparator(styles StyleChain) Content {
	return Content{}
}

func (r *PackedFigure) Synthesize(engine Engine, styles StyleChain) error {
	return nil
}

func (r PackedFigure) ShowSet(p0 StyleChain) Styles {
	return Styles{}
}

func (r PackedFigure) Update() *CounterUpdate {
	return nil
}

func (r PackedFigure) Supplement() Content {
	return Content{}
}

func (r PackedFigure) Counter() Counter {
	return Counter{}
}

func (r PackedFigure) Numbering() *Numbering {
	return nil
}

func (r PackedFigure) Outlined() bool {
	return false
}

func (r PackedFigure) Prefix(numbers Content) Content {
	return numbers
}

func (r PackedFigure) Body() Content {
	return Content{}
}

func (r PackedFigureCaption) Realize(engine Engine, styles StyleChain) (Content, error) {
	return Content{}, nil
}

func (r *PackedFigureCaption) Synthesize(p0 Engine, styles StyleChain) error {
	return nil
}
