package introspection


type Here struct{}

func NewHere(context Tracked) (Location, error) { panic("unimplemented") }

func (r Here) Data() NativeFuncData { panic("unimplemented") }
