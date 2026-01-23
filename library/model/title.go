package model


type TitleElem struct {
	Body Settable
}

type PackedTitle struct{}

func (r PackedTitle) ShowSet(styles StyleChain) Styles {
	return Styles{}
}

func (r TitleElem) New() TitleElem {
	return TitleElem{}
}

func (r *TitleElem) WithBody(body Smart) TitleElem {
	r.Body = Settable{Value: body, IsSet: true}
	return *r
}

func (r TitleElem) ResolveBody(styles StyleChain) (Content, error) {
	if r.Body.IsSet {
		smart, ok := r.Body.Value.(Smart)
		if ok && !smart.IsAuto() {
			c, ok := smart.Custom().(Content)
			if ok {
				return c, nil
			}
		}
	}
	return Content{}, nil
}
