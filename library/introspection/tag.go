package introspection


type Tag interface { isTag() }

type TagStart struct {
	V0 Content
	V1 TagFlags
}
type TagEnd struct {
	V0 Location
	V1 uint64
	V2 TagFlags
}

func (TagStart) isTag() {}
func (TagEnd) isTag() {}

type TagFlags struct {
	Introspectable bool
	Tagged bool
}

type TagElem struct {
	Tag Tag
}

func (r TagElem) New(tag Tag) TagElem { panic("unimplemented") }

func (r TagElem) Packed(tag Tag) Content { panic("unimplemented") }

func (r TagFlags) Any() bool { panic("unimplemented") }
