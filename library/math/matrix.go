package math

import "fmt"

type VecElem struct {
	Delim Settable
	Align Settable
	Gap Settable
	Children []Content
}

type MatElem struct {
	Delim Settable
	Align Settable
	Augment Settable
	RowGap Settable
	ColumnGap Settable
	Rows [][]Content
}

type CasesElem struct {
	Delim Settable
	Reverse Settable
	Gap Settable
	Children []Content
}

type Delimiter struct {
	Field0 *rune
}

type DelimiterPair struct {
	OpenField Delimiter
	CloseField Delimiter
}

type Augment struct {
	Hline AugmentOffsets
	Vline AugmentOffsets
	Stroke Smart
}

type AugmentOffsets struct {
	Field0 []int
}

func (r CasesElem) New(children []Content) CasesElem {
	return CasesElem{Children: children}
}

func (r *CasesElem) WithDelim(delim DelimiterPair) CasesElem {
	r.Delim = Settable{Value: delim, IsSet: true}
	return *r
}

func (r *CasesElem) WithReverse(reverse bool) CasesElem {
	r.Reverse = Settable{Value: reverse, IsSet: true}
	return *r
}

func (r *CasesElem) WithGap(gap Rel) CasesElem {
	r.Gap = Settable{Value: gap, IsSet: true}
	return *r
}

func (r Delimiter) None() Delimiter {
	return Delimiter{Field0: nil}
}

func (r Delimiter) Char(c rune) (Delimiter, error) {
	class := DefaultMathClass(c)
	if class == nil {
		return Delimiter{}, fmt.Errorf("invalid delimiter: %q", string(c))
	}
	switch *class {
	case MathClassOpening, MathClassClosing, MathClassFence:
		return Delimiter{Field0: &c}, nil
	default:
		return Delimiter{}, fmt.Errorf("invalid delimiter: %q", string(c))
	}
}

func (r Delimiter) Get() *rune {
	return r.Field0
}

func (r Delimiter) FindMatching() Delimiter {
	if r.Field0 == nil {
		return Delimiter{}.None()
	}
	c := *r.Field0
	switch c {
	case '[':
		m := ']'
		return Delimiter{Field0: &m}
	case ']':
		m := '['
		return Delimiter{Field0: &m}
	case '{':
		m := '}'
		return Delimiter{Field0: &m}
	case '}':
		m := '{'
		return Delimiter{Field0: &m}
	default:
		class := DefaultMathClass(c)
		if class != nil {
			switch *class {
			case MathClassOpening:
				m := c + 1
				return Delimiter{Field0: &m}
			case MathClassClosing:
				m := c - 1
				return Delimiter{Field0: &m}
			}
		}
		return Delimiter{Field0: &c}
	}
}

func (r DelimiterPair) Open() *rune {
	return r.OpenField.Get()
}

func (r DelimiterPair) Close() *rune {
	return r.CloseField.Get()
}

func (r MatElem) New(rows [][]Content) MatElem {
	return MatElem{Rows: rows}
}

func (r *MatElem) WithDelim(delim DelimiterPair) MatElem {
	r.Delim = Settable{Value: delim, IsSet: true}
	return *r
}

func (r *MatElem) WithAlign(align HAlignment) MatElem {
	r.Align = Settable{Value: align, IsSet: true}
	return *r
}

func (r *MatElem) WithAugment(augment *Augment) MatElem {
	r.Augment = Settable{Value: augment, IsSet: true}
	return *r
}

func (r *MatElem) WithRowGap(rowGap Rel) MatElem {
	r.RowGap = Settable{Value: rowGap, IsSet: true}
	return *r
}

func (r *MatElem) WithColumnGap(columnGap Rel) MatElem {
	r.ColumnGap = Settable{Value: columnGap, IsSet: true}
	return *r
}

func (r VecElem) New(children []Content) VecElem {
	return VecElem{Children: children}
}

func (r *VecElem) WithDelim(delim DelimiterPair) VecElem {
	r.Delim = Settable{Value: delim, IsSet: true}
	return *r
}

func (r *VecElem) WithAlign(align HAlignment) VecElem {
	r.Align = Settable{Value: align, IsSet: true}
	return *r
}

func (r *VecElem) WithGap(gap Rel) VecElem {
	r.Gap = Settable{Value: gap, IsSet: true}
	return *r
}
