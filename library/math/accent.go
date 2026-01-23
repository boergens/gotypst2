package math

type AccentElem struct {
	Base    Content
	Accent  Accent
	Size    Settable
	Dotless Settable
}

type Accent struct {
	Field0 rune
}

var ACCENTSHORTFALL = 0

func GetAccentFunc(value string) *Func { panic("unimplemented") }

func (r Accent) Normalize(s string) *Accent { panic("unimplemented") }

func (r Accent) Combining(value string) *Accent { panic("unimplemented") }

func (r Accent) IsBottom() bool { panic("unimplemented") }

func (r AccentElem) New(base Content, accent Accent) AccentElem { panic("unimplemented") }

func (r AccentElem) WithSize(size Rel) AccentElem { panic("unimplemented") }

func (r AccentElem) WithDotless(dotless bool) AccentElem { panic("unimplemented") }
