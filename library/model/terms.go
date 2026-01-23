package model

type TermsElem struct {
	Tight         Settable
	Separator     Settable
	Indent        Settable
	HangingIndent Settable
	Spacing       Settable
	Children      []Packed
}

type TermItem struct {
	Term        Content
	Description Content
}

func (r TermItem) New(term Content, description Content) TermItem { panic("unimplemented") }

func (r TermItem) Styled(item Packed, styles Styles) Packed { panic("unimplemented") }

func (r TermsElem) New(children []Packed) TermsElem { panic("unimplemented") }

func (r TermsElem) WithTight(tight bool) TermsElem { panic("unimplemented") }

func (r TermsElem) WithSeparator(separator Content) TermsElem { panic("unimplemented") }

func (r TermsElem) WithIndent(indent Length) TermsElem { panic("unimplemented") }

func (r TermsElem) WithHangingIndent(hangingIndent Length) TermsElem { panic("unimplemented") }

func (r TermsElem) WithSpacing(spacing Smart) TermsElem { panic("unimplemented") }

func (r TermsElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r TermsElem) Scope() Scope { panic("unimplemented") }

func (r TermsElem) Create(children []Packed, tight bool) TermsElem { panic("unimplemented") }
