package foundations


type Dict struct {
	Field0 IndexMap
}

type ToDict struct {
	Field0 Dict
}

func (r Dict) New() Dict { panic("unimplemented") }

func (r Dict) IsEmpty() bool { panic("unimplemented") }

func (r Dict) Get(key string) (Value, error) { panic("unimplemented") }

func (r *Dict) AtMut(key string) (Value, error) { panic("unimplemented") }

func (r *Dict) Take(key string) (Value, error) { panic("unimplemented") }

func (r Dict) Contains(key string) bool { panic("unimplemented") }

func (r *Dict) Clear() {}

func (r Dict) Iter() Iter { panic("unimplemented") }

func (r Dict) Finish(expected []string) error { panic("unimplemented") }

func (r Dict) UnexpectedKeys(unexpected []string, hintExpected []string) string { panic("unimplemented") }

func (r Dict) Construct(value ToDict) Dict { panic("unimplemented") }

func (r Dict) Len() uint { panic("unimplemented") }

func (r Dict) At(key Str, defaultVal *Value) (Value, error) { panic("unimplemented") }

func (r *Dict) Insert(key Str, value Value) {}

func (r *Dict) Remove(key Str, defaultVal *Value) (Value, error) { panic("unimplemented") }

func (r Dict) Keys() Array { panic("unimplemented") }

func (r Dict) Values() Array { panic("unimplemented") }

func (r Dict) Pairs() Array { panic("unimplemented") }

func (r Dict) Filter(engine Engine, context Tracked, test Func) (Dict, error) { panic("unimplemented") }

func (r Dict) Map(engine Engine, context Tracked, mapper Func) (Dict, error) { panic("unimplemented") }

func (r Dict) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Dict) Scope() Scope { panic("unimplemented") }

func (r Dict) Repr() string { panic("unimplemented") }

func (r *Dict) Add(rhs Dict) Output { panic("unimplemented") }

func (r *Dict) AddAssign(rhs Dict) {}

func (r *Dict) Extend(iter interface{}) {}
