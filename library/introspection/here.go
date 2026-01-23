package introspection

type Here struct{}

func NewHere(context Tracked) (Location, error) {
	return context.Location()
}

func (r Here) Data() NativeFuncData {
	return NativeFuncData{}
}
