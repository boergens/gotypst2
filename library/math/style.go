package math


type MathSize int

const (
	MathSizeScriptScript MathSize = iota
	MathSizeScript
	MathSizeText
	MathSizeDisplay
)

type Bb struct{}

type Bold struct{}

type Cal struct{}

type Display struct{}

type Frak struct{}

type Inline struct{}

type Italic struct{}

type Mono struct{}

type Sans struct{}

type Scr struct{}

type Script struct{}

type Serif struct{}

type Sscript struct{}

type Upright struct{}

func NewBold(body Content) Content {
	_ = body
	return Content{}
}

func NewUpright(body Content) Content {
	_ = body
	return Content{}
}

func NewItalic(body Content) Content {
	_ = body
	return Content{}
}

func NewSerif(body Content) Content {
	_ = body
	return Content{}
}

func NewSans(body Content) Content {
	_ = body
	return Content{}
}

func NewCal(body Content) Content {
	_ = body
	return Content{}
}

func NewScr(body Content) Content {
	_ = body
	return Content{}
}

func NewFrak(body Content) Content {
	_ = body
	return Content{}
}

func NewMono(body Content) Content {
	_ = body
	return Content{}
}

func NewBb(body Content) Content {
	_ = body
	return Content{}
}

func NewDisplay(body Content, cramped bool) Content {
	_ = body
	_ = cramped
	return Content{}
}

func NewInline(body Content, cramped bool) Content {
	_ = body
	_ = cramped
	return Content{}
}

func NewScript(body Content, cramped bool) Content {
	_ = body
	_ = cramped
	return Content{}
}

func NewSscript(body Content, cramped bool) Content {
	_ = body
	_ = cramped
	return Content{}
}

func StyleCramped() Style {
	return Style{}
}

func StyleFlac() Style {
	return Style{}
}

func StyleDtls() Style {
	return Style{}
}

func StyleForSubscript(styles StyleChain) [2]Style {
	return [2]Style{StyleForSuperscript(styles), StyleCramped()}
}

func StyleForSuperscript(styles StyleChain) Style {
	size := EquationElemSize(styles)
	switch size {
	case MathSizeDisplay, MathSizeText:
		_ = MathSizeScript
	case MathSizeScript, MathSizeScriptScript:
		_ = MathSizeScriptScript
	}
	return Style{}
}

func StyleForNumerator(styles StyleChain) Style {
	size := EquationElemSize(styles)
	switch size {
	case MathSizeDisplay:
		_ = MathSizeText
	case MathSizeText:
		_ = MathSizeScript
	case MathSizeScript, MathSizeScriptScript:
		_ = MathSizeScriptScript
	}
	return Style{}
}

func StyleForDenominator(styles StyleChain) [2]Style {
	return [2]Style{StyleForNumerator(styles), StyleCramped()}
}

func (r Bb) Data() NativeFuncData      { return NativeFuncData{} }
func (r Bold) Data() NativeFuncData    { return NativeFuncData{} }
func (r Cal) Data() NativeFuncData     { return NativeFuncData{} }
func (r Display) Data() NativeFuncData { return NativeFuncData{} }
func (r Frak) Data() NativeFuncData    { return NativeFuncData{} }
func (r Inline) Data() NativeFuncData  { return NativeFuncData{} }
func (r Italic) Data() NativeFuncData  { return NativeFuncData{} }
func (r Mono) Data() NativeFuncData    { return NativeFuncData{} }
func (r Sans) Data() NativeFuncData    { return NativeFuncData{} }
func (r Scr) Data() NativeFuncData     { return NativeFuncData{} }
func (r Script) Data() NativeFuncData  { return NativeFuncData{} }
func (r Serif) Data() NativeFuncData   { return NativeFuncData{} }
func (r Sscript) Data() NativeFuncData { return NativeFuncData{} }
func (r Upright) Data() NativeFuncData { return NativeFuncData{} }
