package visualize

type PolygonElem struct {
	Fill     Settable
	FillRule Settable
	Stroke   Settable
	Vertices []Axes
}

func (r PolygonElem) New(vertices []Axes) PolygonElem { panic("unimplemented") }

func (r PolygonElem) WithFill(fill *Paint) PolygonElem { panic("unimplemented") }

func (r PolygonElem) WithFillRule(fillRule FillRule) PolygonElem { panic("unimplemented") }

func (r PolygonElem) WithStroke(stroke Smart) PolygonElem { panic("unimplemented") }

func (r PolygonElem) Regular(span Span, fill *Paint, stroke *Smart, size Length, vertices uint64) Content {
	panic("unimplemented")
}

func (r PolygonElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r PolygonElem) Scope() Scope { panic("unimplemented") }
