package foundations

type Array struct {
	Field0 []Value
}

type ToArray struct {
	Field0 Array
}

type OneOrMultiple struct {
	Field0 []interface{}
}

func (r Array) New() Array { panic("unimplemented") }

func (r Array) WithCapacity(capacity uint) Array { panic("unimplemented") }

func (r Array) IsEmpty() bool { panic("unimplemented") }

func (r Array) AsSlice() []Value { panic("unimplemented") }

func (r Array) Iter() Iter { panic("unimplemented") }

func (r Array) FirstMut() StrResult { panic("unimplemented") }

func (r Array) LastMut() StrResult { panic("unimplemented") }

func (r Array) AtMut(index int64) StrResult { panic("unimplemented") }

func (r Array) Repeat(n uint) StrResult { panic("unimplemented") }

func (r Array) Construct(value ToArray) Array { panic("unimplemented") }

func (r Array) Len() uint { panic("unimplemented") }

func (r Array) First(defaultVal *Value) StrResult { panic("unimplemented") }

func (r Array) Last(defaultVal *Value) StrResult { panic("unimplemented") }

func (r Array) At(index int64, defaultVal *Value) StrResult { panic("unimplemented") }

func (r Array) Push(value Value) {}

func (r Array) Pop() StrResult { panic("unimplemented") }

func (r Array) Insert(index int64, value Value) StrResult { panic("unimplemented") }

func (r Array) Remove(index int64, defaultVal *Value) StrResult { panic("unimplemented") }

func (r Array) Slice(start int64, end *int64, count *int64) StrResult { panic("unimplemented") }

func (r Array) Contains(value Value) bool { panic("unimplemented") }

func (r Array) Find(engine Engine, context Tracked, searcher Func) SourceResult {
	panic("unimplemented")
}

func (r Array) Position(engine Engine, context Tracked, searcher Func) SourceResult {
	panic("unimplemented")
}

func (r Array) Range(args Args, step NonZeroI64) SourceResult { panic("unimplemented") }

func (r Array) Filter(engine Engine, context Tracked, test Func) SourceResult { panic("unimplemented") }

func (r Array) Map(engine Engine, context Tracked, mapper Func) SourceResult { panic("unimplemented") }

func (r Array) Enumerate(start int64) StrResult { panic("unimplemented") }

func (r Array) Zip(args Args, exact bool) SourceResult { panic("unimplemented") }

func (r Array) Fold(engine Engine, context Tracked, init Value, folder Func) SourceResult {
	panic("unimplemented")
}

func (r Array) Sum(defaultVal *Value) HintedStrResult { panic("unimplemented") }

func (r Array) Product(defaultVal *Value) HintedStrResult { panic("unimplemented") }

func (r Array) Any(engine Engine, context Tracked, test Func) SourceResult { panic("unimplemented") }

func (r Array) All(engine Engine, context Tracked, test Func) SourceResult { panic("unimplemented") }

func (r Array) Flatten() Array { panic("unimplemented") }

func (r Array) Rev() Array { panic("unimplemented") }

func (r Array) Split(at Value) Array { panic("unimplemented") }

func (r Array) Join(separator *Value, last *Value, defaultVal *Value) StrResult {
	panic("unimplemented")
}

func (r Array) Intersperse(separator Value) Array { panic("unimplemented") }

func (r Array) Chunks(chunkSize NonZeroUsize, exact bool) Array { panic("unimplemented") }

func (r Array) Windows(windowSize NonZeroUsize) Array { panic("unimplemented") }

func (r Array) Sorted(engine Engine, context Tracked, span Span, key *Func, by *Func) SourceResult {
	panic("unimplemented")
}

func (r Array) Dedup(engine Engine, context Tracked, key *Func) SourceResult { panic("unimplemented") }

func (r Array) ToDict() StrResult { panic("unimplemented") }

func (r Array) Reduce(engine Engine, context Tracked, reducer Func) SourceResult {
	panic("unimplemented")
}

func (r Array) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Array) Scope() Scope { panic("unimplemented") }

func (r Array) Repr() string { panic("unimplemented") }

func (r Array) Add(rhs Array) Output { panic("unimplemented") }

func (r Array) AddAssign(rhs Array) {}

func (r Array) Extend(iter interface{}) {}
