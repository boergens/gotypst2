package text


type LinebreakElem struct {
	Justify Settable
}

func (r LinebreakElem) New() LinebreakElem { panic("unimplemented") }

func (r *LinebreakElem) WithJustify(justify bool) LinebreakElem { panic("unimplemented") }

func (r LinebreakElem) Shared() interface{} { panic("unimplemented") }
