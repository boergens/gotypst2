package foundations


type Scopes struct {
	Top Scope
	Scopes []Scope
	Base interface{}
}

type Scope struct {
	Map IndexMap
	Deduplicate bool
	Category *Category
}

type NativeScope interface {
	Constructor() interface{}
	Scope() Scope
}

type Binding struct {
	Value Value
	Kind BindingKind
	SpanField Span
	CategoryField *Category
	DeprecationField *Deprecation
}

type Capturer int

const (
	CapturerFunction Capturer = iota
	CapturerContext
)

type Deprecation struct {
	MessageField interface{}
	UntilField interface{}
}

func (r Binding) New(value ImplIntoValue, span Span) Binding { panic("unimplemented") }

func (r Binding) Detached(value ImplIntoValue) Binding { panic("unimplemented") }

func (r *Binding) Deprecated(deprecation Deprecation) Binding { panic("unimplemented") }

func (r Binding) Read() Value { panic("unimplemented") }

func (r Binding) ReadChecked(sink ImplDeprecationSink) Value { panic("unimplemented") }

func (r *Binding) Write() (Value, error) { panic("unimplemented") }

func (r Binding) Capture(capturer Capturer) Binding { panic("unimplemented") }

func (r Binding) Span() Span { panic("unimplemented") }

func (r Binding) Deprecation() *Deprecation { panic("unimplemented") }

func (r Binding) Category() *Category { panic("unimplemented") }

func (r Deprecation) New() Deprecation { panic("unimplemented") }

func (r *Deprecation) WithMessage(message interface{}) Deprecation { panic("unimplemented") }

func (r *Deprecation) WithUntil(version interface{}) Deprecation { panic("unimplemented") }

func (r Deprecation) Message() interface{} { panic("unimplemented") }

func (r Deprecation) Until() interface{} { panic("unimplemented") }

func (r Scope) New() Scope { panic("unimplemented") }

func (r Scope) Deduplicating() Scope { panic("unimplemented") }

func (r *Scope) StartCategory(category Category) {}

func (r *Scope) ResetCategory() {}

func (r *Scope) DefineFunc() Binding { panic("unimplemented") }

func (r *Scope) DefineFuncWithData(data interface{}) Binding { panic("unimplemented") }

func (r *Scope) DefineType() Binding { panic("unimplemented") }

func (r *Scope) DefineElem() Binding { panic("unimplemented") }

func (r *Scope) Define(name interface{}, value ImplIntoValue) Binding { panic("unimplemented") }

func (r *Scope) Bind(name string, binding Binding) Binding { panic("unimplemented") }

func (r Scope) Get(varVal string) *Binding { panic("unimplemented") }

func (r *Scope) GetMut(varVal string) *Binding { panic("unimplemented") }

func (r Scope) Iter() ImplIterator { panic("unimplemented") }

func (r Scopes) New(base interface{}) Scopes { panic("unimplemented") }

func (r *Scopes) Enter() {}

func (r *Scopes) Exit() {}

func (r Scopes) Get(varVal string) (Binding, error) { panic("unimplemented") }

func (r *Scopes) GetMut(varVal string) (Binding, error) { panic("unimplemented") }

func (r Scopes) GetInMath(varVal string) (Binding, error) { panic("unimplemented") }

func (r Scopes) CheckStdShadowed(varVal string) bool { panic("unimplemented") }
