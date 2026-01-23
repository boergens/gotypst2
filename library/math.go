package library


type Mathy interface{}

type AlignPointElem struct{}

type ClassElem struct {
	Class MathClass
	Body Content
}

type LeftRightAlternator int

const (
	LeftRightAlternatorNone LeftRightAlternator = iota
	LeftRightAlternatorLeft
	LeftRightAlternatorRight
)


var (
	THIN = 0
	MEDIUM = 0
	THICK = 0
	QUAD = 0
	WIDE = 0
)

func Module() Module { panic("unimplemented") }

func Families(styles StyleChain) ImplIterator { panic("unimplemented") }

func (r AlignPointElem) New() AlignPointElem { panic("unimplemented") }

func (r AlignPointElem) Shared() interface{} { panic("unimplemented") }

func (r ClassElem) New(class MathClass, body Content) ClassElem { panic("unimplemented") }
