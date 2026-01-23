package introspection

type Locatable interface{}

type Unqueriable interface{}

type Tagged interface{}

type Location struct {
	Field0 uint64
}

type LocationKey struct {
	Field0 uint64
}

type PositionIntrospection struct {
	Field0 Location
	Field1 Span
}

type PageIntrospection struct {
	Field0 Location
	Field1 Span
}

type PageNumberingIntrospection struct {
	Field0 Location
	Field1 Span
}

type PageSupplementIntrospection struct {
	Field0 Location
	Field1 Span
}

func (r Location) New(hash uint64) Location { panic("unimplemented") }

func (r Location) Hash() uint64 { panic("unimplemented") }

func (r Location) Variant(n uint) Location { panic("unimplemented") }

func (r Location) Page(engine Engine, span Span) NonZeroUsize { panic("unimplemented") }

func (r Location) Position(engine Engine, span Span) Position { panic("unimplemented") }

func (r Location) PageNumbering(engine Engine, span Span) *Numbering { panic("unimplemented") }

func (r Location) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Location) Scope() Scope { panic("unimplemented") }

func (r Location) Repr() string { panic("unimplemented") }

func (r LocationKey) New(location Location) LocationKey { panic("unimplemented") }

func (r PageIntrospection) Introspect(p0 Engine, introspector Tracked) Output { panic("unimplemented") }

func (r PageIntrospection) Diagnose(history History) SourceDiagnostic { panic("unimplemented") }

func (r PageNumberingIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	panic("unimplemented")
}

func (r PageNumberingIntrospection) Diagnose(history History) SourceDiagnostic {
	panic("unimplemented")
}

func (r PageSupplementIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	panic("unimplemented")
}

func (r PageSupplementIntrospection) Diagnose(history History) SourceDiagnostic {
	panic("unimplemented")
}

func (r PositionIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	panic("unimplemented")
}

func (r PositionIntrospection) Diagnose(history History) SourceDiagnostic { panic("unimplemented") }
