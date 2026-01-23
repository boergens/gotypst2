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

func (r TagElem) New(tag Tag) TagElem {
	return TagElem{Tag: tag}
}

func (r TagElem) Packed(tag Tag) Content {
	elem := TagElem{Tag: tag}
	content := elem.Pack()
	content.MarkPrepared()
	return content
}

func (r TagFlags) Any() bool {
	return r.Introspectable || r.Tagged
}
