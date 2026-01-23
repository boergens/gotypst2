package font


type FontVariant struct {
	Style FontStyle
	Weight FontWeight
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

func (r FontStretch) FromRatio(ratio Ratio) FontStretch { panic("unimplemented") }

func (r FontStretch) FromNumber(stretch uint16) FontStretch { panic("unimplemented") }

func (r FontStretch) ToRatio() Ratio { panic("unimplemented") }

func (r FontStretch) Round() FontStretch { panic("unimplemented") }

func (r FontStretch) Distance(other FontStretch) Ratio { panic("unimplemented") }

func (r FontStretch) Repr() string { panic("unimplemented") }

func (r FontStyle) Distance(other FontStyle) uint16 { panic("unimplemented") }

func (r FontVariant) New(style FontStyle, weight FontWeight, stretch FontStretch) FontVariant { panic("unimplemented") }

func (r FontWeight) FromNumber(weight uint16) FontWeight { panic("unimplemented") }

func (r FontWeight) ToNumber() uint16 { panic("unimplemented") }

func (r FontWeight) Thicken(delta int16) FontWeight { panic("unimplemented") }

func (r FontWeight) Distance(other FontWeight) uint16 { panic("unimplemented") }
