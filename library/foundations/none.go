package foundations

type NoneValue struct{}

func (r NoneValue) Repr() string {
	return "none"
}
