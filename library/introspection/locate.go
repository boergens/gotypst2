package introspection

type Locate struct{}

func NewLocate(engine Engine, context Tracked, span Span, selector LocatableSelector) SourceResult {
	panic("unimplemented")
}

func (r Locate) Data() NativeFuncData { panic("unimplemented") }
