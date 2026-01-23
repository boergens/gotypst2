package model


type LinkElem struct {
	Dest LinkTarget
	Body Content
}

type LinkTarget interface { isLinkTarget() }

type LinkTargetDest struct { V Destination }
type LinkTargetLabel struct { V Label }

func (LinkTargetDest) isLinkTarget() {}
func (LinkTargetLabel) isLinkTarget() {}

type Destination interface { isDestination() }

type DestinationURL struct { V Url }
type DestinationPosition struct { V Position }
type DestinationLocation struct { V Location }

func (DestinationURL) isDestination() {}
func (DestinationPosition) isDestination() {}
func (DestinationLocation) isDestination() {}

type URL struct {
	Field0 string
}

type DirectLinkElem struct {
	Loc Location
	Body Content
	Alt *string
}

type LinkMarker struct {
	Body Content
	Alt *string
}

type UrlContactScheme int

const (
	UrlContactSchemeMailto UrlContactScheme = iota
	UrlContactSchemeTel
)

type Email struct{}

type Telephone struct{}

type PackedLink struct{}

func (r DirectLinkElem) New(loc Location, body Content, alt *string) DirectLinkElem { panic("unimplemented") }

func (r LinkElem) New(dest LinkTarget, body Content) LinkElem { panic("unimplemented") }

func (r LinkElem) FromURL(url Url) LinkElem { panic("unimplemented") }

func (r LinkMarker) New(body Content, alt *string) LinkMarker { panic("unimplemented") }

func (r PackedLink) ShowSet(p0 StyleChain) Styles { panic("unimplemented") }

func (r URL) New(url ImplInto) (URL, error) { panic("unimplemented") }

func (r URL) IntoInner() string { panic("unimplemented") }

func (r URL) StripContactScheme() interface{} { panic("unimplemented") }

func (r UrlContactScheme) AsStr() interface{} { panic("unimplemented") }

func (r UrlContactScheme) LocalNameIn(styles StyleChain) interface{} { panic("unimplemented") }
