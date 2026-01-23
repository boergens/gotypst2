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

func (r TermItem) New(term Content, description Content) TermItem {
	return TermItem{Term: term, Description: description}
}

func (r TermItem) Styled(item Packed, styles Styles) Packed {
	_ = item
	_ = styles
	return Packed{}
}

func (r TermsElem) New(children []Packed) TermsElem {
	return TermsElem{Children: children}
}

func (r *TermsElem) WithTight(tight bool) TermsElem {
	r.Tight = Settable{Value: tight, IsSet: true}
	return *r
}

func (r *TermsElem) WithSeparator(separator Content) TermsElem {
	r.Separator = Settable{Value: separator, IsSet: true}
	return *r
}

func (r *TermsElem) WithIndent(indent Length) TermsElem {
	r.Indent = Settable{Value: indent, IsSet: true}
	return *r
}

func (r *TermsElem) WithHangingIndent(hangingIndent Length) TermsElem {
	r.HangingIndent = Settable{Value: hangingIndent, IsSet: true}
	return *r
}

func (r *TermsElem) WithSpacing(spacing Smart) TermsElem {
	r.Spacing = Settable{Value: spacing, IsSet: true}
	return *r
}

func (r TermsElem) Constructor() *NativeFuncData {
	return nil
}

func (r TermsElem) Scope() Scope {
	return Scope{}
}

func (r TermsElem) Create(children []Packed, tight bool) TermsElem {
	elem := (TermsElem{}).New(children)
	elem = (&elem).WithTight(tight)
	return elem
}
