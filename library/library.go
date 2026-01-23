package library

type World interface{}

type WorldExt interface{}

type Library struct {
	Global   Module
	Math     Module
	Styles   Styles
	Std      Binding
	Features Features
}

type LibraryBuilder struct {
	Routines interface{}
	Inputs   *Dict
	Features Features
}

type Features struct {
	Field0 SmallBitSet
}

type Feature int

type Category int

type StdboxedBox struct{}

type StdsyncArc struct{}

type T struct{}

type W struct{}

func (r Category) Name() interface{} { panic("unimplemented") }

func (r ComemoSurface) Library() Library { panic("unimplemented") }

func (r ComemoSurface) Book() FontBook { panic("unimplemented") }

func (r ComemoSurface) Main() FileId { panic("unimplemented") }

func (r ComemoSurface) Source(id FileId) FileResult { panic("unimplemented") }

func (r ComemoSurface) File(id FileId) FileResult { panic("unimplemented") }

func (r ComemoSurface) Font(index uint) *Font { panic("unimplemented") }

func (r ComemoSurface) Today(offset *int64) *Datetime { panic("unimplemented") }

func (r ComemoSurfaceMut) Library() Library { panic("unimplemented") }

func (r ComemoSurfaceMut) Book() FontBook { panic("unimplemented") }

func (r ComemoSurfaceMut) Main() FileId { panic("unimplemented") }

func (r ComemoSurfaceMut) Source(id FileId) FileResult { panic("unimplemented") }

func (r ComemoSurfaceMut) File(id FileId) FileResult { panic("unimplemented") }

func (r ComemoSurfaceMut) Font(index uint) *Font { panic("unimplemented") }

func (r ComemoSurfaceMut) Today(offset *int64) *Datetime { panic("unimplemented") }

func (r Features) IsEnabled(feature Feature) bool { panic("unimplemented") }

func (r LibraryBuilder) WithInputs(inputs Dict) LibraryBuilder { panic("unimplemented") }

func (r LibraryBuilder) WithFeatures(features Features) LibraryBuilder { panic("unimplemented") }

func (r LibraryBuilder) Build() Library { panic("unimplemented") }

func (r StdboxedBox) Library() Library { panic("unimplemented") }

func (r StdboxedBox) Book() FontBook { panic("unimplemented") }

func (r StdboxedBox) Main() FileId { panic("unimplemented") }

func (r StdboxedBox) Source(id FileId) FileResult { panic("unimplemented") }

func (r StdboxedBox) File(id FileId) FileResult { panic("unimplemented") }

func (r StdboxedBox) Font(index uint) *Font { panic("unimplemented") }

func (r StdboxedBox) Today(offset *int64) *Datetime { panic("unimplemented") }

func (r StdsyncArc) Library() Library { panic("unimplemented") }

func (r StdsyncArc) Book() FontBook { panic("unimplemented") }

func (r StdsyncArc) Main() FileId { panic("unimplemented") }

func (r StdsyncArc) Source(id FileId) FileResult { panic("unimplemented") }

func (r StdsyncArc) File(id FileId) FileResult { panic("unimplemented") }

func (r StdsyncArc) Font(index uint) *Font { panic("unimplemented") }

func (r StdsyncArc) Today(offset *int64) *Datetime { panic("unimplemented") }

func (r T) Range(span Span) *Range { panic("unimplemented") }

func (r W) Library() Library { panic("unimplemented") }

func (r W) Book() FontBook { panic("unimplemented") }

func (r W) Main() FileId { panic("unimplemented") }

func (r W) Source(id FileId) FileResult { panic("unimplemented") }

func (r W) File(id FileId) FileResult { panic("unimplemented") }

func (r W) Font(index uint) *Font { panic("unimplemented") }

func (r W) Today(offset *int64) *Datetime { panic("unimplemented") }
