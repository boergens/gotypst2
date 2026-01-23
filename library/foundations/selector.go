package foundations

import "fmt"

type Selector interface{ isSelector() }

type SelectorElem struct {
	V0 Element
	V1 []interface{}
}
type SelectorLocation struct{ V Location }
type SelectorLabel struct{ V Label }
type SelectorRegex struct{ V Regex }
type SelectorCan struct{ V TypeId }
type SelectorOr struct{ V []Selector }
type SelectorAnd struct{ V []Selector }
type SelectorBefore struct {
	Selector Selector
	End      Selector
	Inclusive bool
}
type SelectorAfter struct {
	Selector Selector
	Start    Selector
	Inclusive bool
}

func (SelectorElem) isSelector()     {}
func (SelectorLocation) isSelector() {}
func (SelectorLabel) isSelector()    {}
func (SelectorRegex) isSelector()    {}
func (SelectorCan) isSelector()      {}
func (SelectorOr) isSelector()       {}
func (SelectorAnd) isSelector()      {}
func (SelectorBefore) isSelector()   {}
func (SelectorAfter) isSelector()    {}

type LocatableSelector struct {
	Field0 Selector
}

type ShowableSelector struct {
	Field0 Selector
}

func (r LocatableSelector) ResolveUnique(engine Engine, context Tracked, span Span) (Location, error) {
	if loc, ok := r.Field0.(SelectorLocation); ok {
		return loc.V, nil
	}
	err := context.Introspect()
	if err != nil {
		return Location{}, err
	}
	c, err := engine.IntrospectQuery(QueryUniqueIntrospection{Selector: r.Field0, Span: span})
	if err != nil {
		return Location{}, fmt.Errorf("element not found")
	}
	loc := c.Location()
	if loc == nil {
		return Location{}, fmt.Errorf("element not found")
	}
	return *loc, nil
}
