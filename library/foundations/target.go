package foundations

type Target int

const (
	TargetPaged Target = iota
	TargetHTML
)

type TargetElem struct {
	Target Settable
}

func NewTarget(context Tracked) (Target, error) {
	styles, err := context.Styles()
	if err != nil {
		return TargetPaged, err
	}
	t := styles.Get(TargetElemTargetField{})
	if target, ok := t.(Target); ok {
		return target, nil
	}
	return TargetPaged, nil
}

func (r Target) IsHTML() bool {
	return r == TargetHTML
}

func (r Target) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r TargetElem) New() TargetElem {
	return TargetElem{}
}

func (r *TargetElem) WithTarget(target Target) TargetElem {
	result := *r
	result.Target = Settable(target)
	return result
}
