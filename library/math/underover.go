package math


type UnderlineElem struct {
	Body Content
}

type OverlineElem struct {
	Body Content
}

type UnderbraceElem struct {
	Body Content
	Annotation Settable
}

type OverbraceElem struct {
	Body Content
	Annotation Settable
}

type UnderbracketElem struct {
	Body Content
	Annotation Settable
}

type OverbracketElem struct {
	Body Content
	Annotation Settable
}

type UnderparenElem struct {
	Body Content
	Annotation Settable
}

type OverparenElem struct {
	Body Content
	Annotation Settable
}

type UndershellElem struct {
	Body Content
	Annotation Settable
}

type OvershellElem struct {
	Body Content
	Annotation Settable
}

func (r OverbraceElem) New(body Content) OverbraceElem {
	return OverbraceElem{Body: body}
}

func (r *OverbraceElem) WithAnnotation(annotation *Content) OverbraceElem {
	r.Annotation = Settable{Value: annotation, IsSet: true}
	return *r
}

func (r OverbracketElem) New(body Content) OverbracketElem {
	return OverbracketElem{Body: body}
}

func (r *OverbracketElem) WithAnnotation(annotation *Content) OverbracketElem {
	r.Annotation = Settable{Value: annotation, IsSet: true}
	return *r
}

func (r OverlineElem) New(body Content) OverlineElem {
	return OverlineElem{Body: body}
}

func (r OverparenElem) New(body Content) OverparenElem {
	return OverparenElem{Body: body}
}

func (r *OverparenElem) WithAnnotation(annotation *Content) OverparenElem {
	r.Annotation = Settable{Value: annotation, IsSet: true}
	return *r
}

func (r OvershellElem) New(body Content) OvershellElem {
	return OvershellElem{Body: body}
}

func (r *OvershellElem) WithAnnotation(annotation *Content) OvershellElem {
	r.Annotation = Settable{Value: annotation, IsSet: true}
	return *r
}

func (r UnderbraceElem) New(body Content) UnderbraceElem {
	return UnderbraceElem{Body: body}
}

func (r *UnderbraceElem) WithAnnotation(annotation *Content) UnderbraceElem {
	r.Annotation = Settable{Value: annotation, IsSet: true}
	return *r
}

func (r UnderbracketElem) New(body Content) UnderbracketElem {
	return UnderbracketElem{Body: body}
}

func (r *UnderbracketElem) WithAnnotation(annotation *Content) UnderbracketElem {
	r.Annotation = Settable{Value: annotation, IsSet: true}
	return *r
}

func (r UnderlineElem) New(body Content) UnderlineElem {
	return UnderlineElem{Body: body}
}

func (r UnderparenElem) New(body Content) UnderparenElem {
	return UnderparenElem{Body: body}
}

func (r *UnderparenElem) WithAnnotation(annotation *Content) UnderparenElem {
	r.Annotation = Settable{Value: annotation, IsSet: true}
	return *r
}

func (r UndershellElem) New(body Content) UndershellElem {
	return UndershellElem{Body: body}
}

func (r *UndershellElem) WithAnnotation(annotation *Content) UndershellElem {
	r.Annotation = Settable{Value: annotation, IsSet: true}
	return *r
}
