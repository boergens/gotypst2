package introspection


type State struct {
	Key Str
	Init Value
}

type StateUpdate interface { isStateUpdate() }

type StateUpdateSet struct { V Value }
type StateUpdateFunc struct { V Func }

func (StateUpdateSet) isStateUpdate() {}
func (StateUpdateFunc) isStateUpdate() {}

type StateUpdateElem struct {
	Key Str
	Update StateUpdate
}

type StateAtIntrospection struct{}

type StateFinalIntrospection struct{}

func (r State) New(key Str, init Value) State { panic("unimplemented") }

func (r State) Select() Selector { panic("unimplemented") }

func (r State) SelectAny() Selector { panic("unimplemented") }

func (r State) Construct(key Str, init Value) State { panic("unimplemented") }

func (r State) Get(engine Engine, context Tracked, span Span) (Value, error) { panic("unimplemented") }

func (r State) At(engine Engine, context Tracked, span Span, selector LocatableSelector) (Value, error) { panic("unimplemented") }

func (r State) Final(engine Engine, context Tracked, span Span) (Value, error) { panic("unimplemented") }

func (r State) Update(span Span, update StateUpdate) Content { panic("unimplemented") }

func (r State) Constructor() *NativeFuncData { panic("unimplemented") }

func (r State) Scope() Scope { panic("unimplemented") }

func (r State) Repr() string { panic("unimplemented") }

func (r StateAtIntrospection) Introspect(engine Engine, introspector Tracked) Output { panic("unimplemented") }

func (r StateAtIntrospection) Diagnose(history History) SourceDiagnostic { panic("unimplemented") }

func (r StateFinalIntrospection) Introspect(engine Engine, introspector Tracked) Output { panic("unimplemented") }

func (r StateFinalIntrospection) Diagnose(history History) SourceDiagnostic { panic("unimplemented") }

func (r StateUpdateElem) New(key Str, update StateUpdate) StateUpdateElem { panic("unimplemented") }
