package text


type SpaceElem struct{}

type PackedSpace struct{}

func (r PackedSpace) PlainText(text string) {}

func (r SpaceElem) New() SpaceElem { panic("unimplemented") }

func (r SpaceElem) Shared() interface{} { panic("unimplemented") }

func (r SpaceElem) Repr() string { panic("unimplemented") }
