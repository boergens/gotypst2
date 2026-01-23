package font


type FontVariant struct {
	Style   FontStyle
	Weight  FontWeight
	Stretch FontStretch
}

type FontStyle int

const (
	FontStyleNormal FontStyle = iota
	FontStyleItalic
	FontStyleOblique
)

type FontWeight struct {
	Field0 uint16
}

type FontStretch struct {
	Field0 uint16
}

func (r FontStretch) FromRatio(ratio Ratio) FontStretch {
	// Stretch is stored as a percentage * 10 (e.g., 100% = 1000).
	_ = ratio
	return FontStretch{Field0: 1000}
}

func (r FontStretch) FromNumber(stretch uint16) FontStretch {
	return FontStretch{Field0: stretch}
}

func (r FontStretch) ToRatio() Ratio {
	return Ratio(float64(r.Field0) / 1000.0)
}

func (r FontStretch) Round() FontStretch {
	return r
}

func (r FontStretch) Distance(other FontStretch) Ratio {
	diff := int(r.Field0) - int(other.Field0)
	if diff < 0 {
		diff = -diff
	}
	return Ratio(float64(diff) / 1000.0)
}

func (r FontStretch) Repr() string {
	return ""
}

func (r FontStyle) Distance(other FontStyle) uint16 {
	if r == other {
		return 0
	}
	return 1
}

func (r FontVariant) New(style FontStyle, weight FontWeight, stretch FontStretch) FontVariant {
	return FontVariant{Style: style, Weight: weight, Stretch: stretch}
}

func (r FontWeight) FromNumber(weight uint16) FontWeight {
	return FontWeight{Field0: weight}
}

func (r FontWeight) ToNumber() uint16 {
	return r.Field0
}

func (r FontWeight) Thicken(delta int16) FontWeight {
	result := int(r.Field0) + int(delta)
	if result < 100 {
		result = 100
	}
	if result > 900 {
		result = 900
	}
	return FontWeight{Field0: uint16(result)}
}

func (r FontWeight) Distance(other FontWeight) uint16 {
	diff := int(r.Field0) - int(other.Field0)
	if diff < 0 {
		diff = -diff
	}
	return uint16(diff)
}
