package foundations


type Args struct {
	Span Span
	Items []Arg
}

type ArgumentKey interface { isArgumentKey() }

type ArgumentKeyIndex struct { V int64 }
type ArgumentKeyName struct { V Str }

func (ArgumentKeyIndex) isArgumentKey() {}
func (ArgumentKeyName) isArgumentKey() {}

type Arg struct {
	Span Span
	Name *Str
	Value Spanned
}

type IntoArgs interface {
	IntoArgs(fallback Span) Args
}

type I struct{}

func (r Arg) Repr() string { panic("unimplemented") }

func (r Args) New(span Span, values ImplIntoIterator) Args { panic("unimplemented") }

func (r *Args) Spanned(span Span) Args { panic("unimplemented") }

func (r Args) Remaining() uint { panic("unimplemented") }

func (r *Args) Insert(index uint, span Span, value Value) {}

func (r *Args) Push(span Span, value Value) {}

func (r *Args) Eat() (interface{}, error) { panic("unimplemented") }

func (r *Args) Consume(n uint) ([]Arg, error) { panic("unimplemented") }

func (r *Args) Expect(what string) (interface{}, error) { panic("unimplemented") }

func (r *Args) Find() (interface{}, error) { panic("unimplemented") }

func (r *Args) All() ([]interface{}, error) { panic("unimplemented") }

func (r *Args) Named(name string) (interface{}, error) { panic("unimplemented") }

func (r *Args) NamedOrFind(name string) (interface{}, error) { panic("unimplemented") }

func (r *Args) Take() Args { panic("unimplemented") }

func (r Args) Finish() error { panic("unimplemented") }

func (r Args) IsEmpty() bool { panic("unimplemented") }

func (r Args) Construct(args Args) Args { panic("unimplemented") }

func (r Args) Len() uint { panic("unimplemented") }

func (r Args) At(key ArgumentKey, defaultVal *Value) (Value, error) { panic("unimplemented") }

func (r Args) ToPos() Array { panic("unimplemented") }

func (r Args) ToNamed() Dict { panic("unimplemented") }

func (r Args) Filter(engine Engine, context Tracked, test Func) (Args, error) { panic("unimplemented") }

func (r Args) Map(engine Engine, context Tracked, mapper Func) (Args, error) { panic("unimplemented") }

func (r Args) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Args) Scope() Scope { panic("unimplemented") }

func (r Args) Repr() string { panic("unimplemented") }

func (r *Args) Add(rhs Args) Output { panic("unimplemented") }

func (r Args) IntoArgs(fallback Span) Args { panic("unimplemented") }

func (r I) IntoArgs(fallback Span) Args { panic("unimplemented") }
