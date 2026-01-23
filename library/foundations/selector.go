package foundations


type Selector interface { isSelector() }

type SelectorElem struct {
	V0 Element
	V1 []interface{}
}
type SelectorLocation struct { V Location }
type SelectorLabel struct { V Label }
type SelectorRegex struct { V Regex }
type SelectorCan struct { V TypeId }
type SelectorOr struct { V []Self }
type SelectorAnd struct { V []Self }
type SelectorBefore struct {
	Selector Self
	End Self
	Inclusive bool
}
type SelectorAfter struct {
	Selector Self
	Start Self
	Inclusive bool
}

func (SelectorElem) isSelector() {}
func (SelectorLocation) isSelector() {}
func (SelectorLabel) isSelector() {}
func (SelectorRegex) isSelector() {}
func (SelectorCan) isSelector() {}
func (SelectorOr) isSelector() {}
func (SelectorAnd) isSelector() {}
func (SelectorBefore) isSelector() {}
func (SelectorAfter) isSelector() {}

type LocatableSelector struct {
	Field0 Selector
}

type ShowableSelector struct {
	Field0 Selector
}

func (r LocatableSelector) ResolveUnique(engine Engine, context Tracked, span Span) (Location, error) { panic("unimplemented") }
