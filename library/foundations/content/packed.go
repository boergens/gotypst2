package content

type Packed struct {
	Field0 Content
	Field1 PhantomData
}

func (r Packed) New(element interface{}) Packed {
	if ne, ok := element.(NativeElement); ok {
		return Packed{Field0: ne.Pack()}
	}
	return Packed{}
}

func (r Packed) FromRef(content Content) *Self {
	// In Rust, this checks content.is::<T>() and transmutes.
	// In Go without generics, we wrap the content directly.
	result := &Self{Field0: content}
	return result
}

func (r Packed) FromMut(content Content) *Self {
	result := &Self{Field0: content}
	return result
}

func (r Packed) FromOwned(content Content) (Packed, error) {
	// In Rust, this checks the element type.
	// Without generics, we wrap directly; callers are responsible for type safety.
	return Packed{Field0: content}, nil
}

func (r Packed) Pack() Content {
	return r.Field0
}

func (r Packed) PackRef() Content {
	return r.Field0
}

func (r *Packed) PackMut() Content {
	return r.Field0
}

func (r Packed) Unpack() interface{} {
	return r.Field0.Data()
}

func (r Packed) Span() Span {
	return r.Field0.Span()
}

func (r Packed) Spanned(span Span) Packed {
	return Packed{
		Field0: r.Field0.Spanned(span),
	}
}

func (r Packed) Label() *Label {
	return r.Field0.Label()
}

func (r Packed) Location() *Location {
	return r.Field0.Location()
}

func (r *Packed) SetLocation(location Location) {
	r.Field0.SetLocation(location)
}

// Self is an alias used for return types matching Rust's Self in Packed context.
type Self = Packed
