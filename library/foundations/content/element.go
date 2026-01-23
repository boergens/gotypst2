package content


type Element struct {
	Field0 Static
}

type LazyElementStore struct {
	Scope OnceLock
	Params OnceLock
}

type NativeElement interface {
	Pack() Content
}

type Construct interface {
	Construct(engine Engine, args Args) (Content, error)
}

type Set interface {
	Set(engine Engine, args Args) (Styles, error)
}

type Synthesize interface {
	Synthesize(engine Engine, styles StyleChain) error
}

type ShowSet interface {
	ShowSet(styles StyleChain) Styles
}

type PlainText interface {
	PlainText(text string)
}

func (r Element) Of() Element { panic("unimplemented") }

func (r Element) FromVtable(vtable interface{}) Element { panic("unimplemented") }

func (r Element) Name() interface{} { panic("unimplemented") }

func (r Element) Title() interface{} { panic("unimplemented") }

func (r Element) Docs() interface{} { panic("unimplemented") }

func (r Element) Keywords() []interface{} { panic("unimplemented") }

func (r Element) Construct(engine Engine, args Args) (Content, error) { panic("unimplemented") }

func (r Element) Set(engine Engine, args Args) (Styles, error) { panic("unimplemented") }

func (r Element) Can() bool { panic("unimplemented") }

func (r Element) CanTypeID(typeID TypeId) bool { panic("unimplemented") }

func (r Element) Select() Selector { panic("unimplemented") }

func (r Element) Where(fields []interface{}) Selector { panic("unimplemented") }

func (r Element) Scope() interface{} { panic("unimplemented") }

func (r Element) Params() []ParamInfo { panic("unimplemented") }

func (r Element) FieldID(name string) *uint8 { panic("unimplemented") }

func (r Element) FieldName(id uint8) interface{} { panic("unimplemented") }

func (r Element) FieldFromStyles(id uint8, styles StyleChain) (Value, error) { panic("unimplemented") }

func (r Element) LocalName(lang Lang, region *Region) interface{} { panic("unimplemented") }

func (r Element) Repr() string { panic("unimplemented") }

func (r LazyElementStore) New() LazyElementStore { panic("unimplemented") }
