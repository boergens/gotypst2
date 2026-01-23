package math


type LrElem struct {
	Size Settable
	Body Content
}

type MidElem struct {
	Body Content
}

type Abs struct{}

type Ceil struct{}

type Floor struct{}

type Norm struct{}

type Round struct{}


var DELIMSHORTFALL = 0

func NewFloor(size *Rel, body Content) Content { panic("unimplemented") }

func NewCeil(size *Rel, body Content) Content { panic("unimplemented") }

func NewRound(size *Rel, body Content) Content { panic("unimplemented") }

func NewAbs(size *Rel, body Content) Content { panic("unimplemented") }

func NewNorm(size *Rel, body Content) Content { panic("unimplemented") }

func GetLrWrapperFunc(value string) *Func { panic("unimplemented") }

func (r Abs) Data() NativeFuncData { panic("unimplemented") }

func (r Ceil) Data() NativeFuncData { panic("unimplemented") }

func (r Floor) Data() NativeFuncData { panic("unimplemented") }

func (r LrElem) New(body Content) LrElem { panic("unimplemented") }

func (r *LrElem) WithSize(size Rel) LrElem { panic("unimplemented") }

func (r MidElem) New(body Content) MidElem { panic("unimplemented") }

func (r Norm) Data() NativeFuncData { panic("unimplemented") }

func (r Round) Data() NativeFuncData { panic("unimplemented") }
