package layout

type RepeatElem struct {
	Body    Content
	Gap     Settable
	Justify Settable
}

func (r RepeatElem) New(body Content) RepeatElem { panic("unimplemented") }

func (r RepeatElem) WithGap(gap Length) RepeatElem { panic("unimplemented") }

func (r RepeatElem) WithJustify(justify bool) RepeatElem { panic("unimplemented") }
