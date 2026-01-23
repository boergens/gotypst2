package foundations

import "fmt"

type Array struct {
	Field0 []Value
}

type ToArray struct {
	Field0 Array
}

type OneOrMultiple struct {
	Field0 []interface{}
}

// New creates a new, empty array.
func (r Array) New() Array {
	return Array{}
}

// WithCapacity creates a new array with the given pre-allocated capacity.
func (r Array) WithCapacity(capacity uint) Array {
	return Array{Field0: make([]Value, 0, capacity)}
}

// IsEmpty returns true if the array has no elements.
func (r Array) IsEmpty() bool {
	return len(r.Field0) == 0
}

// AsSlice returns the underlying slice of values.
func (r Array) AsSlice() []Value {
	return r.Field0
}

// Iter returns an iterator over the array values.
// Blocked: Iter type is not yet defined.
func (r Array) Iter() Iter { panic("unimplemented") }

// FirstMut mutably borrows the first value in the array.
// Blocked: StrResult cannot carry data yet.
func (r *Array) FirstMut() StrResult { panic("unimplemented") }

// LastMut mutably borrows the last value in the array.
// Blocked: StrResult cannot carry data yet.
func (r *Array) LastMut() StrResult { panic("unimplemented") }

// AtMut mutably borrows the value at the given index.
// Blocked: StrResult cannot carry data yet.
func (r *Array) AtMut(index int64) StrResult { panic("unimplemented") }

// Repeat repeats the array n times.
// Blocked: StrResult cannot carry data yet.
func (r Array) Repeat(n uint) StrResult { panic("unimplemented") }

// Construct converts a ToArray value into an Array.
func (r Array) Construct(value ToArray) Array {
	return value.Field0
}

// Len returns the number of values in the array.
func (r Array) Len() uint {
	return uint(len(r.Field0))
}

// First returns the first item in the array.
// Blocked: StrResult cannot carry data yet.
func (r Array) First(defaultVal *Value) StrResult { panic("unimplemented") }

// Last returns the last item in the array.
// Blocked: StrResult cannot carry data yet.
func (r Array) Last(defaultVal *Value) StrResult { panic("unimplemented") }

// At returns the item at the specified index.
// Blocked: StrResult cannot carry data yet.
func (r Array) At(index int64, defaultVal *Value) StrResult { panic("unimplemented") }

// Push adds a value to the end of the array.
func (r *Array) Push(value Value) {
	r.Field0 = append(r.Field0, value)
}

// Pop removes the last item from the array and returns it.
// Blocked: StrResult cannot carry data yet.
func (r *Array) Pop() StrResult { panic("unimplemented") }

// Insert inserts a value at the specified index.
// Blocked: StrResult cannot carry data yet.
func (r *Array) Insert(index int64, value Value) StrResult { panic("unimplemented") }

// Remove removes the value at the specified index.
// Blocked: StrResult cannot carry data yet.
func (r *Array) Remove(index int64, defaultVal *Value) StrResult { panic("unimplemented") }

// Slice extracts a subslice of the array.
// Blocked: StrResult cannot carry data yet.
func (r Array) Slice(start int64, end *int64, count *int64) StrResult { panic("unimplemented") }

// Contains returns whether the array contains the specified value.
func (r Array) Contains(value Value) bool {
	for _, v := range r.Field0 {
		if v == value {
			return true
		}
	}
	return false
}

// Find searches for an item matching the searcher function.
// Blocked: SourceResult cannot carry data yet, Func.Call not implemented.
func (r Array) Find(engine Engine, context Tracked, searcher Func) SourceResult {
	panic("unimplemented")
}

// Position searches for an item matching the searcher function and returns its index.
// Blocked: SourceResult cannot carry data yet, Func.Call not implemented.
func (r Array) Position(engine Engine, context Tracked, searcher Func) SourceResult {
	panic("unimplemented")
}

// Range creates an array of a sequence of numbers.
// Blocked: SourceResult cannot carry data yet, Args methods not implemented.
func (r Array) Range(args Args, step NonZeroI64) SourceResult { panic("unimplemented") }

// Filter produces a new array with items for which the test function returns true.
// Blocked: SourceResult cannot carry data yet, Func.Call not implemented.
func (r Array) Filter(engine Engine, context Tracked, test Func) SourceResult {
	panic("unimplemented")
}

// Map produces a new array by applying mapper to each item.
// Blocked: SourceResult cannot carry data yet, Func.Call not implemented.
func (r Array) Map(engine Engine, context Tracked, mapper Func) SourceResult {
	panic("unimplemented")
}

// Enumerate returns a new array with (index, value) pairs.
// Blocked: StrResult cannot carry data yet.
func (r Array) Enumerate(start int64) StrResult { panic("unimplemented") }

// Zip zips the array with other arrays.
// Blocked: SourceResult cannot carry data yet, Args methods not implemented.
func (r Array) Zip(args Args, exact bool) SourceResult { panic("unimplemented") }

// Fold folds all items into a single value using an accumulator function.
// Blocked: SourceResult cannot carry data yet, Func.Call not implemented.
func (r Array) Fold(engine Engine, context Tracked, init Value, folder Func) SourceResult {
	panic("unimplemented")
}

// Sum sums all items in the array.
// Blocked: HintedStrResult cannot carry data yet, ops.Add not implemented.
func (r Array) Sum(defaultVal *Value) HintedStrResult { panic("unimplemented") }

// Product calculates the product of all items.
// Blocked: HintedStrResult cannot carry data yet, ops.Mul not implemented.
func (r Array) Product(defaultVal *Value) HintedStrResult { panic("unimplemented") }

// Any returns whether the test function returns true for any item.
// Blocked: SourceResult cannot carry data yet, Func.Call not implemented.
func (r Array) Any(engine Engine, context Tracked, test Func) SourceResult { panic("unimplemented") }

// All returns whether the test function returns true for all items.
// Blocked: SourceResult cannot carry data yet, Func.Call not implemented.
func (r Array) All(engine Engine, context Tracked, test Func) SourceResult { panic("unimplemented") }

// Flatten combines all nested arrays into a single flat one.
// Note: Value is currently a stub (int), so nested array detection is not possible.
// When Value becomes a proper variant type, this should recursively flatten.
func (r Array) Flatten() Array {
	// Since Value is currently stub type int, we cannot detect nested arrays.
	// Return a copy of the array as-is.
	result := make([]Value, len(r.Field0))
	copy(result, r.Field0)
	return Array{Field0: result}
}

// Rev returns a new array with items in reverse order.
func (r Array) Rev() Array {
	n := len(r.Field0)
	result := make([]Value, n)
	for i, v := range r.Field0 {
		result[n-1-i] = v
	}
	return Array{Field0: result}
}

// Split splits the array at occurrences of the specified value.
// Note: Returns array of arrays, but since Value is a stub int, we store sub-arrays
// as Value (which won't work correctly until Value is a proper variant type).
func (r Array) Split(at Value) Array {
	// Since Value is int and we can't wrap an Array as a Value, this is blocked.
	// We implement the splitting logic but the result won't be semantically correct
	// until Value can hold Array variants.
	panic("unimplemented")
}

// Join combines all items in the array into one.
// Blocked: StrResult cannot carry data yet, ops.Join not implemented.
func (r Array) Join(separator *Value, last *Value, defaultVal *Value) StrResult {
	panic("unimplemented")
}

// Intersperse returns an array with the separator placed between adjacent elements.
func (r Array) Intersperse(separator Value) Array {
	n := len(r.Field0)
	if n == 0 {
		return Array{}
	}
	size := 2*n - 1
	result := make([]Value, 0, size)
	result = append(result, r.Field0[0])
	for i := 1; i < n; i++ {
		result = append(result, separator)
		result = append(result, r.Field0[i])
	}
	return Array{Field0: result}
}

// Chunks splits the array into non-overlapping chunks.
// Note: NonZeroUsize is not yet defined; using its underlying uint semantics.
func (r Array) Chunks(chunkSize NonZeroUsize, exact bool) Array {
	// Blocked: NonZeroUsize type not defined, and result elements need Value wrapping.
	panic("unimplemented")
}

// Windows returns sliding windows of the given size.
// Note: NonZeroUsize is not yet defined.
func (r Array) Windows(windowSize NonZeroUsize) Array {
	// Blocked: NonZeroUsize type not defined, and result elements need Value wrapping.
	panic("unimplemented")
}

// Sorted returns a sorted version of the array.
// Blocked: SourceResult cannot carry data yet, comparison infrastructure not implemented.
func (r Array) Sorted(engine Engine, context Tracked, span Span, key *Func, by *Func) SourceResult {
	panic("unimplemented")
}

// Dedup deduplicates items in the array.
// Blocked: SourceResult cannot carry data yet, Func.Call not implemented.
func (r Array) Dedup(engine Engine, context Tracked, key *Func) SourceResult {
	panic("unimplemented")
}

// ToDict converts an array of pairs into a dictionary.
// Blocked: StrResult cannot carry data yet, Value.Cast not implemented.
func (r Array) ToDict() StrResult { panic("unimplemented") }

// Reduce reduces elements to a single value using a reducer function.
// Blocked: SourceResult cannot carry data yet, Func.Call not implemented.
func (r Array) Reduce(engine Engine, context Tracked, reducer Func) SourceResult {
	panic("unimplemented")
}

// Constructor returns the native function data for the array constructor.
// Blocked: NativeFuncData population not implemented.
func (r Array) Constructor() *NativeFuncData { panic("unimplemented") }

// Scope returns the scope of methods available on arrays.
// Blocked: Scope population not implemented.
func (r Array) Scope() Scope { panic("unimplemented") }

// Repr returns a string representation of the array.
func (r Array) Repr() string {
	const max = 40
	pieces := make([]string, 0, len(r.Field0))
	for i, v := range r.Field0 {
		if i >= max {
			pieces = append(pieces, fmt.Sprintf(".. (%d items omitted)", len(r.Field0)-max))
			break
		}
		pieces = append(pieces, fmt.Sprintf("%v", v))
	}
	return prettyArrayLike(pieces, len(r.Field0) == 1)
}

// Add concatenates two arrays.
func (r Array) Add(rhs Array) Output {
	// Blocked: Output type not defined.
	panic("unimplemented")
}

// AddAssign appends all elements of rhs to this array.
func (r *Array) AddAssign(rhs Array) {
	r.Field0 = append(r.Field0, rhs.Field0...)
}

// Extend appends all elements from an iterator to the array.
func (r *Array) Extend(iter interface{}) {
	// Blocked: cannot iterate over interface{} without concrete type.
	// When the iterator type is defined, this should append all items.
}

// locateOpt resolves an index, returning the resolved position or -1 if out of bounds.
// index == len is in bounds iff endOK is true.
func (r Array) locateOpt(index int64, endOK bool) int {
	length := int64(len(r.Field0))
	var wrapped int64
	if index >= 0 {
		wrapped = index
	} else {
		wrapped = length + index
		if wrapped < 0 {
			return -1
		}
	}
	limit := length
	if endOK {
		limit++
	}
	if wrapped < limit {
		return int(wrapped)
	}
	return -1
}

// locate resolves an index or returns an error string.
func (r Array) locate(index int64, endOK bool) (int, string) {
	i := r.locateOpt(index, endOK)
	if i < 0 {
		return 0, outOfBounds(index, len(r.Field0))
	}
	return i, ""
}

// arrayIsEmpty returns the error message for empty array operations.
func arrayIsEmpty() string {
	return "array is empty"
}

// outOfBounds returns the error message for out-of-bounds access.
func outOfBounds(index int64, length int) string {
	return fmt.Sprintf("array index out of bounds (index: %d, len: %d)", index, length)
}

// outOfBoundsNoDefault returns the error message when no default value was given.
func outOfBoundsNoDefault(index int64, length int) string {
	return fmt.Sprintf(
		"array index out of bounds (index: %d, len: %d) and no default value was specified",
		index, length,
	)
}

// prettyArrayLike formats an array-like list of pieces.
func prettyArrayLike(pieces []string, trailingComma bool) string {
	if len(pieces) == 0 {
		return "()"
	}
	result := "("
	for i, p := range pieces {
		if i > 0 {
			result += ", "
		}
		result += p
	}
	if trailingComma {
		result += ","
	}
	result += ")"
	return result
}
