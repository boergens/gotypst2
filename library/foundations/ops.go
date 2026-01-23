package foundations

import (
	"fmt"
	"math"
)

func Join(lhs Value, rhs Value) (Value, error) {
	switch a := lhs.(type) {
	case ValueNone:
		return rhs, nil
	case ValueSymbol:
		switch b := rhs.(type) {
		case ValueNone:
			return lhs, nil
		case ValueSymbol:
			return ValueStr{V: Str(fmt.Sprintf("%s%s", a.V.Get(), b.V.Get()))}, nil
		case ValueStr:
			return ValueStr{V: Str(fmt.Sprintf("%s%s", a.V.Get(), string(b.V)))}, nil
		case ValueContent:
			return ValueContent{V: ContentAdd(SymbolElemPacked(a.V.Get()), b.V)}, nil
		}
	case ValueStr:
		switch b := rhs.(type) {
		case ValueNone:
			return lhs, nil
		case ValueStr:
			return ValueStr{V: a.V + b.V}, nil
		case ValueSymbol:
			return ValueStr{V: Str(fmt.Sprintf("%s%s", string(a.V), b.V.Get()))}, nil
		case ValueContent:
			return ValueContent{V: ContentAdd(TextElemPacked(a.V), b.V)}, nil
		}
	case ValueBytes:
		switch b := rhs.(type) {
		case ValueNone:
			return lhs, nil
		case ValueBytes:
			return ValueBytes{V: BytesAdd(a.V, b.V)}, nil
		}
	case ValueContent:
		switch b := rhs.(type) {
		case ValueNone:
			return lhs, nil
		case ValueContent:
			return ValueContent{V: ContentAdd(a.V, b.V)}, nil
		case ValueSymbol:
			return ValueContent{V: ContentAdd(a.V, SymbolElemPacked(b.V.Get()))}, nil
		case ValueStr:
			return ValueContent{V: ContentAdd(a.V, TextElemPacked(b.V))}, nil
		}
	case ValueArray:
		switch b := rhs.(type) {
		case ValueNone:
			return lhs, nil
		case ValueArray:
			return ValueArray{V: ArrayAdd(a.V, b.V)}, nil
		}
	case ValueDict:
		switch b := rhs.(type) {
		case ValueNone:
			return lhs, nil
		case ValueDict:
			return ValueDict{V: DictAdd(a.V, b.V)}, nil
		}
	case ValueArgs:
		switch b := rhs.(type) {
		case ValueNone:
			return lhs, nil
		case ValueArgs:
			return ValueArgs{V: ArgsAdd(a.V, b.V)}, nil
		}
	}
	if _, ok := rhs.(ValueNone); ok {
		return lhs, nil
	}
	return nil, fmt.Errorf("cannot join %s with %s", ValueTy(lhs).Name(), ValueTy(rhs).Name())
}

func Pos(value Value) (Value, error) {
	switch value.(type) {
	case ValueInt, ValueFloat, ValueDecimal, ValueLength, ValueAngle, ValueRatio, ValueRelative, ValueFraction:
		return value, nil
	}
	return nil, fmt.Errorf("cannot apply unary '+' to %s", ValueTy(value).Name())
}

func Neg(value Value) (Value, error) {
	switch v := value.(type) {
	case ValueInt:
		if v.V == math.MinInt64 {
			return nil, fmt.Errorf("value is too large")
		}
		return ValueInt{V: -v.V}, nil
	case ValueFloat:
		return ValueFloat{V: -v.V}, nil
	case ValueDecimal:
		return ValueDecimal{V: v.V.Neg()}, nil
	case ValueLength:
		return ValueLength{V: v.V.Neg()}, nil
	case ValueAngle:
		return ValueAngle{V: v.V.Neg()}, nil
	case ValueRatio:
		return ValueRatio{V: v.V.Neg()}, nil
	case ValueRelative:
		return ValueRelative{V: v.V.Neg()}, nil
	case ValueFraction:
		return ValueFraction{V: v.V.Neg()}, nil
	case ValueDuration:
		return ValueDuration{V: v.V.Neg()}, nil
	}
	return nil, fmt.Errorf("cannot apply '-' to %s", ValueTy(value).Name())
}

func Add(lhs Value, rhs Value) (Value, error) {
	if _, ok := lhs.(ValueNone); ok {
		return rhs, nil
	}
	if _, ok := rhs.(ValueNone); ok {
		return lhs, nil
	}

	switch a := lhs.(type) {
	case ValueInt:
		switch b := rhs.(type) {
		case ValueInt:
			result, ok := checkedAddInt(a.V, b.V)
			if !ok {
				return nil, tooLarge()
			}
			return ValueInt{V: result}, nil
		case ValueFloat:
			return ValueFloat{V: float64(a.V) + b.V}, nil
		case ValueDecimal:
			ad := DecimalFromInt(a.V)
			r := ad.CheckedAdd(b.V)
			if r == nil {
				return nil, tooLarge()
			}
			return ValueDecimal{V: *r}, nil
		case ValueLength:
			return ValueLength{V: b.V.MulF64(float64(a.V))}, nil
		case ValueAngle:
			return ValueAngle{V: b.V.MulF64(float64(a.V))}, nil
		case ValueRatio:
			return ValueRatio{V: b.V.MulF64(float64(a.V))}, nil
		case ValueRelative:
			return ValueRelative{V: b.V.MulF64(float64(a.V))}, nil
		case ValueFraction:
			return ValueFraction{V: b.V.MulF64(float64(a.V))}, nil
		case ValueDuration:
			return ValueDuration{V: b.V.MulF64(float64(a.V))}, nil
		case ValueDatetime:
			return ValueDatetime{V: b.V}, nil
		}
	case ValueFloat:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueFloat{V: a.V + float64(b.V)}, nil
		case ValueFloat:
			return ValueFloat{V: a.V + b.V}, nil
		}
	case ValueDecimal:
		switch b := rhs.(type) {
		case ValueDecimal:
			r := a.V.CheckedAdd(b.V)
			if r == nil {
				return nil, tooLarge()
			}
			return ValueDecimal{V: *r}, nil
		case ValueInt:
			bd := DecimalFromInt(b.V)
			r := a.V.CheckedAdd(bd)
			if r == nil {
				return nil, tooLarge()
			}
			return ValueDecimal{V: *r}, nil
		}
	case ValueAngle:
		if b, ok := rhs.(ValueAngle); ok {
			return ValueAngle{V: a.V.Add(b.V)}, nil
		}
	case ValueLength:
		switch b := rhs.(type) {
		case ValueLength:
			return ValueLength{V: a.V.Add(b.V)}, nil
		case ValueRatio:
			return ValueRelative{V: RelFromRatioAndLength(b.V, a.V)}, nil
		case ValueRelative:
			return ValueRelative{V: b.V.AddLength(a.V)}, nil
		}
	case ValueRatio:
		switch b := rhs.(type) {
		case ValueLength:
			return ValueRelative{V: RelFromRatioAndLength(a.V, b.V)}, nil
		case ValueRatio:
			return ValueRatio{V: a.V.Add(b.V)}, nil
		case ValueRelative:
			return ValueRelative{V: b.V.AddRatio(a.V)}, nil
		}
	case ValueRelative:
		switch b := rhs.(type) {
		case ValueLength:
			return ValueRelative{V: a.V.AddLength(b.V)}, nil
		case ValueRatio:
			return ValueRelative{V: a.V.AddRatio(b.V)}, nil
		case ValueRelative:
			return ValueRelative{V: a.V.Add(b.V)}, nil
		}
	case ValueFraction:
		if b, ok := rhs.(ValueFraction); ok {
			return ValueFraction{V: a.V.Add(b.V)}, nil
		}
	case ValueSymbol:
		switch b := rhs.(type) {
		case ValueSymbol:
			return ValueStr{V: Str(fmt.Sprintf("%s%s", a.V.Get(), b.V.Get()))}, nil
		case ValueStr:
			return ValueStr{V: Str(fmt.Sprintf("%s%s", a.V.Get(), string(b.V)))}, nil
		case ValueContent:
			return ValueContent{V: ContentAdd(SymbolElemPacked(a.V.Get()), b.V)}, nil
		}
	case ValueStr:
		switch b := rhs.(type) {
		case ValueStr:
			return ValueStr{V: a.V + b.V}, nil
		case ValueSymbol:
			return ValueStr{V: Str(fmt.Sprintf("%s%s", string(a.V), b.V.Get()))}, nil
		case ValueContent:
			return ValueContent{V: ContentAdd(TextElemPacked(a.V), b.V)}, nil
		}
	case ValueBytes:
		if b, ok := rhs.(ValueBytes); ok {
			return ValueBytes{V: BytesAdd(a.V, b.V)}, nil
		}
	case ValueContent:
		switch b := rhs.(type) {
		case ValueContent:
			return ValueContent{V: ContentAdd(a.V, b.V)}, nil
		case ValueSymbol:
			return ValueContent{V: ContentAdd(a.V, SymbolElemPacked(b.V.Get()))}, nil
		case ValueStr:
			return ValueContent{V: ContentAdd(a.V, TextElemPacked(b.V))}, nil
		}
	case ValueArray:
		if b, ok := rhs.(ValueArray); ok {
			return ValueArray{V: ArrayAdd(a.V, b.V)}, nil
		}
	case ValueDict:
		if b, ok := rhs.(ValueDict); ok {
			return ValueDict{V: DictAdd(a.V, b.V)}, nil
		}
	case ValueArgs:
		if b, ok := rhs.(ValueArgs); ok {
			return ValueArgs{V: ArgsAdd(a.V, b.V)}, nil
		}
	case ValueDuration:
		switch b := rhs.(type) {
		case ValueDuration:
			return ValueDuration{V: a.V.Add(b.V)}, nil
		case ValueDatetime:
			return ValueDatetime{V: b.V.AddDuration(a.V)}, nil
		}
	case ValueDatetime:
		if b, ok := rhs.(ValueDuration); ok {
			return ValueDatetime{V: a.V.AddDuration(b.V)}, nil
		}
	}
	return nil, fmt.Errorf("cannot add %s and %s", ValueTy(lhs).Name(), ValueTy(rhs).Name())
}

func Sub(lhs Value, rhs Value) (Value, error) {
	switch a := lhs.(type) {
	case ValueInt:
		switch b := rhs.(type) {
		case ValueInt:
			result, ok := checkedSubInt(a.V, b.V)
			if !ok {
				return nil, tooLarge()
			}
			return ValueInt{V: result}, nil
		case ValueFloat:
			return ValueFloat{V: float64(a.V) - b.V}, nil
		case ValueDecimal:
			ad := DecimalFromInt(a.V)
			r := ad.CheckedSub(b.V)
			if r == nil {
				return nil, tooLarge()
			}
			return ValueDecimal{V: *r}, nil
		}
	case ValueFloat:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueFloat{V: a.V - float64(b.V)}, nil
		case ValueFloat:
			return ValueFloat{V: a.V - b.V}, nil
		}
	case ValueDecimal:
		switch b := rhs.(type) {
		case ValueDecimal:
			r := a.V.CheckedSub(b.V)
			if r == nil {
				return nil, tooLarge()
			}
			return ValueDecimal{V: *r}, nil
		case ValueInt:
			bd := DecimalFromInt(b.V)
			r := a.V.CheckedSub(bd)
			if r == nil {
				return nil, tooLarge()
			}
			return ValueDecimal{V: *r}, nil
		}
	case ValueAngle:
		if b, ok := rhs.(ValueAngle); ok {
			return ValueAngle{V: a.V.Sub(b.V)}, nil
		}
	case ValueLength:
		switch b := rhs.(type) {
		case ValueLength:
			return ValueLength{V: a.V.Sub(b.V)}, nil
		case ValueRatio:
			return ValueRelative{V: RelFromRatioAndLength(b.V.Neg(), a.V)}, nil
		case ValueRelative:
			return ValueRelative{V: b.V.Neg().AddLength(a.V)}, nil
		}
	case ValueRatio:
		switch b := rhs.(type) {
		case ValueLength:
			return ValueRelative{V: RelFromRatioAndLength(a.V, b.V.Neg())}, nil
		case ValueRatio:
			return ValueRatio{V: a.V.Sub(b.V)}, nil
		case ValueRelative:
			return ValueRelative{V: b.V.Neg().AddRatio(a.V)}, nil
		}
	case ValueRelative:
		switch b := rhs.(type) {
		case ValueLength:
			return ValueRelative{V: a.V.AddLength(b.V.Neg())}, nil
		case ValueRatio:
			return ValueRelative{V: a.V.AddRatio(b.V.Neg())}, nil
		case ValueRelative:
			return ValueRelative{V: a.V.Sub(b.V)}, nil
		}
	case ValueFraction:
		if b, ok := rhs.(ValueFraction); ok {
			return ValueFraction{V: a.V.Sub(b.V)}, nil
		}
	case ValueDuration:
		switch b := rhs.(type) {
		case ValueDuration:
			return ValueDuration{V: a.V.Sub(b.V)}, nil
		}
	case ValueDatetime:
		switch b := rhs.(type) {
		case ValueDuration:
			return ValueDatetime{V: a.V.SubDuration(b.V)}, nil
		case ValueDatetime:
			d, err := a.V.SubDatetime(b.V)
			if err != nil {
				return nil, err
			}
			return ValueDuration{V: d}, nil
		}
	}
	return nil, fmt.Errorf("cannot subtract %s from %s", ValueTy(rhs).Name(), ValueTy(lhs).Name())
}

func Mul(lhs Value, rhs Value) (Value, error) {
	switch a := lhs.(type) {
	case ValueInt:
		switch b := rhs.(type) {
		case ValueInt:
			result, ok := checkedMulInt(a.V, b.V)
			if !ok {
				return nil, tooLarge()
			}
			return ValueInt{V: result}, nil
		case ValueFloat:
			return ValueFloat{V: float64(a.V) * b.V}, nil
		case ValueDecimal:
			ad := DecimalFromInt(a.V)
			r := ad.CheckedMul(b.V)
			if r == nil {
				return nil, tooLarge()
			}
			return ValueDecimal{V: *r}, nil
		case ValueLength:
			return ValueLength{V: b.V.MulF64(float64(a.V))}, nil
		case ValueAngle:
			return ValueAngle{V: b.V.MulF64(float64(a.V))}, nil
		case ValueRatio:
			return ValueRatio{V: b.V.MulF64(float64(a.V))}, nil
		case ValueRelative:
			return ValueRelative{V: b.V.MulF64(float64(a.V))}, nil
		case ValueFraction:
			return ValueFraction{V: b.V.MulF64(float64(a.V))}, nil
		case ValueStr:
			return ValueStr{V: b.V.Repeat(int(a.V))}, nil
		case ValueArray:
			return ValueArray{V: b.V.RepeatN(int(a.V))}, nil
		case ValueContent:
			return ValueContent{V: b.V.RepeatN(int(a.V))}, nil
		case ValueDuration:
			return ValueDuration{V: b.V.MulF64(float64(a.V))}, nil
		}
	case ValueFloat:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueFloat{V: a.V * float64(b.V)}, nil
		case ValueFloat:
			return ValueFloat{V: a.V * b.V}, nil
		case ValueLength:
			return ValueLength{V: b.V.MulF64(a.V)}, nil
		case ValueAngle:
			return ValueAngle{V: b.V.MulF64(a.V)}, nil
		case ValueRatio:
			return ValueRatio{V: b.V.MulF64(a.V)}, nil
		case ValueRelative:
			return ValueRelative{V: b.V.MulF64(a.V)}, nil
		case ValueFraction:
			return ValueFraction{V: b.V.MulF64(a.V)}, nil
		case ValueDuration:
			return ValueDuration{V: b.V.MulF64(a.V)}, nil
		}
	case ValueDecimal:
		switch b := rhs.(type) {
		case ValueDecimal:
			r := a.V.CheckedMul(b.V)
			if r == nil {
				return nil, tooLarge()
			}
			return ValueDecimal{V: *r}, nil
		case ValueInt:
			bd := DecimalFromInt(b.V)
			r := a.V.CheckedMul(bd)
			if r == nil {
				return nil, tooLarge()
			}
			return ValueDecimal{V: *r}, nil
		}
	case ValueLength:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueLength{V: a.V.MulF64(float64(b.V))}, nil
		case ValueFloat:
			return ValueLength{V: a.V.MulF64(b.V)}, nil
		case ValueRatio:
			return ValueLength{V: a.V.MulF64(b.V.Get())}, nil
		}
	case ValueAngle:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueAngle{V: a.V.MulF64(float64(b.V))}, nil
		case ValueFloat:
			return ValueAngle{V: a.V.MulF64(b.V)}, nil
		case ValueRatio:
			return ValueAngle{V: a.V.MulF64(b.V.Get())}, nil
		}
	case ValueRatio:
		switch b := rhs.(type) {
		case ValueRatio:
			return ValueRatio{V: a.V.Mul(b.V)}, nil
		case ValueInt:
			return ValueRatio{V: a.V.MulF64(float64(b.V))}, nil
		case ValueFloat:
			return ValueRatio{V: a.V.MulF64(b.V)}, nil
		case ValueLength:
			return ValueLength{V: b.V.MulF64(a.V.Get())}, nil
		case ValueAngle:
			return ValueAngle{V: b.V.MulF64(a.V.Get())}, nil
		case ValueRelative:
			return ValueRelative{V: b.V.MulF64(a.V.Get())}, nil
		case ValueFraction:
			return ValueFraction{V: b.V.MulF64(a.V.Get())}, nil
		}
	case ValueRelative:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueRelative{V: a.V.MulF64(float64(b.V))}, nil
		case ValueFloat:
			return ValueRelative{V: a.V.MulF64(b.V)}, nil
		case ValueRatio:
			return ValueRelative{V: a.V.MulF64(b.V.Get())}, nil
		}
	case ValueFraction:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueFraction{V: a.V.MulF64(float64(b.V))}, nil
		case ValueFloat:
			return ValueFraction{V: a.V.MulF64(b.V)}, nil
		case ValueRatio:
			return ValueFraction{V: a.V.MulF64(b.V.Get())}, nil
		}
	case ValueStr:
		if b, ok := rhs.(ValueInt); ok {
			return ValueStr{V: a.V.Repeat(int(b.V))}, nil
		}
	case ValueArray:
		if b, ok := rhs.(ValueInt); ok {
			return ValueArray{V: a.V.RepeatN(int(b.V))}, nil
		}
	case ValueContent:
		if b, ok := rhs.(ValueInt); ok {
			return ValueContent{V: a.V.RepeatN(int(b.V))}, nil
		}
	case ValueDuration:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueDuration{V: a.V.MulF64(float64(b.V))}, nil
		case ValueFloat:
			return ValueDuration{V: a.V.MulF64(b.V)}, nil
		}
	}
	return nil, fmt.Errorf("cannot multiply %s with %s", ValueTy(lhs).Name(), ValueTy(rhs).Name())
}

func Div(lhs Value, rhs Value) (Value, error) {
	if opsIsZero(rhs) {
		return nil, fmt.Errorf("cannot divide by zero")
	}

	switch a := lhs.(type) {
	case ValueInt:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueFloat{V: float64(a.V) / float64(b.V)}, nil
		case ValueFloat:
			return ValueFloat{V: float64(a.V) / b.V}, nil
		case ValueDecimal:
			ad := DecimalFromInt(a.V)
			r := ad.CheckedDiv(b.V)
			if r == nil {
				return nil, tooLarge()
			}
			return ValueDecimal{V: *r}, nil
		}
	case ValueFloat:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueFloat{V: a.V / float64(b.V)}, nil
		case ValueFloat:
			return ValueFloat{V: a.V / b.V}, nil
		}
	case ValueDecimal:
		switch b := rhs.(type) {
		case ValueDecimal:
			r := a.V.CheckedDiv(b.V)
			if r == nil {
				return nil, tooLarge()
			}
			return ValueDecimal{V: *r}, nil
		case ValueInt:
			bd := DecimalFromInt(b.V)
			r := a.V.CheckedDiv(bd)
			if r == nil {
				return nil, tooLarge()
			}
			return ValueDecimal{V: *r}, nil
		}
	case ValueLength:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueLength{V: a.V.DivF64(float64(b.V))}, nil
		case ValueFloat:
			return ValueLength{V: a.V.DivF64(b.V)}, nil
		case ValueLength:
			r, err := tryDivLength(a.V, b.V)
			if err != nil {
				return nil, err
			}
			return ValueFloat{V: r}, nil
		}
	case ValueAngle:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueAngle{V: a.V.DivF64(float64(b.V))}, nil
		case ValueFloat:
			return ValueAngle{V: a.V.DivF64(b.V)}, nil
		case ValueAngle:
			return ValueFloat{V: a.V.Div(b.V)}, nil
		}
	case ValueRatio:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueRatio{V: a.V.DivF64(float64(b.V))}, nil
		case ValueFloat:
			return ValueRatio{V: a.V.DivF64(b.V)}, nil
		case ValueRatio:
			return ValueFloat{V: a.V.Div(b.V)}, nil
		}
	case ValueRelative:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueRelative{V: a.V.DivF64(float64(b.V))}, nil
		case ValueFloat:
			return ValueRelative{V: a.V.DivF64(b.V)}, nil
		case ValueRelative:
			r, err := tryDivRelative(a.V, b.V)
			if err != nil {
				return nil, err
			}
			return ValueFloat{V: r}, nil
		}
	case ValueFraction:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueFraction{V: a.V.DivF64(float64(b.V))}, nil
		case ValueFloat:
			return ValueFraction{V: a.V.DivF64(b.V)}, nil
		case ValueFraction:
			return ValueFloat{V: a.V.Div(b.V)}, nil
		}
	case ValueDuration:
		switch b := rhs.(type) {
		case ValueInt:
			return ValueDuration{V: a.V.DivF64(float64(b.V))}, nil
		case ValueFloat:
			return ValueDuration{V: a.V.DivF64(b.V)}, nil
		case ValueDuration:
			return ValueFloat{V: a.V.Div(b.V)}, nil
		}
	}
	return nil, fmt.Errorf("cannot divide %s by %s", ValueTy(lhs).Name(), ValueTy(rhs).Name())
}

func Not(value Value) (Value, error) {
	if v, ok := value.(ValueBool); ok {
		return ValueBool{V: !v.V}, nil
	}
	return nil, fmt.Errorf("cannot apply 'not' to %s", ValueTy(value).Name())
}

func And(lhs Value, rhs Value) (Value, error) {
	a, aOk := lhs.(ValueBool)
	b, bOk := rhs.(ValueBool)
	if aOk && bOk {
		return ValueBool{V: a.V && b.V}, nil
	}
	return nil, fmt.Errorf("cannot apply 'and' to %s and %s", ValueTy(lhs).Name(), ValueTy(rhs).Name())
}

func Or(lhs Value, rhs Value) (Value, error) {
	a, aOk := lhs.(ValueBool)
	b, bOk := rhs.(ValueBool)
	if aOk && bOk {
		return ValueBool{V: a.V || b.V}, nil
	}
	return nil, fmt.Errorf("cannot apply 'or' to %s and %s", ValueTy(lhs).Name(), ValueTy(rhs).Name())
}

func Eq(lhs Value, rhs Value) (Value, error) {
	return ValueBool{V: Equal(lhs, rhs)}, nil
}

func Neq(lhs Value, rhs Value) (Value, error) {
	return ValueBool{V: !Equal(lhs, rhs)}, nil
}

func Lt(lhs Value, rhs Value) (Value, error) {
	ord, err := Compare(lhs, rhs)
	if err != nil {
		return nil, err
	}
	return ValueBool{V: ord == OrderingLess}, nil
}

func Leq(lhs Value, rhs Value) (Value, error) {
	ord, err := Compare(lhs, rhs)
	if err != nil {
		return nil, err
	}
	return ValueBool{V: ord == OrderingLess || ord == OrderingEqual}, nil
}

func Gt(lhs Value, rhs Value) (Value, error) {
	ord, err := Compare(lhs, rhs)
	if err != nil {
		return nil, err
	}
	return ValueBool{V: ord == OrderingGreater}, nil
}

func Geq(lhs Value, rhs Value) (Value, error) {
	ord, err := Compare(lhs, rhs)
	if err != nil {
		return nil, err
	}
	return ValueBool{V: ord == OrderingGreater || ord == OrderingEqual}, nil
}

func Equal(lhs Value, rhs Value) bool {
	switch a := lhs.(type) {
	case ValueNone:
		_, ok := rhs.(ValueNone)
		return ok
	case ValueAuto:
		_, ok := rhs.(ValueAuto)
		return ok
	case ValueBool:
		if b, ok := rhs.(ValueBool); ok {
			return a.V == b.V
		}
	case ValueInt:
		switch b := rhs.(type) {
		case ValueInt:
			return a.V == b.V
		case ValueFloat:
			return float64(a.V) == b.V
		case ValueDecimal:
			return DecimalFromInt(a.V) == b.V
		}
	case ValueFloat:
		switch b := rhs.(type) {
		case ValueFloat:
			return a.V == b.V
		case ValueInt:
			return a.V == float64(b.V)
		}
	case ValueDecimal:
		switch b := rhs.(type) {
		case ValueDecimal:
			return a.V == b.V
		case ValueInt:
			return a.V == DecimalFromInt(b.V)
		}
	case ValueLength:
		switch b := rhs.(type) {
		case ValueLength:
			return a.V == b.V
		case ValueRelative:
			return a.V == b.V.Abs && b.V.Rel.IsZero()
		}
	case ValueAngle:
		if b, ok := rhs.(ValueAngle); ok {
			return a.V == b.V
		}
	case ValueRatio:
		switch b := rhs.(type) {
		case ValueRatio:
			return a.V == b.V
		case ValueRelative:
			return a.V == b.V.Rel && b.V.Abs.IsZero()
		}
	case ValueRelative:
		switch b := rhs.(type) {
		case ValueRelative:
			return a.V == b.V
		case ValueLength:
			return a.V.Abs == b.V && a.V.Rel.IsZero()
		case ValueRatio:
			return a.V.Rel == b.V && a.V.Abs.IsZero()
		}
	case ValueFraction:
		if b, ok := rhs.(ValueFraction); ok {
			return a.V == b.V
		}
	case ValueColor:
		if b, ok := rhs.(ValueColor); ok {
			return a.V == b.V
		}
	case ValueSymbol:
		if b, ok := rhs.(ValueSymbol); ok {
			return a.V == b.V
		}
	case ValueVersion:
		if b, ok := rhs.(ValueVersion); ok {
			return a.V == b.V
		}
	case ValueStr:
		if b, ok := rhs.(ValueStr); ok {
			return a.V == b.V
		}
	case ValueBytes:
		if b, ok := rhs.(ValueBytes); ok {
			return a.V == b.V
		}
	case ValueLabel:
		if b, ok := rhs.(ValueLabel); ok {
			return a.V == b.V
		}
	case ValueContent:
		if b, ok := rhs.(ValueContent); ok {
			return a.V == b.V
		}
	case ValueArray:
		if b, ok := rhs.(ValueArray); ok {
			return a.V.Equal(b.V)
		}
	case ValueDict:
		if b, ok := rhs.(ValueDict); ok {
			return a.V == b.V
		}
	case ValueFunc:
		if b, ok := rhs.(ValueFunc); ok {
			return a.V == b.V
		}
	case ValueArgs:
		if b, ok := rhs.(ValueArgs); ok {
			return a.V == b.V
		}
	case ValueType:
		if b, ok := rhs.(ValueType); ok {
			return a.V == b.V
		}
	case ValueModule:
		if b, ok := rhs.(ValueModule); ok {
			return a.V == b.V
		}
	case ValueDatetime:
		if b, ok := rhs.(ValueDatetime); ok {
			return a.V == b.V
		}
	case ValueDuration:
		if b, ok := rhs.(ValueDuration); ok {
			return a.V == b.V
		}
	case ValueDyn:
		if b, ok := rhs.(ValueDyn); ok {
			return a.V == b.V
		}
	}
	return false
}

func Compare(lhs Value, rhs Value) (Ordering, error) {
	switch a := lhs.(type) {
	case ValueBool:
		if b, ok := rhs.(ValueBool); ok {
			return cmpBool(a.V, b.V), nil
		}
	case ValueInt:
		switch b := rhs.(type) {
		case ValueInt:
			return cmpInt(a.V, b.V), nil
		case ValueFloat:
			return tryCmpFloat(float64(a.V), b.V)
		case ValueDecimal:
			return cmpDecimal(DecimalFromInt(a.V), b.V), nil
		}
	case ValueFloat:
		switch b := rhs.(type) {
		case ValueFloat:
			return tryCmpFloat(a.V, b.V)
		case ValueInt:
			return tryCmpFloat(a.V, float64(b.V))
		}
	case ValueDecimal:
		switch b := rhs.(type) {
		case ValueDecimal:
			return cmpDecimal(a.V, b.V), nil
		case ValueInt:
			return cmpDecimal(a.V, DecimalFromInt(b.V)), nil
		}
	case ValueLength:
		if b, ok := rhs.(ValueLength); ok {
			return tryCmpLength(a.V, b.V)
		}
	case ValueAngle:
		if b, ok := rhs.(ValueAngle); ok {
			return cmpAngle(a.V, b.V), nil
		}
	case ValueRatio:
		if b, ok := rhs.(ValueRatio); ok {
			return cmpRatio(a.V, b.V), nil
		}
	case ValueRelative:
		if b, ok := rhs.(ValueRelative); ok {
			return tryCmpRelative(a.V, b.V)
		}
	case ValueFraction:
		if b, ok := rhs.(ValueFraction); ok {
			return cmpFraction(a.V, b.V), nil
		}
	case ValueVersion:
		if b, ok := rhs.(ValueVersion); ok {
			return cmpVersion(a.V, b.V), nil
		}
	case ValueStr:
		if b, ok := rhs.(ValueStr); ok {
			return cmpStr(a.V, b.V), nil
		}
	case ValueDuration:
		if b, ok := rhs.(ValueDuration); ok {
			return cmpDuration(a.V, b.V), nil
		}
	case ValueDatetime:
		if b, ok := rhs.(ValueDatetime); ok {
			return tryCmpDatetime(a.V, b.V)
		}
	case ValueArray:
		if b, ok := rhs.(ValueArray); ok {
			return tryCmpArrays(a.V.Field0, b.V.Field0)
		}
	}
	return OrderingEqual, fmt.Errorf("cannot compare %s and %s", ValueTy(lhs).Name(), ValueTy(rhs).Name())
}

func In(lhs Value, rhs Value) (Value, error) {
	if b := Contains(lhs, rhs); b != nil {
		return ValueBool{V: *b}, nil
	}
	return nil, fmt.Errorf("cannot apply 'in' to %s and %s", ValueTy(lhs).Name(), ValueTy(rhs).Name())
}

func NotIn(lhs Value, rhs Value) (Value, error) {
	if b := Contains(lhs, rhs); b != nil {
		return ValueBool{V: !*b}, nil
	}
	return nil, fmt.Errorf("cannot apply 'not in' to %s and %s", ValueTy(lhs).Name(), ValueTy(rhs).Name())
}

func Contains(lhs Value, rhs Value) *bool {
	switch a := lhs.(type) {
	case ValueStr:
		switch b := rhs.(type) {
		case ValueStr:
			result := strContains(string(b.V), string(a.V))
			return &result
		case ValueDict:
			result := b.V.Contains(string(a.V))
			return &result
		case ValueModule:
			result := b.V.Scope().Get(string(a.V)) != nil
			return &result
		case ValueArray:
			result := b.V.ContainsValue(lhs)
			return &result
		}
	case ValueDyn:
		if b, ok := rhs.(ValueStr); ok {
			if regex, ok := a.V.(Regex); ok {
				result := regex.IsMatch(b.V)
				return &result
			}
		}
	}
	if b, ok := rhs.(ValueArray); ok {
		result := b.V.ContainsValue(lhs)
		return &result
	}
	return nil
}

// Helper functions

func opsIsZero(v Value) bool {
	switch val := v.(type) {
	case ValueInt:
		return val.V == 0
	case ValueFloat:
		return val.V == 0.0
	case ValueDecimal:
		return val.V.IsZero()
	case ValueLength:
		return val.V.IsZero()
	case ValueAngle:
		return val.V.IsZero()
	case ValueRatio:
		return val.V.IsZero()
	case ValueRelative:
		return val.V.IsZero()
	case ValueFraction:
		return val.V.IsZero()
	case ValueDuration:
		return val.V.IsZero()
	}
	return false
}

func tooLarge() error {
	return fmt.Errorf("value is too large")
}

func checkedAddInt(a, b int64) (int64, bool) {
	result := a + b
	if (b > 0 && result < a) || (b < 0 && result > a) {
		return 0, false
	}
	return result, true
}

func checkedSubInt(a, b int64) (int64, bool) {
	result := a - b
	if (b > 0 && result > a) || (b < 0 && result < a) {
		return 0, false
	}
	return result, true
}

func checkedMulInt(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	result := a * b
	if result/a != b {
		return 0, false
	}
	return result, true
}

func tryDivLength(a, b Length) (float64, error) {
	r := a.TryDiv(b)
	if r == nil {
		return 0, fmt.Errorf("cannot divide these two lengths")
	}
	return *r, nil
}

func tryDivRelative(a, b Rel) (float64, error) {
	r := a.TryDiv(b)
	if r == nil {
		return 0, fmt.Errorf("cannot divide these two relative lengths")
	}
	return *r, nil
}

func tryCmpFloat(a, b float64) (Ordering, error) {
	if math.IsNaN(a) || math.IsNaN(b) {
		return OrderingEqual, fmt.Errorf("cannot compare %v with %v", a, b)
	}
	if a < b {
		return OrderingLess, nil
	}
	if a > b {
		return OrderingGreater, nil
	}
	return OrderingEqual, nil
}

func tryCmpLength(a, b Length) (Ordering, error) {
	r := a.PartialCmp(b)
	if r == nil {
		return OrderingEqual, fmt.Errorf("cannot compare %s with %s", a.Repr(), b.Repr())
	}
	return *r, nil
}

func tryCmpRelative(a, b Rel) (Ordering, error) {
	r := a.PartialCmp(b)
	if r == nil {
		return OrderingEqual, fmt.Errorf("cannot compare %s with %s", a.Repr(), b.Repr())
	}
	return *r, nil
}

func tryCmpDatetime(a, b Datetime) (Ordering, error) {
	r := a.PartialCmp(b)
	if r == nil {
		return OrderingEqual, fmt.Errorf("cannot compare %s and %s", a.Kind(), b.Kind())
	}
	return *r, nil
}

func tryCmpArrays(a, b []Value) (Ordering, error) {
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}
	for i := 0; i < minLen; i++ {
		ord, err := Compare(a[i], b[i])
		if err != nil {
			return OrderingEqual, err
		}
		if ord != OrderingEqual {
			return ord, nil
		}
	}
	return cmpInt(int64(len(a)), int64(len(b))), nil
}

func cmpBool(a, b bool) Ordering {
	if a == b {
		return OrderingEqual
	}
	if !a {
		return OrderingLess
	}
	return OrderingGreater
}

func cmpInt(a, b int64) Ordering {
	if a < b {
		return OrderingLess
	}
	if a > b {
		return OrderingGreater
	}
	return OrderingEqual
}

func cmpDecimal(a, b Decimal) Ordering {
	return a.Cmp(b)
}

func cmpAngle(a, b Angle) Ordering {
	return a.Cmp(b)
}

func cmpRatio(a, b Ratio) Ordering {
	return a.Cmp(b)
}

func cmpFraction(a, b Fr) Ordering {
	return a.Cmp(b)
}

func cmpVersion(a, b Version) Ordering {
	return a.Cmp(b)
}

func cmpStr(a, b Str) Ordering {
	if a < b {
		return OrderingLess
	}
	if a > b {
		return OrderingGreater
	}
	return OrderingEqual
}

func cmpDuration(a, b Duration) Ordering {
	return a.Cmp(b)
}

func strContains(haystack, needle string) bool {
	return len(needle) == 0 || (len(haystack) >= len(needle) && containsSubstr(haystack, needle))
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
