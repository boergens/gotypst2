package layout

import "reflect"

type Corners struct {
	TopLeft     interface{}
	TopRight    interface{}
	BottomRight interface{}
	BottomLeft  interface{}
}

type Corner int

const (
	CornerTopLeft Corner = iota
	CornerTopRight
	CornerBottomRight
	CornerBottomLeft
)

func (r Corner) Inv() Corner {
	switch r {
	case CornerTopLeft:
		return CornerBottomRight
	case CornerTopRight:
		return CornerBottomLeft
	case CornerBottomRight:
		return CornerTopLeft
	case CornerBottomLeft:
		return CornerTopRight
	}
	return r
}

func (r Corner) NextCw() Corner {
	switch r {
	case CornerTopLeft:
		return CornerTopRight
	case CornerTopRight:
		return CornerBottomRight
	case CornerBottomRight:
		return CornerBottomLeft
	case CornerBottomLeft:
		return CornerTopLeft
	}
	return r
}

func (r Corner) NextCcw() Corner {
	switch r {
	case CornerTopLeft:
		return CornerBottomLeft
	case CornerTopRight:
		return CornerTopLeft
	case CornerBottomRight:
		return CornerTopRight
	case CornerBottomLeft:
		return CornerBottomRight
	}
	return r
}

func (r Corner) SideCw() Side {
	switch r {
	case CornerTopLeft:
		return SideTop
	case CornerTopRight:
		return SideRight
	case CornerBottomRight:
		return SideBottom
	case CornerBottomLeft:
		return SideLeft
	}
	return SideTop
}

func (r Corner) SideCcw() Side {
	switch r {
	case CornerTopLeft:
		return SideLeft
	case CornerTopRight:
		return SideTop
	case CornerBottomRight:
		return SideRight
	case CornerBottomLeft:
		return SideBottom
	}
	return SideTop
}

func (r Corners) New(topLeft interface{}, topRight interface{}, bottomRight interface{}, bottomLeft interface{}) Corners {
	return Corners{
		TopLeft:     topLeft,
		TopRight:    topRight,
		BottomRight: bottomRight,
		BottomLeft:  bottomLeft,
	}
}

func (r Corners) Splat(value interface{}) Corners {
	return Corners{
		TopLeft:     value,
		TopRight:    value,
		BottomRight: value,
		BottomLeft:  value,
	}
}

func (r Corners) Map(f interface{}) Corners {
	fn := reflect.ValueOf(f)
	return Corners{
		TopLeft:     fn.Call([]reflect.Value{reflect.ValueOf(r.TopLeft)})[0].Interface(),
		TopRight:    fn.Call([]reflect.Value{reflect.ValueOf(r.TopRight)})[0].Interface(),
		BottomRight: fn.Call([]reflect.Value{reflect.ValueOf(r.BottomRight)})[0].Interface(),
		BottomLeft:  fn.Call([]reflect.Value{reflect.ValueOf(r.BottomLeft)})[0].Interface(),
	}
}

func (r Corners) Zip(other Corners) Corners {
	return Corners{
		TopLeft:     [2]interface{}{r.TopLeft, other.TopLeft},
		TopRight:    [2]interface{}{r.TopRight, other.TopRight},
		BottomRight: [2]interface{}{r.BottomRight, other.BottomRight},
		BottomLeft:  [2]interface{}{r.BottomLeft, other.BottomLeft},
	}
}

func (r Corners) Iter() ImplIterator {
	return ImplIterator{}
}

func (r Corners) IsUniform() bool {
	return reflect.DeepEqual(r.TopLeft, r.TopRight) &&
		reflect.DeepEqual(r.TopRight, r.BottomRight) &&
		reflect.DeepEqual(r.BottomRight, r.BottomLeft)
}

func (r Corners) UnwrapOrDefault() Corners {
	return Corners{
		TopLeft:     cornersUnwrapOrDefault(r.TopLeft),
		TopRight:    cornersUnwrapOrDefault(r.TopRight),
		BottomRight: cornersUnwrapOrDefault(r.BottomRight),
		BottomLeft:  cornersUnwrapOrDefault(r.BottomLeft),
	}
}

func (r Corners) GetRef(corner Corner) interface{} {
	switch corner {
	case CornerTopLeft:
		return r.TopLeft
	case CornerTopRight:
		return r.TopRight
	case CornerBottomRight:
		return r.BottomRight
	case CornerBottomLeft:
		return r.BottomLeft
	}
	return nil
}

func (r *Corners) GetMut(corner Corner) interface{} {
	switch corner {
	case CornerTopLeft:
		return &r.TopLeft
	case CornerTopRight:
		return &r.TopRight
	case CornerBottomRight:
		return &r.BottomRight
	case CornerBottomLeft:
		return &r.BottomLeft
	}
	return nil
}

func cornersUnwrapOrDefault(v interface{}) interface{} {
	if v == nil {
		return nil
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr && rv.IsNil() {
		return reflect.Zero(rv.Type().Elem()).Interface()
	}
	return v
}
