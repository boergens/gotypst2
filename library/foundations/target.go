package foundations

type Target int

type TargetElem struct {
	Target Settable
}

func NewTarget(context Tracked) HintedStrResult { panic("unimplemented") }

func (r Target) IsHTML() bool { panic("unimplemented") }

func (r Target) Data() NativeFuncData { panic("unimplemented") }

func (r TargetElem) New() TargetElem { panic("unimplemented") }

func (r TargetElem) WithTarget(target Target) TargetElem { panic("unimplemented") }
