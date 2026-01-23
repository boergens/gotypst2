package model


type EnumElem struct {
	Tight Settable
	Numbering Settable
	Start Settable
	Full Settable
	Reversed Settable
	Indent Settable
	BodyIndent Settable
	Spacing Settable
	NumberAlign Settable
	Children []Packed
}

type EnumItem struct {
	Number Settable
	Body Content
}

func (r EnumElem) New(children []Packed) EnumElem {
	return EnumElem{Children: children}
}

func (r *EnumElem) WithTight(tight bool) EnumElem {
	r.Tight = Settable{Value: tight, IsSet: true}
	return *r
}

func (r *EnumElem) WithNumbering(numbering Numbering) EnumElem {
	r.Numbering = Settable{Value: numbering, IsSet: true}
	return *r
}

func (r *EnumElem) WithStart(start Smart) EnumElem {
	r.Start = Settable{Value: start, IsSet: true}
	return *r
}

func (r *EnumElem) WithFull(full bool) EnumElem {
	r.Full = Settable{Value: full, IsSet: true}
	return *r
}

func (r *EnumElem) WithReversed(reversed bool) EnumElem {
	r.Reversed = Settable{Value: reversed, IsSet: true}
	return *r
}

func (r *EnumElem) WithIndent(indent Length) EnumElem {
	r.Indent = Settable{Value: indent, IsSet: true}
	return *r
}

func (r *EnumElem) WithBodyIndent(bodyIndent Length) EnumElem {
	r.BodyIndent = Settable{Value: bodyIndent, IsSet: true}
	return *r
}

func (r *EnumElem) WithSpacing(spacing Smart) EnumElem {
	r.Spacing = Settable{Value: spacing, IsSet: true}
	return *r
}

func (r *EnumElem) WithNumberAlign(numberAlign Alignment) EnumElem {
	r.NumberAlign = Settable{Value: numberAlign, IsSet: true}
	return *r
}

func (r EnumElem) Constructor() *NativeFuncData {
	return nil
}

func (r EnumElem) Scope() Scope {
	return Scope{}
}

func (r EnumElem) Create(children []Packed, tight bool) EnumElem {
	elem := (EnumElem{}).New(children)
	elem = (&elem).WithTight(tight)
	return elem
}

func (r EnumItem) New(body Content) EnumItem {
	return EnumItem{Body: body}
}

func (r *EnumItem) WithNumber(number Smart) EnumItem {
	r.Number = Settable{Value: number, IsSet: true}
	return *r
}

func (r EnumItem) Styled(item Packed, styles Styles) Packed {
	_ = item
	_ = styles
	return Packed{}
}
