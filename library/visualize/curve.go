package visualize


type CurveElem struct {
	Fill Settable
	FillRule Settable
	Stroke Settable
	Components []CurveComponent
}

type CurveComponent interface { isCurveComponent() }

type CurveComponentMove struct { V Packed }
type CurveComponentLine struct { V Packed }
type CurveComponentQuad struct { V Packed }
type CurveComponentCubic struct { V Packed }
type CurveComponentClose struct { V Packed }

func (CurveComponentMove) isCurveComponent() {}
func (CurveComponentLine) isCurveComponent() {}
func (CurveComponentQuad) isCurveComponent() {}
func (CurveComponentCubic) isCurveComponent() {}
func (CurveComponentClose) isCurveComponent() {}

type CurveMove struct {
	Start Axes
	Relative Settable
}

type CurveLine struct {
	End Axes
	Relative Settable
}

type CurveQuad struct {
	Control Smart
	End Axes
	Relative Settable
}

type CurveCubic struct {
	ControlStart *Smart
	ControlEnd *Axes
	End Axes
	Relative Settable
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

type CurveItem interface { isCurveItem() }

type CurveItemMove struct { V Point }
type CurveItemLine struct { V Point }
type CurveItemCubic struct {
	V0 Point
	V1 Point
	V2 Point
}
type CurveItemClose struct{}

func (CurveItemMove) isCurveItem() {}
func (CurveItemLine) isCurveItem() {}
func (CurveItemCubic) isCurveItem() {}
func (CurveItemClose) isCurveItem() {}

func (r Curve) New() Curve { panic("unimplemented") }

func (r Curve) Rect(size Size) Curve { panic("unimplemented") }

func (r Curve) Ellipse(size Size) Curve { panic("unimplemented") }

func (r *Curve) Move(p Point) {}

func (r *Curve) Line(p Point) {}

func (r *Curve) Cubic(p1 Point, p2 Point, p3 Point) {}

func (r *Curve) Close() {}

func (r Curve) IsEmpty() bool { panic("unimplemented") }

func (r *Curve) Translate(offset Point) {}

func (r Curve) Bbox() Rect { panic("unimplemented") }

func (r Curve) BboxSize() Size { panic("unimplemented") }

func (r Curve) Contains(fillRule FillRule, needle Point) bool { panic("unimplemented") }

func (r Curve) StrokeContains(stroke FixedStroke, needle Point) bool { panic("unimplemented") }

func (r CurveClose) New() CurveClose { panic("unimplemented") }

func (r *CurveClose) WithMode(mode CloseMode) CurveClose { panic("unimplemented") }

func (r CurveCubic) New(controlStart *Smart, controlEnd *Axes, end Axes) CurveCubic { panic("unimplemented") }

func (r *CurveCubic) WithRelative(relative bool) CurveCubic { panic("unimplemented") }

func (r CurveElem) New(components []CurveComponent) CurveElem { panic("unimplemented") }

func (r *CurveElem) WithFill(fill *Paint) CurveElem { panic("unimplemented") }

func (r *CurveElem) WithFillRule(fillRule FillRule) CurveElem { panic("unimplemented") }

func (r *CurveElem) WithStroke(stroke Smart) CurveElem { panic("unimplemented") }

func (r CurveElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r CurveElem) Scope() Scope { panic("unimplemented") }

func (r CurveLine) New(end Axes) CurveLine { panic("unimplemented") }

func (r *CurveLine) WithRelative(relative bool) CurveLine { panic("unimplemented") }

func (r CurveMove) New(start Axes) CurveMove { panic("unimplemented") }

func (r *CurveMove) WithRelative(relative bool) CurveMove { panic("unimplemented") }

func (r CurveQuad) New(control Smart, end Axes) CurveQuad { panic("unimplemented") }

func (r *CurveQuad) WithRelative(relative bool) CurveQuad { panic("unimplemented") }
