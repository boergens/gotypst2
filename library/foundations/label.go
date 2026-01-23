package foundations


type Label struct {
	Field0 PicoStr
}

type Unlabellable interface{}

func (r Label) New(name PicoStr) *Label { panic("unimplemented") }

func (r Label) Resolve() ResolvedPicoStr { panic("unimplemented") }

func (r Label) IntoInner() PicoStr { panic("unimplemented") }

func (r Label) Construct(name Str) (Label, error) { panic("unimplemented") }

func (r Label) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Label) Scope() Scope { panic("unimplemented") }

func (r Label) Repr() string { panic("unimplemented") }
