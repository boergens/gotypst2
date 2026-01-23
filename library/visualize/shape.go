package visualize

type RectElem struct {
	Width  Settable
	Height Settable
	Fill   Settable
	Stroke Settable
	Radius Settable
	Inset  Settable
	Outset Settable
	Body   Settable
}

type SquareElem struct {
	Width  Settable
	Height Settable
	Fill   Settable
	Stroke Settable
	Radius Settable
	Inset  Settable
	Outset Settable
	Body   Settable
}

type EllipseElem struct {
	Width  Settable
	Height Settable
	Fill   Settable
	Stroke Settable
	Inset  Settable
	Outset Settable
	Body   Settable
}

type CircleElem struct {
	Width  Settable
	Height Settable
	Fill   Settable
	Stroke Settable
	Inset  Settable
	Outset Settable
	Body   Settable
}

type Shape struct {
	Geometry Geometry
	Fill     *Paint
	FillRule FillRule
	Stroke   *FixedStroke
}

type FillRule int

type Geometry int

func (r CircleElem) New() CircleElem { panic("unimplemented") }

func (r CircleElem) WithWidth(width Smart) CircleElem { panic("unimplemented") }

func (r CircleElem) WithHeight(height Sizing) CircleElem { panic("unimplemented") }

func (r CircleElem) WithFill(fill *Paint) CircleElem { panic("unimplemented") }

func (r CircleElem) WithStroke(stroke Smart) CircleElem { panic("unimplemented") }

func (r CircleElem) WithInset(inset Sides) CircleElem { panic("unimplemented") }

func (r CircleElem) WithOutset(outset Sides) CircleElem { panic("unimplemented") }

func (r CircleElem) WithBody(body *Content) CircleElem { panic("unimplemented") }

func (r EllipseElem) New() EllipseElem { panic("unimplemented") }

func (r EllipseElem) WithWidth(width Smart) EllipseElem { panic("unimplemented") }

func (r EllipseElem) WithHeight(height Sizing) EllipseElem { panic("unimplemented") }

func (r EllipseElem) WithFill(fill *Paint) EllipseElem { panic("unimplemented") }

func (r EllipseElem) WithStroke(stroke Smart) EllipseElem { panic("unimplemented") }

func (r EllipseElem) WithInset(inset Sides) EllipseElem { panic("unimplemented") }

func (r EllipseElem) WithOutset(outset Sides) EllipseElem { panic("unimplemented") }

func (r EllipseElem) WithBody(body *Content) EllipseElem { panic("unimplemented") }

func (r Geometry) Filled(fill ImplInto) Shape { panic("unimplemented") }

func (r Geometry) Stroked(stroke FixedStroke) Shape { panic("unimplemented") }

func (r Geometry) FilledAndStroked(fill ImplInto, stroke FixedStroke) Shape { panic("unimplemented") }

func (r Geometry) Bbox() Rect { panic("unimplemented") }

func (r Geometry) BboxSize() Size { panic("unimplemented") }

func (r RectElem) New() RectElem { panic("unimplemented") }

func (r RectElem) WithWidth(width Smart) RectElem { panic("unimplemented") }

func (r RectElem) WithHeight(height Sizing) RectElem { panic("unimplemented") }

func (r RectElem) WithFill(fill *Paint) RectElem { panic("unimplemented") }

func (r RectElem) WithStroke(stroke Smart) RectElem { panic("unimplemented") }

func (r RectElem) WithRadius(radius Corners) RectElem { panic("unimplemented") }

func (r RectElem) WithInset(inset Sides) RectElem { panic("unimplemented") }

func (r RectElem) WithOutset(outset Sides) RectElem { panic("unimplemented") }

func (r RectElem) WithBody(body *Content) RectElem { panic("unimplemented") }

func (r SquareElem) New() SquareElem { panic("unimplemented") }

func (r SquareElem) WithWidth(width Smart) SquareElem { panic("unimplemented") }

func (r SquareElem) WithHeight(height Sizing) SquareElem { panic("unimplemented") }

func (r SquareElem) WithFill(fill *Paint) SquareElem { panic("unimplemented") }

func (r SquareElem) WithStroke(stroke Smart) SquareElem { panic("unimplemented") }

func (r SquareElem) WithRadius(radius Corners) SquareElem { panic("unimplemented") }

func (r SquareElem) WithInset(inset Sides) SquareElem { panic("unimplemented") }

func (r SquareElem) WithOutset(outset Sides) SquareElem { panic("unimplemented") }

func (r SquareElem) WithBody(body *Content) SquareElem { panic("unimplemented") }
