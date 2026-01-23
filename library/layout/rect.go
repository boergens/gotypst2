package layout


type Rect struct {
	Min Point
	Max Point
}

func (r Rect) New(min Point, max Point) Rect { panic("unimplemented") }

func (r Rect) FromPosSize(pos Point, size Size) Rect { panic("unimplemented") }

func (r Rect) Size() Size { panic("unimplemented") }
