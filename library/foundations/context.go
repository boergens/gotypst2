package foundations

import "fmt"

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

func (r ComemoSurface) Location() (Location, error) {
	return Location{}, requireError()
}

func (r ComemoSurface) Styles() (StyleChain, error) {
	return StyleChain{}, requireError()
}

func (r ComemoSurface) Introspect() error {
	return requireError()
}

func (r ComemoSurfaceMut) Location() (Location, error) {
	return Location{}, requireError()
}

func (r ComemoSurfaceMut) Styles() (StyleChain, error) {
	return StyleChain{}, requireError()
}

func (r ComemoSurfaceMut) Introspect() error {
	return requireError()
}

func (r Context) None() Context {
	return Context{}
}

func (r Context) New(location *Location, styles *StyleChain) Context {
	return Context{
		LocationField: location,
		StylesField:   styles,
	}
}

func (r Context) Location() (Location, error) {
	if r.LocationField != nil {
		return *r.LocationField, nil
	}
	return Location{}, requireError()
}

func (r Context) Styles() (StyleChain, error) {
	if r.StylesField != nil {
		return *r.StylesField, nil
	}
	return StyleChain{}, requireError()
}

func (r Context) Introspect() error {
	if r.LocationField != nil || r.StylesField != nil {
		return nil
	}
	return requireError()
}

func (r ContextElem) New(funcVal Func) ContextElem {
	return ContextElem{Func: funcVal}
}

func requireError() error {
	return fmt.Errorf("can only be used when context is known")
}
