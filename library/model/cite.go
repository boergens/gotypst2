package model

import "fmt"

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

func (r CiteElem) New(key Label) CiteElem {
	return CiteElem{Key: key}
}

func (r *CiteElem) WithSupplement(supplement *Content) CiteElem {
	r.Supplement = Settable{Value: supplement, IsSet: true}
	return *r
}

func (r *CiteElem) WithForm(form *CitationForm) CiteElem {
	r.Form = Settable{Value: form, IsSet: true}
	return *r
}

func (r *CiteElem) WithStyle(style Smart) CiteElem {
	r.Style = Settable{Value: style, IsSet: true}
	return *r
}

func (r *CiteElem) WithLang(lang Lang) CiteElem {
	r.Lang = &lang
	return *r
}

func (r *CiteElem) WithRegion(region *Region) CiteElem {
	r.Region = region
	return *r
}

func (r CiteGroup) New(children []Packed) CiteGroup {
	return CiteGroup{Children: children}
}

func (r *PackedCite) Synthesize(p0 Engine, styles StyleChain) error {
	return nil
}

func (r PackedCiteGroup) Realize(engine Engine) (Content, error) {
	return Content{}, fmt.Errorf("not yet implemented: cite group realization")
}
