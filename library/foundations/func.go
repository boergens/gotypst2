package foundations


type Func struct {
	Inner FuncInner
	SpanField Span
}

type NativeFunc interface {
	Func() Func
	Data() interface{}
}

type NativeFuncData struct {
	Function NativeFuncPtr
	Name interface{}
	Title interface{}
	Docs interface{}
	Keywords []interface{}
	Contextual bool
	Scope DynLazyLock
	Params DynLazyLock
	Returns DynLazyLock
}

type NativeFuncPtr struct {
	Field0 interface{}
}

type ParamInfo struct {
	Name interface{}
	Docs interface{}
	Input CastInfo
	Default interface{}
	Positional bool
	Named bool
	Variadic bool
	Required bool
	Settable bool
}

type ClosureNode interface { isClosureNode() }

type ClosureNodeClosure struct { V SyntaxNode }
type ClosureNodeContext struct { V SyntaxNode }

func (ClosureNodeClosure) isClosureNode() {}
func (ClosureNodeContext) isClosureNode() {}

type Closure struct {
	Node ClosureNode
	Defaults []Value
	Captured Scope
	NumPosParams uint
}

func (r Closure) Name() *string { panic("unimplemented") }

func (r Func) Name() *string { panic("unimplemented") }

func (r Func) Title() interface{} { panic("unimplemented") }

func (r Func) Docs() interface{} { panic("unimplemented") }

func (r Func) Contextual() *bool { panic("unimplemented") }

func (r Func) Params() []ParamInfo { panic("unimplemented") }

func (r Func) Param(name string) interface{} { panic("unimplemented") }

func (r Func) Returns() interface{} { panic("unimplemented") }

func (r Func) Keywords() []interface{} { panic("unimplemented") }

func (r Func) Scope() interface{} { panic("unimplemented") }

func (r Func) Field(field string, sink ImplDeprecationSink) (interface{}, error) { panic("unimplemented") }

func (r Func) ToElement() *Element { panic("unimplemented") }

func (r Func) ToPlugin() *PluginFunc { panic("unimplemented") }

func (r Func) Call(engine Engine, context Tracked, args interface{}) (Value, error) { panic("unimplemented") }

func (r Func) Span() Span { panic("unimplemented") }

func (r *Func) Spanned(span Span) Func { panic("unimplemented") }

func (r Func) With(args Args) Func { panic("unimplemented") }

func (r Func) Where(args Args) (Selector, error) { panic("unimplemented") }

func (r Func) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Func) Repr() string { panic("unimplemented") }
