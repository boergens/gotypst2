package introspection

import "fmt"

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

func (r Location) New(hash uint64) Location {
	return Location{Field0: hash}
}

func (r Location) Hash() uint64 {
	return r.Field0
}

func (r Location) Variant(n uint) Location {
	h := Hash128([2]interface{}{r.Field0, n})
	return Location{Field0: h}
}

func (r Location) Page(engine Engine, span Span) NonZeroUsize {
	result := engine.Introspect(PageIntrospection{Field0: r, Field1: span})
	if page, ok := result.(NonZeroUsize); ok {
		return page
	}
	return NonZeroUsize(1)
}

func (r Location) Position(engine Engine, span Span) Position {
	result := engine.Introspect(PositionIntrospection{Field0: r, Field1: span})
	if pos, ok := result.(Position); ok {
		return pos
	}
	return Position{}
}

func (r Location) PageNumbering(engine Engine, span Span) *Numbering {
	result := engine.Introspect(PageNumberingIntrospection{Field0: r, Field1: span})
	if num, ok := result.(*Numbering); ok {
		return num
	}
	return nil
}

func (r Location) Constructor() *NativeFuncData { return &NativeFuncData{} }

func (r Location) Scope() Scope { return Scope{} }

func (r Location) Repr() string { return "location(..)" }

func (r LocationKey) New(location Location) LocationKey {
	return LocationKey{Field0: location.Field0}
}

func (r PageIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	intr, ok := introspector.(Introspector)
	if !ok {
		return Output{}
	}
	return Output{Value: intr.Page(r.Field0)}
}

func (r PageIntrospection) Diagnose(history History) SourceDiagnostic {
	return formatConvergenceWarning(r.Field0, r.Field1, history, "page numbers")
}

func (r PageNumberingIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	intr, ok := introspector.(Introspector)
	if !ok {
		return Output{}
	}
	return Output{Value: intr.PageNumbering(r.Field0)}
}

func (r PageNumberingIntrospection) Diagnose(history History) SourceDiagnostic {
	return formatConvergenceWarning(r.Field0, r.Field1, history, "numberings")
}

func (r PageSupplementIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	intr, ok := introspector.(Introspector)
	if !ok {
		return Output{}
	}
	return Output{Value: intr.PageSupplement(r.Field0)}
}

func (r PageSupplementIntrospection) Diagnose(history History) SourceDiagnostic {
	return formatConvergenceWarning(r.Field0, r.Field1, history, "supplements")
}

func (r PositionIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	intr, ok := introspector.(Introspector)
	if !ok {
		return Output{}
	}
	pos := intr.Position(r.Field0)
	if paged, ok := pos.(DocumentPositionPaged); ok {
		return Output{Value: paged.V}
	}
	return Output{Value: Position{}}
}

func (r PositionIntrospection) Diagnose(history History) SourceDiagnostic {
	return formatConvergenceWarning(r.Field0, r.Field1, history, "positions")
}

func formatConvergenceWarning(loc Location, span Span, history History, outputKindPlural string) SourceDiagnostic {
	msg := fmt.Sprintf("%s did not stabilize", outputKindPlural)
	hint := history.Hint(outputKindPlural, nil)
	return SourceDiagnostic{
		Message: msg,
		Hints:   []string{hint},
	}
}
