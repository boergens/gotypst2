package utils

import (
	"sync"
)

// Deferred is a value that is lazily executed on another goroutine.
// Execution will be started in the background and can be waited on.
type Deferred[T any] struct {
	Inner *deferredInner[T]
}

// deferredInner holds the internal state of a Deferred.
type deferredInner[T any] struct {
	once  sync.Once
	wg    sync.WaitGroup
	mu    sync.Mutex
	value T
	done  bool
	fn    func() T
}

// New creates a new deferred value (Rust-style constructor).
// The closure will be called on a secondary goroutine such that the value
// can be initialized in parallel.
func (Deferred[T]) New(f func() T) *Deferred[T] {
	return NewDeferred(f)
}

// NewDeferred creates a new deferred value.
// The closure will be called on a secondary goroutine such that the value
// can be initialized in parallel.
func NewDeferred[T any](f func() T) *Deferred[T] {
	inner := &deferredInner[T]{
		fn: f,
	}
	inner.wg.Add(1)
	go func() {
		defer inner.wg.Done()
		value := f()
		inner.mu.Lock()
		inner.value = value
		inner.done = true
		inner.mu.Unlock()
	}()
	return &Deferred[T]{Inner: inner}
}

// Wait waits for the value to be initialized.
// If the value has already been initialized, this will return immediately.
// Otherwise, this will block until the value is initialized in another goroutine.
func (d *Deferred[T]) Wait() T {
	// Fast path if the value is already available
	d.Inner.mu.Lock()
	if d.Inner.done {
		value := d.Inner.value
		d.Inner.mu.Unlock()
		return value
	}
	d.Inner.mu.Unlock()

	// Wait for completion
	d.Inner.wg.Wait()

	d.Inner.mu.Lock()
	value := d.Inner.value
	d.Inner.mu.Unlock()
	return value
}

// TryGet returns the value if it's already available, otherwise returns the zero value and false.
func (d *Deferred[T]) TryGet() (T, bool) {
	d.Inner.mu.Lock()
	defer d.Inner.mu.Unlock()
	if d.Inner.done {
		return d.Inner.value, true
	}
	var zero T
	return zero, false
}

// IsDone returns true if the value has been computed.
func (d *Deferred[T]) IsDone() bool {
	d.Inner.mu.Lock()
	defer d.Inner.mu.Unlock()
	return d.Inner.done
}

// Clone creates a new Deferred that shares the same value once computed.
// If the original is done, the clone will also be done.
// Otherwise, the clone will wait for the original.
func (d *Deferred[T]) Clone() *Deferred[T] {
	// Create a new deferred that waits on the original
	return NewDeferred(func() T {
		return d.Wait()
	})
}
