package model


type RefElem struct {
	Target Label
	Supplement Settable
	Form Settable
	Citation *Packed
	Element *Content
}

type Supplement interface { isSupplement() }

type SupplementContent struct { V Content }
type SupplementFunc struct { V Func }

func (SupplementContent) isSupplement() {}
func (SupplementFunc) isSupplement() {}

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

func (r *PackedRef) Synthesize(engine Engine, styles StyleChain) error { panic("unimplemented") }

func (r PackedRef) Realize(engine Engine, styles StyleChain) (Content, error) { panic("unimplemented") }

func (r RefElem) New(target Label) RefElem { panic("unimplemented") }

func (r *RefElem) WithSupplement(supplement Smart) RefElem { panic("unimplemented") }

func (r *RefElem) WithForm(form RefForm) RefElem { panic("unimplemented") }

func (r *RefElem) WithCitation(citation *Packed) RefElem { panic("unimplemented") }

func (r *RefElem) WithElement(element *Content) RefElem { panic("unimplemented") }
