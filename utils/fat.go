package utils

import "unsafe"

// Fat pointer handling.
//
// In Go, interfaces are already fat pointers containing a data pointer and
// a type/vtable pointer. This module provides utilities for working with
// these in a similar way to Rust's fat pointers.
//
// Note: This uses unsafe and relies on Go's interface implementation details.
// It should be used with caution.

// FatPointer represents a fat pointer with data and vtable addresses.
// This mirrors Go's internal interface representation.
type FatPointer struct {
	Data   unsafe.Pointer
	Vtable unsafe.Pointer
}

// InterfaceToFat converts an interface to its fat pointer representation.
// The interface must not be nil.
func InterfaceToFat(iface any) FatPointer {
	if iface == nil {
		return FatPointer{}
	}

	// Go interfaces are represented as (type, data) pairs
	// We can extract these using unsafe
	type eface struct {
		_type unsafe.Pointer
		data  unsafe.Pointer
	}

	e := *(*eface)(unsafe.Pointer(&iface))
	return FatPointer{
		Data:   e.data,
		Vtable: e._type,
	}
}

// DataAddress returns the data address from a fat pointer.
func (fp FatPointer) DataAddress() uintptr {
	return uintptr(fp.Data)
}

// VtableAddress returns the vtable/type address from a fat pointer.
func (fp FatPointer) VtableAddress() uintptr {
	return uintptr(fp.Vtable)
}

// IsNil returns true if the fat pointer is nil.
func (fp FatPointer) IsNil() bool {
	return fp.Data == nil && fp.Vtable == nil
}

// InterfaceData extracts the data pointer from an interface.
// Returns nil if the interface is nil.
func InterfaceData(iface any) unsafe.Pointer {
	if iface == nil {
		return nil
	}

	type eface struct {
		_type unsafe.Pointer
		data  unsafe.Pointer
	}

	return (*eface)(unsafe.Pointer(&iface)).data
}

// InterfaceType extracts the type pointer from an interface.
// Returns nil if the interface is nil.
func InterfaceType(iface any) unsafe.Pointer {
	if iface == nil {
		return nil
	}

	type eface struct {
		_type unsafe.Pointer
		data  unsafe.Pointer
	}

	return (*eface)(unsafe.Pointer(&iface))._type
}

// SameType returns true if two interfaces have the same dynamic type.
func SameType(a, b any) bool {
	return InterfaceType(a) == InterfaceType(b)
}

// SameData returns true if two interfaces point to the same data.
func SameData(a, b any) bool {
	return InterfaceData(a) == InterfaceData(b)
}

// FromRawParts creates a fat pointer from a data address and a vtable address.
// In Go, this reconstructs an interface from its components.
// Note: This is unsafe and should be used with caution.
func FromRawParts(data unsafe.Pointer, vtable unsafe.Pointer) any {
	type eface struct {
		_type unsafe.Pointer
		data  unsafe.Pointer
	}
	e := eface{_type: vtable, data: data}
	return *(*any)(unsafe.Pointer(&e))
}

// FromRawPartsMut creates a mutable fat pointer from a data address and a vtable address.
// In Go, this is the same as FromRawParts since Go doesn't distinguish mutability at the type level.
func FromRawPartsMut(data unsafe.Pointer, vtable unsafe.Pointer) any {
	return FromRawParts(data, vtable)
}

// Vtable extracts the vtable/type pointer from an interface.
// Returns the type pointer as an unsafe.Pointer.
func Vtable(iface any) unsafe.Pointer {
	return InterfaceType(iface)
}
