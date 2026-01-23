package library

// valuePair holds a traced value and optional styles, matching Rust's (Value, Option<Styles>).
type valuePair struct {
	Value  Value
	Styles *Styles
}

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

// sinkMaxValues is the maximum number of traced values.
const sinkMaxValues = 10

// Maximum nesting depths for various recursive operations.
// They differ so that show rule errors take precedence over layout/call errors.
const (
	routeMaxShowRuleDepth = 64
	routeMaxLayoutDepth   = 72
	routeMaxHTMLDepth     = 72
	routeMaxCallDepth     = 80
)

type Route struct {
	Outer *Tracked
	ID    *FileId
	Len   uint
	Upper AtomicUsize
}

type ComemoSurface struct{}

type ComemoSurfaceMut struct{}

// Blocked: depends on Tracked/FileId/Span types.
func (r ComemoSurface) Get(id FileId) *Span { panic("unimplemented") }

// Blocked: depends on FileId type.
func (r ComemoSurface) Contains(id FileId) bool { panic("unimplemented") }

// Blocked: depends on Route.Within which needs AtomicUsize/Tracked.
func (r ComemoSurface) Within(depth uint) bool { panic("unimplemented") }

// Blocked: depends on Tracked/FileId/Span types.
func (r ComemoSurfaceMut) Get(id FileId) *Span { panic("unimplemented") }

func (r *ComemoSurfaceMut) Introspection(introspection Introspection) {}

func (r *ComemoSurfaceMut) Delay(errors []SourceDiagnostic) {}

func (r *ComemoSurfaceMut) Warn(warning SourceDiagnostic) {}

func (r *ComemoSurfaceMut) Value(value Value, styles *Styles) {}

// Blocked: depends on FileId type.
func (r ComemoSurfaceMut) Contains(id FileId) bool { panic("unimplemented") }

// Blocked: depends on Route.Within which needs AtomicUsize/Tracked.
func (r ComemoSurfaceMut) Within(depth uint) bool { panic("unimplemented") }

// Blocked: SourceResult is placeholder int type.
func (r Engine) Delay(result SourceResult) interface{} { panic("unimplemented") }

// Blocked: complex parallel logic with interface{} typed params.
func (r Engine) Parallelize(iter interface{}, f interface{}) ImplIterator { panic("unimplemented") }

// Blocked: depends on Introspect trait infrastructure.
func (r Engine) Introspect(introspection interface{}) Output { panic("unimplemented") }

func (r Route) Root() Route {
	return Route{
		Outer: nil,
		ID:    nil,
		Len:   0,
	}
}

// Blocked: Tracked type undefined.
func (r Route) Extend(outer Tracked) Route { panic("unimplemented") }

func (r Route) WithID(id FileId) Route {
	r.ID = &id
	return r
}

func (r Route) Unnested() Route {
	r.Len = 0
	return r
}

// Blocked: Tracked type undefined.
func (r Route) Track() Tracked { panic("unimplemented") }

func (r *Route) Increase() {
	r.Len++
}

func (r *Route) Decrease() {
	r.Len--
}

// Blocked: HintedStrResult is placeholder int type.
func (r Route) CheckShowDepth() HintedStrResult { panic("unimplemented") }

// Blocked: HintedStrResult is placeholder int type.
func (r Route) CheckLayoutDepth() HintedStrResult { panic("unimplemented") }

// Blocked: HintedStrResult is placeholder int type.
func (r Route) CheckHTMLDepth() HintedStrResult { panic("unimplemented") }

// Blocked: StrResult is placeholder int type.
func (r Route) CheckCallDepth() StrResult { panic("unimplemented") }

// Blocked: depends on FileId + Tracked for recursive outer chain.
func (r Route) Contains(id FileId) bool { panic("unimplemented") }

// Blocked: depends on AtomicUsize + Tracked for outer chain traversal.
func (r Route) Within(depth uint) bool { panic("unimplemented") }

func (r Sink) New() Sink {
	return Sink{}
}

func (r Sink) Introspections() []Introspection {
	return r.IntrospectionsField
}

func (r *Sink) Delayed() []SourceDiagnostic {
	result := r.DelayedField
	r.DelayedField = nil
	return result
}

func (r Sink) Warnings() []SourceDiagnostic {
	return r.WarningsField
}

func (r Sink) Values() []interface{} {
	return r.ValuesField
}

func (r *Sink) ExtendFromSink(other Sink) {
	r.IntrospectionsField = append(r.IntrospectionsField, other.IntrospectionsField...)
	r.DelayedField = append(r.DelayedField, other.DelayedField...)
	// Route each warning through Warn for dedup (matches Rust's extend behavior).
	for _, w := range other.WarningsField {
		r.Warn(w)
	}
	remaining := sinkMaxValues - len(r.ValuesField)
	if remaining > 0 && len(other.ValuesField) > 0 {
		take := len(other.ValuesField)
		if take > remaining {
			take = remaining
		}
		r.ValuesField = append(r.ValuesField, other.ValuesField[:take]...)
	}
}

func (r *Sink) Introspection(introspection Introspection) {
	r.IntrospectionsField = append(r.IntrospectionsField, introspection)
}

func (r *Sink) Delay(errors []SourceDiagnostic) {
	r.DelayedField = append(r.DelayedField, errors...)
}

func (r *Sink) Warn(warning SourceDiagnostic) {
	// Ideally we'd check WarningsSet for dedup (hash of span+message),
	// but FxHashSet type is undefined. Append directly for now.
	r.WarningsField = append(r.WarningsField, warning)
}

func (r *Sink) Value(value Value, styles *Styles) {
	if len(r.ValuesField) < sinkMaxValues {
		r.ValuesField = append(r.ValuesField, valuePair{Value: value, Styles: styles})
	}
}

func (r Traced) New(traced Span) Traced {
	return Traced{Field0: &traced}
}

// Blocked: depends on Span.ID() and FileId comparison.
func (r Traced) Get(id FileId) *Span { panic("unimplemented") }
