package foundations

type Context struct {
	LocationField *Location
	StylesField   *StyleChain
}

type ContextElem struct {
	Func Func
}

type ComemoSurface struct{}

type ComemoSurfaceMut struct{}

var CONTEXTRULE = 0

func (r ComemoSurface) Location() HintedStrResult { panic("unimplemented") }

func (r ComemoSurface) Styles() HintedStrResult { panic("unimplemented") }

func (r ComemoSurface) Introspect() HintedStrResult { panic("unimplemented") }

func (r ComemoSurfaceMut) Location() HintedStrResult { panic("unimplemented") }

func (r ComemoSurfaceMut) Styles() HintedStrResult { panic("unimplemented") }

func (r ComemoSurfaceMut) Introspect() HintedStrResult { panic("unimplemented") }

func (r Context) None() Context { panic("unimplemented") }

func (r Context) New(location *Location, styles *StyleChain) Context { panic("unimplemented") }

func (r Context) Location() HintedStrResult { panic("unimplemented") }

func (r Context) Styles() HintedStrResult { panic("unimplemented") }

func (r Context) Introspect() HintedStrResult { panic("unimplemented") }

func (r ContextElem) New(funcVal Func) ContextElem { panic("unimplemented") }
