package loading

import "fmt"

type Cbor struct{}

func NewCbor(engine Engine, source Spanned) (Value, error) {
	return Value{}, fmt.Errorf("not yet implemented: CBOR parsing")
}

func (r Cbor) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r Cbor) Decode(engine Engine, data Spanned) (Value, error) {
	return NewCbor(engine, data)
}

func (r Cbor) Encode(value Spanned) (Bytes, error) {
	return Bytes{}, fmt.Errorf("not yet implemented: CBOR encoding")
}

func (r Cbor) Constructor() *NativeFuncData {
	return nil
}

func (r Cbor) Scope() Scope {
	return Scope{}
}
