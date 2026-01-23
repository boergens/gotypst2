package library

import "fmt"

// maxValues is the maximum number of traced values.
const maxValues = 10

// maxShowRuleDepth is the maximum show rule nesting depth.
const maxShowRuleDepth = 64

// maxLayoutDepth is the maximum layout nesting depth.
const maxLayoutDepth = 72

// maxHTMLDepth is the maximum HTML nesting depth.
const maxHTMLDepth = 72

// maxCallDepth is the maximum function call nesting depth.
const maxCallDepth = 80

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

func (r ComemoSurface) Get(id FileId) *Span { return nil }

func (r ComemoSurface) Contains(id FileId) bool { return false }

func (r ComemoSurface) Within(depth uint) bool { return true }

func (r ComemoSurfaceMut) Get(id FileId) *Span { return nil }

func (r *ComemoSurfaceMut) Introspection(introspection Introspection) {}

func (r *ComemoSurfaceMut) Delay(errors []SourceDiagnostic) {}

func (r *ComemoSurfaceMut) Warn(warning SourceDiagnostic) {}

func (r *ComemoSurfaceMut) Value(value Value, styles *Styles) {}

func (r ComemoSurfaceMut) Contains(id FileId) bool { return false }

func (r ComemoSurfaceMut) Within(depth uint) bool { return true }

func (r *Engine) Delay(result interface{}) interface{} {
	// SourceResult<T> maps to (T, error) in Go.
	// With interface{} typing, we return the result directly.
	// When proper types are available, this will match on Ok/Err
	// and call r.Sink.Delay(errors) on the error case.
	return result
}

func (r *Engine) Parallelize(iter interface{}, f interface{}) ImplIterator {
	// In Rust this uses rayon for parallel execution.
	// With interface{} types we cannot properly iterate or call f.
	// Returns zero value until generics/concrete types are available.
	return ImplIterator{}
}

func (r *Engine) Introspect(introspection interface{}) Output {
	// In Rust: accesses introspector, calls introspection.introspect(),
	// records the introspection in the sink, returns output.
	// With interface{} typing, cannot call methods on introspection.
	return Output{}
}

func (r Route) Root() Route {
	return Route{
		Outer: nil,
		ID:    nil,
		Len:   0,
	}
}

func (r Route) Extend(outer Tracked) Route {
	route := Route{
		Outer: &outer,
		ID:    nil,
		Len:   1,
	}
	route.Upper.Store(^uint(0)) // usize::MAX
	return route
}

func (r Route) WithID(id FileId) Route {
	return Route{
		Outer: r.Outer,
		ID:    &id,
		Len:   r.Len,
		Upper: r.Upper,
	}
}

func (r Route) Unnested() Route {
	return Route{
		Outer: r.Outer,
		ID:    r.ID,
		Len:   0,
		Upper: r.Upper,
	}
}

func (r Route) Track() Tracked {
	if r.Outer != nil && r.ID == nil && r.Len == 0 {
		return *r.Outer
	}
	return Tracked{}
}

func (r *Route) Increase() {
	r.Len++
}

func (r *Route) Decrease() {
	r.Len--
}

func (r Route) CheckShowDepth() error {
	if !r.Within(maxShowRuleDepth) {
		return fmt.Errorf("maximum show rule depth exceeded")
	}
	return nil
}

func (r Route) CheckLayoutDepth() error {
	if !r.Within(maxLayoutDepth) {
		return fmt.Errorf("maximum layout depth exceeded")
	}
	return nil
}

func (r Route) CheckHTMLDepth() error {
	if !r.Within(maxHTMLDepth) {
		return fmt.Errorf("maximum HTML depth exceeded")
	}
	return nil
}

func (r Route) CheckCallDepth() error {
	if !r.Within(maxCallDepth) {
		return fmt.Errorf("maximum function call depth exceeded")
	}
	return nil
}

func (r Route) Contains(id FileId) bool {
	if r.ID != nil && *r.ID == id {
		return true
	}
	if r.Outer != nil {
		return r.Outer.Contains(id)
	}
	return false
}

func (r Route) Within(depth uint) bool {
	upper := r.Upper.Load()

	// Saturating add: if upper + Len would overflow or is <= depth, fast path
	if upper <= depth && r.Len <= depth-upper {
		return true
	}

	if r.Outer == nil {
		return true
	}

	if depth < r.Len {
		return false
	}

	within := r.Outer.Within(depth - r.Len)
	if within && depth < upper {
		r.Upper.CompareAndSwap(upper, depth)
	}
	return within
}

func (r Sink) New() Sink {
	return Sink{}
}

func (r Sink) Introspections() []Introspection {
	return r.IntrospectionsField
}

func (r *Sink) Delayed() []SourceDiagnostic {
	delayed := r.DelayedField
	r.DelayedField = nil
	return delayed
}

func (r Sink) Warnings() []SourceDiagnostic {
	return r.WarningsField
}

func (r Sink) Values() []interface{} {
	return r.ValuesField
}

func (r *Sink) ExtendFromSink(other Sink) {
	r.extend(other.IntrospectionsField, other.DelayedField, other.WarningsField, other.ValuesField)
}

func (r *Sink) Introspection(introspection Introspection) {
	r.IntrospectionsField = append(r.IntrospectionsField, introspection)
}

func (r *Sink) Delay(errors []SourceDiagnostic) {
	r.DelayedField = append(r.DelayedField, errors...)
}

func (r *Sink) Warn(warning SourceDiagnostic) {
	hash := Hash128(warning.Span, warning.Message)
	if r.WarningsSet.Insert(hash) {
		r.WarningsField = append(r.WarningsField, warning)
	}
}

func (r *Sink) Value(value Value, styles *Styles) {
	if len(r.ValuesField) < maxValues {
		r.ValuesField = append(r.ValuesField, [2]interface{}{value, styles})
	}
}

func (r Traced) New(traced Span) Traced {
	return Traced{Field0: &traced}
}

func (r Traced) Get(id FileId) *Span {
	if r.Field0 != nil {
		spanID := r.Field0.FileID()
		if spanID != nil && *spanID == id {
			return r.Field0
		}
	}
	return nil
}

// extend merges parts of another sink into this one.
func (r *Sink) extend(introspections []Introspection, delayed []SourceDiagnostic, warnings []SourceDiagnostic, values []interface{}) {
	r.IntrospectionsField = append(r.IntrospectionsField, introspections...)
	r.DelayedField = append(r.DelayedField, delayed...)
	for _, w := range warnings {
		r.Warn(w)
	}
	remaining := maxValues - len(r.ValuesField)
	if remaining > 0 {
		take := len(values)
		if take > remaining {
			take = remaining
		}
		r.ValuesField = append(r.ValuesField, values[:take]...)
	}
}
