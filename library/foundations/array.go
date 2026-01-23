package foundations

import (
	"fmt"
	"sort"
)

type Array struct {
	Field0 []Value
}

type ToArray struct {
	Field0 Array
}

type OneOrMultiple struct {
	Field0 []interface{}
}

func (r Array) New() Array {
	return Array{}
}

func (r Array) WithCapacity(capacity uint) Array {
	return Array{Field0: make([]Value, 0, capacity)}
}

func (r Array) IsEmpty() bool {
	return len(r.Field0) == 0
}

func (r Array) AsSlice() []Value {
	return r.Field0
}

func (r Array) Iter() Iter {
	return Iter{}
}

func (r *Array) FirstMut() (Value, error) {
	if len(r.Field0) == 0 {
		return nil, fmt.Errorf("array is empty")
	}
	return r.Field0[0], nil
}

func (r *Array) LastMut() (Value, error) {
	if len(r.Field0) == 0 {
		return nil, fmt.Errorf("array is empty")
	}
	return r.Field0[len(r.Field0)-1], nil
}

func (r *Array) AtMut(index int64) (Value, error) {
	i, ok := r.locateOpt(index, false)
	if !ok {
		return nil, fmt.Errorf("array index out of bounds (index: %d, len: %d)", index, len(r.Field0))
	}
	return r.Field0[i], nil
}

func (r Array) locate(index int64, endOk bool) (uint, error) {
	i, ok := r.locateOpt(index, endOk)
	if !ok {
		return 0, fmt.Errorf("array index out of bounds (index: %d, len: %d)", index, len(r.Field0))
	}
	return i, nil
}

func (r Array) locateOpt(index int64, endOk bool) (uint, bool) {
	var wrapped int64
	if index >= 0 {
		wrapped = index
	} else {
		wrapped = int64(len(r.Field0)) + index
		if wrapped < 0 {
			return 0, false
		}
	}
	limit := uint(len(r.Field0))
	if endOk {
		limit++
	}
	if uint(wrapped) < limit {
		return uint(wrapped), true
	}
	return 0, false
}

func (r Array) Repeat(n uint) (Array, error) {
	count := uint(len(r.Field0)) * n
	if n > 0 && count/n != uint(len(r.Field0)) {
		return Array{}, fmt.Errorf("cannot repeat this array %d times", n)
	}
	result := make([]Value, 0, count)
	for i := uint(0); i < n; i++ {
		result = append(result, r.Field0...)
	}
	return Array{Field0: result}, nil
}

func (r Array) Construct(value ToArray) Array {
	return value.Field0
}

func (r Array) Len() uint {
	return uint(len(r.Field0))
}

func (r Array) First(defaultVal *Value) (Value, error) {
	if len(r.Field0) > 0 {
		return r.Field0[0], nil
	}
	if defaultVal != nil {
		return *defaultVal, nil
	}
	return nil, fmt.Errorf("array is empty")
}

func (r Array) Last(defaultVal *Value) (Value, error) {
	if len(r.Field0) > 0 {
		return r.Field0[len(r.Field0)-1], nil
	}
	if defaultVal != nil {
		return *defaultVal, nil
	}
	return nil, fmt.Errorf("array is empty")
}

func (r Array) At(index int64, defaultVal *Value) (Value, error) {
	i, ok := r.locateOpt(index, false)
	if ok {
		return r.Field0[i], nil
	}
	if defaultVal != nil {
		return *defaultVal, nil
	}
	return nil, fmt.Errorf("array index out of bounds (index: %d, len: %d) and no default value was specified", index, len(r.Field0))
}

func (r *Array) Push(value Value) {
	r.Field0 = append(r.Field0, value)
}

func (r *Array) Pop() (Value, error) {
	if len(r.Field0) == 0 {
		return nil, fmt.Errorf("array is empty")
	}
	last := r.Field0[len(r.Field0)-1]
	r.Field0 = r.Field0[:len(r.Field0)-1]
	return last, nil
}

func (r *Array) Insert(index int64, value Value) error {
	i, err := r.locate(index, true)
	if err != nil {
		return err
	}
	r.Field0 = append(r.Field0, nil)
	copy(r.Field0[i+1:], r.Field0[i:])
	r.Field0[i] = value
	return nil
}

func (r *Array) Remove(index int64, defaultVal *Value) (Value, error) {
	i, ok := r.locateOpt(index, false)
	if ok {
		val := r.Field0[i]
		r.Field0 = append(r.Field0[:i], r.Field0[i+1:]...)
		return val, nil
	}
	if defaultVal != nil {
		return *defaultVal, nil
	}
	return nil, fmt.Errorf("array index out of bounds (index: %d, len: %d) and no default value was specified", index, len(r.Field0))
}

func (r Array) Slice(start int64, end *int64, count *int64) (Array, error) {
	if end != nil && count != nil {
		return Array{}, fmt.Errorf("`end` and `count` are mutually exclusive")
	}
	startIdx, err := r.locate(start, true)
	if err != nil {
		return Array{}, err
	}
	var endVal int64
	if end != nil {
		endVal = *end
	} else if count != nil {
		endVal = int64(startIdx) + *count
	} else {
		endVal = int64(len(r.Field0))
	}
	endIdx, err := r.locate(endVal, true)
	if err != nil {
		return Array{}, err
	}
	if endIdx < startIdx {
		endIdx = startIdx
	}
	result := make([]Value, endIdx-startIdx)
	copy(result, r.Field0[startIdx:endIdx])
	return Array{Field0: result}, nil
}

func (r Array) Contains(value Value) bool {
	for _, v := range r.Field0 {
		if OpsEqual(v, value) {
			return true
		}
	}
	return false
}

func (r Array) Find(engine Engine, context Tracked, searcher Func) (*Value, error) {
	for _, item := range r.Field0 {
		result, err := searcher.Call(engine, context, []Value{item})
		if err != nil {
			return nil, err
		}
		b, ok := result.(ValueBool)
		if !ok {
			return nil, fmt.Errorf("expected boolean")
		}
		if b.V {
			val := item
			return &val, nil
		}
	}
	return nil, nil
}

func (r Array) Position(engine Engine, context Tracked, searcher Func) (*int64, error) {
	for i, item := range r.Field0 {
		result, err := searcher.Call(engine, context, []Value{item})
		if err != nil {
			return nil, err
		}
		b, ok := result.(ValueBool)
		if !ok {
			return nil, fmt.Errorf("expected boolean")
		}
		if b.V {
			idx := int64(i)
			return &idx, nil
		}
	}
	return nil, nil
}

func (r Array) Range(args Args, step NonZeroI64) (Array, error) {
	first, err := args.Expect("end")
	if err != nil {
		return Array{}, err
	}
	firstInt := first.(ValueInt).V

	var start, end int64
	second, err := args.Eat()
	if err != nil {
		return Array{}, err
	}
	if second != nil {
		start = firstInt
		end = second.(ValueInt).V
	} else {
		start = 0
		end = firstInt
	}

	stepVal := step.Get()
	var result []Value
	x := start
	for {
		if stepVal > 0 && x >= end {
			break
		}
		if stepVal < 0 && x <= end {
			break
		}
		result = append(result, ValueInt{V: x})
		x += stepVal
	}
	return Array{Field0: result}, nil
}

func (r Array) Filter(engine Engine, context Tracked, test Func) (Array, error) {
	var kept []Value
	for _, item := range r.Field0 {
		result, err := test.Call(engine, context, []Value{item})
		if err != nil {
			return Array{}, err
		}
		b, ok := result.(ValueBool)
		if !ok {
			return Array{}, fmt.Errorf("expected boolean")
		}
		if b.V {
			kept = append(kept, item)
		}
	}
	return Array{Field0: kept}, nil
}

func (r Array) Map(engine Engine, context Tracked, mapper Func) (Array, error) {
	result := make([]Value, 0, len(r.Field0))
	for _, item := range r.Field0 {
		mapped, err := mapper.Call(engine, context, []Value{item})
		if err != nil {
			return Array{}, err
		}
		result = append(result, mapped)
	}
	return Array{Field0: result}, nil
}

func (r Array) Enumerate(start int64) (Array, error) {
	result := make([]Value, 0, len(r.Field0))
	for i, value := range r.Field0 {
		idx := start + int64(i)
		if int64(i) > 0 && idx < start {
			return Array{}, fmt.Errorf("array index is too large")
		}
		pair := Array{Field0: []Value{ValueInt{V: idx}, value}}
		result = append(result, ValueArray{V: pair})
	}
	return Array{Field0: result}, nil
}

func (r Array) Zip(args Args, exact bool) (Array, error) {
	remaining := args.Remaining()

	// Fast path for no other arrays.
	if remaining == 0 {
		result := make([]Value, 0, len(r.Field0))
		for _, item := range r.Field0 {
			result = append(result, ValueArray{V: Array{Field0: []Value{item}}})
		}
		return Array{Field0: result}, nil
	}

	// Fast path for one other array.
	if remaining == 1 {
		other, err := args.ExpectArray("others")
		if err != nil {
			return Array{}, err
		}
		if exact && r.Len() != other.Len() {
			return Array{}, fmt.Errorf("second array has different length (%d) from first array (%d)", other.Len(), r.Len())
		}
		minLen := len(r.Field0)
		if len(other.Field0) < minLen {
			minLen = len(other.Field0)
		}
		result := make([]Value, 0, minLen)
		for i := 0; i < minLen; i++ {
			pair := Array{Field0: []Value{r.Field0[i], other.Field0[i]}}
			result = append(result, ValueArray{V: pair})
		}
		return Array{Field0: result}, nil
	}

	// General case with multiple arrays.
	arrays, err := args.AllArrays()
	if err != nil {
		return Array{}, err
	}
	if exact {
		for _, arr := range arrays {
			if arr.Len() != r.Len() {
				return Array{}, fmt.Errorf("array has different length (%d) from first array (%d)", arr.Len(), r.Len())
			}
		}
	}

	var out []Value
	iterators := make([]int, len(arrays))
	for idx, item := range r.Field0 {
		row := make([]Value, 0, 1+len(arrays))
		row = append(row, item)
		done := false
		for ai, arr := range arrays {
			if iterators[ai]+idx >= len(arr.Field0) {
				done = true
				break
			}
			row = append(row, arr.Field0[idx])
		}
		if done {
			break
		}
		out = append(out, ValueArray{V: Array{Field0: row}})
	}
	_ = iterators
	return Array{Field0: out}, nil
}

func (r Array) Fold(engine Engine, context Tracked, init Value, folder Func) (Value, error) {
	acc := init
	for _, item := range r.Field0 {
		var err error
		acc, err = folder.Call(engine, context, []Value{acc, item})
		if err != nil {
			return nil, err
		}
	}
	return acc, nil
}

func (r Array) Sum(defaultVal *Value) (Value, error) {
	if len(r.Field0) == 0 {
		if defaultVal != nil {
			return *defaultVal, nil
		}
		return nil, fmt.Errorf("cannot calculate sum of empty array with no default")
	}
	acc := r.Field0[0]
	for _, item := range r.Field0[1:] {
		var err error
		acc, err = OpsAdd(acc, item)
		if err != nil {
			return nil, err
		}
	}
	return acc, nil
}

func (r Array) Product(defaultVal *Value) (Value, error) {
	if len(r.Field0) == 0 {
		if defaultVal != nil {
			return *defaultVal, nil
		}
		return nil, fmt.Errorf("cannot calculate product of empty array with no default")
	}
	acc := r.Field0[0]
	for _, item := range r.Field0[1:] {
		var err error
		acc, err = OpsMul(acc, item)
		if err != nil {
			return nil, err
		}
	}
	return acc, nil
}

func (r Array) Any(engine Engine, context Tracked, test Func) (bool, error) {
	for _, item := range r.Field0 {
		result, err := test.Call(engine, context, []Value{item})
		if err != nil {
			return false, err
		}
		b, ok := result.(ValueBool)
		if !ok {
			return false, fmt.Errorf("expected boolean")
		}
		if b.V {
			return true, nil
		}
	}
	return false, nil
}

func (r Array) All(engine Engine, context Tracked, test Func) (bool, error) {
	for _, item := range r.Field0 {
		result, err := test.Call(engine, context, []Value{item})
		if err != nil {
			return false, err
		}
		b, ok := result.(ValueBool)
		if !ok {
			return false, fmt.Errorf("expected boolean")
		}
		if !b.V {
			return false, nil
		}
	}
	return true, nil
}

func (r Array) Flatten() Array {
	flat := make([]Value, 0, len(r.Field0))
	for _, item := range r.Field0 {
		if nested, ok := item.(ValueArray); ok {
			flat = append(flat, nested.V.Flatten().Field0...)
		} else {
			flat = append(flat, item)
		}
	}
	return Array{Field0: flat}
}

func (r Array) Rev() Array {
	n := len(r.Field0)
	result := make([]Value, n)
	for i, v := range r.Field0 {
		result[n-1-i] = v
	}
	return Array{Field0: result}
}

func (r Array) Split(at Value) Array {
	var result []Value
	var current []Value
	for _, v := range r.Field0 {
		if OpsEqual(v, at) {
			result = append(result, ValueArray{V: Array{Field0: current}})
			current = nil
		} else {
			current = append(current, v)
		}
	}
	result = append(result, ValueArray{V: Array{Field0: current}})
	return Array{Field0: result}
}

func (r Array) Join(separator *Value, last *Value, defaultVal *Value) (Value, error) {
	length := len(r.Field0)
	if defaultVal != nil && length == 0 {
		return *defaultVal, nil
	}

	sep := Value(ValueNone{})
	if separator != nil {
		sep = *separator
	}

	var lastSep *Value
	if last != nil {
		cp := *last
		lastSep = &cp
	}

	var result Value = ValueNone{}
	for i, value := range r.Field0 {
		if i > 0 {
			if i+1 == length && lastSep != nil {
				var err error
				result, err = OpsJoin(result, *lastSep)
				if err != nil {
					return nil, err
				}
				lastSep = nil
			} else {
				var err error
				result, err = OpsJoin(result, sep)
				if err != nil {
					return nil, err
				}
			}
		}
		var err error
		result, err = OpsJoin(result, value)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

func (r Array) Intersperse(separator Value) Array {
	n := len(r.Field0)
	if n == 0 {
		return Array{}
	}
	size := 2*n - 1
	result := make([]Value, 0, size)
	for i, v := range r.Field0 {
		if i > 0 {
			result = append(result, separator)
		}
		result = append(result, v)
	}
	return Array{Field0: result}
}

func (r Array) Chunks(chunkSize NonZeroUsize, exact bool) Array {
	size := chunkSize.Get()
	var result []Value
	for i := uint(0); i < uint(len(r.Field0)); i += size {
		end := i + size
		if end > uint(len(r.Field0)) {
			if exact {
				break
			}
			end = uint(len(r.Field0))
		}
		chunk := make([]Value, end-i)
		copy(chunk, r.Field0[i:end])
		result = append(result, ValueArray{V: Array{Field0: chunk}})
	}
	return Array{Field0: result}
}

func (r Array) Windows(windowSize NonZeroUsize) Array {
	size := windowSize.Get()
	if uint(len(r.Field0)) < size {
		return Array{}
	}
	var result []Value
	for i := uint(0); i+size <= uint(len(r.Field0)); i++ {
		window := make([]Value, size)
		copy(window, r.Field0[i:i+size])
		result = append(result, ValueArray{V: Array{Field0: window}})
	}
	return Array{Field0: result}
}

func (r Array) Sorted(engine Engine, context Tracked, span Span, key *Func, by *Func) (Array, error) {
	if by != nil {
		// Sort with custom comparison function.
		type indexedValue struct {
			index int
			value Value
		}
		vec := make([]indexedValue, len(r.Field0))
		for i, v := range r.Field0 {
			vec[i] = indexedValue{index: i, value: v}
		}

		var sortErr error
		sort.SliceStable(vec, func(a, b int) bool {
			if sortErr != nil {
				return false
			}
			x := vec[a].value
			y := vec[b].value
			if key != nil {
				var err error
				x, err = key.Call(engine, context, []Value{x})
				if err != nil {
					sortErr = err
					return false
				}
				y, err = key.Call(engine, context, []Value{y})
				if err != nil {
					sortErr = err
					return false
				}
			}

			if vec[a].index < vec[b].index {
				result, err := by.Call(engine, context, []Value{x, y})
				if err != nil {
					sortErr = err
					return false
				}
				bv, ok := result.(ValueBool)
				if !ok {
					sortErr = fmt.Errorf("expected boolean from `by` function, got %T", result)
					return false
				}
				return bv.V
			}
			result, err := by.Call(engine, context, []Value{y, x})
			if err != nil {
				sortErr = err
				return false
			}
			bv, ok := result.(ValueBool)
			if !ok {
				sortErr = fmt.Errorf("expected boolean from `by` function, got %T", result)
				return false
			}
			return !bv.V
		})
		if sortErr != nil {
			return Array{}, sortErr
		}

		result := make([]Value, len(vec))
		for i, iv := range vec {
			result[i] = iv.value
		}
		return Array{Field0: result}, nil
	}

	// Sort with default comparison.
	vec := make([]Value, len(r.Field0))
	copy(vec, r.Field0)

	var sortErr error
	sort.SliceStable(vec, func(a, b int) bool {
		if sortErr != nil {
			return false
		}
		x := vec[a]
		y := vec[b]
		if key != nil {
			var err error
			x, err = key.Call(engine, context, []Value{x})
			if err != nil {
				sortErr = err
				return false
			}
			y, err = key.Call(engine, context, []Value{y})
			if err != nil {
				sortErr = err
				return false
			}
		}
		cmp, err := OpsCompare(x, y)
		if err != nil {
			sortErr = err
			return false
		}
		return cmp < 0
	})
	if sortErr != nil {
		return Array{}, sortErr
	}
	return Array{Field0: vec}, nil
}

func (r Array) Dedup(engine Engine, context Tracked, key *Func) (Array, error) {
	keyOf := func(x Value) (Value, error) {
		if key != nil {
			return key.Call(engine, context, []Value{x})
		}
		return x, nil
	}

	var out []Value
	for _, value := range r.Field0 {
		k, err := keyOf(value)
		if err != nil {
			return Array{}, err
		}
		if len(out) == 0 {
			out = append(out, value)
			continue
		}
		duplicate := false
		for _, existing := range out {
			ek, err := keyOf(existing)
			if err != nil {
				return Array{}, err
			}
			if OpsEqual(k, ek) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			out = append(out, value)
		}
	}
	return Array{Field0: out}, nil
}

func (r Array) ToDict() (Dict, error) {
	dict := NewDict()
	for _, value := range r.Field0 {
		arr, ok := value.(ValueArray)
		if !ok {
			return Dict{}, fmt.Errorf("expected (str, any) pairs, found %T", value)
		}
		pair := arr.V
		if len(pair.Field0) != 2 {
			return Dict{}, fmt.Errorf("expected pairs of length 2, found length %d", len(pair.Field0))
		}
		keyVal, ok := pair.Field0[0].(ValueStr)
		if !ok {
			return Dict{}, fmt.Errorf("expected key of type str, found %T", pair.Field0[0])
		}
		dict.Insert(keyVal.V, pair.Field0[1])
	}
	return dict, nil
}

func (r Array) Reduce(engine Engine, context Tracked, reducer Func) (Value, error) {
	if len(r.Field0) == 0 {
		return ValueNone{}, nil
	}
	acc := r.Field0[0]
	for _, item := range r.Field0[1:] {
		var err error
		acc, err = reducer.Call(engine, context, []Value{acc, item})
		if err != nil {
			return nil, err
		}
	}
	return acc, nil
}

func (r Array) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r Array) Scope() Scope {
	return Scope{}
}

func (r Array) Repr() string {
	const max = 40
	pieces := make([]string, 0, len(r.Field0))
	for i, value := range r.Field0 {
		if i >= max {
			pieces = append(pieces, fmt.Sprintf(".. (%d items omitted)", len(r.Field0)-max))
			break
		}
		pieces = append(pieces, ValueRepr(value))
	}
	return PrettyArrayLike(pieces, len(r.Field0) == 1)
}

func (r *Array) Add(rhs Array) Output {
	result := make([]Value, 0, len(r.Field0)+len(rhs.Field0))
	result = append(result, r.Field0...)
	result = append(result, rhs.Field0...)
	return Output{}
}

func (r *Array) AddAssign(rhs Array) {
	r.Field0 = append(r.Field0, rhs.Field0...)
}

func (r *Array) Extend(iter interface{}) {
	if values, ok := iter.([]Value); ok {
		r.Field0 = append(r.Field0, values...)
	}
}
