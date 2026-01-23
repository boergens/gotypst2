package visualize

import "math"

type PolygonElem struct {
	Fill     Settable
	FillRule Settable
	Stroke   Settable
	Vertices []Axes
}

func (r PolygonElem) New(vertices []Axes) PolygonElem {
	return PolygonElem{Vertices: vertices}
}

func (r *PolygonElem) WithFill(fill *Paint) PolygonElem {
	r.Fill.Set(fill)
	return *r
}

func (r *PolygonElem) WithFillRule(fillRule FillRule) PolygonElem {
	r.FillRule.Set(fillRule)
	return *r
}

func (r *PolygonElem) WithStroke(stroke Smart) PolygonElem {
	r.Stroke.Set(stroke)
	return *r
}

func (r PolygonElem) Regular(span Span, fill *Paint, stroke *Smart, size Length, vertices uint64) Content {
	radius := polygonLengthDivF(size, 2.0)

	angle := func(i float64) Angle {
		offset := Angle{}.Rad(math.Pi * (1.0/2.0 - 1.0/float64(vertices)))
		rotation := Angle{}.FromRatio(Ratio{}.New(i / float64(vertices)))
		return offset.Add(rotation)
	}

	// Find minimum offsets (horizontal and vertical).
	horizontalOffset := radius
	verticalOffset := radius
	for v := uint64(0); v <= vertices; v++ {
		a := angle(float64(v))
		vx := polygonLengthAdd(polygonLengthMulF(radius, a.Cos()), radius)
		vy := polygonLengthAdd(polygonLengthMulF(radius, a.Sin()), radius)
		if polygonLengthLess(vx, horizontalOffset) {
			horizontalOffset = vx
		}
		if polygonLengthLess(vy, verticalOffset) {
			verticalOffset = vy
		}
	}

	// Build vertex list.
	verts := make([]Axes, 0, vertices+1)
	for v := uint64(0); v <= vertices; v++ {
		a := angle(float64(v))
		x := polygonLengthSub(polygonLengthAdd(polygonLengthMulF(radius, a.Cos()), radius), horizontalOffset)
		y := polygonLengthSub(polygonLengthAdd(polygonLengthMulF(radius, a.Sin()), radius), verticalOffset)
		verts = append(verts, Axes{X: polygonRelFromLength(x), Y: polygonRelFromLength(y)})
	}

	elem := PolygonElem{}.New(verts)
	if fill != nil {
		elem.Fill.Set(*fill)
	}
	if stroke != nil {
		elem.Stroke.Set(*stroke)
	}
	c := Content{}.New(elem)
	return c.Spanned(span)
}

func (r PolygonElem) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r PolygonElem) Scope() Scope {
	return Scope{}
}

// polygonLengthMulF multiplies a Length by a float64 scalar.
func polygonLengthMulF(l Length, f float64) Length {
	return Length{
		Abs: Abs{Field0: Scalar{Value: l.Abs.Field0.Value * f}},
		Em:  Em{Field0: Scalar{Value: l.Em.Field0.Value * f}},
	}
}

// polygonLengthDivF divides a Length by a float64 scalar.
func polygonLengthDivF(l Length, f float64) Length {
	return Length{
		Abs: Abs{Field0: Scalar{Value: l.Abs.Field0.Value / f}},
		Em:  Em{Field0: Scalar{Value: l.Em.Field0.Value / f}},
	}
}

// polygonLengthAdd adds two Length values.
func polygonLengthAdd(a, b Length) Length {
	return Length{
		Abs: Abs{Field0: Scalar{Value: a.Abs.Field0.Value + b.Abs.Field0.Value}},
		Em:  Em{Field0: Scalar{Value: a.Em.Field0.Value + b.Em.Field0.Value}},
	}
}

// polygonLengthSub subtracts b from a.
func polygonLengthSub(a, b Length) Length {
	return Length{
		Abs: Abs{Field0: Scalar{Value: a.Abs.Field0.Value - b.Abs.Field0.Value}},
		Em:  Em{Field0: Scalar{Value: a.Em.Field0.Value - b.Em.Field0.Value}},
	}
}

// polygonLengthLess returns whether a is less than b.
func polygonLengthLess(a, b Length) bool {
	if a.Abs.Field0.Value != b.Abs.Field0.Value {
		return a.Abs.Field0.Value < b.Abs.Field0.Value
	}
	return a.Em.Field0.Value < b.Em.Field0.Value
}

// polygonRelFromLength creates a Rel from a Length (absolute component only).
func polygonRelFromLength(l Length) Rel {
	return Rel{Abs: l}
}
