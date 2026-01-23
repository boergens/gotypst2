package styles


type NativeShowRule struct {
	Elem Element
	F interface{}
}

func (r NativeShowRule) New(f ShowFn) NativeShowRule { panic("unimplemented") }

func (r NativeShowRule) Apply(content Content, engine Engine, styles StyleChain) (Content, error) { panic("unimplemented") }
