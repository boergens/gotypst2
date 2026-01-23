package layout


type HideElem struct {
	Body Content
}

func (r HideElem) New(body Content) HideElem {
	return HideElem{Body: body}
}
