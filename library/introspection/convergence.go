package introspection


type Introspect interface {
	Introspect(engine Engine, introspector Tracked) Output
	Diagnose(history History) SourceDiagnostic
}

type Introspection struct {
	Field0 DynBounds
}

type History struct {
	Field0 [INSTANCES]interface{}
}

type T struct{}


var (
	MAXITERS = 0
	ITERNAMES = 0
)

func Analyze(world Tracked, routines Routines, introspectors [INSTANCES]Introspector, introspections []Introspection) []SourceDiagnostic { panic("unimplemented") }

func (r History) Converged() bool { panic("unimplemented") }

func (r History) Map(f interface{}) History { panic("unimplemented") }

func (r History) AsRef() History { panic("unimplemented") }

func (r History) FinalIntrospector() interface{} { panic("unimplemented") }

func (r History) Hint(what string, f interface{}) string { panic("unimplemented") }

func (r Introspection) New(inner interface{}) Introspection { panic("unimplemented") }

func (r T) Diagnose(world Tracked, routines Routines, introspectors [INSTANCES]Introspector) *SourceDiagnostic { panic("unimplemented") }

func (r T) DynEq(other Introspection) bool { panic("unimplemented") }

func (r T) DynHash(state DynHasher) {}
