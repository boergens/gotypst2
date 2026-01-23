package math


type AttachElem struct {
	Base Content
	T Settable
	B Settable
	Tl Settable
	Bl Settable
	Tr Settable
	Br Settable
}

type PrimesElem struct {
	Count uint
}

type ScriptsElem struct {
	Body Content
}

type LimitsElem struct {
	Body Content
	Inline Settable
}

type StretchElem struct {
	Body Content
	Size Settable
}

type Limits int

const (
	LimitsNever Limits = iota
	LimitsDisplay
	LimitsAlways
)

type PackedAttach struct{}

func (r AttachElem) New(base Content) AttachElem { panic("unimplemented") }

func (r *AttachElem) WithT(t *Content) AttachElem { panic("unimplemented") }

func (r *AttachElem) WithB(b *Content) AttachElem { panic("unimplemented") }

func (r *AttachElem) WithTl(tl *Content) AttachElem { panic("unimplemented") }

func (r *AttachElem) WithBl(bl *Content) AttachElem { panic("unimplemented") }

func (r *AttachElem) WithTr(tr *Content) AttachElem { panic("unimplemented") }

func (r *AttachElem) WithBr(br *Content) AttachElem { panic("unimplemented") }

func (r Limits) ForChar(c rune) Limits { panic("unimplemented") }

func (r Limits) ForCharWithClass(c rune, class *MathClass) Limits { panic("unimplemented") }

func (r Limits) ForClass(class MathClass) Limits { panic("unimplemented") }

func (r Limits) Active(styles StyleChain) bool { panic("unimplemented") }

func (r LimitsElem) New(body Content) LimitsElem { panic("unimplemented") }

func (r *LimitsElem) WithInline(inline bool) LimitsElem { panic("unimplemented") }

func (r PackedAttach) MergeBase() *PackedAttach { panic("unimplemented") }

func (r PrimesElem) New(count uint) PrimesElem { panic("unimplemented") }

func (r ScriptsElem) New(body Content) ScriptsElem { panic("unimplemented") }

func (r StretchElem) New(body Content) StretchElem { panic("unimplemented") }

func (r *StretchElem) WithSize(size Rel) StretchElem { panic("unimplemented") }
