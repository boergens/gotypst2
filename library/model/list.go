package model


type ListElem struct {
	Tight Settable
	Marker Settable
	Indent Settable
	BodyIndent Settable
	Spacing Settable
	Children []Packed
}

type ListItem struct {
	Body Content
}

type ListMarker interface { isListMarker() }

type ListMarkerContent struct { V []Content }
type ListMarkerFunc struct { V Func }

func (ListMarkerContent) isListMarker() {}
func (ListMarkerFunc) isListMarker() {}

type ListLike interface {
	Create(children []Packed, tight bool) Self
}

type ListItemLike interface {
	Styled(item Packed, styles Styles) Packed
}

func (r ListElem) New(children []Packed) ListElem {
	return ListElem{Children: children}
}

func (r *ListElem) WithTight(tight bool) ListElem {
	r.Tight = Settable{Value: tight, IsSet: true}
	return *r
}

func (r *ListElem) WithMarker(marker ListMarker) ListElem {
	r.Marker = Settable{Value: marker, IsSet: true}
	return *r
}

func (r *ListElem) WithIndent(indent Length) ListElem {
	r.Indent = Settable{Value: indent, IsSet: true}
	return *r
}

func (r *ListElem) WithBodyIndent(bodyIndent Length) ListElem {
	r.BodyIndent = Settable{Value: bodyIndent, IsSet: true}
	return *r
}

func (r *ListElem) WithSpacing(spacing Smart) ListElem {
	r.Spacing = Settable{Value: spacing, IsSet: true}
	return *r
}

func (r ListElem) Constructor() *NativeFuncData {
	return nil
}

func (r ListElem) Scope() Scope {
	return Scope{}
}

func (r ListElem) Create(children []Packed, tight bool) ListElem {
	elem := (ListElem{}).New(children)
	elem = (&elem).WithTight(tight)
	return elem
}

func (r ListItem) New(body Content) ListItem {
	return ListItem{Body: body}
}

func (r ListItem) Styled(item Packed, styles Styles) Packed {
	_ = item
	_ = styles
	return Packed{}
}
