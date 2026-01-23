package visualize

// reprAble is a local interface for types that can produce a repr string.
type reprAble interface {
	Repr() string
}

type Stroke struct {
	Paint      Smart
	Thickness  Smart
	Cap        Smart
	Join       Smart
	Dash       Smart
	MiterLimit Smart
}

type LineCap int

const (
	LineCapButt LineCap = iota
	LineCapRound
	LineCapSquare
)

type LineJoin int

const (
	LineJoinMiter LineJoin = iota
	LineJoinRound
	LineJoinBevel
)

type DashPattern struct {
	Array []DT
	Phase interface{}
}

type DashLength int

type FixedStroke struct {
	Paint      Paint
	Thickness  Abs
	Cap        LineCap
	Join       LineJoin
	Dash       *DashPattern
	MiterLimit Ratio
}

type StrokeAbs struct{}

func (r DashPattern) Repr() string {
	result := "(array: ("
	for i, elem := range r.Array {
		if i != 0 {
			result += ", "
		}
		result += elem.(reprAble).Repr()
	}
	result += "), phase: "
	result += r.Phase.(reprAble).Repr()
	result += ")"
	return result
}

func (r FixedStroke) FromPair(paint ImplInto, thickness Abs) FixedStroke {
	return FixedStroke{
		Paint:      paint.(Paint),
		Thickness:  thickness,
		Cap:        LineCapButt,
		Join:       LineJoinMiter,
		Dash:       nil,
		MiterLimit: RatioNew(4.0),
	}
}

func (r LineCap) Repr() string {
	switch r {
	case LineCapButt:
		return "\"butt\""
	case LineCapRound:
		return "\"round\""
	case LineCapSquare:
		return "\"square\""
	default:
		return "\"butt\""
	}
}

func (r LineJoin) Repr() string {
	switch r {
	case LineJoinMiter:
		return "\"miter\""
	case LineJoinRound:
		return "\"round\""
	case LineJoinBevel:
		return "\"bevel\""
	default:
		return "\"miter\""
	}
}

func (r Stroke) FromPair(paint ImplInto, thickness Length) Stroke {
	return Stroke{
		Paint:      SmartCustom{V: paint},
		Thickness:  SmartCustom{V: thickness},
		Cap:        SmartAuto{},
		Join:       SmartAuto{},
		Dash:       SmartAuto{},
		MiterLimit: SmartAuto{},
	}
}

func (r Stroke) Construct(args Args) (Stroke, error) {
	// Try to eat a stroke directly from positional args
	stroke, err := args.Eat()
	if err != nil {
		return Stroke{}, err
	}
	if stroke != nil {
		return stroke.(Stroke), nil
	}

	// Helper to take a named Smart argument
	take := func(name string) (Smart, error) {
		val, err := args.Named(name)
		if err != nil {
			return nil, err
		}
		if val == nil {
			return SmartAuto{}, nil
		}
		return val.(Smart), nil
	}

	paint, err := take("paint")
	if err != nil {
		return Stroke{}, err
	}
	thickness, err := take("thickness")
	if err != nil {
		return Stroke{}, err
	}
	cap, err := take("cap")
	if err != nil {
		return Stroke{}, err
	}
	join, err := take("join")
	if err != nil {
		return Stroke{}, err
	}
	dash, err := take("dash")
	if err != nil {
		return Stroke{}, err
	}
	miterLimitRaw, err := take("miter-limit")
	if err != nil {
		return Stroke{}, err
	}

	// Map miter-limit from f64 to Ratio if it's a custom value
	var miterLimit Smart
	switch v := miterLimitRaw.(type) {
	case SmartCustom:
		miterLimit = SmartCustom{V: RatioNew(v.V.(float64))}
	default:
		miterLimit = miterLimitRaw
	}

	return Stroke{
		Paint:      paint,
		Thickness:  thickness,
		Cap:        cap,
		Join:       join,
		Dash:       dash,
		MiterLimit: miterLimit,
	}, nil
}

func (r Stroke) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r Stroke) Scope() Scope {
	return Scope{}
}

func (r Stroke) Map(f interface{}) Stroke {
	return Stroke{
		Paint:      r.Paint,
		Thickness:  smartMap(r.Thickness, f),
		Cap:        r.Cap,
		Join:       r.Join,
		Dash:       smartMapDash(r.Dash, f),
		MiterLimit: r.MiterLimit,
	}
}

// smartMap applies a mapping function to the custom value inside a Smart, if present.
func smartMap(s Smart, f interface{}) Smart {
	switch v := s.(type) {
	case SmartCustom:
		fn := f.(func(interface{}) interface{})
		return SmartCustom{V: fn(v.V)}
	default:
		return s
	}
}

// smartMapDash maps the lengths inside a Smart-wrapped dash pattern.
func smartMapDash(s Smart, f interface{}) Smart {
	switch v := s.(type) {
	case SmartCustom:
		if v.V == nil {
			return SmartCustom{V: nil}
		}
		dp, ok := v.V.(*DashPattern)
		if !ok || dp == nil {
			return SmartCustom{V: nil}
		}
		fn := f.(func(interface{}) interface{})
		newArray := make([]DT, len(dp.Array))
		for i, elem := range dp.Array {
			switch dl := elem.(type) {
			case DashLengthLength:
				newArray[i] = DashLengthLength{V: fn(dl.V)}
			case DashLengthLineWidth:
				newArray[i] = dl
			default:
				newArray[i] = elem
			}
		}
		return SmartCustom{V: &DashPattern{
			Array: newArray,
			Phase: fn(dp.Phase),
		}}
	default:
		return s
	}
}

func (r Stroke) Repr() string {
	// Check if cap, join, dash, and miter_limit are all auto
	_, capAuto := r.Cap.(SmartAuto)
	_, joinAuto := r.Join.(SmartAuto)
	_, dashAuto := r.Dash.(SmartAuto)
	_, miterAuto := r.MiterLimit.(SmartAuto)

	if capAuto && joinAuto && dashAuto && miterAuto {
		// Simple format based on paint and thickness
		_, paintCustom := r.Paint.(SmartCustom)
		_, thicknessCustom := r.Thickness.(SmartCustom)

		switch {
		case paintCustom && thicknessCustom:
			p := r.Paint.(SmartCustom).V.(reprAble)
			t := r.Thickness.(SmartCustom).V.(reprAble)
			return t.Repr() + " + " + p.Repr()
		case paintCustom:
			p := r.Paint.(SmartCustom).V.(reprAble)
			return p.Repr()
		case thicknessCustom:
			t := r.Thickness.(SmartCustom).V.(reprAble)
			return t.Repr()
		default:
			return "1pt + black"
		}
	}

	// Dict-like format
	result := "("
	sep := ""

	if pc, ok := r.Paint.(SmartCustom); ok {
		result += sep + "paint: " + pc.V.(reprAble).Repr()
		sep = ", "
	}
	if tc, ok := r.Thickness.(SmartCustom); ok {
		result += sep + "thickness: " + tc.V.(reprAble).Repr()
		sep = ", "
	}
	if cc, ok := r.Cap.(SmartCustom); ok {
		result += sep + "cap: " + cc.V.(reprAble).Repr()
		sep = ", "
	}
	if jc, ok := r.Join.(SmartCustom); ok {
		result += sep + "join: " + jc.V.(reprAble).Repr()
		sep = ", "
	}
	if dc, ok := r.Dash.(SmartCustom); ok {
		result += sep + "dash: "
		if dc.V != nil {
			result += dc.V.(reprAble).Repr()
		} else {
			result += "none"
		}
		sep = ", "
	}
	if mc, ok := r.MiterLimit.(SmartCustom); ok {
		ratio := mc.V.(Ratio)
		result += sep + "miter-limit: " + ratio.Get().(reprAble).Repr()
		_ = sep
	}

	result += ")"
	return result
}

func (r StrokeAbs) UnwrapOr(defaultVal FixedStroke) FixedStroke {
	// StrokeAbs is a stub with no fields; return the default.
	return defaultVal
}

func (r StrokeAbs) UnwrapOrDefault() FixedStroke {
	return r.UnwrapOr(FixedStroke{
		Paint:      PaintSolid{V: ColorBLACK},
		Thickness:  AbsPt(1.0),
		Cap:        LineCapButt,
		Join:       LineJoinMiter,
		Dash:       nil,
		MiterLimit: RatioNew(4.0),
	})
}
