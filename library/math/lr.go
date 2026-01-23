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


var DELIMSHORTFALL = Em(0.1)

// delims is the table of delimiter pairings for callable symbols.
var delims = []struct{ Left, Right rune }{
	{'(', ')'},
	{'⟮', '⟯'},
	{'⦇', '⦈'},
	{'⦅', '⦆'},
	{'⦓', '⦔'},
	{'⦕', '⦖'},
	{'{', '}'},
	{'⦃', '⦄'},
	{'[', ']'},
	{'⦍', '⦐'},
	{'⦏', '⦎'},
	{'⟦', '⟧'},
	{'⦋', '⦌'},
	{'❲', '❳'},
	{'⟬', '⟭'},
	{'⦗', '⦘'},
	{'⟅', '⟆'},
	{'⎰', '⎱'},
	{'⎱', '⎰'},
	{'⧘', '⧙'},
	{'⧚', '⧛'},
	{'⟨', '⟩'},
	{'⧼', '⧽'},
	{'⦑', '⦒'},
	{'⦉', '⦊'},
	{'⟪', '⟫'},
	{'⌜', '⌝'},
	{'⌞', '⌟'},
	{'|', '|'},
	{'‖', '‖'},
	{'⦀', '⦀'},
	{'⦙', '⦙'},
	{'⦚', '⦚'},
}

func delimited(body Content, left rune, right rune, size *Rel) Content {
	elem := (LrElem{}).New(body)
	if size != nil {
		elem = (&elem).WithSize(*size)
	}
	return Content{}
}

func NewFloor(size *Rel, body Content) Content {
	return delimited(body, '⌊', '⌋', size)
}

func NewCeil(size *Rel, body Content) Content {
	return delimited(body, '⌈', '⌉', size)
}

func NewRound(size *Rel, body Content) Content {
	return delimited(body, '⌊', '⌉', size)
}

func NewAbs(size *Rel, body Content) Content {
	return delimited(body, '|', '|', size)
}

func NewNorm(size *Rel, body Content) Content {
	return delimited(body, '‖', '‖', size)
}

func GetLrWrapperFunc(value string) *Func {
	runes := []rune(value)
	if len(runes) != 1 {
		return nil
	}
	left := runes[0]
	switch left {
	case '⌈':
		return &Func{}
	case '⌊':
		return &Func{}
	default:
		for _, d := range delims {
			if d.Left == left {
				return &Func{}
			}
		}
	}
	return nil
}

func (r Abs) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r Ceil) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r Floor) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r LrElem) New(body Content) LrElem {
	return LrElem{Body: body}
}

func (r *LrElem) WithSize(size Rel) LrElem {
	r.Size = Settable{Value: size, IsSet: true}
	return *r
}

func (r MidElem) New(body Content) MidElem {
	return MidElem{Body: body}
}

func (r Norm) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r Round) Data() NativeFuncData {
	return NativeFuncData{}
}
