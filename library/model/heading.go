package model

type HeadingElem struct {
	Level         Settable
	Depth         Settable
	Offset        Settable
	Numbering     Settable
	Supplement    Settable
	Outlined      Settable
	Bookmarked    Settable
	HangingIndent Settable
	Body          Content
	Numbers       *string
}

type PackedHeading struct{}

func (r HeadingElem) New(body Content) HeadingElem { panic("unimplemented") }

func (r HeadingElem) WithLevel(level Smart) HeadingElem { panic("unimplemented") }

func (r HeadingElem) WithDepth(depth NonZeroUsize) HeadingElem { panic("unimplemented") }

func (r HeadingElem) WithOffset(offset uint) HeadingElem { panic("unimplemented") }

func (r HeadingElem) WithNumbering(numbering *Numbering) HeadingElem { panic("unimplemented") }

func (r HeadingElem) WithSupplement(supplement Smart) HeadingElem { panic("unimplemented") }

func (r HeadingElem) WithOutlined(outlined bool) HeadingElem { panic("unimplemented") }

func (r HeadingElem) WithBookmarked(bookmarked Smart) HeadingElem { panic("unimplemented") }

func (r HeadingElem) WithHangingIndent(hangingIndent Smart) HeadingElem { panic("unimplemented") }

func (r HeadingElem) WithNumbers(numbers string) HeadingElem { panic("unimplemented") }

func (r HeadingElem) ResolveLevel(styles StyleChain) NonZeroUsize { panic("unimplemented") }

func (r PackedHeading) Synthesize(engine Engine, styles StyleChain) SourceResult {
	panic("unimplemented")
}

func (r PackedHeading) ShowSet(styles StyleChain) Styles { panic("unimplemented") }

func (r PackedHeading) Update() *CounterUpdate { panic("unimplemented") }

func (r PackedHeading) Supplement() Content { panic("unimplemented") }

func (r PackedHeading) Counter() Counter { panic("unimplemented") }

func (r PackedHeading) Numbering() *Numbering { panic("unimplemented") }

func (r PackedHeading) Outlined() bool { panic("unimplemented") }

func (r PackedHeading) Level() NonZeroUsize { panic("unimplemented") }

func (r PackedHeading) Prefix(numbers Content) Content { panic("unimplemented") }

func (r PackedHeading) Body() Content { panic("unimplemented") }
