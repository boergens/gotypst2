package model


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

func (r BibliographyElem) New(sources OneOrMultiple) BibliographyElem { panic("unimplemented") }

func (r *BibliographyElem) WithTitle(title Smart) BibliographyElem { panic("unimplemented") }

func (r *BibliographyElem) WithFull(full bool) BibliographyElem { panic("unimplemented") }

func (r *BibliographyElem) WithStyle(style CslSource) BibliographyElem { panic("unimplemented") }

func (r *BibliographyElem) WithLang(lang Lang) BibliographyElem { panic("unimplemented") }

func (r *BibliographyElem) WithRegion(region *Region) BibliographyElem { panic("unimplemented") }

func (r BibliographyElem) Find(engine Engine, span Span) (Packed, error) { panic("unimplemented") }

func (r BibliographyElem) Has(engine Engine, key Label, span Span) bool { panic("unimplemented") }

func (r BibliographyElem) Keys(introspector Tracked) []interface{} { panic("unimplemented") }

func (r CiteGroupIntrospection) Introspect(p0 Engine, introspector Tracked) Output { panic("unimplemented") }

func (r CiteGroupIntrospection) Diagnose(p0 History) SourceDiagnostic { panic("unimplemented") }

func (r CslIndentElem) New(body Content) CslIndentElem { panic("unimplemented") }

func (r CslLightElem) New(body Content) CslLightElem { panic("unimplemented") }

func (r CslStyle) Load(engine Engine, p1 Spanned) (CslSource, error) { panic("unimplemented") }

func (r CslStyle) FromArchived(archived ArchivedStyle) CslStyle { panic("unimplemented") }

func (r CslStyle) FromData(bytes Bytes) (CslStyle, error) { panic("unimplemented") }

func (r CslStyle) Get() IndependentStyle { panic("unimplemented") }

func (r PackedBibliography) RealizeTitle(styles StyleChain) *Content { panic("unimplemented") }

func (r *PackedBibliography) Synthesize(p0 Engine, styles StyleChain) error { panic("unimplemented") }

func (r PackedBibliography) ShowSet(p0 StyleChain) Styles { panic("unimplemented") }

func (r Works) Generate(engine Engine, span Span) (Works, error) { panic("unimplemented") }

func (r Works) WithBibliography(engine Engine, bibliography Packed) (Works, error) { panic("unimplemented") }

func (r Works) References(elem Packed, styles StyleChain) ([]interface{}, error) { panic("unimplemented") }
