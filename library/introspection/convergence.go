package introspection

import "fmt"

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
	MAXITERS  = 5
	ITERNAMES = [5]string{"iter (1)", "iter (2)", "iter (3)", "iter (4)", "iter (5)"}
)

func Analyze(world Tracked, routines Routines, introspectors [INSTANCES]Introspector, introspections []Introspection) []SourceDiagnostic {
	var diags []SourceDiagnostic
	for _, introspection := range introspections {
		if introspection.Field0 != nil {
			diag := introspection.Field0.Diagnose(world, routines, introspectors)
			if diag != nil {
				diags = append(diags, *diag)
			}
		}
	}
	if len(diags) > 0 {
		plural := ""
		if len(diags) > 1 {
			plural = "s"
		}
		summary := SourceDiagnostic{
			Message: "document did not converge within five attempts",
			Hints: []string{
				fmt.Sprintf("see %d additional warning%s for more details", len(diags), plural),
				"see https://typst.app/help/convergence for help",
			},
		}
		diags = append([]SourceDiagnostic{summary}, diags...)
	}
	return diags
}

func (r History) Converged() bool {
	if MAXITERS <= 0 || MAXITERS >= len(r.Field0) {
		return true
	}
	prev := r.Field0[MAXITERS-1]
	final := r.Field0[MAXITERS]
	return Hash128(prev) == Hash128(final)
}

func (r History) Map(f interface{}) History {
	result := History{}
	if fn, ok := f.(func(interface{}) interface{}); ok {
		for i, v := range r.Field0 {
			result.Field0[i] = fn(v)
		}
	}
	return result
}

func (r History) AsRef() History {
	return r
}

func (r History) FinalIntrospector() interface{} {
	if MAXITERS < len(r.Field0) {
		return r.Field0[MAXITERS]
	}
	return nil
}

func (r History) Hint(what string, f interface{}) string {
	hint := fmt.Sprintf("the following %s were observed:", what)
	fn, ok := f.(func(interface{}) string)
	if !ok {
		return hint
	}
	for i, val := range r.Field0 {
		var attempt string
		if i < MAXITERS {
			attempt = fmt.Sprintf("run %d", i+1)
		} else {
			attempt = "final"
		}
		output := fn(val)
		hint += fmt.Sprintf("\n- %s: %s", attempt, output)
	}
	return hint
}

func (r Introspection) New(inner interface{}) Introspection {
	if b, ok := inner.(DynBounds); ok {
		return Introspection{Field0: b}
	}
	return Introspection{}
}

func (r T) Diagnose(world Tracked, routines Routines, introspectors [INSTANCES]Introspector) *SourceDiagnostic {
	return nil
}

func (r T) DynEq(other Introspection) bool {
	if other.Field0 == nil {
		return false
	}
	return r == other.Field0
}

func (r T) DynHash(state DynHasher) {}
