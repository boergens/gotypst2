package layout


type ColumnsElem struct {
	Count Settable
	Gutter Settable
	Body Content
}

type ColbreakElem struct {
	Weak Settable
}

func (r ColbreakElem) New() ColbreakElem { panic("unimplemented") }

func (r *ColbreakElem) WithWeak(weak bool) ColbreakElem { panic("unimplemented") }

func (r ColumnsElem) New(body Content) ColumnsElem { panic("unimplemented") }

func (r *ColumnsElem) WithCount(count NonZeroUsize) ColumnsElem { panic("unimplemented") }

func (r *ColumnsElem) WithGutter(gutter Rel) ColumnsElem { panic("unimplemented") }
