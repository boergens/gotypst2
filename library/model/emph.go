package model


type EmphElem struct {
	Body Content
}

func (r EmphElem) New(body Content) EmphElem {
	return EmphElem{Body: body}
}
