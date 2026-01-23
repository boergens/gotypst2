package foundations

type Selector int

type LocatableSelector struct {
	Field0 Selector
}

type ShowableSelector struct {
	Field0 Selector
}

func (r LocatableSelector) ResolveUnique(engine Engine, context Tracked, span Span) SourceResult {
	panic("unimplemented")
}

func (r Selector) Text(text string) StrResult { panic("unimplemented") }

func (r Selector) Regex(regex Regex) StrResult { panic("unimplemented") }

func (r Selector) Can() Selector { panic("unimplemented") }

func (r Selector) Matches(target Content, styles *StyleChain) bool { panic("unimplemented") }

func (r Selector) Construct(target Selector) Selector { panic("unimplemented") }

func (r Selector) Or(others []Selector) Selector { panic("unimplemented") }

func (r Selector) And(others []Selector) Selector { panic("unimplemented") }

func (r Selector) Before(end LocatableSelector, inclusive bool) Selector { panic("unimplemented") }

func (r Selector) After(start LocatableSelector, inclusive bool) Selector { panic("unimplemented") }

func (r Selector) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Selector) Scope() Scope { panic("unimplemented") }

func (r Selector) Repr() string { panic("unimplemented") }
