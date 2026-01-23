package introspection

type Tag int

type TagFlags struct {
	Introspectable bool
	Tagged         bool
}

type TagElem struct {
	Tag Tag
}

func (r Tag) Location() Location { panic("unimplemented") }

func (r TagElem) New(tag Tag) TagElem { panic("unimplemented") }

func (r TagElem) Packed(tag Tag) Content { panic("unimplemented") }

func (r TagFlags) Any() bool { panic("unimplemented") }
