package content

type Element struct {
	Field0 Static
}

type LazyElementStore struct {
	Scope  OnceLock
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

func (r Element) Of() Element {
	return Element{}
}

func (r Element) FromVtable(vtable interface{}) Element {
	if vt, ok := vtable.(*ContentVtable); ok {
		return Element{Field0: Static{V: vt}}
	}
	return Element{}
}

func (r Element) Name() interface{} {
	vt := r.vtable()
	if vt == nil {
		return ""
	}
	return vt.Name
}

func (r Element) Title() interface{} {
	vt := r.vtable()
	if vt == nil {
		return ""
	}
	return vt.Title
}

func (r Element) Docs() interface{} {
	vt := r.vtable()
	if vt == nil {
		return ""
	}
	return vt.Docs
}

func (r Element) Keywords() []interface{} {
	vt := r.vtable()
	if vt == nil {
		return nil
	}
	result := make([]interface{}, len(vt.Keywords))
	for i, k := range vt.Keywords {
		result[i] = k
	}
	return result
}

func (r Element) Construct(engine Engine, args Args) (Content, error) {
	vt := r.vtable()
	if vt == nil || vt.ConstructFn == nil {
		return Content{}, nil
	}
	return vt.ConstructFn(engine, args)
}

func (r Element) Set(engine Engine, args Args) (Styles, error) {
	vt := r.vtable()
	if vt == nil || vt.SetFn == nil {
		return Styles{}, nil
	}
	styles, err := vt.SetFn(engine, args)
	if err != nil {
		return Styles{}, err
	}
	if err := args.Finish(); err != nil {
		return Styles{}, err
	}
	return styles, nil
}

func (r Element) Can() bool {
	return false
}

func (r Element) CanTypeID(typeID TypeId) bool {
	vt := r.vtable()
	if vt == nil || vt.CapabilityFn == nil {
		return false
	}
	return vt.CapabilityFn(typeID)
}

func (r Element) Select() Selector {
	return SelectorElem{Elem: r, Fields: nil}
}

func (r Element) Where(fields []interface{}) Selector {
	return SelectorElem{Elem: r, Fields: fields}
}

func (r Element) Scope() interface{} {
	vt := r.vtable()
	if vt == nil || vt.StoreFn == nil {
		return nil
	}
	store := vt.StoreFn()
	return store.Scope.GetOrInit(func() interface{} {
		if vt.ScopeFn != nil {
			return vt.ScopeFn()
		}
		return Scope{}
	})
}

func (r Element) Params() []ParamInfo {
	vt := r.vtable()
	if vt == nil || vt.StoreFn == nil {
		return nil
	}
	store := vt.StoreFn()
	result := store.Params.GetOrInit(func() interface{} {
		var params []ParamInfo
		for _, field := range vt.Fields {
			if field.Synthesized {
				continue
			}
			params = append(params, ParamInfo{
				Name:       field.Name,
				Docs:       field.Docs,
				Input:      field.InputFn(),
				Default:    field.Default,
				Positional: field.Positional,
				Named:      !field.Positional,
				Variadic:   field.Variadic,
				Required:   field.Required,
				Settable:   field.Settable,
			})
		}
		return params
	})
	if p, ok := result.([]ParamInfo); ok {
		return p
	}
	return nil
}

func (r Element) FieldID(name string) *uint8 {
	if name == "label" {
		id := uint8(255)
		return &id
	}
	vt := r.vtable()
	if vt == nil || vt.FieldIDFn == nil {
		return nil
	}
	return vt.FieldIDFn(name)
}

func (r Element) FieldName(id uint8) interface{} {
	if id == 255 {
		return "label"
	}
	vt := r.vtable()
	if vt == nil || vt.FieldFn == nil {
		return nil
	}
	data := vt.FieldFn(id)
	if data == nil {
		return nil
	}
	return data.Name
}

func (r Element) FieldFromStyles(id uint8, styles StyleChain) (Value, error) {
	vt := r.vtable()
	if vt == nil || vt.FieldFn == nil {
		return nil, FieldAccessErrorUnknown()
	}
	data := vt.FieldFn(id)
	if data == nil || data.GetFromStylesFn == nil {
		return nil, FieldAccessErrorUnknown()
	}
	val := data.GetFromStylesFn(styles)
	if val == nil {
		return nil, FieldAccessErrorUnknown()
	}
	return val, nil
}

func (r Element) LocalName(lang Lang, region *Region) interface{} {
	vt := r.vtable()
	if vt == nil || vt.LocalNameFn == nil {
		return nil
	}
	return vt.LocalNameFn(lang, region)
}

func (r Element) Repr() string {
	vt := r.vtable()
	if vt == nil {
		return ""
	}
	return vt.Name
}

func (r Element) vtable() *ContentVtable {
	if r.Field0.V == nil {
		return nil
	}
	return r.Field0.V
}

func (r LazyElementStore) New() LazyElementStore {
	return LazyElementStore{
		Scope:  NewOnceLock(),
		Params: NewOnceLock(),
	}
}
