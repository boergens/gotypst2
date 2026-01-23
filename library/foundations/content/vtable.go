package content

type ContentVtable struct {
	Name       interface{}
	Title      interface{}
	Docs       interface{}
	Keywords   []interface{}
	Fields     []FieldVtable
	FieldID    interface{}
	Construct  interface{}
	Set        interface{}
	LocalName  interface{}
	Scope      interface{}
	Capability interface{}
	Drop       interface{}
	Clone      interface{}
	Hash       interface{}
	Debug      Result
	Eq         interface{}
	Repr       interface{}
	Store      interface{}
}

type FieldVtable struct {
	Name          interface{}
	Docs          interface{}
	Positional    bool
	Variadic      bool
	Required      bool
	Settable      bool
	Synthesized   bool
	Input         interface{}
	Default       interface{}
	Has           interface{}
	Get           interface{}
	GetWithStyles interface{}
	GetFromStyles interface{}
	Materialize   interface{}
	Eq            interface{}
}

type ContentHandle struct{}

type FieldHandle struct{}

func (r ContentHandle) Debug(f Formatter) Result { panic("unimplemented") }

func (r ContentHandle) Repr() *string { panic("unimplemented") }

func (r ContentHandle) Clone() RawContent { panic("unimplemented") }

func (r ContentHandle) Hash() uint64 { panic("unimplemented") }

func (r ContentHandle) Drop() {}

func (r ContentHandle) Eq() *bool { panic("unimplemented") }

func (r ContentVtable) New(name interface{}, title interface{}, docs interface{}, fields []FieldVtable, fieldID interface{}, capability interface{}, store interface{}) ContentVtable {
	panic("unimplemented")
}

func (r ContentVtable) Field(id uint8) interface{} { panic("unimplemented") }

func (r ContentVtable) WithKeywords(keywords []interface{}) ContentVtable { panic("unimplemented") }

func (r ContentVtable) WithRepr() ContentVtable { panic("unimplemented") }

func (r ContentVtable) WithPartialEq() ContentVtable { panic("unimplemented") }

func (r ContentVtable) WithLocalName() ContentVtable { panic("unimplemented") }

func (r ContentVtable) WithScope() ContentVtable { panic("unimplemented") }

func (r ContentVtable) Erase() ContentVtable { panic("unimplemented") }

func (r FieldHandle) Has() bool { panic("unimplemented") }

func (r FieldHandle) Get() *Value { panic("unimplemented") }

func (r FieldHandle) GetWithStyles(styles StyleChain) *Value { panic("unimplemented") }

func (r FieldHandle) Materialize(styles StyleChain) {}

func (r FieldHandle) Eq() bool { panic("unimplemented") }
