package model

import "fmt"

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

func (r DirectLinkElem) New(loc Location, body Content, alt *string) DirectLinkElem {
	return DirectLinkElem{Loc: loc, Body: body, Alt: alt}
}

func (r LinkElem) New(dest LinkTarget, body Content) LinkElem {
	return LinkElem{Dest: dest, Body: body}
}

func (r LinkElem) FromURL(url Url) LinkElem {
	return LinkElem{Dest: LinkTargetDest{V: DestinationURL{V: url}}, Body: Content{}}
}

func (r LinkMarker) New(body Content, alt *string) LinkMarker {
	return LinkMarker{Body: body, Alt: alt}
}

func (r PackedLink) ShowSet(p0 StyleChain) Styles {
	return Styles{}
}

func (r URL) New(url ImplInto) (URL, error) {
	s, ok := url.(string)
	if !ok {
		return URL{}, fmt.Errorf("expected string URL")
	}
	return URL{Field0: s}, nil
}

func (r URL) IntoInner() string {
	return r.Field0
}

func (r URL) StripContactScheme() interface{} {
	return nil
}

func (r UrlContactScheme) AsStr() interface{} {
	switch r {
	case UrlContactSchemeMailto:
		return "mailto"
	case UrlContactSchemeTel:
		return "tel"
	}
	return nil
}

func (r UrlContactScheme) LocalNameIn(styles StyleChain) interface{} {
	return nil
}
