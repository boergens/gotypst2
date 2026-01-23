package visualize


type Tiling struct {
	Field0 TilingInner
}

func (r Tiling) Construct(engine Engine, span Span, size Spanned, spacing Spanned, relative Smart, body Content) (Tiling, error) { panic("unimplemented") }

func (r Tiling) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Tiling) Scope() Scope { panic("unimplemented") }

func (r *Tiling) WithRelative(relative RelativeTo) Tiling { panic("unimplemented") }

func (r Tiling) Frame() Frame { panic("unimplemented") }

func (r Tiling) Size() Size { panic("unimplemented") }

func (r Tiling) Spacing() Size { panic("unimplemented") }

func (r Tiling) Relative() Smart { panic("unimplemented") }

func (r Tiling) UnwrapRelative(onText bool) RelativeTo { panic("unimplemented") }

func (r Tiling) Repr() string { panic("unimplemented") }
