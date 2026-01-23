package introspection


type Counter struct {
	Field0 CounterKey
}

type CounterKey interface { isCounterKey() }

type CounterKeyPage struct{}
type CounterKeySelector struct { V Selector }
type CounterKeyStr struct { V Str }

func (CounterKeyPage) isCounterKey() {}
func (CounterKeySelector) isCounterKey() {}
func (CounterKeyStr) isCounterKey() {}

type CounterUpdate interface { isCounterUpdate() }

type CounterUpdateSet struct { V CounterState }
type CounterUpdateStep struct { V NonZeroUsize }
type CounterUpdateFunc struct { V Func }

func (CounterUpdateSet) isCounterUpdate() {}
func (CounterUpdateStep) isCounterUpdate() {}
func (CounterUpdateFunc) isCounterUpdate() {}

type Count interface {
	Update() *CounterUpdate
}

type CounterState struct {
	Field0 []uint64
}

type CounterUpdateElem struct {
	Key CounterKey
	Update CounterUpdate
}

type CounterDisplayElem struct {
	Counter Counter
	Numbering Smart
	Both bool
}

type ManualPageCounter struct {
	PhysicalField NonZeroUsize
	LogicalField uint64
}

type CounterAtIntrospection struct{}

type CounterBothIntrospection struct{}

type CounterFinalIntrospection struct{}

type PackedCounterUpdate struct{}


var COUNTERDISPLAYRULE = 0

func (r Counter) New(key CounterKey) Counter { panic("unimplemented") }

func (r Counter) Of(funcVal Element) Counter { panic("unimplemented") }

func (r Counter) SelectAny() Selector { panic("unimplemented") }

func (r Counter) Select() Selector { panic("unimplemented") }

func (r Counter) IsPage() bool { panic("unimplemented") }

func (r Counter) DisplayAt(engine Engine, loc Location, styles StyleChain, numbering Numbering, span Span) (Content, error) { panic("unimplemented") }

func (r Counter) Construct(key CounterKey) Counter { panic("unimplemented") }

func (r Counter) Get(engine Engine, context Tracked, span Span) (CounterState, error) { panic("unimplemented") }

func (r Counter) Display(engine Engine, context Tracked, span Span, numbering Smart, at Smart, both bool) (Value, error) { panic("unimplemented") }

func (r Counter) At(engine Engine, context Tracked, span Span, selector LocatableSelector) (CounterState, error) { panic("unimplemented") }

func (r Counter) Final(engine Engine, context Tracked, span Span) (CounterState, error) { panic("unimplemented") }

func (r Counter) Step(span Span, level NonZeroUsize) Content { panic("unimplemented") }

func (r Counter) Update(span Span, update CounterUpdate) Content { panic("unimplemented") }

func (r Counter) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Counter) Scope() Scope { panic("unimplemented") }

func (r Counter) Repr() string { panic("unimplemented") }

func (r CounterAtIntrospection) Introspect(engine Engine, introspector Tracked) Output { panic("unimplemented") }

func (r CounterAtIntrospection) Diagnose(history History) SourceDiagnostic { panic("unimplemented") }

func (r CounterBothIntrospection) Introspect(engine Engine, introspector Tracked) Output { panic("unimplemented") }

func (r CounterBothIntrospection) Diagnose(history History) SourceDiagnostic { panic("unimplemented") }

func (r CounterDisplayElem) New(counter Counter, numbering Smart, both bool) CounterDisplayElem { panic("unimplemented") }

func (r CounterFinalIntrospection) Introspect(engine Engine, introspector Tracked) Output { panic("unimplemented") }

func (r CounterFinalIntrospection) Diagnose(history History) SourceDiagnostic { panic("unimplemented") }

func (r CounterState) Init(page bool) CounterState { panic("unimplemented") }

func (r *CounterState) Update(engine Engine, update CounterUpdate) error { panic("unimplemented") }

func (r *CounterState) Step(level NonZeroUsize, by uint64) {}

func (r CounterState) First() uint64 { panic("unimplemented") }

func (r CounterState) Display(engine Engine, context Tracked, numbering Numbering) (Value, error) { panic("unimplemented") }

func (r CounterUpdateElem) New(key CounterKey, update CounterUpdate) CounterUpdateElem { panic("unimplemented") }

func (r ManualPageCounter) New() ManualPageCounter { panic("unimplemented") }

func (r ManualPageCounter) Physical() NonZeroUsize { panic("unimplemented") }

func (r ManualPageCounter) Logical() uint64 { panic("unimplemented") }

func (r *ManualPageCounter) Visit(engine Engine, page Frame) error { panic("unimplemented") }

func (r *ManualPageCounter) Step() {}

func (r PackedCounterUpdate) Update() *CounterUpdate { panic("unimplemented") }
