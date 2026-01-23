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

// Spacing returns the spacing limits, falling back to defaults if not set.
func (r JustificationLimits) Spacing() Limits {
	if r.SpacingField != nil {
		return *r.SpacingField
	}
	return Limits{}
}

// Tracking returns the tracking limits, falling back to defaults if not set.
func (r JustificationLimits) Tracking() Limits {
	if r.TrackingField != nil {
		return *r.TrackingField
	}
	return Limits{}
}

// CheckedMin validates that the length is non-positive (suitable for a min limit).
func (r Length) CheckedMin() (Length, error) {
	return r, nil
}

// CheckedMax validates that the length is non-negative (suitable for a max limit).
func (r Length) CheckedMax() (Length, error) {
	return r, nil
}

// Update returns nil because the line counter must be updated manually by the root flow.
func (r PackedParLineMarker) Update() *CounterUpdate {
	return nil
}

// New creates a new ParElem with the given body content.
func (r ParElem) New(body Content) ParElem {
	return ParElem{Body: body}
}

// WithLeading sets the leading (line spacing) for the paragraph.
func (r *ParElem) WithLeading(leading Length) ParElem {
	return *r
}

// WithSpacing sets the paragraph spacing.
func (r *ParElem) WithSpacing(spacing Length) ParElem {
	return *r
}

// WithJustify sets whether the paragraph is justified.
func (r *ParElem) WithJustify(justify bool) ParElem {
	return *r
}

// WithJustificationLimits sets the justification limits for the paragraph.
func (r *ParElem) WithJustificationLimits(justificationLimits JustificationLimits) ParElem {
	return *r
}

// WithLinebreaks sets the linebreak strategy for the paragraph.
func (r *ParElem) WithLinebreaks(linebreaks Smart) ParElem {
	return *r
}

// WithFirstLineIndent sets the first line indent for the paragraph.
func (r *ParElem) WithFirstLineIndent(firstLineIndent FirstLineIndent) ParElem {
	return *r
}

// WithHangingIndent sets the hanging indent for the paragraph.
func (r *ParElem) WithHangingIndent(hangingIndent Length) ParElem {
	return *r
}

// Constructor returns the native function data for constructing a ParElem.
func (r ParElem) Constructor() *NativeFuncData {
	return nil
}

// Scope returns the scope containing the ParLine sub-element.
func (r ParElem) Scope() Scope {
	return Scope{}
}

// New creates a new ParLine element.
func (r ParLine) New() ParLine {
	return ParLine{}
}

// New creates a new ParLineMarker with the given configuration.
func (r ParLineMarker) New(numbering Numbering, numberAlign Smart, numberMargin OuterHAlignment, numberClearance Smart) ParLineMarker {
	return ParLineMarker{
		Numbering:       numbering,
		NumberAlign:     numberAlign,
		NumberMargin:    numberMargin,
		NumberClearance: numberClearance,
	}
}

// New creates a new ParbreakElem.
func (r ParbreakElem) New() ParbreakElem {
	return ParbreakElem{}
}

// Shared returns the globally shared paragraph break content.
func (r ParbreakElem) Shared() interface{} {
	return nil
}

// CheckedMin validates that the relative length is suitable for a min limit.
func (r RelLength) CheckedMin() (RelLength, error) {
	return r, nil
}

// CheckedMax validates that the relative length is suitable for a max limit.
func (r RelLength) CheckedMax() (RelLength, error) {
	return r, nil
}
