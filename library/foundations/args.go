package foundations

// Many functions in this file are blocked because the fundamental types
// (Span, Spanned, Value, SourceResult, StrResult, Engine, Tracked, etc.)
// are still stubs/placeholders and don't support the operations needed.

type Args struct {
	Span  Span
	Items []Arg
}

type ArgumentKey int

type Arg struct {
	Span  Span
	Name  *Str
	Value Spanned
}

type IntoArgs interface{}

type I struct{}

// Blocked: Value.Repr() is unimplemented, Str type is placeholder.
func (r Arg) Repr() string { panic("unimplemented") }

// Blocked: ImplIntoIterator is undefined, can't iterate values.
func (r Args) New(span Span, values ImplIntoIterator) Args { panic("unimplemented") }

// Blocked: Span type is undefined in this package, no IsDetached() method.
func (r Args) Spanned(span Span) Args { panic("unimplemented") }

// Remaining returns the number of remaining positional arguments
// (those without a name).
func (r Args) Remaining() uint {
	count := uint(0)
	for _, item := range r.Items {
		if item.Name == nil {
			count++
		}
	}
	return count
}

// Blocked: Spanned type is undefined, can't construct Arg.Value.
func (r *Args) Insert(index uint, span Span, value Value) { panic("unimplemented") }

// Blocked: Spanned type is undefined, can't construct Arg.Value.
func (r *Args) Push(span Span, value Value) { panic("unimplemented") }

// Blocked: SourceResult is placeholder struct{}, FromValue trait not available.
func (r *Args) Eat() SourceResult { panic("unimplemented") }

// Blocked: SourceResult is placeholder struct{}, can't represent errors.
func (r *Args) Consume(n uint) SourceResult { panic("unimplemented") }

// Blocked: depends on Eat(), SourceResult is placeholder.
func (r *Args) Expect(what string) SourceResult { panic("unimplemented") }

// Blocked: FromValue.castable not available, SourceResult is placeholder.
func (r *Args) Find() SourceResult { panic("unimplemented") }

// Blocked: FromValue.castable not available, SourceResult is placeholder.
func (r *Args) All() SourceResult { panic("unimplemented") }

// Blocked: FromValue trait not available, SourceResult is placeholder.
func (r *Args) Named(name string) SourceResult { panic("unimplemented") }

// Blocked: depends on Named() and Find().
func (r *Args) NamedOrFind(name string) SourceResult { panic("unimplemented") }

// Take moves all arguments out into a new Args, leaving r empty.
func (r *Args) Take() Args {
	items := r.Items
	r.Items = nil
	return Args{Span: r.Span, Items: items}
}

// Blocked: SourceResult is placeholder struct{}, can't represent errors.
func (r Args) Finish() SourceResult { panic("unimplemented") }

// IsEmpty returns true if there are no positional or named arguments.
func (r Args) IsEmpty() bool {
	return len(r.Items) == 0
}

// Construct creates spreadable arguments in place by taking all args.
func (r Args) Construct(args Args) Args {
	return args.Take()
}

// Len returns the total number of arguments (positional and named).
func (r Args) Len() uint {
	return uint(len(r.Items))
}

// Blocked: ArgumentKey is placeholder int, can't distinguish Index vs Name.
func (r Args) At(key ArgumentKey, defaultVal *Value) StrResult { panic("unimplemented") }

// Blocked: Spanned type undefined, can't extract value from Arg.Value.
func (r Args) ToPos() Array { panic("unimplemented") }

// Blocked: Spanned type undefined, can't extract value from Arg.Value.
// Dict/IndexMap construction also unimplemented.
func (r Args) ToNamed() Dict { panic("unimplemented") }

// Blocked: Engine/Tracked/Func.Call not available.
func (r Args) Filter(engine Engine, context Tracked, test Func) SourceResult { panic("unimplemented") }

// Blocked: Engine/Tracked/Func.Call not available.
func (r Args) Map(engine Engine, context Tracked, mapper Func) SourceResult { panic("unimplemented") }

// Blocked: NativeFuncData construction requires scope/param infrastructure.
func (r Args) Constructor() *NativeFuncData { panic("unimplemented") }

// Blocked: Scope construction requires full scope infrastructure.
func (r Args) Scope() Scope { panic("unimplemented") }

// Blocked: Value.Repr() is unimplemented, PrettyArrayLike unavailable.
func (r Args) Repr() string { panic("unimplemented") }

// Blocked: Output type is undefined in this package.
func (r Args) Add(rhs Args) Output { panic("unimplemented") }

// Blocked: Span type undefined, can't call Spanned() method.
func (r Args) IntoArgs(fallback Span) Args { panic("unimplemented") }

// Blocked: ImplIntoIterator undefined, can't iterate to create Args.
func (r I) IntoArgs(fallback Span) Args { panic("unimplemented") }
