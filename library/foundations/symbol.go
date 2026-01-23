package foundations


type Symbol struct {
	Field0 SymbolInner
}

type SymbolVariant struct {
	Field0 string
	Field1 string
}

type SymbolElem struct {
	Text string
}

type PackedSymbol struct{}

func (r PackedSymbol) PlainText(text string) {}

func (r Symbol) Single(value interface{}) Symbol { panic("unimplemented") }

func (r Symbol) List(list []Variant) Symbol { panic("unimplemented") }

func (r Symbol) RuntimeChar(c rune) Symbol { panic("unimplemented") }

func (r Symbol) Runtime(list []Variant) Symbol { panic("unimplemented") }

func (r Symbol) Get() string { panic("unimplemented") }

func (r Symbol) Func() (Func, error) { panic("unimplemented") }

func (r *Symbol) Modified(sink ImplDeprecationSink, modifier string) (Symbol, error) { panic("unimplemented") }

func (r Symbol) Variants() ImplIterator { panic("unimplemented") }

func (r Symbol) Modifiers() ImplIterator { panic("unimplemented") }

func (r Symbol) Construct(span Span, variants []Spanned) (Symbol, error) { panic("unimplemented") }

func (r Symbol) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Symbol) Scope() Scope { panic("unimplemented") }

func (r Symbol) Repr() string { panic("unimplemented") }

func (r SymbolElem) New(text string) SymbolElem { panic("unimplemented") }

func (r SymbolElem) Packed(text ImplInto) Content { panic("unimplemented") }

func (r SymbolElem) Repr() string { panic("unimplemented") }
