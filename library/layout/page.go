package layout


type PageElem struct{}

type PagebreakElem struct {
	Weak Settable
	To Settable
	Boundary Settable
}

type PagedDocument struct {
	Pages []Page
	Info DocumentInfo
	Introspector Introspector
}

type Page struct {
	Frame Frame
	Fill Smart
	Numbering *Numbering
	Supplement Content
	Number uint64
}

type Margin struct {
	Sides Sides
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
	Name interface{}
	WidthField Scalar
	HeightField Scalar
}

func (r Binding) Swap(number NonZeroUsize) bool { panic("unimplemented") }

func (r Margin) Splat(value *Smart) Margin { panic("unimplemented") }

func (r Page) FillOrTransparent() *Paint { panic("unimplemented") }

func (r Page) FillOrWhite() *Paint { panic("unimplemented") }

func (r PageElem) New() PageElem { panic("unimplemented") }

func (r PageRanges) New(ranges []PageRange) PageRanges { panic("unimplemented") }

func (r PageRanges) IncludesPage(page NonZeroUsize) bool { panic("unimplemented") }

func (r PageRanges) IncludesPageIndex(page uint) bool { panic("unimplemented") }

func (r PagebreakElem) New() PagebreakElem { panic("unimplemented") }

func (r *PagebreakElem) WithWeak(weak bool) PagebreakElem { panic("unimplemented") }

func (r *PagebreakElem) WithTo(to *Parity) PagebreakElem { panic("unimplemented") }

func (r *PagebreakElem) WithBoundary(boundary bool) PagebreakElem { panic("unimplemented") }

func (r PagebreakElem) SharedWeak() interface{} { panic("unimplemented") }

func (r PagebreakElem) SharedBoundary() interface{} { panic("unimplemented") }

func (r Paper) Width() Abs { panic("unimplemented") }

func (r Paper) Height() Abs { panic("unimplemented") }

func (r Paper) FromStr(name string) (Paper, error) { panic("unimplemented") }

func (r Parity) Matches(number uint) bool { panic("unimplemented") }
