package layout


type Sides struct {
	Left interface{}
	Top interface{}
	Right interface{}
	Bottom interface{}
}

type Side int

const (
	SideLeft Side = iota
	SideTop
	SideRight
	SideBottom
)

func (r Side) Inv() Side { panic("unimplemented") }

func (r Side) NextCw() Side { panic("unimplemented") }

func (r Side) NextCcw() Side { panic("unimplemented") }

func (r Side) StartCorner() Corner { panic("unimplemented") }

func (r Side) EndCorner() Corner { panic("unimplemented") }

func (r Side) Axis() Axis { panic("unimplemented") }

func (r Sides) New(left interface{}, top interface{}, right interface{}, bottom interface{}) Sides { panic("unimplemented") }

func (r Sides) Splat(value interface{}) Sides { panic("unimplemented") }

func (r Sides) Map(f interface{}) Sides { panic("unimplemented") }

func (r Sides) AsRef() Sides { panic("unimplemented") }

func (r Sides) Zip(other Sides) Sides { panic("unimplemented") }

func (r Sides) Iter() ImplIterator { panic("unimplemented") }

func (r Sides) MapCorners(f interface{}) Corners { panic("unimplemented") }

func (r Sides) IsUniform() bool { panic("unimplemented") }

func (r Sides) SumByAxis() Axes { panic("unimplemented") }

func (r Sides) UnwrapOr(defaultVal interface{}) Sides { panic("unimplemented") }

func (r Sides) UnwrapOrDefault() Sides { panic("unimplemented") }

func (r Sides) RelativeTo(size Size) Sides { panic("unimplemented") }

func (r Sides) IsZero() bool { panic("unimplemented") }

func (r Sides) GetRef(side Side) interface{} { panic("unimplemented") }

func (r *Sides) GetMut(side Side) interface{} { panic("unimplemented") }
