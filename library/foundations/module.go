package foundations

import "fmt"

type Module struct {
	NameField *string
	Inner     ModuleInner
}

func (r Module) New(name ImplInto, scope Scope) Module {
	nameStr := fmt.Sprint(name)
	return Module{
		NameField: &nameStr,
		Inner: ModuleInner{
			Scope:   scope,
			Content: Content{},
			FileID:  nil,
		},
	}
}

func (r Module) Anonymous(scope Scope) Module {
	return Module{
		NameField: nil,
		Inner: ModuleInner{
			Scope:   scope,
			Content: Content{},
			FileID:  nil,
		},
	}
}

func (r *Module) WithName(name ImplInto) Module {
	nameStr := fmt.Sprint(name)
	r.NameField = &nameStr
	return *r
}

func (r *Module) WithScope(scope Scope) Module {
	r.Inner.Scope = scope
	return *r
}

func (r *Module) WithContent(content Content) Module {
	r.Inner.Content = content
	return *r
}

func (r *Module) WithFileID(fileID FileId) Module {
	r.Inner.FileID = &fileID
	return *r
}

func (r Module) Name() *string {
	return r.NameField
}

func (r Module) Scope() Scope {
	return r.Inner.Scope
}

func (r Module) FileID() *FileId {
	return r.Inner.FileID
}

func (r *Module) ScopeMut() Scope {
	return r.Inner.Scope
}

func (r Module) Field(field string, sink ImplDeprecationSink) (Value, error) {
	binding := r.Inner.Scope.Get(field)
	if binding != nil {
		return binding.ReadChecked(sink), nil
	}
	if r.NameField != nil {
		return nil, fmt.Errorf("module `%s` does not contain `%s`", *r.NameField, field)
	}
	return nil, fmt.Errorf("module does not contain `%s`", field)
}

func (r Module) Content() Content {
	return r.Inner.Content
}

func (r Module) Repr() string {
	if r.NameField != nil {
		return fmt.Sprintf("<module %s>", *r.NameField)
	}
	return "<module>"
}
