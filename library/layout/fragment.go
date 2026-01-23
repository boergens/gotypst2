package layout

type Fragment struct {
	Field0 []Frame
}

func (r Fragment) Frame(frame Frame) Fragment {
	return Fragment{Field0: []Frame{frame}}
}

func (r Fragment) Frames(frames []Frame) Fragment {
	return Fragment{Field0: frames}
}

func (r Fragment) IsEmpty() bool {
	return len(r.Field0) == 0
}

func (r Fragment) Len() uint {
	return uint(len(r.Field0))
}

func (r Fragment) IntoFrame() Frame {
	if len(r.Field0) != 1 {
		panic("expected exactly one frame")
	}
	return r.Field0[0]
}

func (r Fragment) IntoFrames() []Frame {
	return r.Field0
}

func (r Fragment) AsSlice() []Frame {
	return r.Field0
}

func (r Fragment) Iter() Iter {
	return Iter{}
}

func (r *Fragment) IterMut() IterMut {
	return IterMut{}
}
