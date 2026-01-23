package visualize


type RectElem struct {
	Width Settable
	Height Settable
	Fill Settable
	Stroke Settable
	Radius Settable
	Inset Settable
	Outset Settable
	Body Settable
}

type SquareElem struct {
	Width Settable
	Height Settable
	Fill Settable
	Stroke Settable
	Radius Settable
	Inset Settable
	Outset Settable
	Body Settable
}

type EllipseElem struct {
	Width Settable
	Height Settable
	Fill Settable
	Stroke Settable
	Inset Settable
	Outset Settable
	Body Settable
}

type CircleElem struct {
	Width Settable
	Height Settable
	Fill Settable
	Stroke Settable
	Inset Settable
	Outset Settable
	Body Settable
}

type Shape struct {
	Geometry Geometry
	Fill *Paint
	FillRule FillRule
	Stroke *FixedStroke
}

type FillRule int

const (
	FillRuleNonZero FillRule = iota
	FillRuleEvenOdd
)

type Geometry interface { isGeometry() }

type GeometryLine struct { V Point }
type GeometryRect struct { V Size }
type GeometryCurve struct { V Curve }

func (GeometryLine) isGeometry() {}
func (GeometryRect) isGeometry() {}
func (GeometryCurve) isGeometry() {}

func (r CircleElem) New() CircleElem {
	return CircleElem{}
}

func (r *CircleElem) WithWidth(width Smart) CircleElem {
	r.Width.Set(Type{})
	return *r
}

func (r *CircleElem) WithHeight(height Sizing) CircleElem {
	r.Height.Set(Type{})
	return *r
}

func (r *CircleElem) WithFill(fill *Paint) CircleElem {
	r.Fill.Set(Type{})
	return *r
}

func (r *CircleElem) WithStroke(stroke Smart) CircleElem {
	r.Stroke.Set(Type{})
	return *r
}

func (r *CircleElem) WithInset(inset Sides) CircleElem {
	r.Inset.Set(Type{})
	return *r
}

func (r *CircleElem) WithOutset(outset Sides) CircleElem {
	r.Outset.Set(Type{})
	return *r
}

func (r *CircleElem) WithBody(body *Content) CircleElem {
	r.Body.Set(Type{})
	return *r
}

func (r EllipseElem) New() EllipseElem {
	return EllipseElem{}
}

func (r *EllipseElem) WithWidth(width Smart) EllipseElem {
	r.Width.Set(Type{})
	return *r
}

func (r *EllipseElem) WithHeight(height Sizing) EllipseElem {
	r.Height.Set(Type{})
	return *r
}

func (r *EllipseElem) WithFill(fill *Paint) EllipseElem {
	r.Fill.Set(Type{})
	return *r
}

func (r *EllipseElem) WithStroke(stroke Smart) EllipseElem {
	r.Stroke.Set(Type{})
	return *r
}

func (r *EllipseElem) WithInset(inset Sides) EllipseElem {
	r.Inset.Set(Type{})
	return *r
}

func (r *EllipseElem) WithOutset(outset Sides) EllipseElem {
	r.Outset.Set(Type{})
	return *r
}

func (r *EllipseElem) WithBody(body *Content) EllipseElem {
	r.Body.Set(Type{})
	return *r
}

func (r RectElem) New() RectElem {
	return RectElem{}
}

func (r *RectElem) WithWidth(width Smart) RectElem {
	r.Width.Set(Type{})
	return *r
}

func (r *RectElem) WithHeight(height Sizing) RectElem {
	r.Height.Set(Type{})
	return *r
}

func (r *RectElem) WithFill(fill *Paint) RectElem {
	r.Fill.Set(Type{})
	return *r
}

func (r *RectElem) WithStroke(stroke Smart) RectElem {
	r.Stroke.Set(Type{})
	return *r
}

func (r *RectElem) WithRadius(radius Corners) RectElem {
	r.Radius.Set(Type{})
	return *r
}

func (r *RectElem) WithInset(inset Sides) RectElem {
	r.Inset.Set(Type{})
	return *r
}

func (r *RectElem) WithOutset(outset Sides) RectElem {
	r.Outset.Set(Type{})
	return *r
}

func (r *RectElem) WithBody(body *Content) RectElem {
	r.Body.Set(Type{})
	return *r
}

func (r SquareElem) New() SquareElem {
	return SquareElem{}
}

func (r *SquareElem) WithWidth(width Smart) SquareElem {
	r.Width.Set(Type{})
	return *r
}

func (r *SquareElem) WithHeight(height Sizing) SquareElem {
	r.Height.Set(Type{})
	return *r
}

func (r *SquareElem) WithFill(fill *Paint) SquareElem {
	r.Fill.Set(Type{})
	return *r
}

func (r *SquareElem) WithStroke(stroke Smart) SquareElem {
	r.Stroke.Set(Type{})
	return *r
}

func (r *SquareElem) WithRadius(radius Corners) SquareElem {
	r.Radius.Set(Type{})
	return *r
}

func (r *SquareElem) WithInset(inset Sides) SquareElem {
	r.Inset.Set(Type{})
	return *r
}

func (r *SquareElem) WithOutset(outset Sides) SquareElem {
	r.Outset.Set(Type{})
	return *r
}

func (r *SquareElem) WithBody(body *Content) SquareElem {
	r.Body.Set(Type{})
	return *r
}
