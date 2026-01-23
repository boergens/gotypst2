package loading

import "fmt"

type JSON struct{}

func NewJSON(engine Engine, source Spanned) (Value, error) {
	return Value{}, fmt.Errorf("not yet implemented: JSON parsing")
}

func (r JSON) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r JSON) Decode(engine Engine, data Spanned) (Value, error) {
	return NewJSON(engine, data)
}

func (r JSON) Encode(value Spanned, pretty bool) (Str, error) {
	return Str{}, fmt.Errorf("not yet implemented: JSON encoding")
}

func (r JSON) Constructor() *NativeFuncData {
	return nil
}

func (r JSON) Scope() Scope {
	return Scope{}
}
