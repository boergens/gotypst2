package introspection

type QueryIntrospection struct {
	Field0 Selector
	Field1 Span
}

type QueryFirstIntrospection struct {
	Field0 Selector
	Field1 Span
}

type QueryUniqueIntrospection struct {
	Field0 Selector
	Field1 Span
}

type QueryLabelIntrospection struct {
	Field0 Label
	Field1 Span
}

type Query struct{}

func NewQuery(engine Engine, context Tracked, span Span, target LocatableSelector) HintedStrResult {
	panic("unimplemented")
}

func (r Query) Data() NativeFuncData { panic("unimplemented") }

func (r QueryFirstIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	panic("unimplemented")
}

func (r QueryFirstIntrospection) Diagnose(history History) SourceDiagnostic { panic("unimplemented") }

func (r QueryIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	panic("unimplemented")
}

func (r QueryIntrospection) Diagnose(history History) SourceDiagnostic { panic("unimplemented") }

func (r QueryLabelIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	panic("unimplemented")
}

func (r QueryLabelIntrospection) Diagnose(history History) SourceDiagnostic { panic("unimplemented") }

func (r QueryUniqueIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	panic("unimplemented")
}

func (r QueryUniqueIntrospection) Diagnose(history History) SourceDiagnostic { panic("unimplemented") }
