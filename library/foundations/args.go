package foundations

import (
	"fmt"
	"strings"
)

type Args struct {
	Span  Span
	Items []Arg
}

type ArgumentKey interface{ isArgumentKey() }

type ArgumentKeyIndex struct{ V int64 }
type ArgumentKeyName struct{ V Str }

func (ArgumentKeyIndex) isArgumentKey() {}
func (ArgumentKeyName) isArgumentKey() {}

type Arg struct {
	Span  Span
	Name  *Str
	Value Spanned
}

type IntoArgs interface {
	IntoArgs(fallback Span) Args
}

type I struct{}

func (r Arg) Repr() string {
	if r.Name != nil {
		return fmt.Sprintf("%s: %s", string(*r.Name), r.Value.V.Repr())
	}
	return r.Value.V.Repr()
}

func (r Args) New(span Span, values ImplIntoIterator) Args {
	// ImplIntoIterator is a placeholder for impl IntoIterator<Item = T: IntoValue>.
	// Cannot iterate the placeholder type, so return Args with just span set.
	return Args{Span: span}
}

func (r *Args) Spanned(span Span) Args {
	if r.Span.IsDetached() {
		r.Span = span
	}
	return *r
}

func (r Args) Remaining() uint {
	var count uint
	for _, item := range r.Items {
		if item.Name == nil {
			count++
		}
	}
	return count
}

func (r *Args) Insert(index uint, span Span, value Value) {
	arg := Arg{
		Span:  r.Span,
		Name:  nil,
		Value: Spanned{V: value, Span: span},
	}
	r.Items = append(r.Items, Arg{})
	copy(r.Items[index+1:], r.Items[index:])
	r.Items[index] = arg
}

func (r *Args) Push(span Span, value Value) {
	r.Items = append(r.Items, Arg{
		Span:  r.Span,
		Name:  nil,
		Value: Spanned{V: value, Span: span},
	})
}

func (r *Args) Eat() (interface{}, error) {
	for i := range r.Items {
		if r.Items[i].Name == nil {
			value := r.Items[i].Value.V
			r.Items = append(r.Items[:i], r.Items[i+1:]...)
			return value, nil
		}
	}
	return nil, nil
}

func (r *Args) Consume(n uint) ([]Arg, error) {
	var list []Arg
	i := 0
	for i < len(r.Items) && uint(len(list)) < n {
		if r.Items[i].Name == nil {
			list = append(list, r.Items[i])
			r.Items = append(r.Items[:i], r.Items[i+1:]...)
		} else {
			i++
		}
	}
	if uint(len(list)) < n {
		return nil, fmt.Errorf("not enough arguments")
	}
	return list, nil
}

func (r *Args) Expect(what string) (interface{}, error) {
	v, err := r.Eat()
	if err != nil {
		return nil, err
	}
	if v != nil {
		return v, nil
	}
	return nil, r.missingArgument(what)
}

func (r *Args) missingArgument(what string) error {
	for _, item := range r.Items {
		if item.Name == nil {
			continue
		}
		name := string(*item.Name)
		if name == what {
			return fmt.Errorf("the argument `%s` is positional", what)
		}
	}
	return fmt.Errorf("missing argument: %s", what)
}

func (r *Args) Find() (interface{}, error) {
	for i := range r.Items {
		if r.Items[i].Name == nil {
			value := r.Items[i].Value.V
			r.Items = append(r.Items[:i], r.Items[i+1:]...)
			return value, nil
		}
	}
	return nil, nil
}

func (r *Args) All() ([]interface{}, error) {
	var list []interface{}
	i := 0
	for i < len(r.Items) {
		if r.Items[i].Name == nil {
			list = append(list, r.Items[i].Value.V)
			r.Items = append(r.Items[:i], r.Items[i+1:]...)
		} else {
			i++
		}
	}
	return list, nil
}

func (r *Args) Named(name string) (interface{}, error) {
	var found interface{}
	i := 0
	for i < len(r.Items) {
		if r.Items[i].Name != nil && string(*r.Items[i].Name) == name {
			found = r.Items[i].Value.V
			r.Items = append(r.Items[:i], r.Items[i+1:]...)
		} else {
			i++
		}
	}
	return found, nil
}

func (r *Args) NamedOrFind(name string) (interface{}, error) {
	v, err := r.Named(name)
	if err != nil {
		return nil, err
	}
	if v != nil {
		return v, nil
	}
	return r.Find()
}

func (r *Args) Take() Args {
	items := r.Items
	r.Items = nil
	return Args{
		Span:  r.Span,
		Items: items,
	}
}

func (r Args) Finish() error {
	if len(r.Items) > 0 {
		arg := r.Items[0]
		if arg.Name != nil {
			return fmt.Errorf("unexpected argument: %s", string(*arg.Name))
		}
		return fmt.Errorf("unexpected argument")
	}
	return nil
}

func (r Args) IsEmpty() bool {
	return len(r.Items) == 0
}

func (r Args) Construct(args Args) Args {
	return args
}

func (r Args) Len() uint {
	return uint(len(r.Items))
}

func (r Args) At(key ArgumentKey, defaultVal *Value) (Value, error) {
	v := r.get(key)
	if v != nil {
		return *v, nil
	}
	if defaultVal != nil {
		return *defaultVal, nil
	}
	return nil, fmt.Errorf("%s", missingKeyNoDefault(key))
}

func (r Args) get(key ArgumentKey) *Value {
	switch k := key.(type) {
	case ArgumentKeyIndex:
		var positional []int
		for i, item := range r.Items {
			if item.Name == nil {
				positional = append(positional, i)
			}
		}
		var idx int
		if k.V < 0 {
			idx = len(positional) + int(k.V)
		} else {
			idx = int(k.V)
		}
		if idx >= 0 && idx < len(positional) {
			v := r.Items[positional[idx]].Value.V
			return &v
		}
	case ArgumentKeyName:
		for i := len(r.Items) - 1; i >= 0; i-- {
			if r.Items[i].Name != nil && *r.Items[i].Name == k.V {
				v := r.Items[i].Value.V
				return &v
			}
		}
	}
	return nil
}

func (r Args) ToPos() Array {
	var values Array
	for _, item := range r.Items {
		if item.Name == nil {
			values = append(values, item.Value.V)
		}
	}
	return values
}

func (r Args) ToNamed() Dict {
	d := make(Dict)
	for _, item := range r.Items {
		if item.Name != nil {
			d[*item.Name] = item.Value.V
		}
	}
	return d
}

func (r Args) Filter(engine Engine, context Tracked, test Func) (Args, error) {
	var result []Arg
	for _, arg := range r.Items {
		val, err := test.Call(&engine, context, arg.Value.V)
		if err != nil {
			return Args{}, err
		}
		boolVal, ok := val.(ValueBool)
		if !ok {
			return Args{}, fmt.Errorf("expected boolean, got %s", val.Repr())
		}
		if boolVal.V {
			result = append(result, arg)
		}
	}
	return Args{Span: r.Span, Items: result}, nil
}

func (r Args) Map(engine Engine, context Tracked, mapper Func) (Args, error) {
	var result []Arg
	for _, arg := range r.Items {
		mappedValue, err := mapper.Call(&engine, context, arg.Value.V)
		if err != nil {
			return Args{}, err
		}
		result = append(result, Arg{
			Span:  arg.Span,
			Name:  arg.Name,
			Value: Spanned{V: mappedValue, Span: Span{}},
		})
	}
	return Args{Span: r.Span, Items: result}, nil
}

func (r Args) Constructor() *NativeFuncData { return nil }

func (r Args) Scope() Scope { return Scope{} }

func (r Args) Repr() string {
	pieces := make([]string, len(r.Items))
	for i, item := range r.Items {
		pieces[i] = item.Repr()
	}
	inner := strings.Join(pieces, ", ")
	if len(pieces) == 0 {
		return "arguments()"
	}
	return fmt.Sprintf("arguments(%s)", inner)
}

func (r *Args) Add(rhs Args) Output {
	// Remove named items from self that also exist in rhs by name.
	i := 0
	for i < len(r.Items) {
		if r.Items[i].Name != nil {
			name := r.Items[i].Name
			found := false
			for _, rhsItem := range rhs.Items {
				if rhsItem.Name != nil && *rhsItem.Name == *name {
					found = true
					break
				}
			}
			if found {
				r.Items = append(r.Items[:i], r.Items[i+1:]...)
				continue
			}
		}
		i++
	}
	r.Items = append(r.Items, rhs.Items...)
	r.Span = Span{}
	return Output(*r)
}

func (r Args) IntoArgs(fallback Span) Args {
	if r.Span.IsDetached() {
		r.Span = fallback
	}
	return r
}

func (r I) IntoArgs(fallback Span) Args {
	return Args{Span: fallback}
}

func missingKeyNoDefault(key ArgumentKey) string {
	switch k := key.(type) {
	case ArgumentKeyIndex:
		return fmt.Sprintf("arguments do not contain key %d and no default value was specified", k.V)
	case ArgumentKeyName:
		return fmt.Sprintf("arguments do not contain key %s and no default value was specified", k.V.Repr())
	}
	return "arguments do not contain key and no default value was specified"
}
