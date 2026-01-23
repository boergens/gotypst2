package text

type SmartQuoteElem struct {
	Double      Settable
	Enabled     Settable
	Alternative Settable
	Quotes      Settable
}

type SmartQuoter struct {
	Depth uint8
	Kinds uint32
}

type SmartQuotes struct {
	SingleOpen  interface{}
	SingleClose interface{}
	DoubleOpen  interface{}
	DoubleClose interface{}
}

type SmartQuoteSet struct {
	Open  string
	Close string
}

type SmartQuoteDict struct {
	Double Smart
	Single Smart
}

type PackedSmartQuote struct{}

func (r PackedSmartQuote) PlainText(text string) {}

func (r SmartQuoteElem) New() SmartQuoteElem { panic("unimplemented") }

func (r SmartQuoteElem) WithDouble(double bool) SmartQuoteElem { panic("unimplemented") }

func (r SmartQuoteElem) WithEnabled(enabled bool) SmartQuoteElem { panic("unimplemented") }

func (r SmartQuoteElem) WithAlternative(alternative bool) SmartQuoteElem { panic("unimplemented") }

func (r SmartQuoteElem) WithQuotes(quotes Smart) SmartQuoteElem { panic("unimplemented") }

func (r SmartQuoter) New() SmartQuoter { panic("unimplemented") }

func (r SmartQuoter) Quote(before *rune, quotes SmartQuotes, double bool) interface{} {
	panic("unimplemented")
}

func (r SmartQuotes) GetIn(styles StyleChain) SmartQuotes { panic("unimplemented") }

func (r SmartQuotes) Get(quotes interface{}, lang Lang, region *Region, alternative bool) SmartQuotes {
	panic("unimplemented")
}

func (r SmartQuotes) Open(double bool) interface{} { panic("unimplemented") }

func (r SmartQuotes) Close(double bool) interface{} { panic("unimplemented") }

func (r SmartQuotes) Fallback(double bool) interface{} { panic("unimplemented") }
