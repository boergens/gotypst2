package text

type Font struct {
	Field0 FontInner
}

type FontMetrics struct {
	UnitsPerEm    float64
	Ascender      Em
	CapHeight     Em
	XHeight       Em
	Descender     Em
	Strikethrough LineMetrics
	Underline     LineMetrics
	Overline      LineMetrics
	Subscript     *ScriptMetrics
	Superscript   *ScriptMetrics
	Math          OnceLock
}

type LineMetrics struct {
	Position  Em
	Thickness Em
}

type ScriptMetrics struct {
	Width            Em
	Height           Em
	HorizontalOffset Em
	VerticalOffset   Em
}

type MathConstants struct {
	SpaceWidth                               Em
	ScriptPercentScaleDown                   int16
	ScriptScriptPercentScaleDown             int16
	DisplayOperatorMinHeight                 Em
	AxisHeight                               Em
	AccentBaseHeight                         Em
	FlattenedAccentBaseHeight                Em
	SubscriptShiftDown                       Em
	SubscriptTopMax                          Em
	SubscriptBaselineDropMin                 Em
	SuperscriptShiftUp                       Em
	SuperscriptShiftUpCramped                Em
	SuperscriptBottomMin                     Em
	SuperscriptBaselineDropMax               Em
	SubSuperscriptGapMin                     Em
	SuperscriptBottomMaxWithSubscript        Em
	SpaceAfterScript                         Em
	UpperLimitGapMin                         Em
	UpperLimitBaselineRiseMin                Em
	LowerLimitGapMin                         Em
	LowerLimitBaselineDropMin                Em
	StackTopShiftUp                          Em
	StackTopDisplayStyleShiftUp              Em
	StackBottomShiftDown                     Em
	StackBottomDisplayStyleShiftDown         Em
	StackGapMin                              Em
	StackDisplayStyleGapMin                  Em
	FractionNumeratorShiftUp                 Em
	FractionNumeratorDisplayStyleShiftUp     Em
	FractionDenominatorShiftDown             Em
	FractionDenominatorDisplayStyleShiftDown Em
	FractionNumeratorGapMin                  Em
	FractionNumDisplayStyleGapMin            Em
	FractionRuleThickness                    Em
	FractionDenominatorGapMin                Em
	FractionDenomDisplayStyleGapMin          Em
	SkewedFractionVerticalGap                Em
	SkewedFractionHorizontalGap              Em
	OverbarVerticalGap                       Em
	OverbarRuleThickness                     Em
	OverbarExtraAscender                     Em
	UnderbarVerticalGap                      Em
	UnderbarRuleThickness                    Em
	UnderbarExtraDescender                   Em
	RadicalVerticalGap                       Em
	RadicalDisplayStyleVerticalGap           Em
	RadicalRuleThickness                     Em
	RadicalExtraAscender                     Em
	RadicalKernBeforeDegree                  Em
	RadicalKernAfterDegree                   Em
	RadicalDegreeBottomRaisePercent          float64
}

type VerticalFontMetric int

type TextEdgeBounds int

func (r Font) New(data Bytes, index uint32) *Font { panic("unimplemented") }

func (r Font) Iter(data Bytes) ImplIterator { panic("unimplemented") }

func (r Font) Data() Bytes { panic("unimplemented") }

func (r Font) Index() uint32 { panic("unimplemented") }

func (r Font) Info() FontInfo { panic("unimplemented") }

func (r Font) Metrics() FontMetrics { panic("unimplemented") }

func (r Font) Math() MathConstants { panic("unimplemented") }

func (r Font) UnitsPerEm() float64 { panic("unimplemented") }

func (r Font) ToEm(units ImplInto) Em { panic("unimplemented") }

func (r Font) XAdvance(glyph uint16) *Em { panic("unimplemented") }

func (r Font) YAdvance(glyph uint16) *Em { panic("unimplemented") }

func (r Font) FindName(id uint16) *string { panic("unimplemented") }

func (r Font) Ttf() Face { panic("unimplemented") }

func (r Font) Rusty() Face { panic("unimplemented") }

func (r Font) Edges(topEdge TopEdge, bottomEdge BottomEdge, fontSize Abs, bounds TextEdgeBounds) (Abs, Abs) {
	panic("unimplemented")
}

func (r FontMetrics) FromTtf(ttf Face) FontMetrics { panic("unimplemented") }

func (r FontMetrics) Vertical(metric VerticalFontMetric) Em { panic("unimplemented") }
