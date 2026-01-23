package loading

import "fmt"

type XML struct{}

func NewXML(engine Engine, source Spanned) (Value, error) {
	return Value{}, fmt.Errorf("not yet implemented: XML parsing")
}

func (r XML) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r XML) Decode(engine Engine, data Spanned) (Value, error) {
	return NewXML(engine, data)
}

func (r XML) Constructor() *NativeFuncData {
	return nil
}

func (r XML) Scope() Scope {
	return Scope{}
}
