package introspection

type Locator struct {
	Local uint64
	Outer interface{}
}

type SplitLocator struct {
	Local          uint64
	Outer          interface{}
	Disambiguators FxHashMap
}

type LocatorLink struct {
	Kind     LinkKind
	Resolved OnceLock
}

type MeasureIntrospection struct{}

func (r Locator) Root() Locator { panic("unimplemented") }

func (r Locator) Synthesize(location Location) Locator { panic("unimplemented") }

func (r Locator) Link(link interface{}) Locator { panic("unimplemented") }

func (r Locator) Split() SplitLocator { panic("unimplemented") }

func (r Locator) Relayout() Locator { panic("unimplemented") }

func (r LocatorLink) New(outer Tracked) LocatorLink { panic("unimplemented") }

func (r LocatorLink) Measure(anchor Location, span Span) LocatorLink { panic("unimplemented") }

func (r MeasureIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	panic("unimplemented")
}

func (r MeasureIntrospection) Diagnose(p0 History) SourceDiagnostic { panic("unimplemented") }

func (r SplitLocator) Next(key interface{}) Locator { panic("unimplemented") }

func (r SplitLocator) NextInner(key uint64) Locator { panic("unimplemented") }

func (r SplitLocator) NextLocation(engine Engine, key uint64, elemSpan Span) Location {
	panic("unimplemented")
}
