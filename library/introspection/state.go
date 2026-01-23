package introspection

import "fmt"

type State struct {
	Key  Str
	Init Value
}

type StateUpdate interface{ isStateUpdate() }

type StateUpdateSet struct{ V Value }
type StateUpdateFunc struct{ V Func }

func (StateUpdateSet) isStateUpdate()  {}
func (StateUpdateFunc) isStateUpdate() {}

type StateUpdateElem struct {
	Key    Str
	Update StateUpdate
}

type StateAtIntrospection struct {
	state State
	loc   Location
	span  Span
}

type StateFinalIntrospection struct {
	state State
	span  Span
}

func (r State) New(key Str, init Value) State {
	return State{Key: key, Init: init}
}

func (r State) Select() Selector {
	return SelectWhere(StateUpdateElemElem(), r.Key)
}

func (r State) SelectAny() Selector {
	return StateUpdateElemSelect()
}

func (r State) Construct(key Str, init Value) State {
	return State{Key: key, Init: init}
}

func (r State) Get(engine Engine, context Tracked, span Span) (Value, error) {
	loc, err := context.Location()
	if err != nil {
		return nil, err
	}
	result := engine.Introspect(StateAtIntrospection{state: r, loc: loc, span: span})
	if val, ok := result.(Value); ok {
		return val, nil
	}
	if err, ok := result.(error); ok {
		return nil, err
	}
	return r.Init, nil
}

func (r State) At(engine Engine, context Tracked, span Span, selector LocatableSelector) (Value, error) {
	loc, err := selector.ResolveUnique(engine, context, span)
	if err != nil {
		return nil, err
	}
	result := engine.Introspect(StateAtIntrospection{state: r, loc: loc, span: span})
	if val, ok := result.(Value); ok {
		return val, nil
	}
	if err, ok := result.(error); ok {
		return nil, err
	}
	return r.Init, nil
}

func (r State) Final(engine Engine, context Tracked, span Span) (Value, error) {
	err := context.Introspect()
	if err != nil {
		return nil, err
	}
	result := engine.Introspect(StateFinalIntrospection{state: r, span: span})
	if val, ok := result.(Value); ok {
		return val, nil
	}
	if err, ok := result.(error); ok {
		return nil, err
	}
	return r.Init, nil
}

func (r State) Update(span Span, update StateUpdate) Content {
	elem := StateUpdateElem{Key: r.Key, Update: update}
	return elem.Pack().Spanned(span)
}

func (r State) Constructor() *NativeFuncData { return &NativeFuncData{} }

func (r State) Scope() Scope { return Scope{} }

func (r State) Repr() string {
	return fmt.Sprintf("state(%s, %s)", r.Key.Repr(), r.Init.Repr())
}

func (r StateAtIntrospection) Introspect(engine Engine, introspector Tracked) Output {
	intr, ok := introspector.(Introspector)
	if !ok {
		return Output{}
	}
	seq, err := stateSequence(r.state, engine, intr)
	if err != nil {
		return Output{Value: err}
	}
	offset := intr.QueryCountBefore(r.state.Select(), r.loc)
	if int(offset) < len(seq) {
		return Output{Value: seq[offset]}
	}
	if len(seq) > 0 {
		return Output{Value: seq[len(seq)-1]}
	}
	return Output{Value: r.state.Init}
}

func (r StateAtIntrospection) Diagnose(history History) SourceDiagnostic {
	return stateFormatConvergenceWarning(r.state, r.span, history)
}

func (r StateFinalIntrospection) Introspect(engine Engine, introspector Tracked) Output {
	intr, ok := introspector.(Introspector)
	if !ok {
		return Output{}
	}
	seq, err := stateSequence(r.state, engine, intr)
	if err != nil {
		return Output{Value: err}
	}
	if len(seq) > 0 {
		return Output{Value: seq[len(seq)-1]}
	}
	return Output{Value: r.state.Init}
}

func (r StateFinalIntrospection) Diagnose(history History) SourceDiagnostic {
	return stateFormatConvergenceWarning(r.state, r.span, history)
}

func (r StateUpdateElem) New(key Str, update StateUpdate) StateUpdateElem {
	return StateUpdateElem{Key: key, Update: update}
}

func stateSequence(state State, engine Engine, introspector Introspector) ([]Value, error) {
	current := state.Init
	stops := []Value{current}

	elems := introspector.Query(state.Select())
	for _, elem := range elems {
		packed := elem.ToPacked()
		if packed == nil {
			continue
		}
		if sue, ok := packed.(StateUpdateElem); ok {
			switch u := sue.Update.(type) {
			case StateUpdateSet:
				current = u.V
			case StateUpdateFunc:
				result, err := u.V.Call(engine, ContextNone().Track(), []Value{current})
				if err != nil {
					return nil, err
				}
				if val, ok := result.(Value); ok {
					current = val
				}
			}
			stops = append(stops, current)
		}
	}

	return stops, nil
}

func stateFormatConvergenceWarning(state State, span Span, history History) SourceDiagnostic {
	msg := fmt.Sprintf("value of `state(%s)` did not converge", state.Key.Repr())
	hint := history.Hint("values", nil)
	return SourceDiagnostic{
		Message: msg,
		Hints: []string{
			hint,
			"see https://typst.app/help/state-convergence for help",
		},
	}
}
