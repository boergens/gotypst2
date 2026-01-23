package layout


type Fragment struct {
	Field0 []Frame
}

func (r Fragment) Frame(frame Frame) Fragment { panic("unimplemented") }

func (r Fragment) Frames(frames []Frame) Fragment { panic("unimplemented") }

func (r Fragment) IsEmpty() bool { panic("unimplemented") }

func (r Fragment) Len() uint { panic("unimplemented") }

func (r Fragment) IntoFrame() Frame { panic("unimplemented") }

func (r Fragment) IntoFrames() []Frame { panic("unimplemented") }

func (r Fragment) AsSlice() []Frame { panic("unimplemented") }

func (r Fragment) Iter() Iter { panic("unimplemented") }

func (r *Fragment) IterMut() IterMut { panic("unimplemented") }
