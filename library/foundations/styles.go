package foundations


type Styles struct {
	Field0 []Style
}

type Style interface { isStyle() }

type StyleProperty struct { V Property }
type StyleRecipe struct { V Recipe }
type StyleRevocation struct { V RecipeIndex }

func (StyleProperty) isStyle() {}
func (StyleRecipe) isStyle() {}
func (StyleRevocation) isStyle() {}

type Property struct {
	Elem Element
	ID uint8
	Value Block
	Span Span
	Liftable bool
	Outside bool
}

type Recipe struct {
	SelectorField *Selector
	TransformField Transformation
	SpanField Span
	Outside bool
}

type RecipeIndex struct {
	Field0 uint
}

type Transformation interface { isTransformation() }

type TransformationContent struct { V Content }
type TransformationFunc struct { V Func }
type TransformationStyle struct { V Styles }

func (TransformationContent) isTransformation() {}
func (TransformationFunc) isTransformation() {}
func (TransformationStyle) isTransformation() {}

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
	Fold(outer Self) Self
}

type FoldFn int

type AlternativeFold interface {
	FoldOr(outer Self) Self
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

func (r LazyHash) Chain(outer interface{}) StyleChain { panic("unimplemented") }

func (r LazyHashN) Chain(outer interface{}) StyleChain { panic("unimplemented") }

func (r LazyHashStyle) Chain(outer interface{}) StyleChain { panic("unimplemented") }

func (r NativeRuleMap) New() NativeRuleMap { panic("unimplemented") }

func (r *NativeRuleMap) Register(target Target, f ShowFn) {}

func (r NativeRuleMap) Get(target Target, content Content) *NativeShowRule { panic("unimplemented") }

func (r Option) FoldOr(outer Option) Option { panic("unimplemented") }

func (r Property) New(p0 Field, value Type) Property { panic("unimplemented") }

func (r Property) Is(elem Element, id uint8) bool { panic("unimplemented") }

func (r Property) IsOf(elem Element) bool { panic("unimplemented") }

func (r Property) Wrap() Style { panic("unimplemented") }

func (r Recipe) New(selector *Selector, transform Transformation, span Span) Recipe { panic("unimplemented") }

func (r Recipe) Selector() *Selector { panic("unimplemented") }

func (r Recipe) Transform() Transformation { panic("unimplemented") }

func (r Recipe) Span() Span { panic("unimplemented") }

func (r Recipe) Apply(engine Engine, context Tracked, content Content) (Content, error) { panic("unimplemented") }

func (r StyleChain) New(root interface{}) StyleChain { panic("unimplemented") }

func (r StyleChain) Get(field Field) Type { panic("unimplemented") }

func (r StyleChain) GetCloned(p0 Field) Type { panic("unimplemented") }

func (r StyleChain) GetRef(p0 Field) Type { panic("unimplemented") }

func (r StyleChain) Resolve(field Field) interface{} { panic("unimplemented") }

func (r StyleChain) Chain(local interface{}) StyleChain { panic("unimplemented") }

func (r StyleChain) Entries() Entries { panic("unimplemented") }

func (r StyleChain) Recipes() ImplIterator { panic("unimplemented") }

func (r StyleChain) Links() Links { panic("unimplemented") }

func (r StyleChain) ToMap() Styles { panic("unimplemented") }

func (r StyleChain) Suffix(len uint) Styles { panic("unimplemented") }

func (r *StyleChain) Pop() {}

func (r StyleChain) Trunk(iter ImplIntoIterator) *StyleChain { panic("unimplemented") }

func (r StyleChain) TrunkFromPairs(iter []interface{}) *StyleChain { panic("unimplemented") }

func (r Styles) New() Styles { panic("unimplemented") }

func (r Styles) IsEmpty() bool { panic("unimplemented") }

func (r Styles) Iter() ImplIterator { panic("unimplemented") }

func (r Styles) AsSlice() []Style { panic("unimplemented") }

func (r *Styles) Set(field Field, value Type) {}

func (r *Styles) Push(style ImplInto) {}

func (r *Styles) Unset() {}

func (r *Styles) Apply(outer Styles) {}

func (r *Styles) ApplyOne(outer Style) {}

func (r *Styles) Spanned(span Span) Styles { panic("unimplemented") }

func (r *Styles) Outside() Styles { panic("unimplemented") }

func (r *Styles) Liftable() Styles { panic("unimplemented") }

func (r Styles) Has(p0 Field) bool { panic("unimplemented") }

func (r Styles) Root(children []interface{}, initial StyleChain) Styles { panic("unimplemented") }

func (r Styles) Repr() string { panic("unimplemented") }

func (r Styles) Chain(outer interface{}) StyleChain { panic("unimplemented") }

func (r T) DynHash(state DynHasher) {}

func (r T) DynClone() Block { panic("unimplemented") }
