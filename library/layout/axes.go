package layout


type Axes struct {
	X interface{}
	Y interface{}
}

type Axis int

const (
	AxisX Axis = iota
	AxisY
)

type AxesBool struct{}

func (r Axes) New(x interface{}, y interface{}) Axes { panic("unimplemented") }

func (r Axes) Splat(v interface{}) Axes { panic("unimplemented") }

func (r Axes) Map(f interface{}) Axes { panic("unimplemented") }

func (r Axes) AsRef() Axes { panic("unimplemented") }

func (r Axes) AsDeref() Axes { panic("unimplemented") }

func (r *Axes) AsMut() Axes { panic("unimplemented") }

func (r Axes) Zip(other Axes) Axes { panic("unimplemented") }

func (r Axes) ZipMap(other Axes, f interface{}) Axes { panic("unimplemented") }

func (r Axes) Any(f interface{}) bool { panic("unimplemented") }

func (r Axes) All(f interface{}) bool { panic("unimplemented") }

func (r Axes) WithX(x interface{}) Axes { panic("unimplemented") }

func (r Axes) WithY(y interface{}) Axes { panic("unimplemented") }

func (r Axes) Min(other Axes) Axes { panic("unimplemented") }

func (r Axes) Max(other Axes) Axes { panic("unimplemented") }

func (r Axes) MinBySide() interface{} { panic("unimplemented") }

func (r Axes) MaxBySide() interface{} { panic("unimplemented") }

func (r Axes) RelativeTo(size Size) Size { panic("unimplemented") }

func (r Axes) GetRef(axis Axis) interface{} { panic("unimplemented") }

func (r *Axes) GetMut(axis Axis) interface{} { panic("unimplemented") }

func (r Axes) UnwrapOr(other Axes) Axes { panic("unimplemented") }

func (r AxesBool) Select(t Axes, f Axes) Axes { panic("unimplemented") }

func (r AxesBool) Not() Output { panic("unimplemented") }

func (r AxesBool) Bitor(rhs AxesBool) Output { panic("unimplemented") }

func (r AxesBool) Bitand(rhs AxesBool) Output { panic("unimplemented") }

func (r *AxesBool) BitorAssign(rhs AxesBool) {}

func (r *AxesBool) BitandAssign(rhs AxesBool) {}

func (r Axis) Dir(positive bool) Dir { panic("unimplemented") }

func (r Axis) Other() Axis { panic("unimplemented") }
