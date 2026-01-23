package model


type RefElem struct {
	Target     Label
	Supplement Settable
	Form       Settable
	Citation   *Packed
	Element    *Content
}

type Supplement interface{ isSupplement() }

type SupplementContent struct{ V Content }
type SupplementFunc struct{ V Func }

func (SupplementContent) isSupplement() {}
func (SupplementFunc) isSupplement()    {}

type RefForm int

const (
	RefFormNormal RefForm = iota
	RefFormPage
)

type Refable interface {
	Supplement() Content
	Counter() Counter
	Numbering() *Numbering
}

type PackedRef struct{}

func (r *PackedRef) Synthesize(engine Engine, styles StyleChain) error {
	return nil
}

func (r PackedRef) Realize(engine Engine, styles StyleChain) (Content, error) {
	return Content{}, nil
}

func (r RefElem) New(target Label) RefElem {
	return RefElem{Target: target}
}

func (r *RefElem) WithSupplement(supplement Smart) RefElem {
	r.Supplement = Settable{Value: supplement, IsSet: true}
	return *r
}

func (r *RefElem) WithForm(form RefForm) RefElem {
	r.Form = Settable{Value: form, IsSet: true}
	return *r
}

func (r *RefElem) WithCitation(citation *Packed) RefElem {
	r.Citation = citation
	return *r
}

func (r *RefElem) WithElement(element *Content) RefElem {
	r.Element = element
	return *r
}
