package introspection

type Locate struct{}

func NewLocate(engine Engine, context Tracked, span Span, selector LocatableSelector) (Location, error) {
	return selector.ResolveUnique(engine, context, span)
}

func (r Locate) Data() NativeFuncData { return NativeFuncData{} }
