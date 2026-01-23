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

func (r SmartQuoteElem) New() SmartQuoteElem {
	return SmartQuoteElem{}
}

func (r *SmartQuoteElem) WithDouble(double bool) SmartQuoteElem {
	r.Double = Settable{Value: double, IsSet: true}
	return *r
}

func (r *SmartQuoteElem) WithEnabled(enabled bool) SmartQuoteElem {
	r.Enabled = Settable{Value: enabled, IsSet: true}
	return *r
}

func (r *SmartQuoteElem) WithAlternative(alternative bool) SmartQuoteElem {
	r.Alternative = Settable{Value: alternative, IsSet: true}
	return *r
}

func (r *SmartQuoteElem) WithQuotes(quotes Smart) SmartQuoteElem {
	r.Quotes = Settable{Value: quotes, IsSet: true}
	return *r
}

func (r SmartQuoter) New() SmartQuoter {
	return SmartQuoter{Depth: 0, Kinds: 0}
}

func (r *SmartQuoter) Quote(before *rune, quotes SmartQuotes, double bool) interface{} {
	_ = before
	if double {
		return quotes.DoubleOpen
	}
	return quotes.SingleOpen
}

func (r SmartQuotes) GetIn(styles StyleChain) SmartQuotes {
	_ = styles
	// Default English quotes.
	return SmartQuotes{
		SingleOpen:  "\u2018",
		SingleClose: "\u2019",
		DoubleOpen:  "\u201C",
		DoubleClose: "\u201D",
	}
}

func (r SmartQuotes) Get(quotes interface{}, lang Lang, region *Region, alternative bool) SmartQuotes {
	_ = quotes
	_ = lang
	_ = region
	_ = alternative
	return SmartQuotes{
		SingleOpen:  "\u2018",
		SingleClose: "\u2019",
		DoubleOpen:  "\u201C",
		DoubleClose: "\u201D",
	}
}

func (r SmartQuotes) Open(double bool) interface{} {
	if double {
		return r.DoubleOpen
	}
	return r.SingleOpen
}

func (r SmartQuotes) Close(double bool) interface{} {
	if double {
		return r.DoubleClose
	}
	return r.SingleClose
}

func (r SmartQuotes) Fallback(double bool) interface{} {
	if double {
		return "\""
	}
	return "'"
}
