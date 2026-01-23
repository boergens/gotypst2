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

func (r Region) New(size Size, expand Axes) Region { panic("unimplemented") }

func (r Regions) Repeat(size Size, expand Axes) Regions { panic("unimplemented") }

func (r Regions) Base() Size { panic("unimplemented") }

func (r Regions) Map(backlog interface{}, f interface{}) Regions { panic("unimplemented") }

func (r Regions) IsFull() bool { panic("unimplemented") }

func (r Regions) MayBreak() bool { panic("unimplemented") }

func (r Regions) MayProgress() bool { panic("unimplemented") }

func (r Regions) Next() {}

func (r Regions) Iter() ImplIterator { panic("unimplemented") }
