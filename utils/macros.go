// Package utils provides macro-equivalent utilities.
//
// This file provides Go equivalents for Rust macros defined in typst-utils/src/macros.rs.
// Since Go doesn't have macros, we use functions and generics instead.
package utils

import "sync"

// Singleton creates a lazily-initialized, globally unique reference to a value.
// This is equivalent to the Rust `singleton!` macro.
//
// Usage:
//
//	var myValue = Singleton(func() *MyType {
//	    return &MyType{...}
//	})
//
// Then access with: myValue()
func Singleton[T any](init func() T) func() T {
	var (
		once  sync.Once
		value T
	)
	return func() T {
		once.Do(func() {
			value = init()
		})
		return value
	}
}

// SingletonRef creates a lazily-initialized singleton that returns a pointer.
// This matches the Rust pattern of returning &'static T.
func SingletonRef[T any](init func() *T) func() *T {
	var (
		once  sync.Once
		value *T
	)
	return func() *T {
		once.Do(func() {
			value = init()
		})
		return value
	}
}

// Note on Rust macro equivalents:
//
// The following Rust macros from macros.rs don't need direct Go equivalents:
//
// 1. sub_impl! - Implements Sub trait based on Neg and Add
//    In Go, we implement subtraction methods directly on types.
//    Example: func (s Scalar) Sub(other Scalar) Scalar { return s.Add(other.Neg()) }
//
// 2. assign_impl! - Implements assignment operators (+=, -=, *=, /=, %=)
//    Go doesn't have operator overloading, so we use method names like:
//    - AddAssign, SubAssign, MulAssign, DivAssign, RemAssign
//    Or simply modify the receiver in place with regular methods.
//
// These patterns are applied directly in the type implementations throughout
// the utils package (e.g., scalar.go) rather than via macros.
