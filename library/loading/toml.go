package loading

import "fmt"

type Toml struct{}

func NewToml(engine Engine, source Spanned) (Dict, error) {
	return Dict{}, fmt.Errorf("not yet implemented: TOML parsing")
}

func (r Toml) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r Toml) Decode(engine Engine, data Spanned) (Dict, error) {
	return NewToml(engine, data)
}

func (r Toml) Encode(value Spanned, pretty bool) (Str, error) {
	return Str{}, fmt.Errorf("not yet implemented: TOML encoding")
}

func (r Toml) Constructor() *NativeFuncData {
	return nil
}

func (r Toml) Scope() Scope {
	return Scope{}
}
