package loading

import "fmt"

type Yaml struct{}

func NewYaml(engine Engine, source Spanned) (Value, error) {
	return Value{}, fmt.Errorf("not yet implemented: YAML parsing")
}

func FormatYamlError(err Error) LoadError {
	return LoadError{}
}

func (r Yaml) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r Yaml) Decode(engine Engine, data Spanned) (Value, error) {
	return NewYaml(engine, data)
}

func (r Yaml) Encode(value Spanned) (Str, error) {
	return Str{}, fmt.Errorf("not yet implemented: YAML encoding")
}

func (r Yaml) Constructor() *NativeFuncData {
	return nil
}

func (r Yaml) Scope() Scope {
	return Scope{}
}
