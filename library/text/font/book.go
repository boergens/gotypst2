package font


type FontBook struct {
	FamiliesField map[string][]uint
	Infos []FontInfo
}

type FontInfo struct {
	Family string
	Variant FontVariant
	Flags FontFlags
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

func (r Coverage) FromVec(codepoints []uint32) Coverage { panic("unimplemented") }

func (r Coverage) Contains(c uint32) bool { panic("unimplemented") }

func (r Coverage) Iter() ImplIterator { panic("unimplemented") }

func (r FontBook) New() FontBook { panic("unimplemented") }

func (r FontBook) FromInfos(infos ImplIntoIterator) FontBook { panic("unimplemented") }

func (r FontBook) FromFonts(fonts ImplIntoIterator) FontBook { panic("unimplemented") }

func (r *FontBook) Push(info FontInfo) {}

func (r FontBook) Info(index uint) *FontInfo { panic("unimplemented") }

func (r FontBook) ContainsFamily(family string) bool { panic("unimplemented") }

func (r FontBook) Families() ImplIterator { panic("unimplemented") }

func (r FontBook) Select(family string, variant FontVariant) *uint { panic("unimplemented") }

func (r FontBook) SelectFamily(family string) ImplIterator { panic("unimplemented") }

func (r FontBook) SelectFallback(like *FontInfo, variant FontVariant, text string) *uint { panic("unimplemented") }

func (r FontFlags) Bits() uint32 { panic("unimplemented") }

func (r FontFlags) FromBitsRetain(bits uint32) FontFlags { panic("unimplemented") }

func (r FontFlags) Empty() FontFlags { panic("unimplemented") }

func (r FontFlags) All() FontFlags { panic("unimplemented") }

func (r FontFlags) FromBits(bits uint32) *FontFlags { panic("unimplemented") }

func (r FontFlags) FromBitsTruncate(bits uint32) FontFlags { panic("unimplemented") }

func (r FontFlags) FromName(name string) *FontFlags { panic("unimplemented") }

func (r FontFlags) IsEmpty() bool { panic("unimplemented") }

func (r FontFlags) IsAll() bool { panic("unimplemented") }

func (r FontFlags) Intersects(other FontFlags) bool { panic("unimplemented") }

func (r FontFlags) Contains(other FontFlags) bool { panic("unimplemented") }

func (r *FontFlags) Insert(other FontFlags) {}

func (r *FontFlags) Remove(other FontFlags) {}

func (r *FontFlags) Toggle(other FontFlags) {}

func (r *FontFlags) Set(other FontFlags, value bool) {}

func (r FontFlags) Intersection(other FontFlags) FontFlags { panic("unimplemented") }

func (r FontFlags) Union(other FontFlags) FontFlags { panic("unimplemented") }

func (r FontFlags) Difference(other FontFlags) FontFlags { panic("unimplemented") }

func (r FontFlags) SymmetricDifference(other FontFlags) FontFlags { panic("unimplemented") }

func (r FontFlags) Complement() FontFlags { panic("unimplemented") }

func (r FontFlags) Fmt(f Formatter) Result { panic("unimplemented") }

func (r FontFlags) Bitor(other FontFlags) FontFlags { panic("unimplemented") }

func (r *FontFlags) BitorAssign(other FontFlags) {}

func (r FontFlags) Bitxor(other FontFlags) FontFlags { panic("unimplemented") }

func (r *FontFlags) BitxorAssign(other FontFlags) {}

func (r FontFlags) Bitand(other FontFlags) FontFlags { panic("unimplemented") }

func (r *FontFlags) BitandAssign(other FontFlags) {}

func (r FontFlags) Sub(other FontFlags) FontFlags { panic("unimplemented") }

func (r *FontFlags) SubAssign(other FontFlags) {}

func (r FontFlags) Not() FontFlags { panic("unimplemented") }

func (r *FontFlags) Extend(iterator interface{}) {}

func (r FontFlags) Iter() Iter { panic("unimplemented") }

func (r FontFlags) IterNames() IterNames { panic("unimplemented") }

func (r FontInfo) New(data []uint8, index uint32) *FontInfo { panic("unimplemented") }

func (r FontInfo) Iter(data []uint8) ImplIterator { panic("unimplemented") }

func (r FontInfo) IsLastResort() bool { panic("unimplemented") }

func (r InternalBitFlags) FromStr(s string) (InternalBitFlags, error) { panic("unimplemented") }

func (r InternalBitFlags) Empty() InternalBitFlags { panic("unimplemented") }

func (r InternalBitFlags) All() InternalBitFlags { panic("unimplemented") }

func (r InternalBitFlags) Bits() uint32 { panic("unimplemented") }

func (r InternalBitFlags) FromBits(bits uint32) *InternalBitFlags { panic("unimplemented") }

func (r InternalBitFlags) FromBitsTruncate(bits uint32) InternalBitFlags { panic("unimplemented") }

func (r InternalBitFlags) FromBitsRetain(bits uint32) InternalBitFlags { panic("unimplemented") }

func (r InternalBitFlags) FromName(name string) *InternalBitFlags { panic("unimplemented") }

func (r InternalBitFlags) IsEmpty() bool { panic("unimplemented") }

func (r InternalBitFlags) IsAll() bool { panic("unimplemented") }

func (r InternalBitFlags) Intersects(other InternalBitFlags) bool { panic("unimplemented") }

func (r InternalBitFlags) Contains(other InternalBitFlags) bool { panic("unimplemented") }

func (r *InternalBitFlags) Insert(other InternalBitFlags) {}

func (r *InternalBitFlags) Remove(other InternalBitFlags) {}

func (r *InternalBitFlags) Toggle(other InternalBitFlags) {}

func (r *InternalBitFlags) Set(other InternalBitFlags, value bool) {}

func (r InternalBitFlags) Intersection(other InternalBitFlags) InternalBitFlags { panic("unimplemented") }

func (r InternalBitFlags) Union(other InternalBitFlags) InternalBitFlags { panic("unimplemented") }

func (r InternalBitFlags) Difference(other InternalBitFlags) InternalBitFlags { panic("unimplemented") }

func (r InternalBitFlags) SymmetricDifference(other InternalBitFlags) InternalBitFlags { panic("unimplemented") }

func (r InternalBitFlags) Complement() InternalBitFlags { panic("unimplemented") }

func (r InternalBitFlags) Fmt(f Formatter) Result { panic("unimplemented") }

func (r InternalBitFlags) Bitor(other InternalBitFlags) InternalBitFlags { panic("unimplemented") }

func (r *InternalBitFlags) BitorAssign(other InternalBitFlags) {}

func (r InternalBitFlags) Bitxor(other InternalBitFlags) InternalBitFlags { panic("unimplemented") }

func (r *InternalBitFlags) BitxorAssign(other InternalBitFlags) {}

func (r InternalBitFlags) Bitand(other InternalBitFlags) InternalBitFlags { panic("unimplemented") }

func (r *InternalBitFlags) BitandAssign(other InternalBitFlags) {}

func (r InternalBitFlags) Sub(other InternalBitFlags) InternalBitFlags { panic("unimplemented") }

func (r *InternalBitFlags) SubAssign(other InternalBitFlags) {}

func (r InternalBitFlags) Not() InternalBitFlags { panic("unimplemented") }

func (r *InternalBitFlags) Extend(iterator interface{}) {}

func (r InternalBitFlags) Iter() Iter { panic("unimplemented") }

func (r InternalBitFlags) IterNames() IterNames { panic("unimplemented") }

func (r *InternalBitFlags) BitsMut() uint32 { panic("unimplemented") }
