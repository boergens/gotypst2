package layout

type Region struct {
	Size   Size
	Expand Axes
}

type Regions struct {
	Size    Size
	Expand  Axes
	Full    Abs
	Backlog []Abs
	Last    *Abs
}

func (r Region) New(size Size, expand Axes) Region {
	return Region{Size: size, Expand: expand}
}

func (r Regions) Repeat(size Size, expand Axes) Regions {
	lastVal := size.Y
	return Regions{
		Size:    size,
		Expand:  expand,
		Full:    size.Y,
		Backlog: nil,
		Last:    &lastVal,
	}
}

func (r Regions) Base() Size {
	return Size{X: r.Size.X, Y: r.Full}
}

func (r Regions) Map(backlog interface{}, f interface{}) Regions {
	if fn, ok := f.(func(Size) Size); ok {
		x := r.Size.X
		var newBacklog []Abs
		for _, y := range r.Backlog {
			mapped := fn(Size{X: x, Y: y})
			newBacklog = append(newBacklog, mapped.Y)
		}
		newSize := fn(r.Size)
		newFull := fn(Size{X: x, Y: r.Full}).Y
		var newLast *Abs
		if r.Last != nil {
			lastY := fn(Size{X: x, Y: *r.Last}).Y
			newLast = &lastY
		}
		return Regions{
			Size:    newSize,
			Expand:  r.Expand,
			Full:    newFull,
			Backlog: newBacklog,
			Last:    newLast,
		}
	}
	return r
}

func (r Regions) IsFull() bool {
	return Abs{}.Zero().Fits(r.Size.Y) && r.MayProgress()
}

func (r Regions) MayBreak() bool {
	return len(r.Backlog) > 0 || r.Last != nil
}

func (r Regions) MayProgress() bool {
	if len(r.Backlog) > 0 {
		return true
	}
	if r.Last != nil {
		return r.Size.Y != *r.Last
	}
	return false
}

func (r *Regions) Next() {
	if len(r.Backlog) > 0 {
		height := r.Backlog[0]
		r.Backlog = r.Backlog[1:]
		r.Size.Y = height
		r.Full = height
	} else if r.Last != nil {
		r.Size.Y = *r.Last
		r.Full = *r.Last
	}
}

func (r Regions) Iter() ImplIterator {
	return ImplIterator{}
}
