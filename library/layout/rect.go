package layout

type Rect struct {
	Min Point
	Max Point
}

func (r Rect) New(min Point, max Point) Rect {
	return Rect{Min: min, Max: max}
}

func (r Rect) FromPosSize(pos Point, size Size) Rect {
	return Rect{
		Min: pos,
		Max: Point{X: pos.X.Add(size.X), Y: pos.Y.Add(size.Y)},
	}
}

func (r Rect) Size() Size {
	return Size{X: r.Max.X.Sub(r.Min.X), Y: r.Max.Y.Sub(r.Min.Y)}
}
