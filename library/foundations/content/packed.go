package content


type Packed struct {
	Field0 Content
	Field1 PhantomData
}

func (r Packed) New(element interface{}) Packed { panic("unimplemented") }

func (r Packed) FromRef(content Content) *Self { panic("unimplemented") }

func (r Packed) FromMut(content Content) *Self { panic("unimplemented") }

func (r Packed) FromOwned(content Content) (Packed, error) { panic("unimplemented") }

func (r Packed) Pack() Content { panic("unimplemented") }

func (r Packed) PackRef() Content { panic("unimplemented") }

func (r *Packed) PackMut() Content { panic("unimplemented") }

func (r Packed) Unpack() interface{} { panic("unimplemented") }

func (r Packed) Span() Span { panic("unimplemented") }

func (r Packed) Spanned(span Span) Packed { panic("unimplemented") }

func (r Packed) Label() *Label { panic("unimplemented") }

func (r Packed) Location() *Location { panic("unimplemented") }

func (r *Packed) SetLocation(location Location) {}
