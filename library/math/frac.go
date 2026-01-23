package math


type FracElem struct {
	Num Content
	Denom Content
	Style Settable
	NumDeparenthesized Settable
	DenomDeparenthesized Settable
}

type FracStyle int

const (
	FracStyleVertical FracStyle = iota
	FracStyleSkewed
	FracStyleHorizontal
)

type BinomElem struct {
	Upper Content
	Lower []Content
}


var FRACPADDING = 0

func (r BinomElem) New(upper Content, lower []Content) BinomElem { panic("unimplemented") }

func (r FracElem) New(num Content, denom Content) FracElem { panic("unimplemented") }

func (r *FracElem) WithStyle(style FracStyle) FracElem { panic("unimplemented") }

func (r *FracElem) WithNumDeparenthesized(numDeparenthesized bool) FracElem { panic("unimplemented") }

func (r *FracElem) WithDenomDeparenthesized(denomDeparenthesized bool) FracElem { panic("unimplemented") }
