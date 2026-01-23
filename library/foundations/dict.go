package foundations

import "fmt"

type Dict struct {
	Field0 IndexMap
}

type ToDict struct {
	Field0 Dict
}

func NewDict() Dict {
	return Dict{Field0: NewIndexMap()}
}

func (r Dict) New() Dict {
	return NewDict()
}

func (r Dict) IsEmpty() bool {
	return r.Field0.Len() == 0
}

func (r Dict) Get(key string) (Value, error) {
	val, ok := r.Field0.Get(key)
	if !ok {
		return nil, fmt.Errorf("dictionary does not contain key \"%s\"", key)
	}
	return val, nil
}

func (r *Dict) AtMut(key string) (Value, error) {
	val, ok := r.Field0.Get(key)
	if !ok {
		return nil, fmt.Errorf("dictionary does not contain key \"%s\"; use `insert` to add or update values", key)
	}
	return val, nil
}

func (r *Dict) Take(key string) (Value, error) {
	val, ok := r.Field0.Remove(key)
	if !ok {
		return nil, fmt.Errorf("dictionary does not contain key \"%s\"", key)
	}
	return val, nil
}

func (r Dict) Contains(key string) bool {
	_, ok := r.Field0.Get(key)
	return ok
}

func (r *Dict) Clear() {
	r.Field0 = NewIndexMap()
}

func (r Dict) Iter() Iter {
	return Iter{}
}

func (r Dict) Finish(expected []string) error {
	keys := r.Field0.Keys()
	if len(keys) == 0 {
		return nil
	}
	expectedSet := make(map[string]bool, len(expected))
	for _, e := range expected {
		expectedSet[e] = true
	}
	var unexpected []string
	for _, k := range keys {
		if !expectedSet[k] {
			unexpected = append(unexpected, k)
		}
	}
	if len(unexpected) == 0 {
		return nil
	}
	return fmt.Errorf("%s", r.UnexpectedKeys(unexpected, expected))
}

func (r Dict) UnexpectedKeys(unexpected []string, hintExpected []string) string {
	var msg string
	if len(unexpected) == 1 {
		msg = fmt.Sprintf("unexpected key \"%s\"", unexpected[0])
	} else {
		msg = "unexpected keys "
		for i, k := range unexpected {
			if i > 0 {
				if i == len(unexpected)-1 {
					msg += " and "
				} else {
					msg += ", "
				}
			}
			msg += fmt.Sprintf("\"%s\"", k)
		}
	}
	if len(hintExpected) > 0 {
		msg += ", valid keys are "
		for i, k := range hintExpected {
			if i > 0 {
				if i == len(hintExpected)-1 {
					msg += " and "
				} else {
					msg += ", "
				}
			}
			msg += fmt.Sprintf("\"%s\"", k)
		}
	}
	return msg
}

func (r Dict) Construct(value ToDict) Dict {
	return value.Field0
}

func (r Dict) Len() uint {
	return uint(r.Field0.Len())
}

func (r Dict) At(key Str, defaultVal *Value) (Value, error) {
	val, ok := r.Field0.Get(string(key))
	if ok {
		return val, nil
	}
	if defaultVal != nil {
		return *defaultVal, nil
	}
	return nil, fmt.Errorf("dictionary does not contain key \"%s\" and no default value was specified", string(key))
}

func (r *Dict) Insert(key Str, value Value) {
	r.Field0.Set(string(key), value)
}

func (r *Dict) Remove(key Str, defaultVal *Value) (Value, error) {
	val, ok := r.Field0.Remove(string(key))
	if ok {
		return val, nil
	}
	if defaultVal != nil {
		return *defaultVal, nil
	}
	return nil, fmt.Errorf("dictionary does not contain key \"%s\"", string(key))
}

func (r Dict) Keys() Array {
	keys := r.Field0.Keys()
	result := make([]Value, 0, len(keys))
	for _, k := range keys {
		result = append(result, ValueStr{V: k})
	}
	return Array{Field0: result}
}

func (r Dict) Values() Array {
	values := r.Field0.Values()
	result := make([]Value, 0, len(values))
	for _, v := range values {
		result = append(result, v)
	}
	return Array{Field0: result}
}

func (r Dict) Pairs() Array {
	keys := r.Field0.Keys()
	result := make([]Value, 0, len(keys))
	for _, k := range keys {
		v, _ := r.Field0.Get(k)
		pair := Array{Field0: []Value{ValueStr{V: k}, v}}
		result = append(result, ValueArray{V: pair})
	}
	return Array{Field0: result}
}

func (r Dict) Filter(engine Engine, context Tracked, test Func) (Dict, error) {
	result := NewDict()
	keys := r.Field0.Keys()
	for _, k := range keys {
		v, _ := r.Field0.Get(k)
		res, err := test.Call(engine, context, []Value{v})
		if err != nil {
			return Dict{}, err
		}
		b, ok := res.(ValueBool)
		if !ok {
			return Dict{}, fmt.Errorf("expected boolean")
		}
		if b.V {
			result.Field0.Set(k, v)
		}
	}
	return result, nil
}

func (r Dict) Map(engine Engine, context Tracked, mapper Func) (Dict, error) {
	result := NewDict()
	keys := r.Field0.Keys()
	for _, k := range keys {
		v, _ := r.Field0.Get(k)
		mapped, err := mapper.Call(engine, context, []Value{v})
		if err != nil {
			return Dict{}, err
		}
		result.Field0.Set(k, mapped)
	}
	return result, nil
}

func (r Dict) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r Dict) Scope() Scope {
	return Scope{}
}

func (r Dict) Repr() string {
	if r.IsEmpty() {
		return "(:)"
	}
	const max = 40
	keys := r.Field0.Keys()
	var pieces []string
	for i, k := range keys {
		if i >= max {
			pieces = append(pieces, fmt.Sprintf(".. (%d pairs omitted)", len(keys)-max))
			break
		}
		v, _ := r.Field0.Get(k)
		pieces = append(pieces, fmt.Sprintf("%s: %s", k, ValueRepr(v)))
	}
	return PrettyArrayLike(pieces, false)
}

func (r *Dict) Add(rhs Dict) Output {
	result := NewDict()
	keys := r.Field0.Keys()
	for _, k := range keys {
		v, _ := r.Field0.Get(k)
		result.Field0.Set(k, v)
	}
	rhsKeys := rhs.Field0.Keys()
	for _, k := range rhsKeys {
		v, _ := rhs.Field0.Get(k)
		result.Field0.Set(k, v)
	}
	return Output{}
}

func (r *Dict) AddAssign(rhs Dict) {
	rhsKeys := rhs.Field0.Keys()
	for _, k := range rhsKeys {
		v, _ := rhs.Field0.Get(k)
		r.Field0.Set(k, v)
	}
}

func (r *Dict) Extend(iter interface{}) {
	if pairs, ok := iter.([][2]interface{}); ok {
		for _, pair := range pairs {
			if key, ok := pair[0].(string); ok {
				if val, ok := pair[1].(Value); ok {
					r.Field0.Set(key, val)
				}
			}
		}
	}
}
