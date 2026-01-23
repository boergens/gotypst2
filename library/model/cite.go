package model


type CiteElem struct {
	Key Label
	Supplement Settable
	Form Settable
	Style Settable
	Lang *Lang
	Region *Region
}

type CitationForm int

const (
	CitationFormNormal CitationForm = iota
	CitationFormProse
	CitationFormFull
	CitationFormAuthor
	CitationFormYear
)

type CiteGroup struct {
	Children []Packed
}

type PackedCite struct{}

type PackedCiteGroup struct{}

func (r CiteElem) New(key Label) CiteElem { panic("unimplemented") }

func (r *CiteElem) WithSupplement(supplement *Content) CiteElem { panic("unimplemented") }

func (r *CiteElem) WithForm(form *CitationForm) CiteElem { panic("unimplemented") }

func (r *CiteElem) WithStyle(style Smart) CiteElem { panic("unimplemented") }

func (r *CiteElem) WithLang(lang Lang) CiteElem { panic("unimplemented") }

func (r *CiteElem) WithRegion(region *Region) CiteElem { panic("unimplemented") }

func (r CiteGroup) New(children []Packed) CiteGroup { panic("unimplemented") }

func (r *PackedCite) Synthesize(p0 Engine, styles StyleChain) error { panic("unimplemented") }

func (r PackedCiteGroup) Realize(engine Engine) (Content, error) { panic("unimplemented") }
