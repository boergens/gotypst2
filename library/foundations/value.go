package foundations

type Value interface{ isValue() }

type ValueNone struct{}
type ValueAuto struct{}
type ValueBool struct{ V bool }
type ValueInt struct{ V int64 }
type ValueFloat struct{ V float64 }
type ValueLength struct{ V Length }
type ValueAngle struct{ V Angle }
type ValueRatio struct{ V Ratio }
type ValueRelative struct{ V Rel }
type ValueFraction struct{ V Fr }
type ValueColor struct{ V Color }
type ValueGradient struct{ V Gradient }
type ValueTiling struct{ V Tiling }
type ValueSymbol struct{ V Symbol }
type ValueVersion struct{ V Version }
type ValueStr struct{ V Str }
type ValueBytes struct{ V Bytes }
type ValueLabel struct{ V Label }
type ValueDatetime struct{ V Datetime }
type ValueDecimal struct{ V Decimal }
type ValueDuration struct{ V Duration }
type ValueContent struct{ V Content }
type ValueStyles struct{ V Styles }
type ValueArray struct{ V Array }
type ValueDict struct{ V Dict }
type ValueFunc struct{ V Func }
type ValueArgs struct{ V Args }
type ValueType struct{ V Type }
type ValueModule struct{ V Module }
type ValueDyn struct{ V Dynamic }

func (ValueNone) isValue()     {}
func (ValueAuto) isValue()     {}
func (ValueBool) isValue()     {}
func (ValueInt) isValue()      {}
func (ValueFloat) isValue()    {}
func (ValueLength) isValue()   {}
func (ValueAngle) isValue()    {}
func (ValueRatio) isValue()    {}
func (ValueRelative) isValue() {}
func (ValueFraction) isValue() {}
func (ValueColor) isValue()    {}
func (ValueGradient) isValue() {}
func (ValueTiling) isValue()   {}
func (ValueSymbol) isValue()   {}
func (ValueVersion) isValue()  {}
func (ValueStr) isValue()      {}
func (ValueBytes) isValue()    {}
func (ValueLabel) isValue()    {}
func (ValueDatetime) isValue() {}
func (ValueDecimal) isValue()  {}
func (ValueDuration) isValue() {}
func (ValueContent) isValue()  {}
func (ValueStyles) isValue()   {}
func (ValueArray) isValue()    {}
func (ValueDict) isValue()     {}
func (ValueFunc) isValue()     {}
func (ValueArgs) isValue()     {}
func (ValueType) isValue()     {}
func (ValueModule) isValue()   {}
func (ValueDyn) isValue()      {}

type Dynamic struct {
	Field0 DynBounds
}

func (r Dynamic) New(any interface{}) Dynamic {
	if b, ok := any.(DynBounds); ok {
		return Dynamic{Field0: b}
	}
	return Dynamic{Field0: nil}
}

func (r Dynamic) Is() bool {
	return r.Field0 != nil
}

func (r Dynamic) Downcast() interface{} {
	return r.Field0
}

func (r Dynamic) Ty() Type {
	if r.Field0 != nil {
		return r.Field0.DynTy()
	}
	return Type{}
}

func (r Dynamic) Repr() string {
	if r.Field0 != nil {
		return r.Field0.DynRepr()
	}
	return "dynamic(..)"
}

func (r T) DynEq(other Dynamic) bool {
	if other.Field0 == nil {
		return false
	}
	return r == other.Field0
}

func (r T) DynTy() Type {
	return Type{}
}
