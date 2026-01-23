package model

type RefElem struct {
	Target     Label
	Supplement Settable
	Form       Settable
	Citation   *Packed
	Element    *Content
}

type Supplement int

type RefForm int

type Refable interface{}

type PackedRef struct{}

func (r PackedRef) Synthesize(engine Engine, styles StyleChain) SourceResult { panic("unimplemented") }

func (r PackedRef) Realize(engine Engine, styles StyleChain) SourceResult { panic("unimplemented") }

func (r RefElem) New(target Label) RefElem { panic("unimplemented") }

func (r RefElem) WithSupplement(supplement Smart) RefElem { panic("unimplemented") }

func (r RefElem) WithForm(form RefForm) RefElem { panic("unimplemented") }

func (r RefElem) WithCitation(citation *Packed) RefElem { panic("unimplemented") }

func (r RefElem) WithElement(element *Content) RefElem { panic("unimplemented") }

func (r Supplement) Resolve(engine Engine, styles StyleChain, args ImplIntoIterator) SourceResult {
	panic("unimplemented")
}
