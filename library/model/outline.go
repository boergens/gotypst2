package model

import "fmt"

type OutlineElem struct {
	Title  Settable
	Target Settable
	Depth  Settable
	Indent Settable
}

type OutlineNode struct {
	Entry    interface{}
	Level    NonZeroUsize
	Children []OutlineNode
}

type OutlineIndent interface{ isOutlineIndent() }

type OutlineIndentRel struct{ V Rel }
type OutlineIndentFunc struct{ V Func }

func (OutlineIndentRel) isOutlineIndent()  {}
func (OutlineIndentFunc) isOutlineIndent() {}

type Outlinable interface {
	Outlined() bool
	Level() NonZeroUsize
	Prefix(numbers Content) Content
	Body() Content
}

type OutlineEntry struct {
	Level   NonZeroUsize
	Element Content
	Fill    Settable
}

type PackedOutline struct {
	span   Span
	title  Settable
	target Settable
	depth  Settable
	indent Settable
}

type PrefixInfo struct {
	key   Location
	level NonZeroUsize
	inset Abs
}

// buildTreeItem represents a tuple of (entry, level, included) for BuildTree.
type buildTreeItem struct {
	entry    interface{}
	level    NonZeroUsize
	included bool
}

func (r OutlineElem) New() OutlineElem {
	return OutlineElem{}
}

func (r *OutlineElem) WithTitle(title Smart) OutlineElem {
	r.Title.Set(title)
	return *r
}

func (r *OutlineElem) WithTarget(target LocatableSelector) OutlineElem {
	r.Target.Set(target)
	return *r
}

func (r *OutlineElem) WithDepth(depth *NonZeroUsize) OutlineElem {
	r.Depth.Set(depth)
	return *r
}

func (r *OutlineElem) WithIndent(indent Smart) OutlineElem {
	r.Indent.Set(indent)
	return *r
}

func (r OutlineElem) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r OutlineElem) Scope() Scope {
	return Scope{}
}

func (r OutlineEntry) New(level NonZeroUsize, element Content) OutlineEntry {
	return OutlineEntry{
		Level:   level,
		Element: element,
	}
}

func (r *OutlineEntry) WithFill(fill *Content) OutlineEntry {
	r.Fill.Set(fill)
	return *r
}

func (r OutlineEntry) Indented(engine Engine, context Tracked, span Span, prefix *Content, inner Content, gap Length) (Content, error) {
	styles, err := context.Styles().At(span)
	if err != nil {
		return Content{}, err
	}

	parentRef := styles.GetRef(OutlineEntryParent)
	if parentRef == nil {
		return Content{}, fmt.Errorf("must be called within the context of an outline")
	}
	outline := parentRef.(PackedOutline)
	outlineLoc := outline.Location()

	var prefixWidth *Abs
	if prefix != nil {
		pw, err := measurePrefix(engine, prefix, outlineLoc, styles, span)
		if err != nil {
			return Content{}, err
		}
		prefixWidth = &pw
	}

	var prefixInset *Abs
	if prefixWidth != nil {
		inset := *prefixWidth + gap.Resolve(styles)
		prefixInset = &inset
	}

	indent := outline.indent.GetRef(styles)

	var baseIndent Rel
	var hangingIndent *Abs

	switch {
	case indent.IsAuto():
		baseIndent, hangingIndent = computeAutoIndents(engine, outlineLoc, styles, r.Level, prefixInset, span)
	default:
		amount := indent.Custom().(OutlineIndent)
		base, err := outlineIndentResolve(amount, engine, context, r.Level, span)
		if err != nil {
			return Content{}, err
		}
		baseIndent = base
		hangingIndent = prefixInset
	}

	var body Content
	if prefix != nil && prefixWidth != nil && prefixInset != nil && hangingIndent != nil {
		seq := make([]Content, 0, 5)
		if indent.IsAuto() {
			seq = append(seq, PrefixInfo{}.New(outlineLoc, r.Level, *prefixInset).Pack())
		}

		negHang := -*hangingIndent
		seq = append(seq,
			HElem{}.New(Rel(negHang)).Pack(),
			PdfMarkerTagLabel(*prefix),
			HElem{}.New(Rel(*hangingIndent-*prefixWidth)).Pack(),
			inner,
		)
		body = ContentSequence(seq)
	} else {
		body = inner
	}

	dir := styles.Resolve(TextElemDir)
	hangAbs := AbsZero()
	if hangingIndent != nil {
		hangAbs = *hangingIndent
	}
	inset := SidesDefault().With(dir.Start(), baseIndent+RelFromAbs(hangAbs))

	block := BlockElem{}.New().
		WithInset(inset).
		WithBody(BlockBodyContent(body)).
		Pack().
		Spanned(span)

	return block, nil
}

func (r OutlineEntry) Prefix(engine Engine, context Tracked, span Span) (*Content, error) {
	outlinable, err := r.outlinable()
	if err != nil {
		return nil, err
	}

	numbering := outlinable.Numbering()
	if numbering == nil {
		return nil, nil
	}

	loc, err := r.ElementLocation()
	if err != nil {
		return nil, err
	}

	styles, err := context.Styles().At(span)
	if err != nil {
		return nil, err
	}

	numbers, err := outlinable.Counter().DisplayAt(engine, loc, styles, numbering, span)
	if err != nil {
		return nil, err
	}

	result := outlinable.Prefix(numbers)
	return &result, nil
}

func (r OutlineEntry) Inner(engine Engine, context Tracked, span Span) (Content, error) {
	body, err := r.Body()
	if err != nil {
		return Content{}, err
	}

	page, err := r.Page(engine, context, span)
	if err != nil {
		return Content{}, err
	}

	return r.BuildInner(context, span, body, page)
}

func (r OutlineEntry) Body() (Content, error) {
	outlinable, err := r.outlinable()
	if err != nil {
		return Content{}, err
	}
	return outlinable.Body(), nil
}

func (r OutlineEntry) Page(engine Engine, context Tracked, span Span) (Content, error) {
	loc, err := r.ElementLocation()
	if err != nil {
		return Content{}, err
	}

	styles, err := context.Styles().At(span)
	if err != nil {
		return Content{}, err
	}

	numbering := engine.Introspect(PageNumberingIntrospection{Loc: loc, Span: span})
	if numbering == nil {
		numbering = DefaultPageNumbering()
	}

	return CounterNew(CounterKeyPage).DisplayAt(engine, loc, styles, numbering, span)
}

func (r OutlineEntry) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r OutlineEntry) Scope() Scope {
	return Scope{}
}

func (r OutlineEntry) BuildInner(context Tracked, span Span, body Content, page Content) (Content, error) {
	styles, err := context.Styles().At(span)
	if err != nil {
		return Content{}, err
	}

	var seq []Content

	// Isolate the entry body in RTL because the page number is typically LTR.
	rtl := styles.Resolve(TextElemDir) == DirRTL
	if rtl {
		// "Right-to-Left Embedding"
		seq = append(seq, TextElemPacked("\u202B"))
	}

	seq = append(seq, body)

	if rtl {
		// "Pop Directional Formatting"
		seq = append(seq, TextElemPacked("\u202C"))
	}

	// Add the filler between the section name and page number.
	fill := r.Fill.GetCloned(styles)
	if fill != nil {
		filler := fill.(Content)
		seq = append(seq, SpaceElemShared())
		seq = append(seq,
			BoxElem{}.New().
				WithBody(&filler).
				WithWidth(FrOne()).
				Pack().
				Spanned(span),
		)
		seq = append(seq, SpaceElemShared())
	} else {
		seq = append(seq, HElem{}.New(FrOne()).Pack().Spanned(span))
	}

	// Add the page number. The word joiner in front ensures that the page
	// number doesn't stand alone in its line.
	seq = append(seq, TextElemPacked("\u2060"))
	seq = append(seq, page)

	return ContentSequence(seq), nil
}

func (r OutlineEntry) ElementLocation() (Location, error) {
	loc := r.Element.Location()
	if loc != nil {
		return *loc, nil
	}

	elemName := r.Element.Func().Name()
	if r.Element.Can((*Outlinable)(nil)) {
		return Location{}, fmt.Errorf("%s must have a location; hint: try using a show rule to customize the outline.entry instead", elemName)
	}
	return Location{}, fmt.Errorf("cannot outline %s", elemName)
}

func (r OutlineNode) BuildTree(flat ImplIntoIterator) []OutlineNode {
	items := flat.([]buildTreeItem)

	// Stores the level of the topmost skipped ancestor of the next included entry.
	var lastSkippedLevel *NonZeroUsize
	var tree []OutlineNode

	for _, item := range items {
		if item.included {
			children := &tree

			// Descend the tree through the latest included entry of each
			// level until reaching the correct insertion point.
			for len(*children) > 0 {
				last := &(*children)[len(*children)-1]
				if lastSkippedLevel != nil && last.Level >= *lastSkippedLevel {
					break
				}
				if last.Level >= item.level {
					break
				}
				children = &last.Children
			}

			// Since this entry was included, the next entry (if it is a
			// child of this one) won't have a skipped direct ancestor.
			lastSkippedLevel = nil
			*children = append(*children, OutlineNode{
				Entry:    item.entry,
				Level:    item.level,
				Children: nil,
			})
		} else if lastSkippedLevel == nil || item.level < *lastSkippedLevel {
			// Only the topmost / lowest-level skipped entry matters when
			// we have consecutive skipped entries.
			level := item.level
			lastSkippedLevel = &level
		}
	}

	return tree
}

func (r PackedOutline) RealizeTitle(styles StyleChain) *Content {
	span := r.span
	titleSmart := r.title.GetCloned(styles).(Smart)

	var titleOpt *Content
	if titleSmart.IsAuto() {
		// When Auto, use the local name for the current language.
		localName := PackedOutlineLocalNameIn(styles)
		c := TextElemPacked(localName).Spanned(span)
		titleOpt = &c
	} else {
		// Custom value: Option<Content> in Rust -> *Content in Go.
		titleOpt, _ = titleSmart.Custom().(*Content)
	}

	if titleOpt == nil {
		return nil
	}

	heading := HeadingElem{}.New(*titleOpt).
		WithDepth(NonZeroUsize(1)).
		Pack().
		Spanned(span)
	return &heading
}

func (r PackedOutline) RealizeFlat(engine Engine, styles StyleChain) ([]Packed, error) {
	span := r.span
	target := r.target.GetCloned(styles).(LocatableSelector)
	depth := r.depth.Get(styles)

	maxDepth := NonZeroUsize(0)
	if depth != nil {
		maxDepth = depth.(NonZeroUsize)
	} else {
		maxDepth = NonZeroUsizeMax
	}

	elems := engine.Introspect(QueryIntrospection{Selector: target.Selector(), Span: span})

	var entries []Packed
	for _, elem := range elems {
		outlinable, ok := elem.With((*Outlinable)(nil)).(Outlinable)
		if !ok {
			return nil, fmt.Errorf("cannot outline %s", elem.Func().Name())
		}

		level := outlinable.Level()
		if outlinable.Outlined() && level <= maxDepth {
			entry := PackedNew(OutlineEntry{}.New(level, elem)).Spanned(span)
			entries = append(entries, entry)
		}
	}

	return entries, nil
}

func (r PackedOutline) RealizeTree(engine Engine, styles StyleChain) ([]OutlineNode, error) {
	span := r.span
	target := r.target.GetCloned(styles).(LocatableSelector)
	depth := r.depth.Get(styles)

	maxDepth := NonZeroUsize(0)
	if depth != nil {
		maxDepth = depth.(NonZeroUsize)
	} else {
		maxDepth = NonZeroUsizeMax
	}

	elems := engine.Introspect(QueryIntrospection{Selector: target.Selector(), Span: span})

	var flat []buildTreeItem
	for _, elem := range elems {
		outlinable, ok := elem.With((*Outlinable)(nil)).(Outlinable)
		if !ok {
			return nil, fmt.Errorf("cannot outline %s", elem.Func().Name())
		}

		level := outlinable.Level()
		included := outlinable.Outlined() && level <= maxDepth
		flat = append(flat, buildTreeItem{
			entry:    PackedNew(OutlineEntry{}.New(level, elem)).Spanned(span),
			level:    level,
			included: included,
		})
	}

	tree := OutlineNode{}.BuildTree(flat)
	return tree, nil
}

func (r PackedOutline) ShowSet(styles StyleChain) Styles {
	out := NewStyles()
	out.Set(HeadingElemOutlined, false)
	out.Set(HeadingElemNumbering, nil)
	out.Set(ParElemJustify, false)
	leading := styles.Get(ParElemLeading)
	out.Set(BlockElemAbove, SmartCustom(leading))
	out.Set(OutlineEntryParent, &r)
	return out
}

func (r PrefixInfo) New(key Location, level NonZeroUsize, inset Abs) PrefixInfo {
	return PrefixInfo{
		key:   key,
		level: level,
		inset: inset,
	}
}

// outlinable returns the Outlinable interface for this entry's element.
func (r OutlineEntry) outlinable() (Outlinable, error) {
	outlinable, ok := r.Element.With((*Outlinable)(nil)).(Outlinable)
	if !ok {
		return nil, fmt.Errorf("cannot outline %s", r.Element.Func().Name())
	}
	return outlinable, nil
}

// outlineIndentResolve resolves the indent for an entry with the given level.
func outlineIndentResolve(indent OutlineIndent, engine Engine, context Tracked, level NonZeroUsize, span Span) (Rel, error) {
	depth := int(level) - 1
	switch v := indent.(type) {
	case OutlineIndentRel:
		return v.V * float64(depth), nil
	case OutlineIndentFunc:
		result, err := v.V.Call(engine, context, depth)
		if err != nil {
			return Rel{}, err
		}
		cast, err := result.Cast()
		if err != nil {
			return Rel{}, err
		}
		return cast.(Rel), nil
	default:
		return Rel{}, fmt.Errorf("unknown outline indent type")
	}
}

// measurePrefix measures the width of a prefix.
func measurePrefix(engine Engine, prefix *Content, loc Location, styles StyleChain, span Span) (Abs, error) {
	pod := RegionNew(AxesSplat(AbsInf()), AxesSplat(false))
	link := LocatorLinkMeasure(loc, span)
	frame, err := engine.Routines.LayoutFrame(engine, prefix, LocatorLink(link), styles, pod)
	if err != nil {
		return Abs(0), err
	}
	return frame.Width(), nil
}

// computeAutoIndents computes the base indent and hanging indent for an
// auto-indented outline entry.
func computeAutoIndents(engine Engine, outlineLoc Location, styles StyleChain, level NonZeroUsize, prefixInset *Abs, span Span) (Rel, *Abs) {
	elems := engine.Introspect(QueryIntrospection{
		Selector: SelectWhere(PrefixInfoElem, "key", outlineLoc),
		Span:     span,
	})
	indents := determinePrefixWidths(elems)

	fallback := EmNew(1.2).Resolve(styles)
	get := func(i int) Abs {
		if i < len(indents) && indents[i] != nil {
			return *indents[i]
		}
		return fallback
	}

	last := int(level) - 1
	var base Abs
	for i := 0; i < last; i++ {
		base += get(i)
	}

	var hang *Abs
	if prefixInset != nil {
		h := absMax(*prefixInset, get(last))
		hang = &h
	}

	return RelFromAbs(base), hang
}

// determinePrefixWidths determines the maximum prefix inset at each outline level.
func determinePrefixWidths(elems []Content) []*Abs {
	var widths []*Abs
	for _, elem := range elems {
		info := elem.ToPacked().(PrefixInfo)
		level := int(info.level)
		for len(widths) < level {
			widths = append(widths, nil)
		}
		idx := level - 1
		if widths[idx] == nil {
			inset := info.inset
			widths[idx] = &inset
		} else if info.inset > *widths[idx] {
			*widths[idx] = info.inset
		}
	}
	return widths
}

// absMax returns the maximum of two Abs values.
func absMax(a, b Abs) Abs {
	if a > b {
		return a
	}
	return b
}
