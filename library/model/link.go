package model

type LinkElem struct {
	Dest LinkTarget
	Body Content
}

type LinkTarget int

type Destination int

type URL struct {
	Field0 string
}

type DirectLinkElem struct {
	Loc  Location
	Body Content
	Alt  *string
}

type LinkMarker struct {
	Body Content
	Alt  *string
}

type UrlContactScheme int

type Email struct{}

type Telephone struct{}

type PackedLink struct{}

func (r Destination) AltText(engine Engine, styles StyleChain, span Span) SourceResult {
	panic("unimplemented")
}

func (r Destination) Repr() string { panic("unimplemented") }

func (r DirectLinkElem) New(loc Location, body Content, alt *string) DirectLinkElem {
	panic("unimplemented")
}

func (r LinkElem) New(dest LinkTarget, body Content) LinkElem { panic("unimplemented") }

func (r LinkElem) FromURL(url Url) LinkElem { panic("unimplemented") }

func (r LinkMarker) New(body Content, alt *string) LinkMarker { panic("unimplemented") }

func (r LinkTarget) Resolve(engine Engine, span Span) SourceResult { panic("unimplemented") }

func (r LinkTarget) ResolveWithIntrospector(introspector Introspector) StrResult {
	panic("unimplemented")
}

func (r PackedLink) ShowSet(p0 StyleChain) Styles { panic("unimplemented") }

func (r URL) New(url ImplInto) StrResult { panic("unimplemented") }

func (r URL) IntoInner() string { panic("unimplemented") }

func (r URL) StripContactScheme() interface{} { panic("unimplemented") }

func (r UrlContactScheme) AsStr() interface{} { panic("unimplemented") }

func (r UrlContactScheme) LocalNameIn(styles StyleChain) interface{} { panic("unimplemented") }
