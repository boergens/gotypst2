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

func NewBold(body Content) Content { panic("unimplemented") }

func NewUpright(body Content) Content { panic("unimplemented") }

func NewItalic(body Content) Content { panic("unimplemented") }

func NewSerif(body Content) Content { panic("unimplemented") }

func NewSans(body Content) Content { panic("unimplemented") }

func NewCal(body Content) Content { panic("unimplemented") }

func NewScr(body Content) Content { panic("unimplemented") }

func NewFrak(body Content) Content { panic("unimplemented") }

func NewMono(body Content) Content { panic("unimplemented") }

func NewBb(body Content) Content { panic("unimplemented") }

func NewDisplay(body Content, cramped bool) Content { panic("unimplemented") }

func NewInline(body Content, cramped bool) Content { panic("unimplemented") }

func NewScript(body Content, cramped bool) Content { panic("unimplemented") }

func NewSscript(body Content, cramped bool) Content { panic("unimplemented") }

func StyleCramped() Style { panic("unimplemented") }

func StyleFlac() Style { panic("unimplemented") }

func StyleDtls() Style { panic("unimplemented") }

func StyleForSubscript(styles StyleChain) [2]Style { panic("unimplemented") }

func StyleForSuperscript(styles StyleChain) Style { panic("unimplemented") }

func StyleForNumerator(styles StyleChain) Style { panic("unimplemented") }

func StyleForDenominator(styles StyleChain) [2]Style { panic("unimplemented") }

func (r Bb) Data() NativeFuncData { panic("unimplemented") }

func (r Bold) Data() NativeFuncData { panic("unimplemented") }

func (r Cal) Data() NativeFuncData { panic("unimplemented") }

func (r Display) Data() NativeFuncData { panic("unimplemented") }

func (r Frak) Data() NativeFuncData { panic("unimplemented") }

func (r Inline) Data() NativeFuncData { panic("unimplemented") }

func (r Italic) Data() NativeFuncData { panic("unimplemented") }

func (r Mono) Data() NativeFuncData { panic("unimplemented") }

func (r Sans) Data() NativeFuncData { panic("unimplemented") }

func (r Scr) Data() NativeFuncData { panic("unimplemented") }

func (r Script) Data() NativeFuncData { panic("unimplemented") }

func (r Serif) Data() NativeFuncData { panic("unimplemented") }

func (r Sscript) Data() NativeFuncData { panic("unimplemented") }

func (r Upright) Data() NativeFuncData { panic("unimplemented") }
