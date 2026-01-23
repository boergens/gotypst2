package foundations

type Bool struct {
	value bool
}

func (r Bool) Repr() string {
	if r.value {
		return "true"
	}
	return "false"
}
