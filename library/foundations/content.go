package foundations


type Content struct {
	Field0 RawContent
}

type SequenceElem struct {
	Children []Content
}

type StyledElem struct {
	Child Content
	Styles Styles
}

func (r Content) New(elem interface{}) Content { panic("unimplemented") }

func (r Content) Empty() Content { panic("unimplemented") }

func (r Content) Elem() Element { panic("unimplemented") }

func (r Content) Span() Span { panic("unimplemented") }

func (r *Content) Spanned(span Span) Content { panic("unimplemented") }

func (r Content) Label() *Label { panic("unimplemented") }

func (r *Content) Labelled(label Label) Content { panic("unimplemented") }

func (r *Content) SetLabel(label Label) {}

func (r *Content) Located(loc Location) Content { panic("unimplemented") }

func (r *Content) SetLocation(location Location) {}

func (r Content) IsGuarded(index RecipeIndex) bool { panic("unimplemented") }

func (r *Content) Guarded(index RecipeIndex) Content { panic("unimplemented") }

func (r Content) IsPrepared() bool { panic("unimplemented") }

func (r *Content) MarkPrepared() {}

func (r Content) Get(id uint8, styles *StyleChain) (Value, error) { panic("unimplemented") }

func (r Content) GetByName(name string) (Value, error) { panic("unimplemented") }

func (r Content) Field(id uint8) (Value, error) { panic("unimplemented") }

func (r Content) FieldByName(name string) (Value, error) { panic("unimplemented") }

func (r *Content) Materialize(styles StyleChain) {}

func (r Content) Sequence(iter ImplIntoIterator) Content { panic("unimplemented") }

func (r Content) Is() bool { panic("unimplemented") }

func (r Content) ToPacked() *Packed { panic("unimplemented") }

func (r *Content) ToPackedMut() *Packed { panic("unimplemented") }

func (r Content) IntoPacked() (Packed, error) { panic("unimplemented") }

func (r Content) Unpack() (interface{}, error) { panic("unimplemented") }

func (r Content) Can() bool { panic("unimplemented") }

func (r Content) With() interface{} { panic("unimplemented") }

func (r *Content) WithMut() interface{} { panic("unimplemented") }

func (r Content) IsEmpty() bool { panic("unimplemented") }

func (r Content) SequenceRecursiveForEach(f interface{}) {}

func (r Content) StyledWithRecipe(engine Engine, context Tracked, recipe Recipe) (Content, error) { panic("unimplemented") }

func (r Content) Repeat(count uint) Content { panic("unimplemented") }

func (r Content) Set(field Field, value Type) Content { panic("unimplemented") }

func (r *Content) Styled(style ImplInto) Content { panic("unimplemented") }

func (r *Content) StyledWithMap(styles Styles) Content { panic("unimplemented") }

func (r *Content) StyleInPlace(styles Styles) {}

func (r Content) QueryFirstNaive(selector Selector) *Content { panic("unimplemented") }

func (r Content) PlainText() string { panic("unimplemented") }

func (r Content) Traverse(f interface{}) ControlFlow { panic("unimplemented") }

func (r Content) Strong() Content { panic("unimplemented") }

func (r Content) Emph() Content { panic("unimplemented") }

func (r Content) Underlined() Content { panic("unimplemented") }

func (r Content) Linked(dest Destination, alt *string) Content { panic("unimplemented") }

func (r Content) Aligned(align Alignment) Content { panic("unimplemented") }

func (r Content) Padded(padding Sides) Content { panic("unimplemented") }

func (r Content) Moved(delta Axes) Content { panic("unimplemented") }

func (r Content) Artifact(kind ArtifactKind) Content { panic("unimplemented") }

func (r Content) Func() Element { panic("unimplemented") }

func (r Content) Has(field Str) bool { panic("unimplemented") }

func (r Content) At(field Str, defaultVal *Value) (Value, error) { panic("unimplemented") }

func (r Content) Fields() Dict { panic("unimplemented") }

func (r Content) Location() *Location { panic("unimplemented") }

func (r Content) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Content) Scope() Scope { panic("unimplemented") }

func (r Content) Repr() string { panic("unimplemented") }

func (r Content) Add(rhs Content) Output { panic("unimplemented") }

func (r *Content) AddAssign(rhs Content) {}

func (r Content) Sum(iter interface{}) Content { panic("unimplemented") }

func (r SequenceElem) New(children []Content) SequenceElem { panic("unimplemented") }

func (r SequenceElem) Repr() string { panic("unimplemented") }

func (r StyledElem) New(child Content, styles Styles) StyledElem { panic("unimplemented") }

func (r StyledElem) Repr() string { panic("unimplemented") }
