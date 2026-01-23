package visualize

import "fmt"

type Tiling struct {
	Field0 TilingInner
}

func (r Tiling) Construct(engine Engine, span Span, size Spanned, spacing Spanned, relative Smart, body Content) (Tiling, error) {
	// Validate size if custom.
	if custom, ok := size.V.(SmartCustom); ok {
		axes, _ := custom.V.(Axes)
		xLen, _ := axes.X.(Length)
		yLen, _ := axes.Y.(Length)

		// Ensure that sizes are absolute.
		if !xLen.Em.IsZero() || !yLen.Em.IsZero() {
			return Tiling{}, fmt.Errorf("tile size must be absolute")
		}

		// Ensure that sizes are non-zero and finite.
		if xLen.IsZero() || yLen.IsZero() || !xLen.IsFinite() || !yLen.IsFinite() {
			return Tiling{}, fmt.Errorf("tile size must be non-zero and non-infinite")
		}
	}

	// Extract spacing axes.
	spacingAxes, _ := spacing.V.(Axes)
	spacingX, _ := spacingAxes.X.(Length)
	spacingY, _ := spacingAxes.Y.(Length)

	// Ensure that spacing is absolute.
	if !spacingX.Em.IsZero() || !spacingY.Em.IsZero() {
		return Tiling{}, fmt.Errorf("tile spacing must be absolute")
	}

	// Ensure that spacing is finite.
	if !spacingX.IsFinite() || !spacingY.IsFinite() {
		return Tiling{}, fmt.Errorf("tile spacing must be finite")
	}

	// Compute the region size.
	var region Size
	if custom, ok := size.V.(SmartCustom); ok {
		axes, _ := custom.V.(Axes)
		xLen, _ := axes.X.(Length)
		yLen, _ := axes.Y.(Length)
		region = Size{X: xLen.Abs, Y: yLen.Abs}
	} else {
		region = Size{X: AbsInf(), Y: AbsInf()}
	}

	// Layout the tiling.
	world := engine.World
	library := world.Library()
	locator := LocatorRoot()
	styles := StyleChainNew(library.Styles)
	pod := RegionNew(region, Axes{X: false, Y: false})
	frame, err := engine.Routines.LayoutFrame(engine, body, locator, styles, pod)
	if err != nil {
		return Tiling{}, err
	}

	// Set the size of the frame if the size is enforced.
	if custom, ok := size.V.(SmartCustom); ok {
		axes, _ := custom.V.(Axes)
		xLen, _ := axes.X.(Length)
		yLen, _ := axes.Y.(Length)
		frame.SetSize(Size{X: xLen.Abs, Y: yLen.Abs})
	}

	// Check that the frame is non-zero.
	if frame.Width().IsZero() || frame.Height().IsZero() {
		return Tiling{}, fmt.Errorf("tile size must be non-zero")
	}

	return Tiling{
		Field0: TilingInner{
			Size:     frame.Size(),
			Frame:    frame,
			Spacing:  Size{X: spacingX.Abs, Y: spacingY.Abs},
			Relative: relative,
		},
	}, nil
}

func (r Tiling) Constructor() *NativeFuncData { return nil }

func (r Tiling) Scope() Scope { return Scope{} }

func (r *Tiling) WithRelative(relative RelativeTo) Tiling {
	r.Field0.Relative = SmartCustom{V: relative}
	return *r
}

func (r Tiling) Frame() Frame { return r.Field0.Frame }

func (r Tiling) Size() Size { return r.Field0.Size }

func (r Tiling) Spacing() Size { return r.Field0.Spacing }

func (r Tiling) Relative() Smart { return r.Field0.Relative }

func (r Tiling) UnwrapRelative(onText bool) RelativeTo {
	switch r.Field0.Relative.(type) {
	case SmartCustom:
		return r.Field0.Relative.(SmartCustom).V.(RelativeTo)
	default:
		if onText {
			return RelativeToParent
		}
		return RelativeToSelf
	}
}

func (r Tiling) Repr() string {
	out := fmt.Sprintf("tiling((%s, %s)", AbsRepr(r.Field0.Size.X), AbsRepr(r.Field0.Size.Y))

	if r.Field0.Spacing.IsZero() {
		out += ", spacing: ("
		out += AbsRepr(r.Field0.Spacing.X)
		out += ", "
		out += AbsRepr(r.Field0.Spacing.Y)
		out += ")"
	}

	out += ", ..)"
	return out
}
