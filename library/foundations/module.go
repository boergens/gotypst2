package foundations


type Module struct {
	NameField *string
	Inner ModuleInner
}

func (r Module) New(name ImplInto, scope Scope) Module { panic("unimplemented") }

func (r Module) Anonymous(scope Scope) Module { panic("unimplemented") }

func (r *Module) WithName(name ImplInto) Module { panic("unimplemented") }

func (r *Module) WithScope(scope Scope) Module { panic("unimplemented") }

func (r *Module) WithContent(content Content) Module { panic("unimplemented") }

func (r *Module) WithFileID(fileID FileId) Module { panic("unimplemented") }

func (r Module) Name() *string { panic("unimplemented") }

func (r Module) Scope() Scope { panic("unimplemented") }

func (r Module) FileID() *FileId { panic("unimplemented") }

func (r *Module) ScopeMut() Scope { panic("unimplemented") }

func (r Module) Field(field string, sink ImplDeprecationSink) (Value, error) { panic("unimplemented") }

func (r Module) Content() Content { panic("unimplemented") }

func (r Module) Repr() string { panic("unimplemented") }
