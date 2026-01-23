package text


type SpaceElem struct{}

type PackedSpace struct{}

func (r PackedSpace) PlainText(text string) {}

func (r SpaceElem) New() SpaceElem {
	return SpaceElem{}
}

func (r SpaceElem) Shared() interface{} {
	return nil
}

func (r SpaceElem) Repr() string {
	return "[ ]"
}
