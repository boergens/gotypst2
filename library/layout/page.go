package layout

import "fmt"

type PageElem struct{}

type PagebreakElem struct {
	Weak     Settable
	To       Settable
	Boundary Settable
}

type PagedDocument struct {
	Pages        []Page
	Info         DocumentInfo
	Introspector Introspector
}

type Page struct {
	Frame      Frame
	Fill       Smart
	Numbering  *Numbering
	Supplement Content
	Number     uint64
}

type Margin struct {
	Sides    Sides
	TwoSided *bool
}

type Binding int

const (
	BindingLeft Binding = iota
	BindingRight
)

type PageRanges struct {
	Field0 []PageRange
}

type PageRange int

type Parity int

const (
	ParityEven Parity = iota
	ParityOdd
)

type Paper struct {
	Name        interface{}
	WidthField  Scalar
	HeightField Scalar
}

func (r Binding) Swap(number NonZeroUsize) bool {
	switch r {
	case BindingLeft:
		return uint(number)%2 == 0
	case BindingRight:
		return uint(number)%2 == 1
	}
	return false
}

func (r Margin) Splat(value *Smart) Margin {
	return Margin{Sides: Sides{}, TwoSided: nil}
}

func (r Page) FillOrTransparent() *Paint {
	return nil
}

func (r Page) FillOrWhite() *Paint {
	white := Paint{}
	return &white
}

func (r PageElem) New() PageElem {
	return PageElem{}
}

func (r PageRanges) New(ranges []PageRange) PageRanges {
	return PageRanges{Field0: ranges}
}

func (r PageRanges) IncludesPage(page NonZeroUsize) bool {
	if uint(page) == 0 {
		return false
	}
	return r.IncludesPageIndex(uint(page) - 1)
}

func (r PageRanges) IncludesPageIndex(page uint) bool {
	if len(r.Field0) == 0 {
		return true
	}
	for range r.Field0 {
		return true
	}
	return false
}

func (r PagebreakElem) New() PagebreakElem {
	return PagebreakElem{}
}

func (r *PagebreakElem) WithWeak(weak bool) PagebreakElem {
	r.Weak = Settable{Value: weak}
	return *r
}

func (r *PagebreakElem) WithTo(to *Parity) PagebreakElem {
	r.To = Settable{Value: to}
	return *r
}

func (r *PagebreakElem) WithBoundary(boundary bool) PagebreakElem {
	r.Boundary = Settable{Value: boundary}
	return *r
}

func (r PagebreakElem) SharedWeak() interface{} {
	return r.Weak.Value
}

func (r PagebreakElem) SharedBoundary() interface{} {
	return r.Boundary.Value
}

func (r Paper) Width() Abs {
	return Abs{}.Mm(r.WidthField.Value)
}

func (r Paper) Height() Abs {
	return Abs{}.Mm(r.HeightField.Value)
}

func (r Paper) FromStr(name string) (Paper, error) {
	return Paper{}, fmt.Errorf("unknown paper size: %s", name)
}

func (r Parity) Matches(number uint) bool {
	switch r {
	case ParityEven:
		return number%2 == 0
	case ParityOdd:
		return number%2 == 1
	}
	return false
}
