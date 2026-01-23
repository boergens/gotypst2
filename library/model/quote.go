package model

type QuoteElem struct {
	Block       Settable
	Quotes      Settable
	Attribution Settable
	Body        Content
}

type Attribution int

type PackedQuote struct{}

func (r Attribution) Realize(span Span) Content { panic("unimplemented") }

func (r PackedQuote) ShowSet(styles StyleChain) Styles { panic("unimplemented") }

func (r QuoteElem) New(body Content) QuoteElem { panic("unimplemented") }

func (r QuoteElem) WithBlock(block bool) QuoteElem { panic("unimplemented") }

func (r QuoteElem) WithQuotes(quotes Smart) QuoteElem { panic("unimplemented") }

func (r QuoteElem) WithAttribution(attribution *Attribution) QuoteElem { panic("unimplemented") }

func (r QuoteElem) Quoted(body Content, styles StyleChain) Content { panic("unimplemented") }
