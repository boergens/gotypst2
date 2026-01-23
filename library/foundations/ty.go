package foundations

import "fmt"

type Type struct {
	Field0 Static
}

type NativeType interface {
	Ty() Type
	Data() interface{}
}

type NativeTypeData struct {
	Name        interface{}
	LongName    interface{}
	Title       interface{}
	Docs        interface{}
	Keywords    []interface{}
	Constructor interface{}
	Scope       Scope
}

func (r Type) Of() Type {
	return r
}

func (r Type) ShortName() interface{} {
	d := typeGetData(r)
	if d != nil {
		return d.Name
	}
	return ""
}

func (r Type) LongName() interface{} {
	d := typeGetData(r)
	if d != nil {
		return d.LongName
	}
	return ""
}

func (r Type) Title() interface{} {
	d := typeGetData(r)
	if d != nil {
		return d.Title
	}
	return ""
}

func (r Type) Docs() interface{} {
	d := typeGetData(r)
	if d != nil {
		return d.Docs
	}
	return ""
}

func (r Type) Keywords() []interface{} {
	d := typeGetData(r)
	if d != nil {
		return d.Keywords
	}
	return nil
}

func (r Type) Constructor() (Func, error) {
	d := typeGetData(r)
	if d != nil && d.Constructor != nil {
		if nfd, ok := d.Constructor.(*NativeFuncData); ok && nfd != nil {
			return FuncFrom(nfd), nil
		}
	}
	name := r.LongName()
	return Func{}, fmt.Errorf("type %v does not have a constructor", name)
}

func (r Type) Scope() interface{} {
	d := typeGetData(r)
	if d != nil {
		return &d.Scope
	}
	return &Scope{}
}

func (r Type) Field(field string, sink ImplDeprecationSink) (interface{}, error) {
	d := typeGetData(r)
	if d != nil {
		binding := d.Scope.Get(field)
		if binding != nil {
			return binding.ReadChecked(sink), nil
		}
	}
	name := r.LongName()
	return nil, fmt.Errorf("type %v does not contain field `%s`", name, field)
}

func (r Type) Construct(value Value) Type {
	return value.Ty()
}

func (r Type) Repr() string {
	name := r.ShortName()
	if s, ok := name.(string); ok {
		if s == "auto" || s == "none" {
			return fmt.Sprintf("type(%s)", s)
		}
		return s
	}
	return "type"
}

// typeGetData retrieves the NativeTypeData from a Type's Static wrapper.
func typeGetData(t Type) *NativeTypeData {
	if d, ok := t.Field0.Field0.(*NativeTypeData); ok {
		return d
	}
	return nil
}
