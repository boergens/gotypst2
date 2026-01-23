package foundations


type AutoValue struct{}

type Smart int

func (r AutoValue) Repr() string { panic("unimplemented") }
