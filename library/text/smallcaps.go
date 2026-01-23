package text


type SmallcapsElem struct {
	All Settable
	Body Content
}

type Smallcaps int

const (
	SmallcapsMinuscules Smallcaps = iota
	SmallcapsAll
)

func (r SmallcapsElem) New(body Content) SmallcapsElem { panic("unimplemented") }

func (r *SmallcapsElem) WithAll(all bool) SmallcapsElem { panic("unimplemented") }
