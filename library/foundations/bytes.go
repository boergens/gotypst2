package foundations

import (
	"fmt"
	"unicode/utf8"
)

type Bytes struct {
	Field0 DynBytelike
}

type IntoStringError struct {
	Bytes Bytes
	Error Utf8Error
}

type ToBytes struct {
	Field0 Bytes
}

type StrWrapper struct{}

type T struct{}

// unexported helper: wraps a []uint8 as DynBytelike
type byteSlice []uint8

func (b byteSlice) AsBytes() []uint8 { return []uint8(b) }
func (b byteSlice) AsStr() (string, error) {
	if !utf8.Valid([]byte(b)) {
		return "", fmt.Errorf("invalid utf-8 sequence")
	}
	return string(b), nil
}

// unexported helper: wraps a string as DynBytelike (UTF-8 is guaranteed)
type strBytes string

func (s strBytes) AsBytes() []uint8    { return []byte(string(s)) }
func (s strBytes) AsStr() (string, error) { return string(s), nil }

// unexported helpers for index resolution
func (r Bytes) locate(index int64) (int, error) {
	i, ok := r.locateOpt(index)
	if !ok {
		return 0, fmt.Errorf("byte index out of bounds (index: %d, len: %d)", index, r.Len())
	}
	return i, nil
}

func (r Bytes) locateOpt(index int64) (int, bool) {
	length := int64(r.Len())
	var wrapped int64
	if index >= 0 {
		wrapped = index
	} else {
		wrapped = length + index
		if wrapped < 0 {
			return 0, false
		}
	}
	if wrapped > length {
		return 0, false
	}
	return int(wrapped), true
}

func (r Bytes) New(data interface{}) Bytes {
	switch v := data.(type) {
	case DynBytelike:
		return Bytes{Field0: v}
	case []uint8:
		return Bytes{Field0: byteSlice(v)}
	default:
		return Bytes{}
	}
}

func (r Bytes) FromString(data interface{}) Bytes {
	switch v := data.(type) {
	case string:
		return Bytes{Field0: strBytes(v)}
	case DynBytelike:
		return Bytes{Field0: v}
	default:
		return Bytes{}
	}
}

func (r Bytes) IsEmpty() bool {
	return len(r.AsSlice()) == 0
}

func (r Bytes) AsSlice() []uint8 {
	if r.Field0 == nil {
		return nil
	}
	return r.Field0.AsBytes()
}

func (r Bytes) AsStr() (string, error) {
	if r.Field0 == nil {
		return "", nil
	}
	return r.Field0.AsStr()
}

func (r *Bytes) IntoVec() []uint8 {
	s := r.AsSlice()
	result := make([]uint8, len(s))
	copy(result, s)
	return result
}

func (r *Bytes) IntoString() (string, error) {
	s, err := r.AsStr()
	if err != nil {
		return "", err
	}
	return s, nil
}

func (r Bytes) ToStr() (Str, error) {
	s, err := r.AsStr()
	if err != nil {
		var zero Str
		return zero, err
	}
	return Str(s), nil
}

func (r Bytes) Lines() (Lines, error) {
	_, err := r.AsStr()
	if err != nil {
		return Lines{}, err
	}
	return Lines{}, nil
}

func (r Bytes) Construct(value ToBytes) Bytes {
	return value.Field0
}

func (r Bytes) Len() uint {
	return uint(len(r.AsSlice()))
}

func (r Bytes) At(index int64, defaultVal *Value) (Value, error) {
	i, ok := r.locateOpt(index)
	if ok {
		slice := r.AsSlice()
		if i < len(slice) {
			return ValueInt{V: int64(slice[i])}, nil
		}
	}
	if defaultVal != nil {
		return *defaultVal, nil
	}
	return nil, fmt.Errorf(
		"byte index out of bounds (index: %d, len: %d) and no default value was specified",
		index, r.Len())
}

func (r Bytes) Slice(start int64, end *int64, count *int64) (Bytes, error) {
	startIdx, err := r.locate(start)
	if err != nil {
		return Bytes{}, err
	}
	var endVal int64
	if end != nil {
		endVal = *end
	} else if count != nil {
		endVal = int64(startIdx) + *count
	} else {
		endVal = int64(r.Len())
	}
	endIdx, err := r.locate(endVal)
	if err != nil {
		return Bytes{}, err
	}
	if endIdx < startIdx {
		endIdx = startIdx
	}
	slice := r.AsSlice()[startIdx:endIdx]
	copied := make([]uint8, len(slice))
	copy(copied, slice)
	return Bytes{Field0: byteSlice(copied)}, nil
}

func (r Bytes) Constructor() *NativeFuncData { return nil }

func (r Bytes) Scope() Scope { return Scope{} }

func (r Bytes) Repr() string {
	return fmt.Sprintf("bytes(%d)", r.Len())
}

func (r *Bytes) Add(rhs Bytes) Output {
	result := *r
	result.AddAssign(rhs)
	return Output(result)
}

func (r *Bytes) AddAssign(rhs Bytes) {
	if rhs.IsEmpty() {
		return
	}
	if r.IsEmpty() {
		*r = rhs
		return
	}
	combined := append(r.AsSlice(), rhs.AsSlice()...)
	*r = Bytes{Field0: byteSlice(combined)}
}

func (r StrWrapper) AsBytes() []uint8      { return nil }
func (r StrWrapper) AsStr() (string, error) { return "", nil }

func (r T) AsBytes() []uint8      { return nil }
func (r T) AsStr() (string, error) { return "", nil }
