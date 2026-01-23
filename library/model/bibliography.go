package model

import "fmt"

type BibliographyElem struct {
	Sources OneOrMultiple
	Title Settable
	Full Settable
	Style Settable
	Lang *Lang
	Region *Region
}

type Bibliography struct {
	Field0 ManuallyHash
}

type CslStyle struct {
	Field0 ManuallyHash
}

type CslSource interface { isCslSource() }

type CslSourceNamed struct {
	V0 ArchivedStyle
	V1 interface{}
}
type CslSourceNormal struct { V DataSource }

func (CslSourceNamed) isCslSource() {}
func (CslSourceNormal) isCslSource() {}

type Works struct {
	Citations FxHashMap
	ReferencesField []interface{}
	HangingIndent bool
}

type CslLightElem struct {
	Body Content
}

type CslIndentElem struct {
	Body Content
}

type CiteGroupIntrospection struct{}

type PackedBibliography struct{}

func (r BibliographyElem) New(sources OneOrMultiple) BibliographyElem {
	return BibliographyElem{Sources: sources}
}

func (r *BibliographyElem) WithTitle(title Smart) BibliographyElem {
	r.Title = Settable{Value: title, IsSet: true}
	return *r
}

func (r *BibliographyElem) WithFull(full bool) BibliographyElem {
	r.Full = Settable{Value: full, IsSet: true}
	return *r
}

func (r *BibliographyElem) WithStyle(style CslSource) BibliographyElem {
	r.Style = Settable{Value: style, IsSet: true}
	return *r
}

func (r *BibliographyElem) WithLang(lang Lang) BibliographyElem {
	r.Lang = &lang
	return *r
}

func (r *BibliographyElem) WithRegion(region *Region) BibliographyElem {
	r.Region = region
	return *r
}

func (r BibliographyElem) Find(engine Engine, span Span) (Packed, error) {
	return Packed{}, fmt.Errorf("not yet implemented: bibliography find")
}

func (r BibliographyElem) Has(engine Engine, key Label, span Span) bool {
	return false
}

func (r BibliographyElem) Keys(introspector Tracked) []interface{} {
	return nil
}

func (r CiteGroupIntrospection) Introspect(p0 Engine, introspector Tracked) Output {
	return Output{}
}

func (r CiteGroupIntrospection) Diagnose(p0 History) SourceDiagnostic {
	return SourceDiagnostic{}
}

func (r CslIndentElem) New(body Content) CslIndentElem {
	return CslIndentElem{Body: body}
}

func (r CslLightElem) New(body Content) CslLightElem {
	return CslLightElem{Body: body}
}

func (r CslStyle) Load(engine Engine, p1 Spanned) (CslSource, error) {
	return nil, fmt.Errorf("not yet implemented: CSL style loading")
}

func (r CslStyle) FromArchived(archived ArchivedStyle) CslStyle {
	return CslStyle{}
}

func (r CslStyle) FromData(bytes Bytes) (CslStyle, error) {
	return CslStyle{}, fmt.Errorf("not yet implemented: CSL style from data")
}

func (r CslStyle) Get() IndependentStyle {
	return IndependentStyle{}
}

func (r PackedBibliography) RealizeTitle(styles StyleChain) *Content {
	return nil
}

func (r *PackedBibliography) Synthesize(p0 Engine, styles StyleChain) error {
	return nil
}

func (r PackedBibliography) ShowSet(p0 StyleChain) Styles {
	return Styles{}
}

func (r Works) Generate(engine Engine, span Span) (Works, error) {
	return Works{}, fmt.Errorf("not yet implemented: works generation")
}

func (r Works) WithBibliography(engine Engine, bibliography Packed) (Works, error) {
	return Works{}, fmt.Errorf("not yet implemented: works with bibliography")
}

func (r Works) References(elem Packed, styles StyleChain) ([]interface{}, error) {
	return nil, fmt.Errorf("not yet implemented: works references")
}
