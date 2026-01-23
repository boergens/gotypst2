package layout

import "reflect"

// Output is a type alias for operator trait associated types.
// In Rust, each operator trait (Not, BitOr, BitAnd, etc.) has an associated
// Output type. In Go, we use interface{} as a placeholder.
type Output = interface{}

type Axes struct {
	X interface{}
	Y interface{}
}

type Axis int

const (
	AxisX Axis = iota
	AxisY
)

type AxesBool struct {
	X bool
	Y bool
}

func (r Axes) New(x interface{}, y interface{}) Axes {
	return Axes{X: x, Y: y}
}

func (r Axes) Splat(v interface{}) Axes {
	return Axes{X: v, Y: v}
}

func (r Axes) Map(f interface{}) Axes {
	fn := reflect.ValueOf(f)
	xResult := fn.Call([]reflect.Value{reflect.ValueOf(r.X)})
	yResult := fn.Call([]reflect.Value{reflect.ValueOf(r.Y)})
	return Axes{X: xResult[0].Interface(), Y: yResult[0].Interface()}
}

func (r Axes) AsRef() Axes {
	return Axes{X: &r.X, Y: &r.Y}
}

func (r Axes) AsDeref() Axes {
	xv := reflect.ValueOf(r.X)
	yv := reflect.ValueOf(r.Y)
	if xv.Kind() == reflect.Ptr {
		xv = xv.Elem()
	}
	if yv.Kind() == reflect.Ptr {
		yv = yv.Elem()
	}
	return Axes{X: xv.Interface(), Y: yv.Interface()}
}

func (r *Axes) AsMut() Axes {
	return Axes{X: &r.X, Y: &r.Y}
}

func (r Axes) Zip(other Axes) Axes {
	return Axes{
		X: [2]interface{}{r.X, other.X},
		Y: [2]interface{}{r.Y, other.Y},
	}
}

func (r Axes) ZipMap(other Axes, f interface{}) Axes {
	fn := reflect.ValueOf(f)
	xResult := fn.Call([]reflect.Value{reflect.ValueOf(r.X), reflect.ValueOf(other.X)})
	yResult := fn.Call([]reflect.Value{reflect.ValueOf(r.Y), reflect.ValueOf(other.Y)})
	return Axes{X: xResult[0].Interface(), Y: yResult[0].Interface()}
}

func (r Axes) Any(f interface{}) bool {
	fn := reflect.ValueOf(f)
	xResult := fn.Call([]reflect.Value{reflect.ValueOf(r.X)})
	if xResult[0].Bool() {
		return true
	}
	yResult := fn.Call([]reflect.Value{reflect.ValueOf(r.Y)})
	return yResult[0].Bool()
}

func (r Axes) All(f interface{}) bool {
	fn := reflect.ValueOf(f)
	xResult := fn.Call([]reflect.Value{reflect.ValueOf(r.X)})
	if !xResult[0].Bool() {
		return false
	}
	yResult := fn.Call([]reflect.Value{reflect.ValueOf(r.Y)})
	return yResult[0].Bool()
}

func (r Axes) WithX(x interface{}) Axes {
	return Axes{X: x, Y: nil}
}

func (r Axes) WithY(y interface{}) Axes {
	return Axes{X: nil, Y: y}
}

func (r Axes) Min(other Axes) Axes {
	return Axes{
		X: minVal(r.X, other.X),
		Y: minVal(r.Y, other.Y),
	}
}

func (r Axes) Max(other Axes) Axes {
	return Axes{
		X: maxVal(r.X, other.X),
		Y: maxVal(r.Y, other.Y),
	}
}

func (r Axes) MinBySide() interface{} {
	return minVal(r.X, r.Y)
}

func (r Axes) MaxBySide() interface{} {
	return maxVal(r.X, r.Y)
}

func (r Axes) RelativeTo(size Size) Size {
	// In Rust, this calls self.x.relative_to(size.x) and self.y.relative_to(size.y).
	// Since Size is currently a stub type, return zero value.
	return Size(0)
}

func (r Axes) GetRef(axis Axis) interface{} {
	switch axis {
	case AxisX:
		return r.X
	case AxisY:
		return r.Y
	}
	return nil
}

func (r *Axes) GetMut(axis Axis) interface{} {
	switch axis {
	case AxisX:
		return &r.X
	case AxisY:
		return &r.Y
	}
	return nil
}

func (r Axes) UnwrapOr(other Axes) Axes {
	xv := reflect.ValueOf(r.X)
	yv := reflect.ValueOf(r.Y)
	var x, y interface{}
	if xv.IsValid() {
		m := xv.MethodByName("UnwrapOr")
		if m.IsValid() {
			x = m.Call([]reflect.Value{reflect.ValueOf(other.X)})[0].Interface()
		} else {
			x = other.X
		}
	} else {
		x = other.X
	}
	if yv.IsValid() {
		m := yv.MethodByName("UnwrapOr")
		if m.IsValid() {
			y = m.Call([]reflect.Value{reflect.ValueOf(other.Y)})[0].Interface()
		} else {
			y = other.Y
		}
	} else {
		y = other.Y
	}
	return Axes{X: x, Y: y}
}

func (r AxesBool) Select(t Axes, f Axes) Axes {
	var result Axes
	if r.X {
		result.X = t.X
	} else {
		result.X = f.X
	}
	if r.Y {
		result.Y = t.Y
	} else {
		result.Y = f.Y
	}
	return result
}

func (r AxesBool) Not() Output {
	return AxesBool{X: !r.X, Y: !r.Y}
}

func (r AxesBool) Bitor(rhs AxesBool) Output {
	return AxesBool{X: r.X || rhs.X, Y: r.Y || rhs.Y}
}

func (r AxesBool) Bitand(rhs AxesBool) Output {
	return AxesBool{X: r.X && rhs.X, Y: r.Y && rhs.Y}
}

func (r *AxesBool) BitorAssign(rhs AxesBool) {
	r.X = r.X || rhs.X
	r.Y = r.Y || rhs.Y
}

func (r *AxesBool) BitandAssign(rhs AxesBool) {
	r.X = r.X && rhs.X
	r.Y = r.Y && rhs.Y
}

func (r Axis) Dir(positive bool) Dir {
	switch r {
	case AxisX:
		if positive {
			return DirLTR
		}
		return DirRTL
	case AxisY:
		if positive {
			return DirTTB
		}
		return DirBTT
	}
	return DirLTR
}

func (r Axis) Other() Axis {
	switch r {
	case AxisX:
		return AxisY
	case AxisY:
		return AxisX
	}
	return AxisX
}

// compareVals compares two interface{} values for ordering.
// Returns -1 if a < b, 0 if a == b, 1 if a > b.
func compareVals(a, b interface{}) int {
	av := reflect.ValueOf(a)
	bv := reflect.ValueOf(b)
	switch av.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		ai, bi := av.Int(), bv.Int()
		if ai < bi {
			return -1
		}
		if ai > bi {
			return 1
		}
		return 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		ai, bi := av.Uint(), bv.Uint()
		if ai < bi {
			return -1
		}
		if ai > bi {
			return 1
		}
		return 0
	case reflect.Float32, reflect.Float64:
		af, bf := av.Float(), bv.Float()
		if af < bf {
			return -1
		}
		if af > bf {
			return 1
		}
		return 0
	}
	// Try calling Cmp method if available
	m := av.MethodByName("Cmp")
	if m.IsValid() {
		result := m.Call([]reflect.Value{bv})
		return int(result[0].Int())
	}
	return 0
}

func minVal(a, b interface{}) interface{} {
	if compareVals(a, b) <= 0 {
		return a
	}
	return b
}

func maxVal(a, b interface{}) interface{} {
	if compareVals(a, b) >= 0 {
		return a
	}
	return b
}
