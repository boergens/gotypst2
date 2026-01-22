package utils

// Protected wraps a type, requiring justification on access.
//
// On the type-system level, this does not do much, but it makes sure that
// users of the value think twice and justify their use.
type Protected[T any] struct {
	Inner T
}

// New wraps a value of type T (Rust-style constructor).
func (Protected[T]) New(inner T) Protected[T] {
	return NewProtected(inner)
}

// NewProtected wraps a value of type T.
func NewProtected[T any](inner T) Protected[T] {
	return Protected[T]{Inner: inner}
}

// FromRaw rewraps a value extracted via IntoRaw.
// This is distinct from NewProtected as it's only meant to be used
// for rewrapping and not for initial wrapping.
func (Protected[T]) FromRaw(inner T) Protected[T] {
	return Protected[T]{Inner: inner}
}

// ProtectedFromRaw rewraps a value extracted via IntoRaw.
func ProtectedFromRaw[T any](inner T) Protected[T] {
	return Protected[T]{Inner: inner}
}

// IntoRaw extracts the inner value without justification.
// The result may only be used with FromRaw.
func (p Protected[T]) IntoRaw() T {
	return p.Inner
}

// Access returns the underlying value, requiring justification why it's okay.
// The justification parameter documents why this access is safe.
func (p *Protected[T]) Access(justification string) *T {
	_ = justification // Used for documentation purposes
	return &p.Inner
}

// AccessValue returns a copy of the underlying value with justification.
func (p Protected[T]) AccessValue(justification string) T {
	_ = justification
	return p.Inner
}
