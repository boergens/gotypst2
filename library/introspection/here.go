package introspection

type Here struct{}

func NewHere(context Tracked) HintedStrResult { panic("unimplemented") }

func (r Here) Data() NativeFuncData { panic("unimplemented") }
