package text


type SmallcapsElem struct {
	All  Settable
	Body Content
}

type Smallcaps int

const (
	SmallcapsMinuscules Smallcaps = iota
	SmallcapsAll
)

func (r SmallcapsElem) New(body Content) SmallcapsElem {
	return SmallcapsElem{Body: body}
}

func (r *SmallcapsElem) WithAll(all bool) SmallcapsElem {
	r.All = Settable{Value: all, IsSet: true}
	return *r
}
