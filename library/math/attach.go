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

func (r AttachElem) New(base Content) AttachElem {
	return AttachElem{Base: base}
}

func (r *AttachElem) WithT(t *Content) AttachElem {
	r.T = Settable{Value: t, IsSet: true}
	return *r
}

func (r *AttachElem) WithB(b *Content) AttachElem {
	r.B = Settable{Value: b, IsSet: true}
	return *r
}

func (r *AttachElem) WithTl(tl *Content) AttachElem {
	r.Tl = Settable{Value: tl, IsSet: true}
	return *r
}

func (r *AttachElem) WithBl(bl *Content) AttachElem {
	r.Bl = Settable{Value: bl, IsSet: true}
	return *r
}

func (r *AttachElem) WithTr(tr *Content) AttachElem {
	r.Tr = Settable{Value: tr, IsSet: true}
	return *r
}

func (r *AttachElem) WithBr(br *Content) AttachElem {
	r.Br = Settable{Value: br, IsSet: true}
	return *r
}

func (r Limits) ForChar(c rune) Limits {
	return r.ForCharWithClass(c, DefaultMathClass(c))
}

func (r Limits) ForCharWithClass(c rune, class *MathClass) Limits {
	if class == nil {
		return LimitsNever
	}
	switch *class {
	case MathClassLarge:
		if isIntegralChar(c) {
			return LimitsNever
		}
		return LimitsDisplay
	case MathClassRelation:
		return LimitsAlways
	default:
		return LimitsNever
	}
}

func (r Limits) ForClass(class MathClass) Limits {
	switch class {
	case MathClassLarge:
		return LimitsDisplay
	case MathClassRelation:
		return LimitsAlways
	default:
		return LimitsNever
	}
}

func (r Limits) Active(styles StyleChain) bool {
	switch r {
	case LimitsAlways:
		return true
	case LimitsDisplay:
		return EquationElemSize(styles) == MathSizeDisplay
	case LimitsNever:
		return false
	}
	return false
}

func (r LimitsElem) New(body Content) LimitsElem {
	return LimitsElem{Body: body}
}

func (r *LimitsElem) WithInline(inline bool) LimitsElem {
	r.Inline = Settable{Value: inline, IsSet: true}
	return *r
}

func (r PackedAttach) MergeBase() *PackedAttach {
	// Cannot merge without access to packed element fields.
	return nil
}

func (r PrimesElem) New(count uint) PrimesElem {
	return PrimesElem{Count: count}
}

func (r ScriptsElem) New(body Content) ScriptsElem {
	return ScriptsElem{Body: body}
}

func (r StretchElem) New(body Content) StretchElem {
	return StretchElem{Body: body}
}

func (r *StretchElem) WithSize(size Rel) StretchElem {
	r.Size = Settable{Value: size, IsSet: true}
	return *r
}

// isIntegralChar determines if the character is one of a variety of integral signs.
func isIntegralChar(c rune) bool {
	return (c >= '∫' && c <= '∳') || (c >= '⨋' && c <= '⨜')
}
