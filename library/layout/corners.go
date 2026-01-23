package layout


type Corners struct {
	TopLeft interface{}
	TopRight interface{}
	BottomRight interface{}
	BottomLeft interface{}
}

type Corner int

const (
	CornerTopLeft Corner = iota
	CornerTopRight
	CornerBottomRight
	CornerBottomLeft
)

func (r Corner) Inv() Corner { panic("unimplemented") }

func (r Corner) NextCw() Corner { panic("unimplemented") }

func (r Corner) NextCcw() Corner { panic("unimplemented") }

func (r Corner) SideCw() Side { panic("unimplemented") }

func (r Corner) SideCcw() Side { panic("unimplemented") }

func (r Corners) New(topLeft interface{}, topRight interface{}, bottomRight interface{}, bottomLeft interface{}) Corners { panic("unimplemented") }

func (r Corners) Splat(value interface{}) Corners { panic("unimplemented") }

func (r Corners) Map(f interface{}) Corners { panic("unimplemented") }

func (r Corners) Zip(other Corners) Corners { panic("unimplemented") }

func (r Corners) Iter() ImplIterator { panic("unimplemented") }

func (r Corners) IsUniform() bool { panic("unimplemented") }

func (r Corners) UnwrapOrDefault() Corners { panic("unimplemented") }

func (r Corners) GetRef(corner Corner) interface{} { panic("unimplemented") }

func (r *Corners) GetMut(corner Corner) interface{} { panic("unimplemented") }
