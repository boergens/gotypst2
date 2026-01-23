package content


type Field struct {
	Field0 PhantomData
}

type RequiredField interface{}

type RequiredFieldData struct {
	Name interface{}
	Docs interface{}
	Get interface{}
}

type SynthesizedField interface{}

type SynthesizedFieldData struct {
	Name interface{}
	Docs interface{}
	Get interface{}
}

type ExternalField interface{}

type ExternalFieldData struct {
	Name interface{}
	Docs interface{}
	Default interface{}
}

type SettableField interface{}

type SettableFieldData struct {
	Get interface{}
	GetMut interface{}
	Property SettablePropertyData
}

type SettableProperty interface {
	Default() Type
	DefaultRef() Type
}

type SettablePropertyData struct {
	Name interface{}
	Docs interface{}
	Positional bool
	Default interface{}
	Slot interface{}
	Fold *FoldFn
}

type RefableProperty interface{}

type Settable struct {
	Field0 *Type
}

type FieldAccessError int

const (
	FieldAccessErrorUnknown FieldAccessError = iota
	FieldAccessErrorUnset
)

func (r ExternalFieldData) New(name interface{}, docs interface{}, defaultVal interface{}) ExternalFieldData { panic("unimplemented") }

func (r ExternalFieldData) Vtable() FieldVtable { panic("unimplemented") }

func (r Field) New() Field { panic("unimplemented") }

func (r Field) Index() uint8 { panic("unimplemented") }

func (r Field) Set(value Type) Property { panic("unimplemented") }

func (r FieldAccessError) Message(content Content, field string) string { panic("unimplemented") }

func (r FieldAccessError) MessageNoDefault(content Content, field string) string { panic("unimplemented") }

func (r RequiredFieldData) New(name interface{}, docs interface{}, get interface{}) RequiredFieldData { panic("unimplemented") }

func (r RequiredFieldData) Vtable() FieldVtable { panic("unimplemented") }

func (r RequiredFieldData) VtableVariadic() FieldVtable { panic("unimplemented") }

func (r Settable) New() Settable { panic("unimplemented") }

func (r *Settable) Set(value Type) {}

func (r *Settable) Unset() {}

func (r Settable) AsOption() *Type { panic("unimplemented") }

func (r *Settable) AsOptionMut() *Type { panic("unimplemented") }

func (r Settable) IsSet() bool { panic("unimplemented") }

func (r Settable) Get(styles StyleChain) Type { panic("unimplemented") }

func (r Settable) GetCloned(styles StyleChain) Type { panic("unimplemented") }

func (r Settable) GetRef(styles StyleChain) Type { panic("unimplemented") }

func (r Settable) Resolve(styles StyleChain) interface{} { panic("unimplemented") }

func (r SettableFieldData) New(name interface{}, docs interface{}, positional bool, get interface{}, getMut interface{}, defaultVal interface{}, slot interface{}) SettableFieldData { panic("unimplemented") }

func (r *SettableFieldData) WithFold() SettableFieldData { panic("unimplemented") }

func (r SettableFieldData) Vtable() FieldVtable { panic("unimplemented") }

func (r SettablePropertyData) New(name interface{}, docs interface{}, positional bool, defaultVal interface{}, slot interface{}) SettablePropertyData { panic("unimplemented") }

func (r SettablePropertyData) WithFold() SettablePropertyData { panic("unimplemented") }

func (r SettablePropertyData) Vtable() FieldVtable { panic("unimplemented") }

func (r SynthesizedFieldData) New(name interface{}, docs interface{}, get interface{}) SynthesizedFieldData { panic("unimplemented") }

func (r SynthesizedFieldData) Vtable() FieldVtable { panic("unimplemented") }
