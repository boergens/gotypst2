package model


type TitleElem struct {
	Body Settable
}

type PackedTitle struct{}

func (r PackedTitle) ShowSet(Styles StyleChain) Styles { panic("unimplemented") }

func (r TitleElem) New() TitleElem { panic("unimplemented") }

func (r *TitleElem) WithBody(body Smart) TitleElem { panic("unimplemented") }

func (r TitleElem) ResolveBody(styles StyleChain) (Content, error) { panic("unimplemented") }
