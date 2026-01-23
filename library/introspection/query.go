package introspection

import "fmt"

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

func NewQuery(engine Engine, context Tracked, span Span, target LocatableSelector) (Array, error) {
	err := context.Introspect()
	if err != nil {
		return nil, err
	}
	result := engine.Introspect(QueryIntrospection{Field0: target.Field0, Field1: span})
	contents, ok := result.([]Content)
	if !ok {
		return nil, nil
	}
	arr := make(Array, len(contents))
	for i, c := range contents {
		arr[i] = ValueContent{V: c}
	}
	return arr, nil
}

func (r Query) Data() NativeFuncData { return NativeFuncData{} }

func (r QueryIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	if intr, ok := introspector.(Introspector); ok {
		results := intr.Query(r.Field0)
		return Output{Value: results}
	}
	return Output{}
}

func (r QueryIntrospection) Diagnose(history History) SourceDiagnostic {
	return queryFormatConvergenceWarning(r.Field1, formatSelector(r.Field0, "elements"))
}

func (r QueryFirstIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	if intr, ok := introspector.(Introspector); ok {
		result := intr.QueryFirst(r.Field0)
		return Output{Value: result}
	}
	return Output{}
}

func (r QueryFirstIntrospection) Diagnose(history History) SourceDiagnostic {
	thing := formatSelector(r.Field0, "element")
	what := fmt.Sprintf("query for the first %s", thing)
	return queryFormatConvergenceWarning(r.Field1, what)
}

func (r QueryUniqueIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	if intr, ok := introspector.(Introspector); ok {
		result, err := intr.QueryUnique(r.Field0)
		if err != nil {
			return Output{Value: err}
		}
		return Output{Value: result}
	}
	return Output{}
}

func (r QueryUniqueIntrospection) Diagnose(history History) SourceDiagnostic {
	thing := formatSelector(r.Field0, "element")
	what := fmt.Sprintf("query for a unique %s", thing)
	return queryFormatConvergenceWarning(r.Field1, what)
}

func (r QueryLabelIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	if intr, ok := introspector.(Introspector); ok {
		result, err := intr.QueryLabel(r.Field0)
		if err != nil {
			return Output{Value: err}
		}
		return Output{Value: result}
	}
	return Output{}
}

func (r QueryLabelIntrospection) Diagnose(history History) SourceDiagnostic {
	delegate := QueryUniqueIntrospection{
		Field0: SelectorLabel{V: r.Field0},
		Field1: r.Field1,
	}
	return delegate.Diagnose(history)
}

func queryFormatConvergenceWarning(span Span, what string) SourceDiagnostic {
	msg := fmt.Sprintf("%s did not stabilize", what)
	return SourceDiagnostic{
		Message: msg,
	}
}

func formatSelector(selector Selector, kind string) string {
	switch sel := selector.(type) {
	case SelectorElem:
		return fmt.Sprintf("%s %s", sel.V0.Name(), kind)
	case SelectorLabel:
		return fmt.Sprintf("%s labelled `%s`", kind, sel.V.Repr())
	default:
		return fmt.Sprintf("%s matching `%s`", kind, selector.Repr())
	}
}
