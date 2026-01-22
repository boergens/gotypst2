package utils

import "sort"

// CutOff is the threshold for switching between linear and binary search.
// Picked by gut feeling. Could probably even be a bit larger.
const listSetCutOff = 15

// ListSet is a set backed by a mutable slice-like data structure.
//
// This data structure uses two different strategies depending on size:
// - When the list is small, it is just kept as is and searched linearly in Contains.
// - When the list is a bit bigger, it's sorted in NewListSet and then binary-searched.
type ListSet[T any] struct {
	List   []T
	Less   func(a, b T) bool
	Sorted bool
}

// New creates a new list set (Rust-style constructor).
func (ListSet[T]) New(list []T, less func(a, b T) bool) *ListSet[T] {
	return NewListSet(list, less)
}

// NewListSet creates a new list set.
// If the list is longer than the cutoff point, it is sorted.
// The less function is used for sorting and binary search.
func NewListSet[T any](list []T, less func(a, b T) bool) *ListSet[T] {
	ls := &ListSet[T]{
		List: list,
		Less: less,
	}

	if len(list) > listSetCutOff {
		sort.Slice(ls.List, func(i, j int) bool {
			return less(ls.List[i], ls.List[j])
		})
		ls.Sorted = true
	}

	return ls
}

// IsEmpty returns whether the set contains no elements.
func (ls *ListSet[T]) IsEmpty() bool {
	return len(ls.List) == 0
}

// Len returns the number of elements in the set.
func (ls *ListSet[T]) Len() int {
	return len(ls.List)
}

// Contains checks whether the set contains the given value.
// If the list is shorter than the cutoff point, performs a linear search.
// If it is longer, performs a binary search.
func (ls *ListSet[T]) Contains(value T, equals func(a, b T) bool) bool {
	if ls.Sorted {
		// Binary search
		idx := sort.Search(len(ls.List), func(i int) bool {
			return !ls.Less(ls.List[i], value)
		})
		if idx < len(ls.List) && equals(ls.List[idx], value) {
			return true
		}
		return false
	}

	// Linear search
	for i := range ls.List {
		if equals(ls.List[i], value) {
			return true
		}
	}
	return false
}

// ListSetOrdered is a specialized ListSet for ordered types.
type ListSetOrdered[T ordered] struct {
	List   []T
	Sorted bool
}

// ordered is a constraint for types that support ordering.
type ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 |
		~string
}

// NewListSetOrdered creates a new list set for ordered types.
func NewListSetOrdered[T ordered](list []T) *ListSetOrdered[T] {
	ls := &ListSetOrdered[T]{
		List: list,
	}

	if len(list) > listSetCutOff {
		sort.Slice(ls.List, func(i, j int) bool {
			return ls.List[i] < ls.List[j]
		})
		ls.Sorted = true
	}

	return ls
}

// IsEmpty returns whether the set contains no elements.
func (ls *ListSetOrdered[T]) IsEmpty() bool {
	return len(ls.List) == 0
}

// Len returns the number of elements in the set.
func (ls *ListSetOrdered[T]) Len() int {
	return len(ls.List)
}

// Contains checks whether the set contains the given value.
func (ls *ListSetOrdered[T]) Contains(value T) bool {
	if ls.Sorted {
		// Binary search
		idx := sort.Search(len(ls.List), func(i int) bool {
			return ls.List[i] >= value
		})
		return idx < len(ls.List) && ls.List[idx] == value
	}

	// Linear search
	for _, v := range ls.List {
		if v == value {
			return true
		}
	}
	return false
}
