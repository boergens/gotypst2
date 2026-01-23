package model


type QuoteElem struct {
	Block       Settable
	Quotes      Settable
	Attribution Settable
	Body        Content
}

type Attribution interface{ isAttribution() }

type AttributionContent struct{ V Content }
type AttributionLabel struct{ V Label }

func (AttributionContent) isAttribution() {}
func (AttributionLabel) isAttribution()   {}

type PackedQuote struct{}

func (r PackedQuote) ShowSet(styles StyleChain) Styles {
	out := NewStyles()
	block := styles.Get(QuoteElemBlock)
	if b, ok := block.(bool); ok && b {
		out.Set(PadElemLeft, EmNew(1.0).Into())
		out.Set(PadElemRight, EmNew(1.0).Into())
		out.Set(BlockElemAbove, SmartCustom(EmNew(2.4).Into()))
		out.Set(BlockElemBelow, SmartCustom(EmNew(1.8).Into()))
	}
	return out
}

func (r QuoteElem) New(body Content) QuoteElem {
	return QuoteElem{Body: body}
}

func (r *QuoteElem) WithBlock(block bool) QuoteElem {
	r.Block = Settable{Value: block, IsSet: true}
	return *r
}

func (r *QuoteElem) WithQuotes(quotes Smart) QuoteElem {
	r.Quotes = Settable{Value: quotes, IsSet: true}
	return *r
}

func (r *QuoteElem) WithAttribution(attribution *Attribution) QuoteElem {
	r.Attribution = Settable{Value: attribution, IsSet: true}
	return *r
}

func (r QuoteElem) Quoted(body Content, styles StyleChain) Content {
	quotes := SmartQuotesGetIn(styles)

	// Alternate between single and double quotes based on depth.
	depth := styles.Get(QuoteElemDepth)
	d, _ := depth.(int)
	double := d%2 == 0

	open := quotes.Open(double)
	close := quotes.Close(double)

	return ContentSequence([]Content{
		TextElemPacked(open),
		body,
		TextElemPacked(close),
	}).Set(QuoteElemDepth, 1)
}
