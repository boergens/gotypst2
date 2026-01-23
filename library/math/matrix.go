package math

type VecElem struct {
	Delim    Settable
	Align    Settable
	Gap      Settable
	Children []Content
}

type MatElem struct {
	Delim     Settable
	Align     Settable
	Augment   Settable
	RowGap    Settable
	ColumnGap Settable
	Rows      [][]Content
}

type CasesElem struct {
	Delim    Settable
	Reverse  Settable
	Gap      Settable
	Children []Content
}

type Delimiter struct {
	Field0 *rune
}

type DelimiterPair struct {
	OpenField  Delimiter
	CloseField Delimiter
}

type Augment struct {
	Hline  AugmentOffsets
	Vline  AugmentOffsets
	Stroke Smart
}

type AugmentOffsets struct {
	Field0 []int
}

func (r CasesElem) New(children []Content) CasesElem { panic("unimplemented") }

func (r CasesElem) WithDelim(delim DelimiterPair) CasesElem { panic("unimplemented") }

func (r CasesElem) WithReverse(reverse bool) CasesElem { panic("unimplemented") }

func (r CasesElem) WithGap(gap Rel) CasesElem { panic("unimplemented") }

func (r Delimiter) None() Delimiter { panic("unimplemented") }

func (r Delimiter) Char(c rune) StrResult { panic("unimplemented") }

func (r Delimiter) Get() *rune { panic("unimplemented") }

func (r Delimiter) FindMatching() Delimiter { panic("unimplemented") }

func (r DelimiterPair) Open() *rune { panic("unimplemented") }

func (r DelimiterPair) Close() *rune { panic("unimplemented") }

func (r MatElem) New(rows [][]Content) MatElem { panic("unimplemented") }

func (r MatElem) WithDelim(delim DelimiterPair) MatElem { panic("unimplemented") }

func (r MatElem) WithAlign(align HAlignment) MatElem { panic("unimplemented") }

func (r MatElem) WithAugment(augment *Augment) MatElem { panic("unimplemented") }

func (r MatElem) WithRowGap(rowGap Rel) MatElem { panic("unimplemented") }

func (r MatElem) WithColumnGap(columnGap Rel) MatElem { panic("unimplemented") }

func (r VecElem) New(children []Content) VecElem { panic("unimplemented") }

func (r VecElem) WithDelim(delim DelimiterPair) VecElem { panic("unimplemented") }

func (r VecElem) WithAlign(align HAlignment) VecElem { panic("unimplemented") }

func (r VecElem) WithGap(gap Rel) VecElem { panic("unimplemented") }
