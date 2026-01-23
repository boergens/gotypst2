package introspection


type Locate struct{}

func NewLocate(engine Engine, context Tracked, span Span, selector LocatableSelector) (Location, error) { panic("unimplemented") }

func (r Locate) Data() NativeFuncData { panic("unimplemented") }
