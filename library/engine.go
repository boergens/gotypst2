package library

type Engine struct {
	Routines     interface{}
	World        Tracked
	Introspector Protected
	Traced       Tracked
	Sink         TrackedMut
	Route        Route
}

type Traced struct {
	Field0 *Span
}

type Sink struct {
	IntrospectionsField []Introspection
	DelayedField        []SourceDiagnostic
	WarningsField       []SourceDiagnostic
	WarningsSet         FxHashSet
	ValuesField         []interface{}
}

type Route struct {
	Outer *Tracked
	ID    *FileId
	Len   uint
	Upper AtomicUsize
}

type ComemoSurface struct{}

type ComemoSurfaceMut struct{}

func (r ComemoSurface) Get(id FileId) *Span { panic("unimplemented") }

func (r ComemoSurface) Contains(id FileId) bool { panic("unimplemented") }

func (r ComemoSurface) Within(depth uint) bool { panic("unimplemented") }

func (r ComemoSurfaceMut) Get(id FileId) *Span { panic("unimplemented") }

func (r ComemoSurfaceMut) Introspection(introspection Introspection) {}

func (r ComemoSurfaceMut) Delay(errors []SourceDiagnostic) {}

func (r ComemoSurfaceMut) Warn(warning SourceDiagnostic) {}

func (r ComemoSurfaceMut) Value(value Value, styles *Styles) {}

func (r ComemoSurfaceMut) Contains(id FileId) bool { panic("unimplemented") }

func (r ComemoSurfaceMut) Within(depth uint) bool { panic("unimplemented") }

func (r Engine) Delay(result SourceResult) interface{} { panic("unimplemented") }

func (r Engine) Parallelize(iter interface{}, f interface{}) ImplIterator { panic("unimplemented") }

func (r Engine) Introspect(introspection interface{}) Output { panic("unimplemented") }

func (r Route) Root() Route { panic("unimplemented") }

func (r Route) Extend(outer Tracked) Route { panic("unimplemented") }

func (r Route) WithID(id FileId) Route { panic("unimplemented") }

func (r Route) Unnested() Route { panic("unimplemented") }

func (r Route) Track() Tracked { panic("unimplemented") }

func (r Route) Increase() {}

func (r Route) Decrease() {}

func (r Route) CheckShowDepth() HintedStrResult { panic("unimplemented") }

func (r Route) CheckLayoutDepth() HintedStrResult { panic("unimplemented") }

func (r Route) CheckHTMLDepth() HintedStrResult { panic("unimplemented") }

func (r Route) CheckCallDepth() StrResult { panic("unimplemented") }

func (r Route) Contains(id FileId) bool { panic("unimplemented") }

func (r Route) Within(depth uint) bool { panic("unimplemented") }

func (r Sink) New() Sink { panic("unimplemented") }

func (r Sink) Introspections() []Introspection { panic("unimplemented") }

func (r Sink) Delayed() []SourceDiagnostic { panic("unimplemented") }

func (r Sink) Warnings() []SourceDiagnostic { panic("unimplemented") }

func (r Sink) Values() []interface{} { panic("unimplemented") }

func (r Sink) ExtendFromSink(other Sink) {}

func (r Sink) Introspection(introspection Introspection) {}

func (r Sink) Delay(errors []SourceDiagnostic) {}

func (r Sink) Warn(warning SourceDiagnostic) {}

func (r Sink) Value(value Value, styles *Styles) {}

func (r Traced) New(traced Span) Traced { panic("unimplemented") }

func (r Traced) Get(id FileId) *Span { panic("unimplemented") }
