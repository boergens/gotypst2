package visualize

type Paint interface{ isPaint() }

type PaintSolid struct{ V Color }
type PaintGradient struct{ V Gradient }
type PaintTiling struct{ V Tiling }

func (PaintSolid) isPaint()    {}
func (PaintGradient) isPaint() {}
func (PaintTiling) isPaint()   {}

// PaintUnwrapSolid unwraps a solid color used for text rendering.
// Panics if the paint is not solid.
func PaintUnwrapSolid(p Paint) Color {
	switch v := p.(type) {
	case PaintSolid:
		return v.V
	default:
		panic("expected solid color")
	}
}

// PaintRelative gets the relative coordinate system for this paint.
func PaintRelative(p Paint) Smart {
	switch v := p.(type) {
	case PaintSolid:
		return Smart(0)
	case PaintGradient:
		switch g := v.V.(type) {
		case GradientLinear:
			return g.V.Relative
		case GradientRadial:
			return g.V.Relative
		case GradientConic:
			return g.V.Relative
		}
		return Smart(0)
	case PaintTiling:
		return v.V.Relative()
	default:
		return Smart(0)
	}
}

// PaintAsDecoration turns this paint into a paint for a text decoration.
// If this paint is a gradient or tiling, its relative will be set to Parent.
func PaintAsDecoration(p Paint) Paint {
	switch v := p.(type) {
	case PaintSolid:
		return PaintSolid{V: v.V}
	case PaintGradient:
		switch g := v.V.(type) {
		case GradientLinear:
			ng := g.V
			ng.Relative = Smart(RelativeToParent)
			return PaintGradient{V: GradientLinear{V: ng}}
		case GradientRadial:
			ng := g.V
			ng.Relative = Smart(RelativeToParent)
			return PaintGradient{V: GradientRadial{V: ng}}
		case GradientConic:
			ng := g.V
			ng.Relative = Smart(RelativeToParent)
			return PaintGradient{V: GradientConic{V: ng}}
		}
		return p
	case PaintTiling:
		t := v.V
		nt := t.WithRelative(RelativeToParent)
		return PaintTiling{V: nt}
	default:
		return p
	}
}
