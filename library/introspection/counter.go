package introspection

import "fmt"

type Counter struct {
	Field0 CounterKey
}

type CounterKey interface{ isCounterKey() }

type CounterKeyPage struct{}
type CounterKeySelector struct{ V Selector }
type CounterKeyStr struct{ V Str }

func (CounterKeyPage) isCounterKey()     {}
func (CounterKeySelector) isCounterKey() {}
func (CounterKeyStr) isCounterKey()      {}

type CounterUpdate interface{ isCounterUpdate() }

type CounterUpdateSet struct{ V CounterState }
type CounterUpdateStep struct{ V NonZeroUsize }
type CounterUpdateFunc struct{ V Func }

func (CounterUpdateSet) isCounterUpdate()  {}
func (CounterUpdateStep) isCounterUpdate() {}
func (CounterUpdateFunc) isCounterUpdate() {}

type Count interface {
	Update() *CounterUpdate
}

type CounterState struct {
	Field0 []uint64
}

type CounterUpdateElem struct {
	Key    CounterKey
	Update CounterUpdate
}

type CounterDisplayElem struct {
	Counter  Counter
	Numbering Smart
	Both     bool
}

type ManualPageCounter struct {
	PhysicalField NonZeroUsize
	LogicalField  uint64
}

type CounterAtIntrospection struct{}

type CounterBothIntrospection struct{}

type CounterFinalIntrospection struct{}

type PackedCounterUpdate struct{}

var COUNTERDISPLAYRULE = 0

func (r Counter) New(key CounterKey) Counter {
	return Counter{Field0: key}
}

func (r Counter) Of(funcVal Element) Counter {
	return Counter{Field0: CounterKeySelector{V: SelectorElem{V0: funcVal}}}
}

func (r Counter) SelectAny() Selector {
	return CounterUpdateElemSelect()
}

func (r Counter) Select() Selector {
	selector := SelectWhere(CounterUpdateElemElem(), r.Field0)
	if sel, ok := r.Field0.(CounterKeySelector); ok {
		return SelectorOr{V: []Selector{selector, sel.V}}
	}
	return selector
}

func (r Counter) IsPage() bool {
	_, ok := r.Field0.(CounterKeyPage)
	return ok
}

func (r Counter) DisplayAt(engine Engine, loc Location, styles StyleChain, numbering Numbering, span Span) (Content, error) {
	context := ContextNew(Some(loc), Some(styles))
	result := engine.Introspect(CounterAtIntrospection{})
	state, ok := result.(CounterState)
	if !ok {
		return Content{}, fmt.Errorf("counter introspection failed")
	}
	val, err := state.Display(engine, context.Track(), numbering)
	if err != nil {
		return Content{}, err
	}
	return val.Display(), nil
}

func (r Counter) Construct(key CounterKey) Counter {
	return Counter{Field0: key}
}

func (r Counter) Get(engine Engine, context Tracked, span Span) (CounterState, error) {
	_, err := context.Location()
	if err != nil {
		return CounterState{}, err
	}
	result := engine.Introspect(CounterAtIntrospection{})
	if state, ok := result.(CounterState); ok {
		return state, nil
	}
	return CounterState{}, fmt.Errorf("counter introspection failed")
}

func (r Counter) Display(engine Engine, context Tracked, span Span, numbering Smart, at Smart, both bool) (Value, error) {
	loc, err := context.Location()
	if err != nil {
		return nil, err
	}
	var state CounterState
	if both {
		result := engine.Introspect(CounterBothIntrospection{})
		if s, ok := result.(CounterState); ok {
			state = s
		}
	} else {
		result := engine.Introspect(CounterAtIntrospection{})
		if s, ok := result.(CounterState); ok {
			state = s
		}
	}
	num := numbering.Custom()
	if num == nil {
		num = r.matchingNumbering(engine, context, loc, span)
	}
	if num == nil {
		defaultNum := DefaultNumbering()
		num = &defaultNum
	}
	return state.Display(engine, context, num)
}

func (r Counter) At(engine Engine, context Tracked, span Span, selector LocatableSelector) (CounterState, error) {
	_, err := selector.ResolveUnique(engine, context, span)
	if err != nil {
		return CounterState{}, err
	}
	result, ok := engine.Introspect(CounterAtIntrospection{}).(CounterState)
	if !ok {
		return CounterState{}, fmt.Errorf("counter introspection failed")
	}
	return result, nil
}

func (r Counter) Final(engine Engine, context Tracked, span Span) (CounterState, error) {
	err := context.Introspect()
	if err != nil {
		return CounterState{}, err
	}
	result, ok := engine.Introspect(CounterFinalIntrospection{}).(CounterState)
	if !ok {
		return CounterState{}, fmt.Errorf("counter introspection failed")
	}
	return result, nil
}

func (r Counter) Step(span Span, level NonZeroUsize) Content {
	return r.Update(span, CounterUpdateStep{V: level})
}

func (r Counter) Update(span Span, update CounterUpdate) Content {
	elem := CounterUpdateElem{Key: r.Field0, Update: update}
	return elem.Pack().Spanned(span)
}

func (r Counter) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r Counter) Scope() Scope {
	return Scope{}
}

func (r Counter) Repr() string {
	return fmt.Sprintf("counter(%s)", counterKeyRepr(r.Field0))
}

func (r CounterAtIntrospection) Introspect(engine Engine, introspector Tracked) Output {
	return Output{}
}

func (r CounterAtIntrospection) Diagnose(history History) SourceDiagnostic {
	return SourceDiagnostic{}
}

func (r CounterBothIntrospection) Introspect(engine Engine, introspector Tracked) Output {
	return Output{}
}

func (r CounterBothIntrospection) Diagnose(history History) SourceDiagnostic {
	return SourceDiagnostic{}
}

func (r CounterDisplayElem) New(counter Counter, numbering Smart, both bool) CounterDisplayElem {
	return CounterDisplayElem{
		Counter:  counter,
		Numbering: numbering,
		Both:     both,
	}
}

func (r CounterFinalIntrospection) Introspect(engine Engine, introspector Tracked) Output {
	return Output{}
}

func (r CounterFinalIntrospection) Diagnose(history History) SourceDiagnostic {
	return SourceDiagnostic{}
}

func (r CounterState) Init(page bool) CounterState {
	if page {
		return CounterState{Field0: []uint64{1}}
	}
	return CounterState{Field0: []uint64{0}}
}

func (r *CounterState) Update(engine Engine, update CounterUpdate) error {
	switch u := update.(type) {
	case CounterUpdateSet:
		*r = u.V
	case CounterUpdateStep:
		r.Step(u.V, 1)
	case CounterUpdateFunc:
		args := make([]Value, len(r.Field0))
		for i, v := range r.Field0 {
			args[i] = ValueInt{V: int64(v)}
		}
		result, err := u.V.Call(engine, ContextNone().Track(), args)
		if err != nil {
			return err
		}
		if state, ok := result.(CounterState); ok {
			*r = state
		}
	}
	return nil
}

func (r *CounterState) Step(level NonZeroUsize, by uint64) {
	lvl := level.Get()
	for len(r.Field0) < int(lvl) {
		r.Field0 = append(r.Field0, 0)
	}
	if lvl > 0 && int(lvl) <= len(r.Field0) {
		r.Field0[lvl-1] = saturatingAdd(r.Field0[lvl-1], by)
	}
	if int(lvl) < len(r.Field0) {
		r.Field0 = r.Field0[:lvl]
	}
}

func (r CounterState) First() uint64 {
	if len(r.Field0) > 0 {
		return r.Field0[0]
	}
	return 1
}

func (r CounterState) Display(engine Engine, context Tracked, numbering Numbering) (Value, error) {
	return numbering.Apply(engine, context, r.Field0)
}

func (r CounterUpdateElem) New(key CounterKey, update CounterUpdate) CounterUpdateElem {
	return CounterUpdateElem{Key: key, Update: update}
}

func (r ManualPageCounter) New() ManualPageCounter {
	return ManualPageCounter{
		PhysicalField: NonZeroUsize(1),
		LogicalField:  1,
	}
}

func (r ManualPageCounter) Physical() NonZeroUsize {
	return r.PhysicalField
}

func (r ManualPageCounter) Logical() uint64 {
	return r.LogicalField
}

func (r *ManualPageCounter) Visit(engine Engine, page Frame) error {
	items := page.Items()
	for _, item := range items {
		switch it := item.(type) {
		case FrameItemGroup:
			err := r.Visit(engine, it.FrameField)
			if err != nil {
				return err
			}
		case FrameItemTag:
			tag, ok := it.V.(TagStart)
			if !ok {
				continue
			}
			elem, ok := tag.Elem.ToPacked().(PackedCounterUpdateElem)
			if !ok {
				continue
			}
			if _, isPage := elem.Key.(CounterKeyPage); isPage {
				state := CounterState{Field0: []uint64{r.LogicalField}}
				err := state.Update(engine, elem.Update)
				if err != nil {
					return err
				}
				r.LogicalField = state.First()
			}
		}
	}
	return nil
}

func (r *ManualPageCounter) Step() {
	r.PhysicalField = r.PhysicalField.SaturatingAdd(1)
	r.LogicalField++
}

func (r PackedCounterUpdate) Update() *CounterUpdate {
	return nil
}

// Helper functions

func counterKeyRepr(key CounterKey) string {
	switch k := key.(type) {
	case CounterKeyPage:
		return "page"
	case CounterKeySelector:
		return k.V.Repr()
	case CounterKeyStr:
		return k.V.Repr()
	}
	return ""
}

func (r Counter) matchingNumbering(engine Engine, context Tracked, loc Location, span Span) *Numbering {
	return nil
}

func saturatingAdd(a, b uint64) uint64 {
	result := a + b
	if result < a {
		return ^uint64(0) // max uint64
	}
	return result
}
