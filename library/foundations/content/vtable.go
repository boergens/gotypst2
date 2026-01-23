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
	Name           interface{}
	Docs           interface{}
	Positional     bool
	Variadic       bool
	Required       bool
	Settable       bool
	Synthesized    bool
	Input          interface{}
	Default        interface{}
	Has            interface{}
	Get            interface{}
	GetWithStyles  interface{}
	GetFromStyles  interface{}
	Materialize    interface{}
	Eq             interface{}
}

type ContentHandle struct{}

type FieldHandle struct{}

func (r ContentHandle) Debug(f Formatter) Result {
	return Result{}
}

func (r ContentHandle) Repr() *string {
	return nil
}

func (r ContentHandle) Clone() RawContent {
	return RawContent{}
}

func (r ContentHandle) Hash() uint64 {
	return 0
}

func (r *ContentHandle) Drop() {
}

func (r ContentHandle) Eq() *bool {
	return nil
}

func (r ContentVtable) New(name interface{}, title interface{}, docs interface{}, fields []FieldVtable, fieldID interface{}, capability interface{}, store interface{}) ContentVtable {
	return ContentVtable{
		Name:       name,
		Title:      title,
		Docs:       docs,
		Keywords:   nil,
		Fields:     fields,
		FieldID:    fieldID,
		Construct:  nil,
		Set:        nil,
		LocalName:  nil,
		Scope:      nil,
		Capability: capability,
		Drop:       nil,
		Clone:      nil,
		Hash:       nil,
		Eq:         nil,
		Repr:       nil,
		Store:      store,
	}
}

func (r ContentVtable) Field(id uint8) interface{} {
	idx := int(id)
	if idx < len(r.Fields) {
		return &r.Fields[idx]
	}
	return nil
}

func (r *ContentVtable) WithKeywords(keywords []interface{}) ContentVtable {
	result := *r
	result.Keywords = keywords
	return result
}

func (r *ContentVtable) WithRepr() ContentVtable {
	result := *r
	result.Repr = true
	return result
}

func (r *ContentVtable) WithPartialEq() ContentVtable {
	result := *r
	result.Eq = true
	return result
}

func (r *ContentVtable) WithLocalName() ContentVtable {
	result := *r
	result.LocalName = true
	return result
}

func (r *ContentVtable) WithScope() ContentVtable {
	result := *r
	result.Scope = true
	return result
}

func (r ContentVtable) Erase() ContentVtable {
	return r
}

func (r FieldHandle) Has() bool {
	return false
}

func (r FieldHandle) Get() *Value {
	return nil
}

func (r FieldHandle) GetWithStyles(styles StyleChain) *Value {
	return nil
}

func (r *FieldHandle) Materialize(styles StyleChain) {
}

func (r FieldHandle) Eq() bool {
	return true
}
