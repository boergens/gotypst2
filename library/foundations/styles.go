package foundations

type Styles struct {
	Field0 []Style
}

type Style interface{ isStyle() }

type StyleProperty struct{ V Property }
type StyleRecipe struct{ V Recipe }
type StyleRevocation struct{ V RecipeIndex }

func (StyleProperty) isStyle()   {}
func (StyleRecipe) isStyle()     {}
func (StyleRevocation) isStyle() {}

type Property struct {
	Elem     Element
	ID       uint8
	Value    Block
	Span     Span
	Liftable bool
	Outside  bool
}

type Recipe struct {
	SelectorField  *Selector
	TransformField Transformation
	SpanField      Span
	Outside        bool
}

type RecipeIndex struct {
	Field0 uint
}

type Transformation interface{ isTransformation() }

type TransformationContent struct{ V Content }
type TransformationFunc struct{ V Func }
type TransformationStyle struct{ V Styles }

func (TransformationContent) isTransformation() {}
func (TransformationFunc) isTransformation()    {}
func (TransformationStyle) isTransformation()   {}

type StyleChain struct {
	Head []Style
	Tail interface{}
}

type Chainable interface {
	Chain(outer interface{}) StyleChain
}

type Entries struct {
	Inner Iter
	Links Links
}

type Links struct {
	Field0 *StyleChain
}

type Resolve interface {
	Resolve(styles StyleChain) Output
}

type Fold interface {
	Fold(outer interface{}) interface{}
}

type FoldFn int

type AlternativeFold interface {
	FoldOr(outer interface{}) interface{}
}

type Depth struct {
	Field0 uint
}

type NativeRuleMap struct {
	Rules FxHashMap
}

type ShowFn int

type LazyHash struct{}

type LazyHashN struct{}

type LazyHashStyle struct{}

type Option struct{}

func (r LazyHash) Chain(outer interface{}) StyleChain {
	if sc, ok := outer.(*StyleChain); ok && sc != nil {
		return StyleChain{Head: nil, Tail: sc}
	}
	return StyleChain{}
}

func (r LazyHashN) Chain(outer interface{}) StyleChain {
	if sc, ok := outer.(*StyleChain); ok && sc != nil {
		return StyleChain{Head: nil, Tail: sc}
	}
	return StyleChain{}
}

func (r LazyHashStyle) Chain(outer interface{}) StyleChain {
	if sc, ok := outer.(*StyleChain); ok && sc != nil {
		return StyleChain{Head: nil, Tail: sc}
	}
	return StyleChain{}
}

func (r NativeRuleMap) New() NativeRuleMap {
	return NativeRuleMap{Rules: FxHashMap{}}
}

func (r *NativeRuleMap) Register(target Target, f ShowFn) {}

func (r NativeRuleMap) Get(target Target, content Content) *NativeShowRule {
	return nil
}

func (r Option) FoldOr(outer Option) Option {
	return r
}

func (r Property) New(p0 Field, value Type) Property {
	return Property{
		Elem:     p0.Elem(),
		ID:       p0.Index(),
		Value:    Block{},
		Span:     Span{},
		Liftable: false,
		Outside:  false,
	}
}

func (r Property) Is(elem Element, id uint8) bool {
	return r.Elem == elem && r.ID == id
}

func (r Property) IsOf(elem Element) bool {
	return r.Elem == elem
}

func (r Property) Wrap() Style {
	return StyleProperty{V: r}
}

func (r Recipe) New(selector *Selector, transform Transformation, span Span) Recipe {
	return Recipe{
		SelectorField:  selector,
		TransformField: transform,
		SpanField:      span,
		Outside:        false,
	}
}

func (r Recipe) Selector() *Selector {
	return r.SelectorField
}

func (r Recipe) Transform() Transformation {
	return r.TransformField
}

func (r Recipe) Span() Span {
	return r.SpanField
}

func (r Recipe) Apply(engine Engine, context Tracked, content Content) (Content, error) {
	var result Content
	switch t := r.TransformField.(type) {
	case TransformationContent:
		result = t.V
	case TransformationFunc:
		res, err := t.V.Call(engine, context, []Value{ValueContent{V: content}})
		if err != nil {
			return Content{}, err
		}
		result = ValueToContent(res)
	case TransformationStyle:
		result = content.StyledWithMap(t.V)
	default:
		result = content
	}
	if result.Span().IsDetached() {
		result = result.Spanned(r.SpanField)
	}
	return result, nil
}

func (r StyleChain) New(root interface{}) StyleChain {
	if s, ok := root.(*Styles); ok && s != nil {
		return StyleChain{Head: s.Field0, Tail: nil}
	}
	return StyleChain{}
}

func (r StyleChain) Get(field Field) Type {
	return Type{}
}

func (r StyleChain) GetCloned(p0 Field) Type {
	return Type{}
}

func (r StyleChain) GetRef(p0 Field) Type {
	return Type{}
}

func (r StyleChain) Resolve(field Field) interface{} {
	return nil
}

func (r StyleChain) Chain(local interface{}) StyleChain {
	if c, ok := local.(Chainable); ok {
		return c.Chain(&r)
	}
	return r
}

func (r StyleChain) Entries() Entries {
	return Entries{Links: r.Links()}
}

func (r StyleChain) Recipes() ImplIterator {
	return ImplIterator{}
}

func (r StyleChain) Links() Links {
	return Links{Field0: &r}
}

func (r StyleChain) ToMap() Styles {
	var styles []Style
	for _, s := range r.Head {
		styles = append(styles, s)
	}
	// Reverse the order
	for i, j := 0, len(styles)-1; i < j; i, j = i+1, j-1 {
		styles[i], styles[j] = styles[j], styles[i]
	}
	return Styles{Field0: styles}
}

func (r StyleChain) Suffix(length uint) Styles {
	return Styles{}
}

func (r *StyleChain) Pop() {
	if r.Tail != nil {
		if sc, ok := r.Tail.(*StyleChain); ok && sc != nil {
			*r = *sc
			return
		}
	}
	*r = StyleChain{}
}

func (r StyleChain) Trunk(iter ImplIntoIterator) *StyleChain {
	return nil
}

func (r StyleChain) TrunkFromPairs(iter []interface{}) *StyleChain {
	return nil
}

func (r Styles) New() Styles {
	return Styles{Field0: nil}
}

func (r Styles) IsEmpty() bool {
	return len(r.Field0) == 0
}

func (r Styles) Iter() ImplIterator {
	return ImplIterator{}
}

func (r Styles) AsSlice() []Style {
	return r.Field0
}

func (r *Styles) Set(field Field, value Type) {
	prop := Property{
		Elem: field.Elem(),
		ID:   field.Index(),
	}
	r.Field0 = append(r.Field0, StyleProperty{V: prop})
}

func (r *Styles) Push(style ImplInto) {}

func (r *Styles) Unset() {
	if len(r.Field0) > 0 {
		r.Field0 = r.Field0[:len(r.Field0)-1]
	}
}

func (r *Styles) Apply(outer Styles) {
	combined := make([]Style, 0, len(outer.Field0)+len(r.Field0))
	combined = append(combined, outer.Field0...)
	combined = append(combined, r.Field0...)
	r.Field0 = combined
}

func (r *Styles) ApplyOne(outer Style) {
	r.Field0 = append([]Style{outer}, r.Field0...)
}

func (r *Styles) Spanned(span Span) Styles {
	result := Styles{Field0: make([]Style, len(r.Field0))}
	copy(result.Field0, r.Field0)
	for i, s := range result.Field0 {
		if prop, ok := s.(StyleProperty); ok {
			prop.V.Span = span
			result.Field0[i] = prop
		}
	}
	return result
}

func (r *Styles) Outside() Styles {
	result := Styles{Field0: make([]Style, len(r.Field0))}
	copy(result.Field0, r.Field0)
	for i, s := range result.Field0 {
		switch v := s.(type) {
		case StyleProperty:
			v.V.Outside = true
			result.Field0[i] = v
		case StyleRecipe:
			v.V.Outside = true
			result.Field0[i] = v
		}
	}
	return result
}

func (r *Styles) Liftable() Styles {
	result := Styles{Field0: make([]Style, len(r.Field0))}
	copy(result.Field0, r.Field0)
	for i, s := range result.Field0 {
		if prop, ok := s.(StyleProperty); ok {
			prop.V.Liftable = true
			result.Field0[i] = prop
		}
	}
	return result
}

func (r Styles) Has(p0 Field) bool {
	elem := p0.Elem()
	id := p0.Index()
	for _, s := range r.Field0 {
		if prop, ok := s.(StyleProperty); ok {
			if prop.V.IsOf(elem) && prop.V.ID == id {
				return true
			}
		}
	}
	return false
}

func (r Styles) Root(children []interface{}, initial StyleChain) Styles {
	return Styles{}
}

func (r Styles) Repr() string {
	return "styles(..)"
}

func (r Styles) Chain(outer interface{}) StyleChain {
	if len(r.Field0) == 0 {
		if sc, ok := outer.(*StyleChain); ok && sc != nil {
			return *sc
		}
		return StyleChain{}
	}
	if sc, ok := outer.(*StyleChain); ok && sc != nil {
		return StyleChain{Head: r.Field0, Tail: sc}
	}
	return StyleChain{Head: r.Field0}
}

func (r T) DynHash(state DynHasher) {}

func (r T) DynClone() Block { return Block{} }
