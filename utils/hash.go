package utils

import (
	"encoding/binary"
	"hash"
	"sync"
	"sync/atomic"

	"github.com/dchest/siphash"
)

// Hash128 calculates a 128-bit siphash of a value.
// The value must be convertible to bytes via the HashableToBytes interface
// or be a supported primitive type.
func Hash128(value any) (uint64, uint64) {
	h := newStableHasher()
	hashValue(h, value)
	return h.Sum128()
}

// Hash128Single returns the full 128-bit hash as two uint64 values combined.
func Hash128Single(value any) [16]byte {
	hi, lo := Hash128(value)
	var result [16]byte
	binary.LittleEndian.PutUint64(result[0:8], lo)
	binary.LittleEndian.PutUint64(result[8:16], hi)
	return result
}

// HashableToBytes is an interface for types that can provide bytes for hashing.
type HashableToBytes interface {
	HashBytes() []byte
}

// stableHasher wraps siphash to provide stable hashing across platforms.
type stableHasher struct {
	h hash.Hash
}

func newStableHasher() *stableHasher {
	// Use SipHash-1-3 with zero key for determinism
	return &stableHasher{h: siphash.New128(nil)}
}

func (s *stableHasher) Write(p []byte) {
	s.h.Write(p)
}

func (s *stableHasher) WriteUint64(v uint64) {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], v)
	s.h.Write(buf[:])
}

func (s *stableHasher) WriteUint32(v uint32) {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], v)
	s.h.Write(buf[:])
}

func (s *stableHasher) WriteUint16(v uint16) {
	var buf [2]byte
	binary.LittleEndian.PutUint16(buf[:], v)
	s.h.Write(buf[:])
}

func (s *stableHasher) WriteUint8(v uint8) {
	s.h.Write([]byte{v})
}

func (s *stableHasher) WriteString(v string) {
	s.WriteUint64(uint64(len(v)))
	s.h.Write([]byte(v))
}

func (s *stableHasher) Sum128() (uint64, uint64) {
	sum := s.h.Sum(nil)
	lo := binary.LittleEndian.Uint64(sum[0:8])
	hi := binary.LittleEndian.Uint64(sum[8:16])
	return hi, lo
}

// Finish returns the hash value (similar to Rust's Hasher::finish).
func (s *stableHasher) Finish() uint64 {
	sum := s.h.Sum(nil)
	return binary.LittleEndian.Uint64(sum[0:8])
}

// WriteUsize writes a usize value (as uint64 for cross-platform stability).
func (s *stableHasher) WriteUsize(v uint) {
	s.WriteUint64(uint64(v))
}

func hashValue(h *stableHasher, value any) {
	switch v := value.(type) {
	case HashableToBytes:
		h.Write(v.HashBytes())
	case string:
		h.WriteString(v)
	case []byte:
		h.WriteUint64(uint64(len(v)))
		h.Write(v)
	case int:
		h.WriteUint64(uint64(v))
	case int8:
		h.WriteUint8(uint8(v))
	case int16:
		h.WriteUint16(uint16(v))
	case int32:
		h.WriteUint32(uint32(v))
	case int64:
		h.WriteUint64(uint64(v))
	case uint:
		h.WriteUint64(uint64(v))
	case uint8:
		h.WriteUint8(v)
	case uint16:
		h.WriteUint16(v)
	case uint32:
		h.WriteUint32(v)
	case uint64:
		h.WriteUint64(v)
	case float32:
		h.WriteUint32(uint32(v))
	case float64:
		h.WriteUint64(uint64(v))
	case bool:
		if v {
			h.WriteUint8(1)
		} else {
			h.WriteUint8(0)
		}
	default:
		// For unknown types, write type info
		h.WriteString("unknown")
	}
}

// LazyHash is a wrapper type with lazily-computed hash.
//
// This is useful if you want to pass large values of T to memoized
// functions. Especially recursive structures like trees benefit from
// intermediate prehashed nodes.
//
// Note that for a value v of type T, hash(v) is not necessarily equal to
// hash(LazyHash{v}). Writing the precomputed hash into a hasher's
// state produces different output than writing the value's parts directly.
//
// Equality: Because Typst uses high-quality 128 bit hashes in all places,
// the risk of a hash collision is reduced to an absolute minimum. Therefore,
// this type provides Equal methods that compare by hash instead of by value.
type LazyHash[T any] struct {
	Hash  HashLock
	Value T
}

// New wraps an item without pre-computed hash (Rust-style constructor).
func (LazyHash[T]) New(value T) *LazyHash[T] {
	return NewLazyHash(value)
}

// NewLazyHash wraps an item without pre-computed hash.
func NewLazyHash[T any](value T) *LazyHash[T] {
	return &LazyHash[T]{
		Hash:  HashLock{},
		Value: value,
	}
}

// From creates a LazyHash from a value (Rust-style method on zero value).
func (LazyHash[T]) From(value T) *LazyHash[T] {
	return NewLazyHash(value)
}

// LazyHashFrom creates a LazyHash from a value.
func LazyHashFrom[T any](value T) *LazyHash[T] {
	return NewLazyHash(value)
}

// Eq compares two LazyHash values by their hash.
func (l *LazyHash[T]) Eq(other *LazyHash[T], hashFn func(T) (uint64, uint64)) bool {
	return l.Equal(other, hashFn)
}

// GetValue returns the wrapped value.
func (l *LazyHash[T]) GetValue() T {
	return l.Value
}

// IntoInner returns the wrapped value.
func (l *LazyHash[T]) IntoInner() T {
	return l.Value
}

// SetValue updates the value and resets the cached hash.
func (l *LazyHash[T]) SetValue(value T) {
	l.Hash.Reset()
	l.Value = value
}

// GetHash returns the hash, computing it if necessary.
// The hashFn should return consistent results for the same value.
func (l *LazyHash[T]) GetHash(hashFn func(T) (uint64, uint64)) (uint64, uint64) {
	return l.Hash.GetOrInsertWith(func() (uint64, uint64) {
		return hashFn(l.Value)
	})
}

// Equal compares two LazyHash values by their hash.
func (l *LazyHash[T]) Equal(other *LazyHash[T], hashFn func(T) (uint64, uint64)) bool {
	h1hi, h1lo := l.GetHash(hashFn)
	h2hi, h2lo := other.GetHash(hashFn)
	return h1hi == h2hi && h1lo == h2lo
}

// ManuallyHash is a wrapper type with a manually computed hash.
//
// This can be used to turn an unhashable type into a hashable one where the
// hash is provided manually. Typically, the hash is derived from the data
// which was used to construct the unhashable type.
//
// Equality: This type provides Equal methods that compare by hash instead
// of by value.
type ManuallyHash[T any] struct {
	HashHi uint64
	HashLo uint64
	Value  T
}

// New wraps an item with a pre-computed hash (Rust-style constructor).
func (ManuallyHash[T]) New(value T, hashHi, hashLo uint64) *ManuallyHash[T] {
	return NewManuallyHash(value, hashHi, hashLo)
}

// NewManuallyHash wraps an item with a pre-computed hash.
// The hash should be computed with Hash128.
func NewManuallyHash[T any](value T, hashHi, hashLo uint64) *ManuallyHash[T] {
	return &ManuallyHash[T]{
		HashHi: hashHi,
		HashLo: hashLo,
		Value:  value,
	}
}

// GetValue returns the wrapped value.
func (m *ManuallyHash[T]) GetValue() T {
	return m.Value
}

// IntoInner returns the wrapped value.
func (m *ManuallyHash[T]) IntoInner() T {
	return m.Value
}

// GetHash returns the pre-computed hash.
func (m *ManuallyHash[T]) GetHash() (uint64, uint64) {
	return m.HashHi, m.HashLo
}

// Equal compares two ManuallyHash values by their hash.
func (m *ManuallyHash[T]) Equal(other *ManuallyHash[T]) bool {
	return m.HashHi == other.HashHi && m.HashLo == other.HashLo
}

// Eq compares two ManuallyHash values by their hash.
func (m *ManuallyHash[T]) Eq(other *ManuallyHash[T]) bool {
	return m.Equal(other)
}

// HashLock provides storage for lazy hash computation.
// It's safe for concurrent access.
type HashLock struct {
	Mu       sync.Mutex
	Computed atomic.Bool
	HashHi   uint64
	HashLo   uint64
}

// New creates a new unset hash lock (Rust-style constructor).
func (HashLock) New() HashLock {
	return HashLock{}
}

// NewHashLock creates a new unset hash lock.
func NewHashLock() HashLock {
	return HashLock{}
}

// GetOrInsertWith gets the hash or computes it if not set yet.
func (h *HashLock) GetOrInsertWith(f func() (uint64, uint64)) (uint64, uint64) {
	// Fast path: already computed
	if h.Computed.Load() {
		return h.HashHi, h.HashLo
	}

	// Slow path: need to compute
	h.Mu.Lock()
	defer h.Mu.Unlock()

	// Double-check after acquiring lock
	if h.Computed.Load() {
		return h.HashHi, h.HashLo
	}

	hi, lo := f()
	h.HashHi = hi
	h.HashLo = lo
	h.Computed.Store(true)
	return hi, lo
}

// Reset resets the hash to unset.
func (h *HashLock) Reset() {
	h.Mu.Lock()
	defer h.Mu.Unlock()
	h.Computed.Store(false)
	h.HashHi = 0
	h.HashLo = 0
}

// Get returns the hash, returns (0, 0) if not computed yet.
func (h *HashLock) Get() (uint64, uint64) {
	if h.Computed.Load() {
		return h.HashHi, h.HashLo
	}
	return 0, 0
}

// IsSet returns whether the hash has been computed.
func (h *HashLock) IsSet() bool {
	return h.Computed.Load()
}

// Clone returns a copy of the HashLock with the same hash value.
func (h *HashLock) Clone() HashLock {
	if h.Computed.Load() {
		newComputed := atomic.Bool{}
		newComputed.Store(true)
		return HashLock{
			HashHi:   h.HashHi,
			HashLo:   h.HashLo,
			Computed: newComputed,
		}
	}
	return HashLock{}
}
