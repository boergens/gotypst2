package utils

import (
	"fmt"
	"strings"
)

// Bits per chunk in a BitSet.
const bitsPerChunk = 64

// BitSet stores a set of numbers which are expected to be rather small.
// Inserting a very small value is cheap while inserting a large one may be
// very expensive.
//
// Unless you're managing small numbers yourself, you should likely prefer
// SmallBitSet, which has a bit larger memory size, but does not allocate
// for small numbers.
type BitSet struct {
	Chunks []uint64
}

// New creates a new empty bit set (Rust-style constructor).
func (BitSet) New() *BitSet {
	return &BitSet{Chunks: nil}
}

// NewBitSet creates a new empty bit set.
func NewBitSet() *BitSet {
	return &BitSet{Chunks: nil}
}

// Insert inserts a number into the set.
func (b *BitSet) Insert(value int) {
	chunk := value / bitsPerChunk
	within := value % bitsPerChunk

	// Grow the slice if needed
	for chunk >= len(b.Chunks) {
		b.Chunks = append(b.Chunks, 0)
	}

	b.Chunks[chunk] |= 1 << within
}

// Contains checks whether a number is present in the set.
func (b *BitSet) Contains(value int) bool {
	chunk := value / bitsPerChunk
	within := value % bitsPerChunk

	if chunk >= len(b.Chunks) {
		return false
	}

	return (b.Chunks[chunk] & (1 << within)) != 0
}

// String returns a debug string representation of the BitSet.
func (b *BitSet) String() string {
	var elements []string
	numChunks := len(b.Chunks)
	for v := 0; v < numChunks*bitsPerChunk; v++ {
		if b.Contains(v) {
			elements = append(elements, fmt.Sprintf("%d", v))
		}
	}
	return "[" + strings.Join(elements, ", ") + "]"
}

// Clone returns a copy of the BitSet.
func (b *BitSet) Clone() *BitSet {
	if b == nil {
		return nil
	}
	clone := &BitSet{
		Chunks: make([]uint64, len(b.Chunks)),
	}
	copy(clone.Chunks, b.Chunks)
	return clone
}

// Equal checks if two BitSets are equal.
func (b *BitSet) Equal(other *BitSet) bool {
	if b == nil && other == nil {
		return true
	}
	if b == nil || other == nil {
		return false
	}

	// Normalize lengths for comparison
	maxLen := len(b.Chunks)
	if len(other.Chunks) > maxLen {
		maxLen = len(other.Chunks)
	}

	for i := 0; i < maxLen; i++ {
		var bChunk, otherChunk uint64
		if i < len(b.Chunks) {
			bChunk = b.Chunks[i]
		}
		if i < len(other.Chunks) {
			otherChunk = other.Chunks[i]
		}
		if bChunk != otherChunk {
			return false
		}
	}

	return true
}

// SmallBitSet efficiently stores a set of numbers which are expected to be very small.
// Values < 64 are stored inline, while values larger than that will lead to an allocation.
type SmallBitSet struct {
	Low uint64
	Hi  *BitSet
}

// New creates a new empty small bit set (Rust-style constructor).
func (SmallBitSet) New() *SmallBitSet {
	return &SmallBitSet{
		Low: 0,
		Hi:  NewBitSet(),
	}
}

// NewSmallBitSet creates a new empty small bit set.
func NewSmallBitSet() *SmallBitSet {
	return &SmallBitSet{
		Low: 0,
		Hi:  NewBitSet(),
	}
}

// Insert inserts a number into the set.
func (s *SmallBitSet) Insert(value int) {
	if value < bitsPerChunk {
		s.Low |= 1 << value
	} else {
		s.Hi.Insert(value - bitsPerChunk)
	}
}

// Contains checks whether a number is present in the set.
func (s *SmallBitSet) Contains(value int) bool {
	if value < bitsPerChunk {
		return (s.Low & (1 << value)) != 0
	}
	return s.Hi.Contains(value - bitsPerChunk)
}

// String returns a debug string representation of the SmallBitSet.
func (s *SmallBitSet) String() string {
	var elements []string
	numChunks := 1 + len(s.Hi.Chunks)
	for v := 0; v < numChunks*bitsPerChunk; v++ {
		if s.Contains(v) {
			elements = append(elements, fmt.Sprintf("%d", v))
		}
	}
	return "[" + strings.Join(elements, ", ") + "]"
}

// Clone returns a copy of the SmallBitSet.
func (s *SmallBitSet) Clone() *SmallBitSet {
	if s == nil {
		return nil
	}
	return &SmallBitSet{
		Low: s.Low,
		Hi:  s.Hi.Clone(),
	}
}

// Equal checks if two SmallBitSets are equal.
func (s *SmallBitSet) Equal(other *SmallBitSet) bool {
	if s == nil && other == nil {
		return true
	}
	if s == nil || other == nil {
		return false
	}
	if s.Low != other.Low {
		return false
	}
	return s.Hi.Equal(other.Hi)
}
