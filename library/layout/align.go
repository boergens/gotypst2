package layout

type AlignElem struct {
	Alignment Settable
	Body      Content
}

type Alignment int

type FixAlignment interface{}

type HAlignment int

type OuterHAlignment int

type VAlignment int

type OuterVAlignment int

type SpecificAlignment int

type FixedAlignment int

func (r AlignElem) New(body Content) AlignElem { panic("unimplemented") }

func (r AlignElem) WithAlignment(alignment Alignment) AlignElem { panic("unimplemented") }

func (r Alignment) X() *HAlignment { panic("unimplemented") }

func (r Alignment) Y() *VAlignment { panic("unimplemented") }

func (r Alignment) Fix(textDir Dir) Axes { panic("unimplemented") }

func (r Alignment) Axis() *Axis { panic("unimplemented") }

func (r Alignment) Inv() Alignment { panic("unimplemented") }

func (r Alignment) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Alignment) Scope() Scope { panic("unimplemented") }

func (r Alignment) Add(rhs Alignment) Output { panic("unimplemented") }

func (r Alignment) Repr() string { panic("unimplemented") }

func (r FixedAlignment) Position(extent Abs) Abs { panic("unimplemented") }

func (r FixedAlignment) Inv() FixedAlignment { panic("unimplemented") }

func (r HAlignment) Inv() HAlignment { panic("unimplemented") }

func (r HAlignment) Fix(dir Dir) FixedAlignment { panic("unimplemented") }

func (r HAlignment) Repr() string { panic("unimplemented") }

func (r HAlignment) Add(rhs VAlignment) Output { panic("unimplemented") }

func (r OuterHAlignment) Fix(dir Dir) FixedAlignment { panic("unimplemented") }

func (r OuterVAlignment) Fix(p0 Dir) FixedAlignment { panic("unimplemented") }

func (r SpecificAlignment) X() interface{} { panic("unimplemented") }

func (r SpecificAlignment) Y() interface{} { panic("unimplemented") }

func (r SpecificAlignment) Fix(textDir Dir) Axes { panic("unimplemented") }

func (r VAlignment) Inv() VAlignment { panic("unimplemented") }

func (r VAlignment) Position(extent Abs) Abs { panic("unimplemented") }

func (r VAlignment) Fix(p0 Dir) FixedAlignment { panic("unimplemented") }

func (r VAlignment) Repr() string { panic("unimplemented") }

func (r VAlignment) Add(rhs HAlignment) Output { panic("unimplemented") }
