package text


type RawElem struct {
	Text RawContent
	Block Settable
	Lang Settable
	Align Settable
	Syntaxes Settable
	Theme Settable
	TabSize Settable
	Lines []Packed
}

type RawContent interface { isRawContent() }

type RawContentText struct { V string }
type RawContentLines struct { V []interface{} }

func (RawContentText) isRawContent() {}
func (RawContentLines) isRawContent() {}

type RawSyntax struct {
	Field0 ManuallyHash
}

type RawTheme struct {
	Field0 ManuallyHash
}

type RawLine struct {
	Number int64
	Count int64
	Text string
	Body Content
}

type PackedRaw struct{}

type PackedRawLine struct{}

type ThemedHighlighter struct{}


var (
	RAWSYNTAXES = 0
	RAWTHEME = 0
)

func (r *PackedRaw) Synthesize(engine Engine, styles StyleChain) error { panic("unimplemented") }

func (r PackedRaw) ShowSet(styles StyleChain) Styles { panic("unimplemented") }

func (r PackedRaw) PlainText(text string) {}

func (r PackedRawLine) PlainText(text string) {}

func (r RawElem) New(text RawContent) RawElem { panic("unimplemented") }

func (r *RawElem) WithBlock(block bool) RawElem { panic("unimplemented") }

func (r *RawElem) WithLang(lang *string) RawElem { panic("unimplemented") }

func (r *RawElem) WithAlign(align HAlignment) RawElem { panic("unimplemented") }

func (r *RawElem) WithSyntaxes(syntaxes OneOrMultiple) RawElem { panic("unimplemented") }

func (r *RawElem) WithTheme(theme Smart) RawElem { panic("unimplemented") }

func (r *RawElem) WithTabSize(tabSize uint) RawElem { panic("unimplemented") }

func (r *RawElem) WithLines(lines []Packed) RawElem { panic("unimplemented") }

func (r RawElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r RawElem) Scope() Scope { panic("unimplemented") }

func (r RawElem) Languages() []interface{} { panic("unimplemented") }

func (r RawLine) New(number int64, count int64, text string, body Content) RawLine { panic("unimplemented") }

func (r RawTheme) Get() Theme { panic("unimplemented") }

func (r ThemedHighlighter) New(code interface{}, top LinkedNode, highlighter Highlighter, styleFn StyleFn, lineFn LineFn) ThemedHighlighter { panic("unimplemented") }

func (r *ThemedHighlighter) Highlight() {}
