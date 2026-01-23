package foundations


type Context struct {
	LocationField *Location
	StylesField *StyleChain
}

type ContextElem struct {
	Func Func
}

type ComemoSurface struct{}

type ComemoSurfaceMut struct{}


var CONTEXTRULE = 0

func (r ComemoSurface) Location() (Location, error) { panic("unimplemented") }

func (r ComemoSurface) Styles() (StyleChain, error) { panic("unimplemented") }

func (r ComemoSurface) Introspect() error { panic("unimplemented") }

func (r ComemoSurfaceMut) Location() (Location, error) { panic("unimplemented") }

func (r ComemoSurfaceMut) Styles() (StyleChain, error) { panic("unimplemented") }

func (r ComemoSurfaceMut) Introspect() error { panic("unimplemented") }

func (r Context) None() Context { panic("unimplemented") }

func (r Context) New(location *Location, styles *StyleChain) Context { panic("unimplemented") }

func (r Context) Location() (Location, error) { panic("unimplemented") }

func (r Context) Styles() (StyleChain, error) { panic("unimplemented") }

func (r Context) Introspect() error { panic("unimplemented") }

func (r ContextElem) New(funcVal Func) ContextElem { panic("unimplemented") }
