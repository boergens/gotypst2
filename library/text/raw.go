package text


type RawElem struct {
	Text     RawContent
	Block    Settable
	Lang     Settable
	Align    Settable
	Syntaxes Settable
	Theme    Settable
	TabSize  Settable
	Lines    []Packed
}

type RawContent interface{ isRawContent() }

type RawContentText struct{ V string }
type RawContentLines struct{ V []interface{} }

func (RawContentText) isRawContent()  {}
func (RawContentLines) isRawContent() {}

type RawSyntax struct {
	Field0 ManuallyHash
}

type RawTheme struct {
	Field0 ManuallyHash
}

type RawLine struct {
	Number int64
	Count  int64
	Text   string
	Body   Content
}

type PackedRaw struct{}

type PackedRawLine struct{}

type ThemedHighlighter struct{}

var (
	RAWSYNTAXES = 0
	RAWTHEME    = 0
)

func (r *PackedRaw) Synthesize(engine Engine, styles StyleChain) error {
	return nil
}

func (r PackedRaw) ShowSet(styles StyleChain) Styles {
	return Styles{}
}

func (r PackedRaw) PlainText(text string) {}

func (r PackedRawLine) PlainText(text string) {}

func (r RawElem) New(text RawContent) RawElem {
	return RawElem{Text: text}
}

func (r *RawElem) WithBlock(block bool) RawElem {
	r.Block = Settable{Value: block, IsSet: true}
	return *r
}

func (r *RawElem) WithLang(lang *string) RawElem {
	r.Lang = Settable{Value: lang, IsSet: true}
	return *r
}

func (r *RawElem) WithAlign(align HAlignment) RawElem {
	r.Align = Settable{Value: align, IsSet: true}
	return *r
}

func (r *RawElem) WithSyntaxes(syntaxes OneOrMultiple) RawElem {
	r.Syntaxes = Settable{Value: syntaxes, IsSet: true}
	return *r
}

func (r *RawElem) WithTheme(theme Smart) RawElem {
	r.Theme = Settable{Value: theme, IsSet: true}
	return *r
}

func (r *RawElem) WithTabSize(tabSize uint) RawElem {
	r.TabSize = Settable{Value: tabSize, IsSet: true}
	return *r
}

func (r *RawElem) WithLines(lines []Packed) RawElem {
	r.Lines = lines
	return *r
}

func (r RawElem) Constructor() *NativeFuncData {
	return nil
}

func (r RawElem) Scope() Scope {
	return Scope{}
}

func (r RawElem) Languages() []interface{} {
	return nil
}

func (r RawLine) New(number int64, count int64, text string, body Content) RawLine {
	return RawLine{Number: number, Count: count, Text: text, Body: body}
}

func (r RawTheme) Get() Theme {
	return Theme{}
}

func (r ThemedHighlighter) New(code interface{}, top LinkedNode, highlighter Highlighter, styleFn StyleFn, lineFn LineFn) ThemedHighlighter {
	_ = code
	_ = top
	_ = highlighter
	_ = styleFn
	_ = lineFn
	return ThemedHighlighter{}
}

func (r *ThemedHighlighter) Highlight() {}
