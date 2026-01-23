package layout


type Frame struct {
	SizeField Size
	BaselineField *Abs
	ItemsField []interface{}
	KindField FrameKind
}

type FrameKind int

const (
	FrameKindSoft FrameKind = iota
	FrameKindHard
)

type FrameItem interface { isFrameItem() }

type FrameItemGroup struct { V GroupItem }
type FrameItemText struct { V TextItem }
type FrameItemShape struct {
	V0 Shape
	V1 Span
}
type FrameItemImage struct {
	V0 Image
	V1 Size
	V2 Span
}
type FrameItemLink struct {
	V0 Destination
	V1 Size
}
type FrameItemTag struct { V Tag }

func (FrameItemGroup) isFrameItem() {}
func (FrameItemText) isFrameItem() {}
func (FrameItemShape) isFrameItem() {}
func (FrameItemImage) isFrameItem() {}
func (FrameItemLink) isFrameItem() {}
func (FrameItemTag) isFrameItem() {}

type GroupItem struct {
	Frame Frame
	Transform Transform
	Clip *Curve
	Label *Label
	Parent *FrameParent
}

type FrameParent struct {
	Location Location
	Inherit Inherit
}

type Inherit int

const (
	InheritYes Inherit = iota
	InheritNo
)

type Position struct {
	Page NonZeroUsize
	Point Point
}

func (r Frame) New(size Size, kind FrameKind) Frame { panic("unimplemented") }

func (r Frame) Soft(size Size) Frame { panic("unimplemented") }

func (r Frame) Hard(size Size) Frame { panic("unimplemented") }

func (r *Frame) SetKind(kind FrameKind) {}

func (r *Frame) WithKind(kind FrameKind) Frame { panic("unimplemented") }

func (r Frame) Kind() FrameKind { panic("unimplemented") }

func (r Frame) IsEmpty() bool { panic("unimplemented") }

func (r Frame) Size() Size { panic("unimplemented") }

func (r *Frame) SizeMut() Size { panic("unimplemented") }

func (r *Frame) SetSize(size Size) {}

func (r Frame) Width() Abs { panic("unimplemented") }

func (r Frame) Height() Abs { panic("unimplemented") }

func (r Frame) Baseline() Abs { panic("unimplemented") }

func (r Frame) HasBaseline() bool { panic("unimplemented") }

func (r *Frame) SetBaseline(baseline Abs) {}

func (r Frame) Ascent() Abs { panic("unimplemented") }

func (r Frame) Descent() Abs { panic("unimplemented") }

func (r Frame) Items() Iter { panic("unimplemented") }

func (r Frame) Layer() uint { panic("unimplemented") }

func (r *Frame) Push(pos Point, item FrameItem) {}

func (r *Frame) PushMultiple(items interface{}) {}

func (r *Frame) PushFrame(pos Point, frame Frame) {}

func (r *Frame) Insert(layer uint, pos Point, item FrameItem) {}

func (r *Frame) Prepend(pos Point, item FrameItem) {}

func (r *Frame) PrependMultiple(items interface{}) {}

func (r *Frame) PrependFrame(pos Point, frame Frame) {}

func (r *Frame) Clear() {}

func (r *Frame) Resize(target Size, align Axes) Point { panic("unimplemented") }

func (r *Frame) Translate(offset Point) {}

func (r *Frame) Hide() {}

func (r *Frame) Fill(fill ImplInto) {}

func (r *Frame) Transform(transform Transform) {}

func (r *Frame) Clip(clipCurve Curve) {}

func (r *Frame) Label(label Label) {}

func (r *Frame) SetParent(parent FrameParent) {}

func (r *Frame) MarkBox() Frame { panic("unimplemented") }

func (r *Frame) MarkBoxInPlace() {}

func (r *Frame) MarkPoint(pos Point) {}

func (r *Frame) MarkLine(y Abs) {}

func (r FrameKind) IsSoft() bool { panic("unimplemented") }

func (r FrameKind) IsHard() bool { panic("unimplemented") }

func (r FrameParent) New(location Location, inherit Inherit) FrameParent { panic("unimplemented") }

func (r GroupItem) New(frame Frame) GroupItem { panic("unimplemented") }
