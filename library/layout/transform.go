package layout

import "math"

type MoveElem struct {
	Dx   Settable
	Dy   Settable
	Body Content
}

type RotateElem struct {
	Angle  Settable
	Origin Settable
	Reflow Settable
	Body   Content
}

type ScaleElem struct {
	X      Settable
	Y      Settable
	Origin Settable
	Reflow Settable
	Body   Content
}

type ScaleAmount interface{ isScaleAmount() }

type ScaleAmountRatio struct{ V Ratio }
type ScaleAmountLength struct{ V Length }

func (ScaleAmountRatio) isScaleAmount()  {}
func (ScaleAmountLength) isScaleAmount() {}

type SkewElem struct {
	Ax     Settable
	Ay     Settable
	Origin Settable
	Reflow Settable
	Body   Content
}

type Transform struct {
	Sx Ratio
	Ky Ratio
	Kx Ratio
	Sy Ratio
	Tx Abs
	Ty Abs
}

// --- Helper functions for arithmetic on Ratio/Abs within Transform operations ---

func ratioOf(ratio Ratio, a Abs) Abs {
	return Abs{Field0: Scalar{Value: ratio.Field0.Value * a.Field0.Value}}
}

func ratioMul(a, b Ratio) Ratio {
	return Ratio{Field0: Scalar{Value: a.Field0.Value * b.Field0.Value}}
}

func ratioAdd(a, b Ratio) Ratio {
	return Ratio{Field0: Scalar{Value: a.Field0.Value + b.Field0.Value}}
}

func ratioMulF(r Ratio, f float64) Ratio {
	return Ratio{Field0: Scalar{Value: r.Field0.Value * f}}
}

func ratioNeg(r Ratio) Ratio {
	return Ratio{Field0: Scalar{Value: -r.Field0.Value}}
}

func absAdd(a, b Abs) Abs {
	return Abs{Field0: Scalar{Value: a.Field0.Value + b.Field0.Value}}
}

func absNeg(a Abs) Abs {
	return Abs{Field0: Scalar{Value: -a.Field0.Value}}
}

func absMulF(a Abs, f float64) Abs {
	return Abs{Field0: Scalar{Value: a.Field0.Value * f}}
}

func absPt(pt float64) Abs {
	return Abs{}.Pt(pt)
}

func ratioOne() Ratio {
	return Ratio{Field0: Scalar{Value: 1.0}}
}

func ratioZero() Ratio {
	return Ratio{Field0: Scalar{Value: 0.0}}
}

func absZero() Abs {
	return Abs{Field0: Scalar{Value: 0.0}}
}

// --- MoveElem methods ---

func (r MoveElem) New(body Content) MoveElem {
	return MoveElem{Body: body}
}

func (r *MoveElem) WithDx(dx Rel) MoveElem {
	r.Dx = Settable{Value: dx, IsSet: true}
	return *r
}

func (r *MoveElem) WithDy(dy Rel) MoveElem {
	r.Dy = Settable{Value: dy, IsSet: true}
	return *r
}

// --- RotateElem methods ---

func (r RotateElem) New(body Content) RotateElem {
	return RotateElem{Body: body}
}

func (r *RotateElem) WithAngle(angle Angle) RotateElem {
	r.Angle = Settable{Value: angle, IsSet: true}
	return *r
}

func (r *RotateElem) WithOrigin(origin Alignment) RotateElem {
	r.Origin = Settable{Value: origin, IsSet: true}
	return *r
}

func (r *RotateElem) WithReflow(reflow bool) RotateElem {
	r.Reflow = Settable{Value: reflow, IsSet: true}
	return *r
}

// --- ScaleElem methods ---

func (r ScaleElem) New(body Content) ScaleElem {
	return ScaleElem{Body: body}
}

func (r *ScaleElem) WithX(x Smart) ScaleElem {
	r.X = Settable{Value: x, IsSet: true}
	return *r
}

func (r *ScaleElem) WithY(y Smart) ScaleElem {
	r.Y = Settable{Value: y, IsSet: true}
	return *r
}

func (r *ScaleElem) WithOrigin(origin Alignment) ScaleElem {
	r.Origin = Settable{Value: origin, IsSet: true}
	return *r
}

func (r *ScaleElem) WithReflow(reflow bool) ScaleElem {
	r.Reflow = Settable{Value: reflow, IsSet: true}
	return *r
}

// --- SkewElem methods ---

func (r SkewElem) New(body Content) SkewElem {
	return SkewElem{Body: body}
}

func (r *SkewElem) WithAx(ax Angle) SkewElem {
	r.Ax = Settable{Value: ax, IsSet: true}
	return *r
}

func (r *SkewElem) WithAy(ay Angle) SkewElem {
	r.Ay = Settable{Value: ay, IsSet: true}
	return *r
}

func (r *SkewElem) WithOrigin(origin Alignment) SkewElem {
	r.Origin = Settable{Value: origin, IsSet: true}
	return *r
}

func (r *SkewElem) WithReflow(reflow bool) SkewElem {
	r.Reflow = Settable{Value: reflow, IsSet: true}
	return *r
}

// --- Transform methods ---

func (r Transform) Identity() Transform {
	return Transform{
		Sx: ratioOne(),
		Ky: ratioZero(),
		Kx: ratioZero(),
		Sy: ratioOne(),
		Tx: absZero(),
		Ty: absZero(),
	}
}

func (r Transform) Translate(tx Abs, ty Abs) Transform {
	return Transform{
		Sx: ratioOne(),
		Ky: ratioZero(),
		Kx: ratioZero(),
		Sy: ratioOne(),
		Tx: tx,
		Ty: ty,
	}
}

func (r Transform) Scale(sx Ratio, sy Ratio) Transform {
	return Transform{
		Sx: sx,
		Ky: ratioZero(),
		Kx: ratioZero(),
		Sy: sy,
		Tx: absZero(),
		Ty: absZero(),
	}
}

func (r Transform) ScaleAt(sx Ratio, sy Ratio, px Abs, py Abs) Transform {
	return r.Translate(px, py).
		PreConcat(r.Scale(sx, sy)).
		PreConcat(r.Translate(absNeg(px), absNeg(py)))
}

func (r Transform) RotateAt(angle Angle, px Abs, py Abs) Transform {
	return r.Translate(px, py).
		PreConcat(r.Rotate(angle)).
		PreConcat(r.Translate(absNeg(px), absNeg(py)))
}

func (r Transform) Rotate(angle Angle) Transform {
	cos := Ratio{Field0: Scalar{Value: angle.Cos()}}
	sin := Ratio{Field0: Scalar{Value: angle.Sin()}}
	return Transform{
		Sx: cos,
		Ky: sin,
		Kx: ratioNeg(sin),
		Sy: cos,
		Tx: absZero(),
		Ty: absZero(),
	}
}

func (r Transform) Skew(ax Angle, ay Angle) Transform {
	return Transform{
		Sx: ratioOne(),
		Ky: Ratio{Field0: Scalar{Value: ay.Tan()}},
		Kx: Ratio{Field0: Scalar{Value: ax.Tan()}},
		Sy: ratioOne(),
		Tx: absZero(),
		Ty: absZero(),
	}
}

func (r Transform) IsIdentity() bool {
	return r == r.Identity()
}

func (r Transform) IsOnlyScale() bool {
	return r.Ky.Field0.Value == 0 &&
		r.Kx.Field0.Value == 0 &&
		r.Tx.Field0.Value == 0 &&
		r.Ty.Field0.Value == 0
}

func (r Transform) IsOnlyTranslate() bool {
	return r.Sx.Field0.Value == 1.0 &&
		r.Sy.Field0.Value == 1.0 &&
		r.Ky.Field0.Value == 0 &&
		r.Kx.Field0.Value == 0
}

func (r Transform) PreConcat(prev Transform) Transform {
	return Transform{
		Sx: ratioAdd(ratioMul(r.Sx, prev.Sx), ratioMul(r.Kx, prev.Ky)),
		Ky: ratioAdd(ratioMul(r.Ky, prev.Sx), ratioMul(r.Sy, prev.Ky)),
		Kx: ratioAdd(ratioMul(r.Sx, prev.Kx), ratioMul(r.Kx, prev.Sy)),
		Sy: ratioAdd(ratioMul(r.Ky, prev.Kx), ratioMul(r.Sy, prev.Sy)),
		Tx: absAdd(absAdd(ratioOf(r.Sx, prev.Tx), ratioOf(r.Kx, prev.Ty)), r.Tx),
		Ty: absAdd(absAdd(ratioOf(r.Ky, prev.Tx), ratioOf(r.Sy, prev.Ty)), r.Ty),
	}
}

func (r Transform) PostConcat(next Transform) Transform {
	return next.PreConcat(r)
}

func (r Transform) Invert() *Transform {
	// Allow the trivial case to be inlined.
	if r.IsIdentity() {
		return &r
	}

	// Fast path for scale-translate-only transforms.
	if r.Kx.Field0.Value == 0 && r.Ky.Field0.Value == 0 {
		if r.Sx.Field0.Value == 0 || r.Sy.Field0.Value == 0 {
			result := r.Translate(absNeg(r.Tx), absNeg(r.Ty))
			return &result
		}

		invX := 1.0 / r.Sx.Field0.Value
		invY := 1.0 / r.Sy.Field0.Value
		result := Transform{
			Sx: Ratio{Field0: Scalar{Value: invX}},
			Ky: ratioZero(),
			Kx: ratioZero(),
			Sy: Ratio{Field0: Scalar{Value: invY}},
			Tx: absMulF(absNeg(r.Tx), invX),
			Ty: absMulF(absNeg(r.Ty), invY),
		}
		return &result
	}

	det := r.Sx.Field0.Value*r.Sy.Field0.Value - r.Kx.Field0.Value*r.Ky.Field0.Value
	if math.Abs(det) < 1e-12 {
		return nil
	}

	invDet := 1.0 / det
	txPt := r.Tx.ToPt()
	tyPt := r.Ty.ToPt()
	result := Transform{
		Sx: ratioMulF(r.Sy, invDet),
		Ky: ratioMulF(ratioNeg(r.Ky), invDet),
		Kx: ratioMulF(ratioNeg(r.Kx), invDet),
		Sy: ratioMulF(r.Sx, invDet),
		Tx: absPt((r.Kx.Field0.Value*tyPt - r.Sy.Field0.Value*txPt) * invDet),
		Ty: absPt((r.Ky.Field0.Value*txPt - r.Sx.Field0.Value*tyPt) * invDet),
	}
	return &result
}
