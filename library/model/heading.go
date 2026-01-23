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

type PackedHeading struct {
	elem HeadingElem
}

func (r HeadingElem) New(body Content) HeadingElem {
	return HeadingElem{Body: body}
}

func (r *HeadingElem) WithLevel(level Smart) HeadingElem {
	r.Level.Set(level)
	return *r
}

func (r *HeadingElem) WithDepth(depth NonZeroUsize) HeadingElem {
	r.Depth.Set(depth)
	return *r
}

func (r *HeadingElem) WithOffset(offset uint) HeadingElem {
	r.Offset.Set(offset)
	return *r
}

func (r *HeadingElem) WithNumbering(numbering *Numbering) HeadingElem {
	r.Numbering.Set(numbering)
	return *r
}

func (r *HeadingElem) WithSupplement(supplement Smart) HeadingElem {
	r.Supplement.Set(supplement)
	return *r
}

func (r *HeadingElem) WithOutlined(outlined bool) HeadingElem {
	r.Outlined.Set(outlined)
	return *r
}

func (r *HeadingElem) WithBookmarked(bookmarked Smart) HeadingElem {
	r.Bookmarked.Set(bookmarked)
	return *r
}

func (r *HeadingElem) WithHangingIndent(hangingIndent Smart) HeadingElem {
	r.HangingIndent.Set(hangingIndent)
	return *r
}

func (r *HeadingElem) WithNumbers(numbers string) HeadingElem {
	r.Numbers = &numbers
	return *r
}

func (r HeadingElem) ResolveLevel(styles StyleChain) NonZeroUsize {
	// If level is explicitly set (Smart::Custom), use it directly.
	// Otherwise compute offset + depth.
	if level := r.Level.Get(styles); level != nil {
		return level.(NonZeroUsize)
	}
	offset := r.Offset.Get(styles).(uint)
	depth := r.Depth.Get(styles).(NonZeroUsize)
	return NonZeroUsize(offset + depth.Get())
}

func (r *PackedHeading) Synthesize(engine Engine, styles StyleChain) error {
	// Resolve the supplement content.
	var supplement Content
	supplementVal := r.elem.Supplement.GetRef(styles)
	switch s := supplementVal.(type) {
	case SmartAuto:
		_ = s
		supplement = TextElemPacked(PackedHeadingLocalNameIn(styles))
	case SmartCustom:
		if s.V == nil {
			supplement = ContentEmpty()
		} else {
			supp := s.V.(Supplement)
			resolved, err := supp.Resolve(engine, styles, []Content{r.pack()})
			if err != nil {
				return err
			}
			supplement = resolved
		}
	default:
		supplement = ContentEmpty()
	}

	// Resolve numbering into plain-text numbers for PDF bookmarks.
	numberingVal := r.elem.Numbering.GetRef(styles)
	loc := r.location()
	if numberingVal != nil && loc != nil {
		numbering := numberingVal.(*Numbering)
		numbers, err := r.Counter().DisplayAt(engine, loc, styles, numbering, r.span())
		if err == nil {
			text := numbers.PlainText()
			r.elem.Numbers = &text
		}
	}

	// Update the element's level and supplement after synthesis.
	resolvedLevel := r.elem.ResolveLevel(styles)
	r.elem.Level.Set(SmartCustom{V: resolvedLevel})
	r.elem.Supplement.Set(SmartCustom{V: SupplementContent{V: supplement}})
	return nil
}

func (r PackedHeading) ShowSet(styles StyleChain) Styles {
	level := r.elem.ResolveLevel(styles).Get()
	var scale float64
	switch level {
	case 1:
		scale = 1.4
	case 2:
		scale = 1.2
	default:
		scale = 1.0
	}

	size := NewEm(scale)
	var aboveVal float64
	if level == 1 {
		aboveVal = 1.8
	} else {
		aboveVal = 1.44
	}
	above := NewEm(aboveVal / scale)
	below := NewEm(0.75 / scale)

	out := NewStyles()
	out.Set(TextElemSizeKey, TextSize(size.Into()))
	out.Set(TextElemWeightKey, FontWeightBold)
	out.Set(BlockElemAboveKey, SmartCustom{V: above.Into()})
	out.Set(BlockElemBelowKey, SmartCustom{V: below.Into()})
	out.Set(BlockElemStickyKey, true)
	return out
}

func (r PackedHeading) Update() *CounterUpdate {
	numberingVal := r.elem.Numbering.GetRef(StyleChainDefault())
	if numberingVal == nil {
		return nil
	}
	level := r.elem.ResolveLevel(StyleChainDefault())
	update := CounterUpdateStep(level)
	return &update
}

func (r PackedHeading) Supplement() Content {
	// After synthesis, this should always be Custom content.
	supplementVal := r.elem.Supplement.GetRef(StyleChainDefault())
	switch s := supplementVal.(type) {
	case SmartCustom:
		if s.V == nil {
			return ContentEmpty()
		}
		if sc, ok := s.V.(SupplementContent); ok {
			return sc.V
		}
	}
	return ContentEmpty()
}

func (r PackedHeading) Counter() Counter {
	return CounterOf(HeadingElemType)
}

func (r PackedHeading) Numbering() *Numbering {
	val := r.elem.Numbering.GetRef(StyleChainDefault())
	if val == nil {
		return nil
	}
	n := val.(*Numbering)
	return n
}

func (r PackedHeading) Outlined() bool {
	val := r.elem.Outlined.Get(StyleChainDefault())
	if val == nil {
		return true // default is true
	}
	return val.(bool)
}

func (r PackedHeading) Level() NonZeroUsize {
	return r.elem.ResolveLevel(StyleChainDefault())
}

func (r PackedHeading) Prefix(numbers Content) Content {
	return numbers
}

func (r PackedHeading) Body() Content {
	return r.elem.Body
}

// Unexported helpers for PackedHeading.

func (r PackedHeading) location() interface{} {
	return r.elem.Body.Location()
}

func (r PackedHeading) span() interface{} {
	return r.elem.Body.Span()
}

func (r PackedHeading) pack() Content {
	return r.elem.Body
}
