package visualize

import "math"

type CurveElem struct {
	Fill       Settable
	FillRule   Settable
	Stroke     Settable
	Components []CurveComponent
}

type CurveComponent interface{ isCurveComponent() }

type CurveComponentMove struct{ V Packed }
type CurveComponentLine struct{ V Packed }
type CurveComponentQuad struct{ V Packed }
type CurveComponentCubic struct{ V Packed }
type CurveComponentClose struct{ V Packed }

func (CurveComponentMove) isCurveComponent()  {}
func (CurveComponentLine) isCurveComponent()  {}
func (CurveComponentQuad) isCurveComponent()  {}
func (CurveComponentCubic) isCurveComponent() {}
func (CurveComponentClose) isCurveComponent() {}

type CurveMove struct {
	Start    Axes
	Relative Settable
}

type CurveLine struct {
	End      Axes
	Relative Settable
}

type CurveQuad struct {
	Control  Smart
	End      Axes
	Relative Settable
}

type CurveCubic struct {
	ControlStart *Smart
	ControlEnd   *Axes
	End          Axes
	Relative     Settable
}

type CurveClose struct {
	Mode Settable
}

type CloseMode int

const (
	CloseModeSmooth CloseMode = iota
	CloseModeStraight
)

type Curve struct {
	Field0 []CurveItem
}

type CurveItem interface{ isCurveItem() }

type CurveItemMove struct{ V Point }
type CurveItemLine struct{ V Point }
type CurveItemCubic struct {
	V0 Point
	V1 Point
	V2 Point
}
type CurveItemClose struct{}

func (CurveItemMove) isCurveItem()  {}
func (CurveItemLine) isCurveItem()  {}
func (CurveItemCubic) isCurveItem() {}
func (CurveItemClose) isCurveItem() {}

func (r Curve) New() Curve {
	return Curve{Field0: nil}
}

func (r Curve) Rect(size Size) Curve {
	z := Abs{}
	c := Curve{Field0: nil}
	c.Move(Point{X: z, Y: z})
	c.Line(Point{X: size.X, Y: z})
	c.Line(Point{X: size.X, Y: size.Y})
	c.Line(Point{X: z, Y: size.Y})
	c.Close()
	return c
}

func (r Curve) Ellipse(size Size) Curve {
	z := Abs{}
	rx := absDiv(size.X, 2.0)
	ry := absDiv(size.Y, 2.0)
	m := 0.551784
	mx := absMul(rx, m)
	my := absMul(ry, m)

	point := func(x, y Abs) Point {
		return Point{X: absAdd(x, rx), Y: absAdd(y, ry)}
	}

	c := Curve{Field0: nil}
	c.Move(point(absNeg(rx), z))
	c.Cubic(point(absNeg(rx), absNeg(my)), point(absNeg(mx), absNeg(ry)), point(z, absNeg(ry)))
	c.Cubic(point(mx, absNeg(ry)), point(rx, absNeg(my)), point(rx, z))
	c.Cubic(point(rx, my), point(mx, ry), point(z, ry))
	c.Cubic(point(absNeg(mx), ry), point(absNeg(rx), my), point(absNeg(rx), z))
	return c
}

func (r *Curve) Move(p Point) {
	r.Field0 = append(r.Field0, CurveItemMove{V: p})
}

func (r *Curve) Line(p Point) {
	r.Field0 = append(r.Field0, CurveItemLine{V: p})
}

func (r *Curve) Cubic(p1 Point, p2 Point, p3 Point) {
	r.Field0 = append(r.Field0, CurveItemCubic{V0: p1, V1: p2, V2: p3})
}

func (r *Curve) Close() {
	r.Field0 = append(r.Field0, CurveItemClose{})
}

func (r Curve) IsEmpty() bool {
	return len(r.Field0) == 0
}

func (r *Curve) Translate(offset Point) {
	if offset.X.IsZero() && offset.Y.IsZero() {
		return
	}
	for i, item := range r.Field0 {
		switch v := item.(type) {
		case CurveItemMove:
			v.V = pointAdd(v.V, offset)
			r.Field0[i] = v
		case CurveItemLine:
			v.V = pointAdd(v.V, offset)
			r.Field0[i] = v
		case CurveItemCubic:
			v.V0 = pointAdd(v.V0, offset)
			v.V1 = pointAdd(v.V1, offset)
			v.V2 = pointAdd(v.V2, offset)
			r.Field0[i] = v
		case CurveItemClose:
			// nothing
		}
	}
}

func (r Curve) Bbox() Rect {
	minX := math.Inf(1)
	minY := math.Inf(1)
	maxX := math.Inf(-1)
	maxY := math.Inf(-1)

	cursor := Point{}
	for _, item := range r.Field0 {
		switch v := item.(type) {
		case CurveItemMove:
			cursor = v.V
		case CurveItemLine:
			cx := absToRaw(cursor.X)
			cy := absToRaw(cursor.Y)
			tx := absToRaw(v.V.X)
			ty := absToRaw(v.V.Y)
			minX = math.Min(minX, math.Min(cx, tx))
			minY = math.Min(minY, math.Min(cy, ty))
			maxX = math.Max(maxX, math.Max(cx, tx))
			maxY = math.Max(maxY, math.Max(cy, ty))
			cursor = v.V
		case CurveItemCubic:
			// Compute bounding box of cubic bezier using parametric extrema
			cx := absToRaw(cursor.X)
			cy := absToRaw(cursor.Y)
			c0x := absToRaw(v.V0.X)
			c0y := absToRaw(v.V0.Y)
			c1x := absToRaw(v.V1.X)
			c1y := absToRaw(v.V1.Y)
			ex := absToRaw(v.V2.X)
			ey := absToRaw(v.V2.Y)

			bMinX, bMaxX := cubicExtrema(cx, c0x, c1x, ex)
			bMinY, bMaxY := cubicExtrema(cy, c0y, c1y, ey)
			minX = math.Min(minX, bMinX)
			minY = math.Min(minY, bMinY)
			maxX = math.Max(maxX, bMaxX)
			maxY = math.Max(maxY, bMaxY)
			cursor = v.V2
		case CurveItemClose:
			// nothing
		}
	}

	if math.IsInf(minX, 1) {
		return Rect{}
	}
	return Rect{
		X0: absFromRaw(minX),
		Y0: absFromRaw(minY),
		X1: absFromRaw(maxX),
		Y1: absFromRaw(maxY),
	}
}

func (r Curve) BboxSize() Size {
	bbox := r.Bbox()
	return Size{
		X: absSub(bbox.X1, bbox.X0),
		Y: absSub(bbox.Y1, bbox.Y0),
	}
}

func (r Curve) Contains(fillRule FillRule, needle Point) bool {
	// Compute winding number using ray casting
	nx := absToRaw(needle.X)
	ny := absToRaw(needle.Y)
	winding := 0

	cursor := Point{}
	start := Point{}
	for _, item := range r.Field0 {
		switch v := item.(type) {
		case CurveItemMove:
			cursor = v.V
			start = v.V
		case CurveItemLine:
			winding += lineWinding(cursor, v.V, nx, ny)
			cursor = v.V
		case CurveItemCubic:
			winding += cubicWinding(cursor, v.V0, v.V1, v.V2, nx, ny)
			cursor = v.V2
		case CurveItemClose:
			winding += lineWinding(cursor, start, nx, ny)
			cursor = start
		}
	}

	switch fillRule {
	case FillRuleNonZero:
		return winding != 0
	case FillRuleEvenOdd:
		return winding%2 != 0
	default:
		return winding != 0
	}
}

func (r Curve) StrokeContains(stroke FixedStroke, needle Point) bool {
	// Check if needle is within stroke.Thickness/2 of any segment
	nx := absToRaw(needle.X)
	ny := absToRaw(needle.Y)
	halfWidth := absToRaw(stroke.Thickness) / 2.0

	cursor := Point{}
	start := Point{}
	for _, item := range r.Field0 {
		switch v := item.(type) {
		case CurveItemMove:
			cursor = v.V
			start = v.V
		case CurveItemLine:
			if lineDistance(cursor, v.V, nx, ny) <= halfWidth {
				return true
			}
			cursor = v.V
		case CurveItemCubic:
			if cubicDistance(cursor, v.V0, v.V1, v.V2, nx, ny) <= halfWidth {
				return true
			}
			cursor = v.V2
		case CurveItemClose:
			if lineDistance(cursor, start, nx, ny) <= halfWidth {
				return true
			}
			cursor = start
		}
	}
	return false
}

func (r CurveClose) New() CurveClose {
	return CurveClose{}
}

func (r *CurveClose) WithMode(mode CloseMode) CurveClose {
	r.Mode = Settable{Value: mode, IsSet: true}
	return *r
}

func (r CurveCubic) New(controlStart *Smart, controlEnd *Axes, end Axes) CurveCubic {
	return CurveCubic{ControlStart: controlStart, ControlEnd: controlEnd, End: end}
}

func (r *CurveCubic) WithRelative(relative bool) CurveCubic {
	r.Relative = Settable{Value: relative, IsSet: true}
	return *r
}

func (r CurveElem) New(components []CurveComponent) CurveElem {
	return CurveElem{Components: components}
}

func (r *CurveElem) WithFill(fill *Paint) CurveElem {
	r.Fill = Settable{Value: fill, IsSet: true}
	return *r
}

func (r *CurveElem) WithFillRule(fillRule FillRule) CurveElem {
	r.FillRule = Settable{Value: fillRule, IsSet: true}
	return *r
}

func (r *CurveElem) WithStroke(stroke Smart) CurveElem {
	r.Stroke = Settable{Value: stroke, IsSet: true}
	return *r
}

func (r CurveElem) Constructor() *NativeFuncData {
	return nil
}

func (r CurveElem) Scope() Scope {
	return Scope{}
}

func (r CurveLine) New(end Axes) CurveLine {
	return CurveLine{End: end}
}

func (r *CurveLine) WithRelative(relative bool) CurveLine {
	r.Relative = Settable{Value: relative, IsSet: true}
	return *r
}

func (r CurveMove) New(start Axes) CurveMove {
	return CurveMove{Start: start}
}

func (r *CurveMove) WithRelative(relative bool) CurveMove {
	r.Relative = Settable{Value: relative, IsSet: true}
	return *r
}

func (r CurveQuad) New(control Smart, end Axes) CurveQuad {
	return CurveQuad{Control: control, End: end}
}

func (r *CurveQuad) WithRelative(relative bool) CurveQuad {
	r.Relative = Settable{Value: relative, IsSet: true}
	return *r
}

// Helper functions for Abs arithmetic
func absAdd(a, b Abs) Abs {
	return absFromRaw(absToRaw(a) + absToRaw(b))
}

func absSub(a, b Abs) Abs {
	return absFromRaw(absToRaw(a) - absToRaw(b))
}

func absMul(a Abs, f float64) Abs {
	return absFromRaw(absToRaw(a) * f)
}

func absDiv(a Abs, f float64) Abs {
	return absFromRaw(absToRaw(a) / f)
}

func absNeg(a Abs) Abs {
	return absFromRaw(-absToRaw(a))
}

func absToRaw(a Abs) float64 {
	return a.Field0.Value
}

func absFromRaw(v float64) Abs {
	return Abs{Field0: Scalar{Value: v}}
}

func pointAdd(a, b Point) Point {
	return Point{X: absAdd(a.X, b.X), Y: absAdd(a.Y, b.Y)}
}

// cubicExtrema finds the min and max of a cubic bezier curve along one axis.
func cubicExtrema(p0, p1, p2, p3 float64) (float64, float64) {
	mn := math.Min(p0, p3)
	mx := math.Max(p0, p3)

	// Coefficients of the derivative: 3at^2 + 2bt + c
	a := -p0 + 3*p1 - 3*p2 + p3
	b := 2*p0 - 4*p1 + 2*p2
	c := -p0 + p1

	disc := b*b - 4*a*c
	if math.Abs(a) < 1e-12 {
		// Linear or constant derivative
		if math.Abs(b) > 1e-12 {
			t := -c / b
			if t > 0 && t < 1 {
				v := cubicEval(p0, p1, p2, p3, t)
				mn = math.Min(mn, v)
				mx = math.Max(mx, v)
			}
		}
		return mn, mx
	}

	if disc >= 0 {
		sqrtDisc := math.Sqrt(disc)
		t1 := (-b + sqrtDisc) / (2 * a)
		t2 := (-b - sqrtDisc) / (2 * a)
		if t1 > 0 && t1 < 1 {
			v := cubicEval(p0, p1, p2, p3, t1)
			mn = math.Min(mn, v)
			mx = math.Max(mx, v)
		}
		if t2 > 0 && t2 < 1 {
			v := cubicEval(p0, p1, p2, p3, t2)
			mn = math.Min(mn, v)
			mx = math.Max(mx, v)
		}
	}
	return mn, mx
}

func cubicEval(p0, p1, p2, p3, t float64) float64 {
	mt := 1 - t
	return mt*mt*mt*p0 + 3*mt*mt*t*p1 + 3*mt*t*t*p2 + t*t*t*p3
}

// lineWinding computes the winding contribution of a line segment.
func lineWinding(from, to Point, nx, ny float64) int {
	fy := absToRaw(from.Y)
	ty := absToRaw(to.Y)
	fx := absToRaw(from.X)
	tx := absToRaw(to.X)

	if fy <= ny && ty > ny {
		// Upward crossing
		cross := (tx-fx)*(ny-fy) - (nx-fx)*(ty-fy)
		if cross > 0 {
			return 1
		}
	} else if fy > ny && ty <= ny {
		// Downward crossing
		cross := (tx-fx)*(ny-fy) - (nx-fx)*(ty-fy)
		if cross < 0 {
			return -1
		}
	}
	return 0
}

// cubicWinding approximates the winding contribution of a cubic bezier by subdivision.
func cubicWinding(from, c0, c1, to Point, nx, ny float64) int {
	// Subdivide into line segments for winding calculation
	const steps = 16
	winding := 0
	prev := from
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		pt := cubicPoint(from, c0, c1, to, t)
		winding += lineWinding(prev, pt, nx, ny)
		prev = pt
	}
	return winding
}

func cubicPoint(p0, p1, p2, p3 Point, t float64) Point {
	mt := 1 - t
	x := mt*mt*mt*absToRaw(p0.X) + 3*mt*mt*t*absToRaw(p1.X) + 3*mt*t*t*absToRaw(p2.X) + t*t*t*absToRaw(p3.X)
	y := mt*mt*mt*absToRaw(p0.Y) + 3*mt*mt*t*absToRaw(p1.Y) + 3*mt*t*t*absToRaw(p2.Y) + t*t*t*absToRaw(p3.Y)
	return Point{X: absFromRaw(x), Y: absFromRaw(y)}
}

// lineDistance computes the minimum distance from point (nx,ny) to the line segment from-to.
func lineDistance(from, to Point, nx, ny float64) float64 {
	fx := absToRaw(from.X)
	fy := absToRaw(from.Y)
	tx := absToRaw(to.X)
	ty := absToRaw(to.Y)

	dx := tx - fx
	dy := ty - fy
	lenSq := dx*dx + dy*dy
	if lenSq < 1e-12 {
		return math.Hypot(nx-fx, ny-fy)
	}

	t := ((nx-fx)*dx + (ny-fy)*dy) / lenSq
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}

	px := fx + t*dx
	py := fy + t*dy
	return math.Hypot(nx-px, ny-py)
}

// cubicDistance approximates the minimum distance from point (nx,ny) to a cubic bezier.
func cubicDistance(from, c0, c1, to Point, nx, ny float64) float64 {
	const steps = 16
	minDist := math.Inf(1)
	prev := from
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		pt := cubicPoint(from, c0, c1, to, t)
		d := lineDistance(prev, pt, nx, ny)
		if d < minDist {
			minDist = d
		}
		prev = pt
	}
	return minDist
}
