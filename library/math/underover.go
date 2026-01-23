package math

type UnderlineElem struct {
	Body Content
}

type OverlineElem struct {
	Body Content
}

type UnderbraceElem struct {
	Body       Content
	Annotation Settable
}

type OverbraceElem struct {
	Body       Content
	Annotation Settable
}

type UnderbracketElem struct {
	Body       Content
	Annotation Settable
}

type OverbracketElem struct {
	Body       Content
	Annotation Settable
}

type UnderparenElem struct {
	Body       Content
	Annotation Settable
}

type OverparenElem struct {
	Body       Content
	Annotation Settable
}

type UndershellElem struct {
	Body       Content
	Annotation Settable
}

type OvershellElem struct {
	Body       Content
	Annotation Settable
}

func (r OverbraceElem) New(body Content) OverbraceElem { panic("unimplemented") }

func (r OverbraceElem) WithAnnotation(annotation *Content) OverbraceElem { panic("unimplemented") }

func (r OverbracketElem) New(body Content) OverbracketElem { panic("unimplemented") }

func (r OverbracketElem) WithAnnotation(annotation *Content) OverbracketElem { panic("unimplemented") }

func (r OverlineElem) New(body Content) OverlineElem { panic("unimplemented") }

func (r OverparenElem) New(body Content) OverparenElem { panic("unimplemented") }

func (r OverparenElem) WithAnnotation(annotation *Content) OverparenElem { panic("unimplemented") }

func (r OvershellElem) New(body Content) OvershellElem { panic("unimplemented") }

func (r OvershellElem) WithAnnotation(annotation *Content) OvershellElem { panic("unimplemented") }

func (r UnderbraceElem) New(body Content) UnderbraceElem { panic("unimplemented") }

func (r UnderbraceElem) WithAnnotation(annotation *Content) UnderbraceElem { panic("unimplemented") }

func (r UnderbracketElem) New(body Content) UnderbracketElem { panic("unimplemented") }

func (r UnderbracketElem) WithAnnotation(annotation *Content) UnderbracketElem {
	panic("unimplemented")
}

func (r UnderlineElem) New(body Content) UnderlineElem { panic("unimplemented") }

func (r UnderparenElem) New(body Content) UnderparenElem { panic("unimplemented") }

func (r UnderparenElem) WithAnnotation(annotation *Content) UnderparenElem { panic("unimplemented") }

func (r UndershellElem) New(body Content) UndershellElem { panic("unimplemented") }

func (r UndershellElem) WithAnnotation(annotation *Content) UndershellElem { panic("unimplemented") }
