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

func (r ListElem) New(children []Packed) ListElem { panic("unimplemented") }

func (r *ListElem) WithTight(tight bool) ListElem { panic("unimplemented") }

func (r *ListElem) WithMarker(marker ListMarker) ListElem { panic("unimplemented") }

func (r *ListElem) WithIndent(indent Length) ListElem { panic("unimplemented") }

func (r *ListElem) WithBodyIndent(bodyIndent Length) ListElem { panic("unimplemented") }

func (r *ListElem) WithSpacing(spacing Smart) ListElem { panic("unimplemented") }

func (r ListElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r ListElem) Scope() Scope { panic("unimplemented") }

func (r ListElem) Create(children []Packed, tight bool) ListElem { panic("unimplemented") }

func (r ListItem) New(body Content) ListItem { panic("unimplemented") }

func (r ListItem) Styled(item Packed, styles Styles) Packed { panic("unimplemented") }
