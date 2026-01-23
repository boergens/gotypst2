package model

type EnumElem struct {
	Tight       Settable
	Numbering   Settable
	Start       Settable
	Full        Settable
	Reversed    Settable
	Indent      Settable
	BodyIndent  Settable
	Spacing     Settable
	NumberAlign Settable
	Children    []Packed
}

type EnumItem struct {
	Number Settable
	Body   Content
}

func (r EnumElem) New(children []Packed) EnumElem { panic("unimplemented") }

func (r EnumElem) WithTight(tight bool) EnumElem { panic("unimplemented") }

func (r EnumElem) WithNumbering(numbering Numbering) EnumElem { panic("unimplemented") }

func (r EnumElem) WithStart(start Smart) EnumElem { panic("unimplemented") }

func (r EnumElem) WithFull(full bool) EnumElem { panic("unimplemented") }

func (r EnumElem) WithReversed(reversed bool) EnumElem { panic("unimplemented") }

func (r EnumElem) WithIndent(indent Length) EnumElem { panic("unimplemented") }

func (r EnumElem) WithBodyIndent(bodyIndent Length) EnumElem { panic("unimplemented") }

func (r EnumElem) WithSpacing(spacing Smart) EnumElem { panic("unimplemented") }

func (r EnumElem) WithNumberAlign(numberAlign Alignment) EnumElem { panic("unimplemented") }

func (r EnumElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r EnumElem) Scope() Scope { panic("unimplemented") }

func (r EnumElem) Create(children []Packed, tight bool) EnumElem { panic("unimplemented") }

func (r EnumItem) New(body Content) EnumItem { panic("unimplemented") }

func (r EnumItem) WithNumber(number Smart) EnumItem { panic("unimplemented") }

func (r EnumItem) Styled(item Packed, styles Styles) Packed { panic("unimplemented") }
