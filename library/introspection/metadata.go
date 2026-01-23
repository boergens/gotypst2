package introspection

type MetadataElem struct {
	Value Value
}

func (r MetadataElem) New(value Value) MetadataElem {
	return MetadataElem{Value: value}
}
