package introspection

type Locator struct {
	Local uint64
	Outer interface{}
}

type SplitLocator struct {
	Local         uint64
	Outer         interface{}
	Disambiguators FxHashMap
}

type LocatorLink struct {
	Kind     LinkKind
	Resolved OnceLock
}

type MeasureIntrospection struct {
	key         uint64
	anchor      Location
	measureSpan Span
	elemSpan    Span
}

type resolved interface{ isResolved() }

type resolvedHash struct{ v uint64 }
type resolvedMeasure struct {
	anchor Location
	span   Span
}

func (resolvedHash) isResolved()    {}
func (resolvedMeasure) isResolved() {}

func (r Locator) Root() Locator {
	return Locator{Local: 0, Outer: nil}
}

func (r Locator) Synthesize(location Location) Locator {
	return Locator{Local: location.Hash(), Outer: nil}
}

func (r Locator) Link(link interface{}) Locator {
	return Locator{Local: 0, Outer: link}
}

func (r Locator) Split() SplitLocator {
	return SplitLocator{
		Local:          r.Local,
		Outer:          r.Outer,
		Disambiguators: FxHashMap{},
	}
}

func (r Locator) Relayout() Locator {
	return Locator{Local: r.Local, Outer: r.Outer}
}

func (r Locator) resolve() resolved {
	if r.Outer == nil {
		return resolvedHash{v: r.Local}
	}
	if link, ok := r.Outer.(*LocatorLink); ok {
		outer := link.resolve()
		switch o := outer.(type) {
		case resolvedHash:
			h := Hash128([2]interface{}{r.Local, o.v})
			return resolvedHash{v: h}
		case resolvedMeasure:
			return o
		}
	}
	return resolvedHash{v: r.Local}
}

func (r LocatorLink) New(outer Tracked) LocatorLink {
	return LocatorLink{
		Kind:     LinkKind(linkKindOuter{outer: outer}),
		Resolved: OnceLock{},
	}
}

func (r LocatorLink) Measure(anchor Location, span Span) LocatorLink {
	return LocatorLink{
		Kind:     LinkKind(linkKindMeasure{anchor: anchor, span: span}),
		Resolved: OnceLock{},
	}
}

func (r *LocatorLink) resolve() resolved {
	if val := r.Resolved.Get(); val != nil {
		if res, ok := val.(resolved); ok {
			return res
		}
	}
	var res resolved
	switch k := r.Kind.(type) {
	case linkKindOuter:
		if locator, ok := k.outer.(Locator); ok {
			res = locator.resolve()
		} else {
			res = resolvedHash{v: 0}
		}
	case linkKindMeasure:
		res = resolvedMeasure{anchor: k.anchor, span: k.span}
	default:
		res = resolvedHash{v: 0}
	}
	r.Resolved.Set(res)
	return res
}

type linkKindOuter struct{ outer Tracked }
type linkKindMeasure struct {
	anchor Location
	span   Span
}

func (r MeasureIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	if intr, ok := introspector.(Introspector); ok {
		loc := intr.Locator(r.key, r.anchor)
		return Output{Value: loc}
	}
	return Output{}
}

func (r MeasureIntrospection) Diagnose(p0 History) SourceDiagnostic {
	return SourceDiagnostic{
		Message: "a measured element did not stabilize",
		Hints: []string{
			"measurement tries to resolve introspections by finding the closest matching elements in the real document",
		},
	}
}

func (r *SplitLocator) Next(key interface{}) Locator {
	return r.NextInner(Hash128(key))
}

func (r *SplitLocator) NextInner(key uint64) Locator {
	disambiguator := uint64(0)
	if v := r.Disambiguators.Get(key); v != nil {
		if d, ok := v.(uint64); ok {
			disambiguator = d
		}
	}
	r.Disambiguators.Insert(key, disambiguator+1)

	local := Hash128([3]interface{}{key, disambiguator, r.Local})
	return Locator{Local: local, Outer: r.Outer}
}

func (r *SplitLocator) NextLocation(engine Engine, key uint64, elemSpan Span) Location {
	locator := r.NextInner(key)
	res := locator.resolve()
	switch v := res.(type) {
	case resolvedHash:
		return Location{}.New(v.v)
	case resolvedMeasure:
		introspection := MeasureIntrospection{
			key:         key,
			anchor:      v.anchor,
			elemSpan:    elemSpan,
			measureSpan: v.span,
		}
		result := engine.Introspect(introspection)
		if loc, ok := result.(*Location); ok && loc != nil {
			return *loc
		}
		return v.anchor
	}
	return Location{}
}
