package layout


type StackElem struct {
	Dir Settable
	Spacing Settable
	Children []StackChild
}

type StackChild interface { isStackChild() }

type StackChildSpacing struct { V Spacing }
type StackChildBlock struct { V Content }

func (StackChildSpacing) isStackChild() {}
func (StackChildBlock) isStackChild() {}

func (r StackElem) New(children []StackChild) StackElem { panic("unimplemented") }

func (r *StackElem) WithDir(dir Dir) StackElem { panic("unimplemented") }

func (r *StackElem) WithSpacing(spacing *Spacing) StackElem { panic("unimplemented") }
