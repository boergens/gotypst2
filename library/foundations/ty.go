package foundations


type Type struct {
	Field0 Static
}

type NativeType interface {
	Ty() Type
	Data() interface{}
}

type NativeTypeData struct {
	Name interface{}
	LongName interface{}
	Title interface{}
	Docs interface{}
	Keywords []interface{}
	Constructor interface{}
	Scope Scope
}

func (r Type) Of() Type { panic("unimplemented") }

func (r Type) ShortName() interface{} { panic("unimplemented") }

func (r Type) LongName() interface{} { panic("unimplemented") }

func (r Type) Title() interface{} { panic("unimplemented") }

func (r Type) Docs() interface{} { panic("unimplemented") }

func (r Type) Keywords() []interface{} { panic("unimplemented") }

func (r Type) Constructor() (Func, error) { panic("unimplemented") }

func (r Type) Scope() interface{} { panic("unimplemented") }

func (r Type) Field(field string, sink ImplDeprecationSink) (interface{}, error) { panic("unimplemented") }

func (r Type) Construct(value Value) Type { panic("unimplemented") }

func (r Type) Repr() string { panic("unimplemented") }
