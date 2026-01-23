package content

import "fmt"

type Field struct {
	Field0 PhantomData
}

type RequiredField interface{}

type RequiredFieldData struct {
	Name interface{}
	Docs interface{}
	Get  interface{}
}

type SynthesizedField interface{}

type SynthesizedFieldData struct {
	Name interface{}
	Docs interface{}
	Get  interface{}
}

type ExternalField interface{}

type ExternalFieldData struct {
	Name    interface{}
	Docs    interface{}
	Default interface{}
}

type SettableField interface{}

type SettableFieldData struct {
	Get      interface{}
	GetMut   interface{}
	Property SettablePropertyData
}

type SettableProperty interface {
	Default() Type
	DefaultRef() Type
}

type SettablePropertyData struct {
	Name       interface{}
	Docs       interface{}
	Positional bool
	Default    interface{}
	Slot       interface{}
	Fold       *FoldFn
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

func (r ExternalFieldData) New(name interface{}, docs interface{}, defaultVal interface{}) ExternalFieldData {
	return ExternalFieldData{
		Name:    name,
		Docs:    docs,
		Default: defaultVal,
	}
}

func (r ExternalFieldData) Vtable() FieldVtable {
	return FieldVtable{
		Name:        r.Name,
		Docs:        r.Docs,
		Positional:  false,
		Required:    false,
		Variadic:    false,
		Settable:    false,
		Synthesized: false,
		Default:     r.Default,
	}
}

func (r Field) New() Field {
	return Field{}
}

func (r Field) Index() uint8 {
	return 0
}

func (r Field) Set(value Type) Property {
	return NewProperty(r, value)
}

func (r FieldAccessError) Message(content Content, field string) string {
	elemName := content.Elem().Name()
	switch r {
	case FieldAccessErrorUnknown:
		return fmt.Sprintf("%s does not have field \"%s\"", elemName, field)
	case FieldAccessErrorUnset:
		return fmt.Sprintf("field \"%s\" in %s is not known at this point", field, elemName)
	default:
		return ""
	}
}

func (r FieldAccessError) MessageNoDefault(content Content, field string) string {
	msg := r.Message(content, field)
	return msg + " and no default was specified"
}

func (r RequiredFieldData) New(name interface{}, docs interface{}, get interface{}) RequiredFieldData {
	return RequiredFieldData{
		Name: name,
		Docs: docs,
		Get:  get,
	}
}

func (r RequiredFieldData) Vtable() FieldVtable {
	return FieldVtable{
		Name:        r.Name,
		Docs:        r.Docs,
		Positional:  true,
		Required:    true,
		Variadic:    false,
		Settable:    false,
		Synthesized: false,
	}
}

func (r RequiredFieldData) VtableVariadic() FieldVtable {
	return FieldVtable{
		Name:        r.Name,
		Docs:        r.Docs,
		Positional:  true,
		Required:    true,
		Variadic:    true,
		Settable:    false,
		Synthesized: false,
	}
}

func (r Settable) New() Settable {
	return Settable{Field0: nil}
}

func (r *Settable) Set(value Type) {
	r.Field0 = &value
}

func (r *Settable) Unset() {
	r.Field0 = nil
}

func (r Settable) AsOption() *Type {
	return r.Field0
}

func (r *Settable) AsOptionMut() *Type {
	return r.Field0
}

func (r Settable) IsSet() bool {
	return r.Field0 != nil
}

func (r Settable) Get(styles StyleChain) Type {
	return r.GetCloned(styles)
}

func (r Settable) GetCloned(styles StyleChain) Type {
	if r.Field0 != nil {
		return *r.Field0
	}
	return styles.GetClonedDefault()
}

func (r Settable) GetRef(styles StyleChain) Type {
	if r.Field0 != nil {
		return *r.Field0
	}
	return styles.GetRefDefault()
}

func (r Settable) Resolve(styles StyleChain) interface{} {
	val := r.GetCloned(styles)
	return val
}

func (r SettableFieldData) New(name interface{}, docs interface{}, positional bool, get interface{}, getMut interface{}, defaultVal interface{}, slot interface{}) SettableFieldData {
	return SettableFieldData{
		Get:    get,
		GetMut: getMut,
		Property: SettablePropertyData{
			Name:       name,
			Docs:       docs,
			Positional: positional,
			Default:    defaultVal,
			Slot:       slot,
			Fold:       nil,
		},
	}
}

func (r *SettableFieldData) WithFold() SettableFieldData {
	result := *r
	result.Property.Fold = &FoldFn{}
	return result
}

func (r SettableFieldData) Vtable() FieldVtable {
	return FieldVtable{
		Name:        r.Property.Name,
		Docs:        r.Property.Docs,
		Positional:  r.Property.Positional,
		Required:    false,
		Variadic:    false,
		Settable:    true,
		Synthesized: false,
		Default:     r.Property.Default,
	}
}

func (r SettablePropertyData) New(name interface{}, docs interface{}, positional bool, defaultVal interface{}, slot interface{}) SettablePropertyData {
	return SettablePropertyData{
		Name:       name,
		Docs:       docs,
		Positional: positional,
		Default:    defaultVal,
		Slot:       slot,
		Fold:       nil,
	}
}

func (r SettablePropertyData) WithFold() SettablePropertyData {
	result := r
	result.Fold = &FoldFn{}
	return result
}

func (r SettablePropertyData) Vtable() FieldVtable {
	return FieldVtable{
		Name:        r.Name,
		Docs:        r.Docs,
		Positional:  r.Positional,
		Required:    false,
		Variadic:    false,
		Settable:    true,
		Synthesized: false,
		Default:     r.Default,
	}
}

func (r SynthesizedFieldData) New(name interface{}, docs interface{}, get interface{}) SynthesizedFieldData {
	return SynthesizedFieldData{
		Name: name,
		Docs: docs,
		Get:  get,
	}
}

func (r SynthesizedFieldData) Vtable() FieldVtable {
	return FieldVtable{
		Name:        r.Name,
		Docs:        r.Docs,
		Positional:  false,
		Required:    false,
		Variadic:    false,
		Settable:    false,
		Synthesized: true,
	}
}
