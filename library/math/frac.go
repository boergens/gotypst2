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


var FRACPADDING = Em(0.1)

func (r BinomElem) New(upper Content, lower []Content) BinomElem {
	return BinomElem{
		Upper: upper,
		Lower: lower,
	}
}

func (r FracElem) New(num Content, denom Content) FracElem {
	return FracElem{
		Num:   num,
		Denom: denom,
	}
}

func (r *FracElem) WithStyle(style FracStyle) FracElem {
	r.Style = Settable{Value: style, IsSet: true}
	return *r
}

func (r *FracElem) WithNumDeparenthesized(numDeparenthesized bool) FracElem {
	r.NumDeparenthesized = Settable{Value: numDeparenthesized, IsSet: true}
	return *r
}

func (r *FracElem) WithDenomDeparenthesized(denomDeparenthesized bool) FracElem {
	r.DenomDeparenthesized = Settable{Value: denomDeparenthesized, IsSet: true}
	return *r
}
