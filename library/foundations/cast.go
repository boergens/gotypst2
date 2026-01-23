package foundations


type Reflect interface {
	Input() CastInfo
	Output() CastInfo
	Castable(value Value) bool
	Error(found Value) HintedString
}

type IntoValue interface {
	IntoValue() Value
}

type IntoResult interface {
	IntoResult(span Span) (Value, error)
}

type FromValue interface {
	FromValue(value interface{}) (Self, error)
}

type CastInfo interface { isCastInfo() }

type CastInfoAny struct{}
type CastInfoValue struct {
	V0 Value
	V1 interface{}
}
type CastInfoType struct { V Type }
type CastInfoUnion struct { V []Self }

func (CastInfoAny) isCastInfo() {}
func (CastInfoValue) isCastInfo() {}
func (CastInfoType) isCastInfo() {}
func (CastInfoUnion) isCastInfo() {}

type Container interface{}

type Never int

type Derived struct {
	Source interface{}
	Derived interface{}
}

func (r Derived) New(source interface{}, derived interface{}) Derived {
	return Derived{Source: source, Derived: derived}
}

func (r T) IntoResult(p0 Span) (Value, error) {
	return r.IntoValue(), nil
}
