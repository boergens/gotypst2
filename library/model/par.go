package model


type ParElem struct {
	Leading Settable
	Spacing Settable
	Justify Settable
	JustificationLimits Settable
	Linebreaks Settable
	FirstLineIndent Settable
	HangingIndent Settable
	Body Content
}

type JustificationLimits struct {
	SpacingField *Limits
	TrackingField *Limits
}

type Limits struct {
	Min interface{}
	Max interface{}
}

type Linebreaks int

const (
	LinebreaksSimple Linebreaks = iota
	LinebreaksOptimized
)

type FirstLineIndent struct {
	Amount Length
	All bool
}

type ParbreakElem struct{}

type ParLine struct{}

type LineNumberingScope int

const (
	LineNumberingScopeDocument LineNumberingScope = iota
	LineNumberingScopePage
)

type ParLineMarker struct {
	Numbering Numbering
	NumberAlign Smart
	NumberMargin OuterHAlignment
	NumberClearance Smart
}

type Length struct{}

type PackedParLineMarker struct{}

type RelLength struct{}

func (r JustificationLimits) Spacing() Limits { panic("unimplemented") }

func (r JustificationLimits) Tracking() Limits { panic("unimplemented") }

func (r Length) CheckedMin() (Length, error) { panic("unimplemented") }

func (r Length) CheckedMax() (Length, error) { panic("unimplemented") }

func (r PackedParLineMarker) Update() *CounterUpdate { panic("unimplemented") }

func (r ParElem) New(body Content) ParElem { panic("unimplemented") }

func (r *ParElem) WithLeading(leading Length) ParElem { panic("unimplemented") }

func (r *ParElem) WithSpacing(spacing Length) ParElem { panic("unimplemented") }

func (r *ParElem) WithJustify(justify bool) ParElem { panic("unimplemented") }

func (r *ParElem) WithJustificationLimits(justificationLimits JustificationLimits) ParElem { panic("unimplemented") }

func (r *ParElem) WithLinebreaks(linebreaks Smart) ParElem { panic("unimplemented") }

func (r *ParElem) WithFirstLineIndent(firstLineIndent FirstLineIndent) ParElem { panic("unimplemented") }

func (r *ParElem) WithHangingIndent(hangingIndent Length) ParElem { panic("unimplemented") }

func (r ParElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r ParElem) Scope() Scope { panic("unimplemented") }

func (r ParLine) New() ParLine { panic("unimplemented") }

func (r ParLineMarker) New(numbering Numbering, numberAlign Smart, numberMargin OuterHAlignment, numberClearance Smart) ParLineMarker { panic("unimplemented") }

func (r ParbreakElem) New() ParbreakElem { panic("unimplemented") }

func (r ParbreakElem) Shared() interface{} { panic("unimplemented") }

func (r RelLength) CheckedMin() (RelLength, error) { panic("unimplemented") }

func (r RelLength) CheckedMax() (RelLength, error) { panic("unimplemented") }
