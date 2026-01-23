package font

import "fmt"

type FontBook struct {
	FamiliesField map[string][]uint
	Infos         []FontInfo
}

type FontInfo struct {
	Family   string
	Variant  FontVariant
	Flags    FontFlags
	Coverage Coverage
}

type FontFlags struct {
	Field0 interface{}
}

type InternalBitFlags struct {
	Field0 uint32
}

type Coverage struct {
	Field0 []uint32
}

type Iter struct{}

type IterNames struct{}

type Formatter struct{}

type Result struct{}

func (r Coverage) FromVec(codepoints []uint32) Coverage {
	return Coverage{Field0: codepoints}
}

func (r Coverage) Contains(c uint32) bool {
	for _, cp := range r.Field0 {
		if cp == c {
			return true
		}
	}
	return false
}

func (r Coverage) Iter() ImplIterator {
	return nil
}

func (r FontBook) New() FontBook {
	return FontBook{
		FamiliesField: make(map[string][]uint),
		Infos:         nil,
	}
}

func (r FontBook) FromInfos(infos ImplIntoIterator) FontBook {
	book := FontBook{}.New()
	if items, ok := infos.([]FontInfo); ok {
		for _, info := range items {
			book.Push(info)
		}
	}
	return book
}

func (r FontBook) FromFonts(fonts ImplIntoIterator) FontBook {
	return FontBook{}.New()
}

func (r *FontBook) Push(info FontInfo) {
	idx := uint(len(r.Infos))
	r.Infos = append(r.Infos, info)
	if r.FamiliesField == nil {
		r.FamiliesField = make(map[string][]uint)
	}
	r.FamiliesField[info.Family] = append(r.FamiliesField[info.Family], idx)
}

func (r FontBook) Info(index uint) *FontInfo {
	if index < uint(len(r.Infos)) {
		return &r.Infos[index]
	}
	return nil
}

func (r FontBook) ContainsFamily(family string) bool {
	_, ok := r.FamiliesField[family]
	return ok
}

func (r FontBook) Families() ImplIterator {
	return nil
}

func (r FontBook) Select(family string, variant FontVariant) *uint {
	indices, ok := r.FamiliesField[family]
	if !ok {
		return nil
	}
	var bestIdx *uint
	var bestDist uint32
	for _, idx := range indices {
		info := &r.Infos[idx]
		dist := uint32(info.Variant.Style.Distance(variant.Style))*1000000 +
			uint32(info.Variant.Weight.Distance(variant.Weight))*1000 +
			uint32(info.Variant.Stretch.Field0)
		if bestIdx == nil || dist < bestDist {
			i := idx
			bestIdx = &i
			bestDist = dist
		}
	}
	return bestIdx
}

func (r FontBook) SelectFamily(family string) ImplIterator {
	return nil
}

func (r FontBook) SelectFallback(like *FontInfo, variant FontVariant, text string) *uint {
	_ = like
	_ = variant
	_ = text
	return nil
}

func (r FontFlags) Bits() uint32 {
	if v, ok := r.Field0.(uint32); ok {
		return v
	}
	return 0
}

func (r FontFlags) FromBitsRetain(bits uint32) FontFlags {
	return FontFlags{Field0: bits}
}

func (r FontFlags) Empty() FontFlags {
	return FontFlags{Field0: uint32(0)}
}

func (r FontFlags) All() FontFlags {
	return FontFlags{Field0: ^uint32(0)}
}

func (r FontFlags) FromBits(bits uint32) *FontFlags {
	f := FontFlags{Field0: bits}
	return &f
}

func (r FontFlags) FromBitsTruncate(bits uint32) FontFlags {
	return FontFlags{Field0: bits}
}

func (r FontFlags) FromName(name string) *FontFlags {
	_ = name
	return nil
}

func (r FontFlags) IsEmpty() bool {
	return r.Bits() == 0
}

func (r FontFlags) IsAll() bool {
	return r.Bits() == ^uint32(0)
}

func (r FontFlags) Intersects(other FontFlags) bool {
	return r.Bits()&other.Bits() != 0
}

func (r FontFlags) Contains(other FontFlags) bool {
	return r.Bits()&other.Bits() == other.Bits()
}

func (r *FontFlags) Insert(other FontFlags) {
	r.Field0 = r.Bits() | other.Bits()
}

func (r *FontFlags) Remove(other FontFlags) {
	r.Field0 = r.Bits() & ^other.Bits()
}

func (r *FontFlags) Toggle(other FontFlags) {
	r.Field0 = r.Bits() ^ other.Bits()
}

func (r *FontFlags) Set(other FontFlags, value bool) {
	if value {
		r.Insert(other)
	} else {
		r.Remove(other)
	}
}

func (r FontFlags) Intersection(other FontFlags) FontFlags {
	return FontFlags{Field0: r.Bits() & other.Bits()}
}

func (r FontFlags) Union(other FontFlags) FontFlags {
	return FontFlags{Field0: r.Bits() | other.Bits()}
}

func (r FontFlags) Difference(other FontFlags) FontFlags {
	return FontFlags{Field0: r.Bits() & ^other.Bits()}
}

func (r FontFlags) SymmetricDifference(other FontFlags) FontFlags {
	return FontFlags{Field0: r.Bits() ^ other.Bits()}
}

func (r FontFlags) Complement() FontFlags {
	return FontFlags{Field0: ^r.Bits()}
}

func (r FontFlags) Fmt(f Formatter) Result {
	return Result{}
}

func (r FontFlags) Bitor(other FontFlags) FontFlags {
	return r.Union(other)
}

func (r *FontFlags) BitorAssign(other FontFlags) {
	r.Insert(other)
}

func (r FontFlags) Bitxor(other FontFlags) FontFlags {
	return r.SymmetricDifference(other)
}

func (r *FontFlags) BitxorAssign(other FontFlags) {
	r.Toggle(other)
}

func (r FontFlags) Bitand(other FontFlags) FontFlags {
	return r.Intersection(other)
}

func (r *FontFlags) BitandAssign(other FontFlags) {
	r.Field0 = r.Bits() & other.Bits()
}

func (r FontFlags) Sub(other FontFlags) FontFlags {
	return r.Difference(other)
}

func (r *FontFlags) SubAssign(other FontFlags) {
	r.Remove(other)
}

func (r FontFlags) Not() FontFlags {
	return r.Complement()
}

func (r *FontFlags) Extend(iterator interface{}) {}

func (r FontFlags) Iter() Iter {
	return Iter{}
}

func (r FontFlags) IterNames() IterNames {
	return IterNames{}
}

func (r FontInfo) New(data []uint8, index uint32) *FontInfo {
	_ = data
	_ = index
	return nil
}

func (r FontInfo) Iter(data []uint8) ImplIterator {
	_ = data
	return nil
}

func (r FontInfo) IsLastResort() bool {
	return false
}

func (r InternalBitFlags) FromStr(s string) (InternalBitFlags, error) {
	_ = s
	return InternalBitFlags{}, fmt.Errorf("not yet implemented: InternalBitFlags.FromStr")
}

func (r InternalBitFlags) Empty() InternalBitFlags {
	return InternalBitFlags{Field0: 0}
}

func (r InternalBitFlags) All() InternalBitFlags {
	return InternalBitFlags{Field0: ^uint32(0)}
}

func (r InternalBitFlags) Bits() uint32 {
	return r.Field0
}

func (r InternalBitFlags) FromBits(bits uint32) *InternalBitFlags {
	f := InternalBitFlags{Field0: bits}
	return &f
}

func (r InternalBitFlags) FromBitsTruncate(bits uint32) InternalBitFlags {
	return InternalBitFlags{Field0: bits}
}

func (r InternalBitFlags) FromBitsRetain(bits uint32) InternalBitFlags {
	return InternalBitFlags{Field0: bits}
}

func (r InternalBitFlags) FromName(name string) *InternalBitFlags {
	_ = name
	return nil
}

func (r InternalBitFlags) IsEmpty() bool {
	return r.Field0 == 0
}

func (r InternalBitFlags) IsAll() bool {
	return r.Field0 == ^uint32(0)
}

func (r InternalBitFlags) Intersects(other InternalBitFlags) bool {
	return r.Field0&other.Field0 != 0
}

func (r InternalBitFlags) Contains(other InternalBitFlags) bool {
	return r.Field0&other.Field0 == other.Field0
}

func (r *InternalBitFlags) Insert(other InternalBitFlags) {
	r.Field0 |= other.Field0
}

func (r *InternalBitFlags) Remove(other InternalBitFlags) {
	r.Field0 &= ^other.Field0
}

func (r *InternalBitFlags) Toggle(other InternalBitFlags) {
	r.Field0 ^= other.Field0
}

func (r *InternalBitFlags) Set(other InternalBitFlags, value bool) {
	if value {
		r.Insert(other)
	} else {
		r.Remove(other)
	}
}

func (r InternalBitFlags) Intersection(other InternalBitFlags) InternalBitFlags {
	return InternalBitFlags{Field0: r.Field0 & other.Field0}
}

func (r InternalBitFlags) Union(other InternalBitFlags) InternalBitFlags {
	return InternalBitFlags{Field0: r.Field0 | other.Field0}
}

func (r InternalBitFlags) Difference(other InternalBitFlags) InternalBitFlags {
	return InternalBitFlags{Field0: r.Field0 & ^other.Field0}
}

func (r InternalBitFlags) SymmetricDifference(other InternalBitFlags) InternalBitFlags {
	return InternalBitFlags{Field0: r.Field0 ^ other.Field0}
}

func (r InternalBitFlags) Complement() InternalBitFlags {
	return InternalBitFlags{Field0: ^r.Field0}
}

func (r InternalBitFlags) Fmt(f Formatter) Result {
	return Result{}
}

func (r InternalBitFlags) Bitor(other InternalBitFlags) InternalBitFlags {
	return r.Union(other)
}

func (r *InternalBitFlags) BitorAssign(other InternalBitFlags) {
	r.Insert(other)
}

func (r InternalBitFlags) Bitxor(other InternalBitFlags) InternalBitFlags {
	return r.SymmetricDifference(other)
}

func (r *InternalBitFlags) BitxorAssign(other InternalBitFlags) {
	r.Toggle(other)
}

func (r InternalBitFlags) Bitand(other InternalBitFlags) InternalBitFlags {
	return r.Intersection(other)
}

func (r *InternalBitFlags) BitandAssign(other InternalBitFlags) {
	r.Field0 &= other.Field0
}

func (r InternalBitFlags) Sub(other InternalBitFlags) InternalBitFlags {
	return r.Difference(other)
}

func (r *InternalBitFlags) SubAssign(other InternalBitFlags) {
	r.Remove(other)
}

func (r InternalBitFlags) Not() InternalBitFlags {
	return r.Complement()
}

func (r *InternalBitFlags) Extend(iterator interface{}) {}

func (r InternalBitFlags) Iter() Iter {
	return Iter{}
}

func (r InternalBitFlags) IterNames() IterNames {
	return IterNames{}
}

func (r *InternalBitFlags) BitsMut() uint32 {
	return r.Field0
}
