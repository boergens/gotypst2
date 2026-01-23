package layout


type MoveElem struct {
	Dx Settable
	Dy Settable
	Body Content
}

type RotateElem struct {
	Angle Settable
	Origin Settable
	Reflow Settable
	Body Content
}

type ScaleElem struct {
	X Settable
	Y Settable
	Origin Settable
	Reflow Settable
	Body Content
}

type ScaleAmount interface { isScaleAmount() }

type ScaleAmountRatio struct { V Ratio }
type ScaleAmountLength struct { V Length }

func (ScaleAmountRatio) isScaleAmount() {}
func (ScaleAmountLength) isScaleAmount() {}

type SkewElem struct {
	Ax Settable
	Ay Settable
	Origin Settable
	Reflow Settable
	Body Content
}

type Transform struct {
	Sx Ratio
	Ky Ratio
	Kx Ratio
	Sy Ratio
	Tx Abs
	Ty Abs
}

func (r MoveElem) New(body Content) MoveElem { panic("unimplemented") }

func (r *MoveElem) WithDx(dx Rel) MoveElem { panic("unimplemented") }

func (r *MoveElem) WithDy(dy Rel) MoveElem { panic("unimplemented") }

func (r RotateElem) New(body Content) RotateElem { panic("unimplemented") }

func (r *RotateElem) WithAngle(angle Angle) RotateElem { panic("unimplemented") }

func (r *RotateElem) WithOrigin(origin Alignment) RotateElem { panic("unimplemented") }

func (r *RotateElem) WithReflow(reflow bool) RotateElem { panic("unimplemented") }

func (r ScaleElem) New(body Content) ScaleElem { panic("unimplemented") }

func (r *ScaleElem) WithX(x Smart) ScaleElem { panic("unimplemented") }

func (r *ScaleElem) WithY(y Smart) ScaleElem { panic("unimplemented") }

func (r *ScaleElem) WithOrigin(origin Alignment) ScaleElem { panic("unimplemented") }

func (r *ScaleElem) WithReflow(reflow bool) ScaleElem { panic("unimplemented") }

func (r SkewElem) New(body Content) SkewElem { panic("unimplemented") }

func (r *SkewElem) WithAx(ax Angle) SkewElem { panic("unimplemented") }

func (r *SkewElem) WithAy(ay Angle) SkewElem { panic("unimplemented") }

func (r *SkewElem) WithOrigin(origin Alignment) SkewElem { panic("unimplemented") }

func (r *SkewElem) WithReflow(reflow bool) SkewElem { panic("unimplemented") }

func (r Transform) Identity() Transform { panic("unimplemented") }

func (r Transform) Translate(tx Abs, ty Abs) Transform { panic("unimplemented") }

func (r Transform) Scale(sx Ratio, sy Ratio) Transform { panic("unimplemented") }

func (r Transform) ScaleAt(sx Ratio, sy Ratio, px Abs, py Abs) Transform { panic("unimplemented") }

func (r Transform) RotateAt(angle Angle, px Abs, py Abs) Transform { panic("unimplemented") }

func (r Transform) Rotate(angle Angle) Transform { panic("unimplemented") }

func (r Transform) Skew(ax Angle, ay Angle) Transform { panic("unimplemented") }

func (r Transform) IsIdentity() bool { panic("unimplemented") }

func (r Transform) IsOnlyScale() bool { panic("unimplemented") }

func (r Transform) IsOnlyTranslate() bool { panic("unimplemented") }

func (r Transform) PreConcat(prev Transform) Transform { panic("unimplemented") }

func (r Transform) PostConcat(next Transform) Transform { panic("unimplemented") }

func (r Transform) Invert() *Transform { panic("unimplemented") }
