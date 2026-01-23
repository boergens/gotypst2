package content

import "fmt"

type Field struct {
	Field0 PhantomData
	index  uint8
}

type RequiredField interface{}

type RequiredFieldData struct {
	Name string
	Docs string
	Get  interface{}
}

type SynthesizedField interface{}

type SynthesizedFieldData struct {
	Name string
	Docs string
	Get  interface{}
}

type ExternalField interface{}

type ExternalFieldData struct {
	Name    string
	Docs    string
	Default interface{}
}

type SettableField interface{}

type SettableFieldData struct {
	Get      interface{}
	GetMut   interface{}
	Property SettablePropertyData
}

type SettableProperty interface{}

type SettablePropertyData struct {
	Name       string
	Docs       string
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
	fieldAccessErrorUnknown FieldAccessError = iota
	fieldAccessErrorUnset
)

func (r ExternalFieldData) New(name string, docs string, defaultVal interface{}) ExternalFieldData {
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
		Has:         func(interface{}) bool { return false },
		Get:         func(interface{}) interface{} { return nil },
		GetWithStyles: func(interface{}, StyleChain) interface{} { return nil },
		GetFromStyles: func(StyleChain) interface{} { return nil },
		Materialize:   func(interface{}, StyleChain) {},
		Eq:            func(interface{}, interface{}) bool { return true },
	}
}

func (r Field) New() Field {
	return Field{}
}

func (r Field) Index() uint8 {
	return r.index
}

func (r Field) Set(value Type) Property {
	panic("unimplemented")
}

func (r FieldAccessError) Message(content Content, field string) string {
	fieldRepr := fmt.Sprintf("\"%s\"", field)
	switch r {
	case fieldAccessErrorUnknown:
		return fmt.Sprintf("%s does not have field %s", content.Elem().Name(), fieldRepr)
	case fieldAccessErrorUnset:
		return fmt.Sprintf("field %s in %s is not known at this point", fieldRepr, content.Elem().Name())
	default:
		return fmt.Sprintf("unknown field access error for field %s", fieldRepr)
	}
}

func (r FieldAccessError) MessageNoDefault(content Content, field string) string {
	msg := r.Message(content, field)
	return msg + " and no default was specified"
}

func (r RequiredFieldData) New(name string, docs string, get interface{}) RequiredFieldData {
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
		Has:         func(interface{}) bool { return true },
		Materialize: func(interface{}, StyleChain) {},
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
		Has:         func(interface{}) bool { return true },
		Materialize: func(interface{}, StyleChain) {},
	}
}

func (r Settable) New() Settable {
	return Settable{}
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

func (r Settable) AsOptionMut() *Type {
	return r.Field0
}

func (r Settable) IsSet() bool {
	return r.Field0 != nil
}

func (r Settable) Get(styles StyleChain) Type {
	return r.GetCloned(styles)
}

func (r Settable) GetCloned(styles StyleChain) Type {
	// Depends on fold logic and StyleChain.GetCloned which are not yet available.
	panic("unimplemented")
}

func (r Settable) GetRef(styles StyleChain) Type {
	// Depends on StyleChain.GetRef which is not yet available.
	panic("unimplemented")
}

func (r Settable) Resolve(styles StyleChain) interface{} {
	// Depends on Resolve trait which is not yet available.
	panic("unimplemented")
}

func (r SettableFieldData) New(name string, docs string, positional bool, get interface{}, getMut interface{}, defaultVal interface{}, slot interface{}) SettableFieldData {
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

func (r SettableFieldData) WithFold() SettableFieldData {
	// Fold function would be set from the element's Fold trait implementation.
	// Without generics, we can't determine the fold function here.
	return r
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
	}
}

func (r SettablePropertyData) New(name string, docs string, positional bool, defaultVal interface{}, slot interface{}) SettablePropertyData {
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
	// Fold function would be set from the element's Fold trait implementation.
	return r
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
		Has:         func(interface{}) bool { return false },
		Get:         func(interface{}) interface{} { return nil },
		Materialize: func(interface{}, StyleChain) {},
		Eq:          func(interface{}, interface{}) bool { return true },
	}
}

func (r SynthesizedFieldData) New(name string, docs string, get interface{}) SynthesizedFieldData {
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
		Materialize: func(interface{}, StyleChain) {},
		Eq:          func(interface{}, interface{}) bool { return true },
	}
}
