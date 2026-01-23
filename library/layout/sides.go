package layout

import "reflect"

type Sides struct {
	Left   interface{}
	Top    interface{}
	Right  interface{}
	Bottom interface{}
}

type Side int

const (
	SideLeft Side = iota
	SideTop
	SideRight
	SideBottom
)

func (r Side) Inv() Side {
	switch r {
	case SideLeft:
		return SideRight
	case SideTop:
		return SideBottom
	case SideRight:
		return SideLeft
	case SideBottom:
		return SideTop
	}
	return r
}

func (r Side) NextCw() Side {
	switch r {
	case SideLeft:
		return SideTop
	case SideTop:
		return SideRight
	case SideRight:
		return SideBottom
	case SideBottom:
		return SideLeft
	}
	return r
}

func (r Side) NextCcw() Side {
	switch r {
	case SideLeft:
		return SideBottom
	case SideTop:
		return SideLeft
	case SideRight:
		return SideTop
	case SideBottom:
		return SideRight
	}
	return r
}

func (r Side) StartCorner() Corner {
	switch r {
	case SideLeft:
		return CornerBottomLeft
	case SideTop:
		return CornerTopLeft
	case SideRight:
		return CornerTopRight
	case SideBottom:
		return CornerBottomRight
	}
	return CornerTopLeft
}

func (r Side) EndCorner() Corner {
	return r.NextCw().StartCorner()
}

func (r Side) Axis() Axis {
	switch r {
	case SideLeft, SideRight:
		return AxisY
	case SideTop, SideBottom:
		return AxisX
	}
	return AxisX
}

func (r Sides) New(left interface{}, top interface{}, right interface{}, bottom interface{}) Sides {
	return Sides{Left: left, Top: top, Right: right, Bottom: bottom}
}

func (r Sides) Splat(value interface{}) Sides {
	return Sides{Left: value, Top: value, Right: value, Bottom: value}
}

func (r Sides) Map(f interface{}) Sides {
	if fn, ok := f.(func(interface{}) interface{}); ok {
		return Sides{
			Left:   fn(r.Left),
			Top:    fn(r.Top),
			Right:  fn(r.Right),
			Bottom: fn(r.Bottom),
		}
	}
	return r
}

func (r Sides) AsRef() Sides {
	return r
}

func (r Sides) Zip(other Sides) Sides {
	return Sides{
		Left:   [2]interface{}{r.Left, other.Left},
		Top:    [2]interface{}{r.Top, other.Top},
		Right:  [2]interface{}{r.Right, other.Right},
		Bottom: [2]interface{}{r.Bottom, other.Bottom},
	}
}

func (r Sides) Iter() ImplIterator {
	return ImplIterator{}
}

func (r Sides) MapCorners(f interface{}) Corners {
	if fn, ok := f.(func(interface{}, interface{}) interface{}); ok {
		return Corners{
			TopLeft:     fn(r.Left, r.Top),
			TopRight:    fn(r.Top, r.Right),
			BottomRight: fn(r.Right, r.Bottom),
			BottomLeft:  fn(r.Bottom, r.Left),
		}
	}
	return Corners{}
}

func (r Sides) IsUniform() bool {
	return reflect.DeepEqual(r.Left, r.Top) &&
		reflect.DeepEqual(r.Top, r.Right) &&
		reflect.DeepEqual(r.Right, r.Bottom)
}

func (r Sides) SumByAxis() Axes {
	return Axes{}
}

func (r Sides) UnwrapOr(defaultVal interface{}) Sides {
	left := r.Left
	if left == nil {
		left = defaultVal
	}
	top := r.Top
	if top == nil {
		top = defaultVal
	}
	right := r.Right
	if right == nil {
		right = defaultVal
	}
	bottom := r.Bottom
	if bottom == nil {
		bottom = defaultVal
	}
	return Sides{Left: left, Top: top, Right: right, Bottom: bottom}
}

func (r Sides) UnwrapOrDefault() Sides {
	return r.UnwrapOr(nil)
}

func (r Sides) RelativeTo(size Size) Sides {
	return Sides{}
}

func (r Sides) IsZero() bool {
	return r.Left == nil && r.Top == nil && r.Right == nil && r.Bottom == nil
}

func (r Sides) GetRef(side Side) interface{} {
	switch side {
	case SideLeft:
		return r.Left
	case SideTop:
		return r.Top
	case SideRight:
		return r.Right
	case SideBottom:
		return r.Bottom
	}
	return nil
}

func (r *Sides) GetMut(side Side) interface{} {
	switch side {
	case SideLeft:
		return r.Left
	case SideTop:
		return r.Top
	case SideRight:
		return r.Right
	case SideBottom:
		return r.Bottom
	}
	return nil
}
