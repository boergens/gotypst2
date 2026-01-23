package layout

type Frame struct {
	SizeField     Size
	BaselineField *Abs
	ItemsField    []interface{}
	KindField     FrameKind
}

type FrameKind int

const (
	FrameKindSoft FrameKind = iota
	FrameKindHard
)

type FrameItem interface{ isFrameItem() }

type FrameItemGroup struct{ V GroupItem }
type FrameItemText struct{ V TextItem }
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
type FrameItemTag struct{ V Tag }

func (FrameItemGroup) isFrameItem() {}
func (FrameItemText) isFrameItem()  {}
func (FrameItemShape) isFrameItem() {}
func (FrameItemImage) isFrameItem() {}
func (FrameItemLink) isFrameItem()  {}
func (FrameItemTag) isFrameItem()   {}

type GroupItem struct {
	FrameField Frame
	Transform  Transform
	Clip       *Curve
	Label      *Label
	Parent     *FrameParent
}

type FrameParent struct {
	Location Location
	Inherit  Inherit
}

type Inherit int

const (
	InheritYes Inherit = iota
	InheritNo
)

type Position struct {
	Page  NonZeroUsize
	Point Point
}

func (r Frame) New(size Size, kind FrameKind) Frame {
	return Frame{
		SizeField: size,
		KindField: kind,
	}
}

func (r Frame) Soft(size Size) Frame {
	return Frame{}.New(size, FrameKindSoft)
}

func (r Frame) Hard(size Size) Frame {
	return Frame{}.New(size, FrameKindHard)
}

func (r *Frame) SetKind(kind FrameKind) {
	r.KindField = kind
}

func (r *Frame) WithKind(kind FrameKind) Frame {
	r.KindField = kind
	return *r
}

func (r Frame) Kind() FrameKind {
	return r.KindField
}

func (r Frame) IsEmpty() bool {
	return len(r.ItemsField) == 0
}

func (r Frame) Size() Size {
	return r.SizeField
}

func (r *Frame) SizeMut() Size {
	return r.SizeField
}

func (r *Frame) SetSize(size Size) {
	r.SizeField = size
}

func (r Frame) Width() Abs {
	return r.SizeField.X
}

func (r Frame) Height() Abs {
	return r.SizeField.Y
}

func (r Frame) Baseline() Abs {
	if r.BaselineField != nil {
		return *r.BaselineField
	}
	return r.SizeField.Y
}

func (r Frame) HasBaseline() bool {
	return r.BaselineField != nil
}

func (r *Frame) SetBaseline(baseline Abs) {
	r.BaselineField = &baseline
}

func (r Frame) Ascent() Abs {
	return r.Baseline()
}

func (r Frame) Descent() Abs {
	return r.SizeField.Y.Sub(r.Baseline())
}

func (r Frame) Items() Iter {
	return Iter{}
}

func (r Frame) Layer() uint {
	return uint(len(r.ItemsField))
}

func (r *Frame) Push(pos Point, item FrameItem) {
	r.ItemsField = append(r.ItemsField, [2]interface{}{pos, item})
}

func (r *Frame) PushMultiple(items interface{}) {
	if pairs, ok := items.([][2]interface{}); ok {
		for _, pair := range pairs {
			r.ItemsField = append(r.ItemsField, pair)
		}
	}
}

func (r *Frame) PushFrame(pos Point, frame Frame) {
	if r.shouldInline(frame) {
		r.inline(int(r.Layer()), pos, frame)
	} else {
		r.Push(pos, FrameItemGroup{V: GroupItem{}.New(frame)})
	}
}

func (r *Frame) Insert(layer uint, pos Point, item FrameItem) {
	entry := [2]interface{}{pos, item}
	idx := int(layer)
	r.ItemsField = append(r.ItemsField, nil)
	copy(r.ItemsField[idx+1:], r.ItemsField[idx:])
	r.ItemsField[idx] = entry
}

func (r *Frame) Prepend(pos Point, item FrameItem) {
	r.Insert(0, pos, item)
}

func (r *Frame) PrependMultiple(items interface{}) {
	if pairs, ok := items.([][2]interface{}); ok {
		r.ItemsField = append(pairs, r.ItemsField...)
	}
}

func (r *Frame) PrependFrame(pos Point, frame Frame) {
	if r.shouldInline(frame) {
		r.inline(0, pos, frame)
	} else {
		r.Prepend(pos, FrameItemGroup{V: GroupItem{}.New(frame)})
	}
}

func (r *Frame) Clear() {
	r.ItemsField = r.ItemsField[:0]
}

func (r *Frame) Resize(target Size, align Axes) Point {
	if r.SizeField == target {
		return Point{}.Zero()
	}
	diff := Size{
		X: target.X.Sub(r.SizeField.X),
		Y: target.Y.Sub(r.SizeField.Y),
	}
	var offset Point
	if xAlign, ok := align.X.(FixedAlignment); ok {
		offset.X = xAlign.Position(diff.X)
	}
	if yAlign, ok := align.Y.(FixedAlignment); ok {
		offset.Y = yAlign.Position(diff.Y)
	}
	r.SizeField = target
	r.Translate(offset)
	return offset
}

func (r *Frame) Translate(offset Point) {
	if offset.IsZero() {
		return
	}
	if r.BaselineField != nil {
		newBase := r.BaselineField.Add(offset.Y)
		r.BaselineField = &newBase
	}
	for i, entry := range r.ItemsField {
		if pair, ok := entry.([2]interface{}); ok {
			if pt, ok := pair[0].(Point); ok {
				pair[0] = pt.Add(offset)
				r.ItemsField[i] = pair
			}
		}
	}
}

func (r *Frame) Hide() {
	var kept []interface{}
	for _, entry := range r.ItemsField {
		if pair, ok := entry.([2]interface{}); ok {
			if item, ok := pair[1].(FrameItem); ok {
				switch it := item.(type) {
				case FrameItemGroup:
					it.V.FrameField.Hide()
					if !it.V.FrameField.IsEmpty() {
						pair[1] = it
						kept = append(kept, pair)
					}
				case FrameItemTag:
					kept = append(kept, pair)
				}
			}
		}
	}
	r.ItemsField = kept
}

func (r *Frame) Fill(fill ImplInto) {
	r.Prepend(Point{}.Zero(), FrameItemShape{V0: Shape{}, V1: Span{}})
}

func (r *Frame) Transform(transform Transform) {
	if !r.IsEmpty() {
		r.group(func(g *GroupItem) {
			g.Transform = transform
		})
	}
}

func (r *Frame) Clip(clipCurve Curve) {
	if !r.IsEmpty() {
		r.group(func(g *GroupItem) {
			g.Clip = &clipCurve
		})
	}
}

func (r *Frame) Label(label Label) {
	r.group(func(g *GroupItem) {
		g.Label = &label
	})
}

func (r *Frame) SetParent(parent FrameParent) {
	if !r.IsEmpty() {
		r.group(func(g *GroupItem) {
			g.Parent = &parent
		})
	}
}

func (r *Frame) MarkBox() Frame {
	r.MarkBoxInPlace()
	return *r
}

func (r *Frame) MarkBoxInPlace() {
	r.Insert(0, Point{}.Zero(), FrameItemShape{V0: Shape{}, V1: Span{}})
	r.Insert(1, Point{}.WithY(r.Baseline()), FrameItemShape{V0: Shape{}, V1: Span{}})
}

func (r *Frame) MarkPoint(pos Point) {
	r.Push(pos, FrameItemShape{V0: Shape{}, V1: Span{}})
}

func (r *Frame) MarkLine(y Abs) {
	r.Push(Point{}.WithY(y), FrameItemShape{V0: Shape{}, V1: Span{}})
}

func (r FrameKind) IsSoft() bool {
	return r == FrameKindSoft
}

func (r FrameKind) IsHard() bool {
	return r == FrameKindHard
}

func (r FrameParent) New(location Location, inherit Inherit) FrameParent {
	return FrameParent{Location: location, Inherit: inherit}
}

func (r GroupItem) New(frame Frame) GroupItem {
	return GroupItem{
		FrameField: frame,
		Transform:  Transform{}.Identity(),
	}
}

func (r *Frame) shouldInline(frame Frame) bool {
	return frame.Kind().IsSoft() && (r.IsEmpty() || len(frame.ItemsField) <= 5)
}

func (r *Frame) inline(layer int, pos Point, frame Frame) {
	if len(frame.ItemsField) == 0 {
		return
	}
	if pos.IsZero() && r.IsEmpty() {
		r.ItemsField = frame.ItemsField
		return
	}
	items := make([]interface{}, len(frame.ItemsField))
	for i, entry := range frame.ItemsField {
		if pair, ok := entry.([2]interface{}); ok {
			if pt, ok := pair[0].(Point); ok {
				items[i] = [2]interface{}{pt.Add(pos), pair[1]}
			} else {
				items[i] = entry
			}
		} else {
			items[i] = entry
		}
	}
	newItems := make([]interface{}, 0, len(r.ItemsField)+len(items))
	newItems = append(newItems, r.ItemsField[:layer]...)
	newItems = append(newItems, items...)
	newItems = append(newItems, r.ItemsField[layer:]...)
	r.ItemsField = newItems
}

func (r *Frame) group(f func(*GroupItem)) {
	wrapper := Frame{}.Soft(r.SizeField)
	wrapper.BaselineField = r.BaselineField
	old := *r
	*r = Frame{}
	group := GroupItem{}.New(old)
	f(&group)
	wrapper.Push(Point{}.Zero(), FrameItemGroup{V: group})
	*r = wrapper
}
