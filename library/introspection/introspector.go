package introspection

import "fmt"

type Introspector struct {
	PagesField      uint
	PageNumberings  []*Numbering
	PageSupplements []Content
	Elems           []Pair
	Keys            MultiMap
	Locations       FxHashMap
	Labels          MultiMap
	HTMLIds         FxHashMap
	Queries         QueryCache
}

type IntrospectorBuilder struct {
	Pages           uint
	PageNumberings  []*Numbering
	PageSupplements []Content
	HTMLIds         FxHashMap
	Seen            FxHashSet
	Insertions      MultiMap
	Keys            MultiMap
	Locations       FxHashMap
	Labels          MultiMap
}

type HtmlPosition struct {
	ElementField []uint
	Inner        *InnerHtmlPosition
}

type InnerHtmlPosition interface{ isInnerHtmlPosition() }

type InnerHtmlPositionFrame struct{ V Point }
type InnerHtmlPositionCharacter struct{ V uint }

func (InnerHtmlPositionFrame) isInnerHtmlPosition()     {}
func (InnerHtmlPositionCharacter) isInnerHtmlPosition() {}

type DocumentPosition interface{ isDocumentPosition() }

type DocumentPositionPaged struct{ V Position }
type DocumentPositionHTML struct{ V HtmlPosition }

func (DocumentPositionPaged) isDocumentPosition() {}
func (DocumentPositionHTML) isDocumentPosition()  {}

type ComemoSurface struct{}

type ComemoSurfaceMut struct{}

func (r ComemoSurface) Query(selector Selector) []Content {
	return nil
}

func (r ComemoSurface) QueryFirst(selector Selector) *Content {
	return nil
}

func (r ComemoSurface) QueryUnique(selector Selector) (Content, error) {
	return Content{}, fmt.Errorf("element does not exist in the document")
}

func (r ComemoSurface) QueryLabel(label Label) (Content, error) {
	return Content{}, fmt.Errorf("label does not exist in the document")
}

func (r ComemoSurface) QueryCountBefore(selector Selector, end Location) uint {
	return 0
}

func (r ComemoSurface) Pages() NonZeroUsize {
	return NonZeroUsize(1)
}

func (r ComemoSurface) Page(location Location) NonZeroUsize {
	return NonZeroUsize(1)
}

func (r ComemoSurface) Position(location Location) DocumentPosition {
	return DocumentPositionPaged{V: Position{}}
}

func (r ComemoSurface) PageNumbering(location Location) *Numbering {
	return nil
}

func (r ComemoSurface) PageSupplement(location Location) Content {
	return Content{}
}

func (r ComemoSurface) HTMLID(location Location) *string {
	return nil
}

func (r ComemoSurface) Locator(key uint64, anchor Location) *Location {
	return nil
}

func (r ComemoSurfaceMut) Query(selector Selector) []Content {
	return nil
}

func (r ComemoSurfaceMut) QueryFirst(selector Selector) *Content {
	return nil
}

func (r ComemoSurfaceMut) QueryUnique(selector Selector) (Content, error) {
	return Content{}, fmt.Errorf("element does not exist in the document")
}

func (r ComemoSurfaceMut) QueryLabel(label Label) (Content, error) {
	return Content{}, fmt.Errorf("label does not exist in the document")
}

func (r ComemoSurfaceMut) QueryCountBefore(selector Selector, end Location) uint {
	return 0
}

func (r ComemoSurfaceMut) Pages() NonZeroUsize {
	return NonZeroUsize(1)
}

func (r ComemoSurfaceMut) Page(location Location) NonZeroUsize {
	return NonZeroUsize(1)
}

func (r ComemoSurfaceMut) Position(location Location) DocumentPosition {
	return DocumentPositionPaged{V: Position{}}
}

func (r ComemoSurfaceMut) PageNumbering(location Location) *Numbering {
	return nil
}

func (r ComemoSurfaceMut) PageSupplement(location Location) Content {
	return Content{}
}

func (r ComemoSurfaceMut) HTMLID(location Location) *string {
	return nil
}

func (r ComemoSurfaceMut) Locator(key uint64, anchor Location) *Location {
	return nil
}

func (r HtmlPosition) New(element []uint) HtmlPosition {
	return HtmlPosition{ElementField: element}
}

func (r HtmlPosition) AtChar(offset uint) HtmlPosition {
	inner := InnerHtmlPositionCharacter{V: offset}
	iface := InnerHtmlPosition(inner)
	return HtmlPosition{ElementField: r.ElementField, Inner: &iface}
}

func (r HtmlPosition) InFrame(point Point) HtmlPosition {
	inner := InnerHtmlPositionFrame{V: point}
	iface := InnerHtmlPosition(inner)
	return HtmlPosition{ElementField: r.ElementField, Inner: &iface}
}

func (r HtmlPosition) Details() *InnerHtmlPosition {
	return r.Inner
}

func (r HtmlPosition) Element() ImplIterator {
	return ImplIterator{}
}

func (r Introspector) All() ImplIterator {
	return ImplIterator{}
}

func (r Introspector) LabelCount(label Label) uint {
	items := r.Labels.Get(label)
	return uint(len(items))
}

func (r *Introspector) SetHTMLIds(htmlIds FxHashMap) {
	r.HTMLIds = htmlIds
}

func (r Introspector) Query(selector Selector) []Content {
	hash := Hash128(selector)
	if output := r.Queries.Get(hash); output != nil {
		return output
	}

	var output []Content
	switch sel := selector.(type) {
	case SelectorElem:
		for _, pair := range r.Elems {
			elem := pair.Content()
			if selector.Matches(elem, nil) {
				output = append(output, elem)
			}
		}
	case SelectorLocation:
		elem := r.getByLoc(sel.V)
		if elem != nil {
			output = append(output, *elem)
		}
	case SelectorLabel:
		indices := r.Labels.Get(sel.V)
		for _, idx := range indices {
			if int(idx) < len(r.Elems) {
				output = append(output, r.Elems[idx].Content())
			}
		}
	case SelectorOr:
		for _, sub := range sel.V {
			output = append(output, r.Query(sub)...)
		}
	case SelectorAnd:
		if len(sel.V) > 0 {
			output = r.Query(sel.V[0])
			for _, sub := range sel.V[1:] {
				other := r.Query(sub)
				output = intersect(output, other)
			}
		}
	case SelectorBefore:
		list := r.Query(sel.Selector)
		if end := r.QueryFirst(sel.End); end != nil {
			split := introspectorBinarySearch(r, list, *end)
			if sel.Inclusive {
				split++
			}
			if split < len(list) {
				output = list[:split]
			} else {
				output = list
			}
		} else {
			output = list
		}
	case SelectorAfter:
		list := r.Query(sel.Selector)
		if start := r.QueryFirst(sel.Start); start != nil {
			split := introspectorBinarySearch(r, list, *start)
			if !sel.Inclusive {
				split++
			}
			if split <= len(list) {
				output = list[split:]
			}
		} else {
			output = list
		}
	default:
		output = nil
	}

	r.Queries.Insert(hash, output)
	return output
}

func (r Introspector) QueryFirst(selector Selector) *Content {
	switch sel := selector.(type) {
	case SelectorLocation:
		return r.getByLoc(sel.V)
	case SelectorLabel:
		indices := r.Labels.Get(sel.V)
		if len(indices) > 0 {
			idx := indices[0]
			if int(idx) < len(r.Elems) {
				c := r.Elems[idx].Content()
				return &c
			}
		}
		return nil
	default:
		results := r.Query(selector)
		if len(results) > 0 {
			return &results[0]
		}
		return nil
	}
}

func (r Introspector) QueryUnique(selector Selector) (Content, error) {
	switch sel := selector.(type) {
	case SelectorLocation:
		elem := r.getByLoc(sel.V)
		if elem != nil {
			return *elem, nil
		}
		return Content{}, fmt.Errorf("element does not exist in the document")
	case SelectorLabel:
		indices := r.Labels.Get(sel.V)
		if len(indices) == 0 {
			return Content{}, fmt.Errorf("label does not exist in the document")
		}
		if len(indices) > 1 {
			return Content{}, fmt.Errorf("label occurs multiple times in the document")
		}
		idx := indices[0]
		if int(idx) < len(r.Elems) {
			return r.Elems[idx].Content(), nil
		}
		return Content{}, fmt.Errorf("element does not exist in the document")
	default:
		elems := r.Query(selector)
		if len(elems) > 1 {
			return Content{}, fmt.Errorf("selector matches multiple elements")
		}
		if len(elems) == 0 {
			return Content{}, fmt.Errorf("selector does not match any element")
		}
		return elems[0], nil
	}
}

func (r Introspector) QueryLabel(label Label) (Content, error) {
	indices := r.Labels.Get(label)
	switch len(indices) {
	case 1:
		idx := indices[0]
		if int(idx) < len(r.Elems) {
			return r.Elems[idx].Content(), nil
		}
		return Content{}, fmt.Errorf("label does not exist in the document")
	case 0:
		return Content{}, fmt.Errorf("label does not exist in the document")
	default:
		return Content{}, fmt.Errorf("label occurs multiple times in the document")
	}
}

func (r Introspector) QueryCountBefore(selector Selector, end Location) uint {
	list := r.Query(selector)
	elem := r.getByLoc(end)
	if elem != nil {
		idx := introspectorBinarySearch(r, list, *elem)
		return uint(idx + 1)
	}
	return uint(len(list))
}

func (r Introspector) Pages() NonZeroUsize {
	if r.PagesField > 0 {
		return NonZeroUsize(r.PagesField)
	}
	return NonZeroUsize(1)
}

func (r Introspector) Page(location Location) NonZeroUsize {
	pos := r.Position(location)
	if paged, ok := pos.(DocumentPositionPaged); ok {
		return paged.V.Page
	}
	return NonZeroUsize(1)
}

func (r Introspector) Position(location Location) DocumentPosition {
	pos := r.getPosByLoc(location)
	if pos != nil {
		return pos
	}
	return DocumentPositionPaged{V: Position{Page: NonZeroUsize(1)}}
}

func (r Introspector) PageNumbering(location Location) *Numbering {
	page := r.Page(location)
	idx := int(page) - 1
	if idx >= 0 && idx < len(r.PageNumberings) {
		return r.PageNumberings[idx]
	}
	return nil
}

func (r Introspector) PageSupplement(location Location) Content {
	page := r.Page(location)
	idx := int(page) - 1
	if idx >= 0 && idx < len(r.PageSupplements) {
		return r.PageSupplements[idx]
	}
	return Content{}
}

func (r Introspector) HTMLID(location Location) *string {
	id := r.HTMLIds.Get(location)
	if id != nil {
		s := id.(string)
		return &s
	}
	return nil
}

func (r Introspector) Locator(key uint64, anchor Location) *Location {
	locs := r.Keys.Get(key)
	if len(locs) == 0 {
		return nil
	}
	anchorIdx := r.locIndex(anchor)
	var bestLoc *Location
	bestDist := ^uint(0)
	for _, loc := range locs {
		l, ok := loc.(Location)
		if !ok {
			continue
		}
		locIdx := r.locIndex(l)
		dist := uint(locIdx - anchorIdx)
		if dist < bestDist {
			bestDist = dist
			bestLoc = &l
		}
	}
	return bestLoc
}

func (r IntrospectorBuilder) New() IntrospectorBuilder {
	return IntrospectorBuilder{}
}

func (r *IntrospectorBuilder) DiscoverInFrame(sink []Pair, frame Frame, ts Transform, toPos interface{}) {
}

func (r *IntrospectorBuilder) DiscoverInTag(sink []Pair, tag Tag, position DocumentPosition) {
}

func (r *IntrospectorBuilder) RegisterInsertion(parent Location, nested []Pair) {
}

func (r *IntrospectorBuilder) Finalize(root []Pair) Introspector {
	return Introspector{
		PagesField:      r.Pages,
		PageNumberings:  r.PageNumberings,
		PageSupplements: r.PageSupplements,
		Elems:           root,
		Keys:            r.Keys,
		Locations:       r.Locations,
		Labels:          r.Labels,
		HTMLIds:         r.HTMLIds,
		Queries:         QueryCache{},
	}
}

// Helper methods

func (r Introspector) getByLoc(location Location) *Content {
	idx := r.Locations.Get(location)
	if idx != nil {
		if i, ok := idx.(int); ok && i < len(r.Elems) {
			c := r.Elems[i].Content()
			return &c
		}
	}
	return nil
}

func (r Introspector) getPosByLoc(location Location) DocumentPosition {
	idx := r.Locations.Get(location)
	if idx != nil {
		if i, ok := idx.(int); ok && i < len(r.Elems) {
			return r.Elems[i].Position()
		}
	}
	return nil
}

func (r Introspector) locIndex(location Location) int {
	idx := r.Locations.Get(location)
	if idx != nil {
		if i, ok := idx.(int); ok {
			return i
		}
	}
	return int(^uint(0) >> 1) // max int
}

func introspectorBinarySearch(r Introspector, list []Content, elem Content) int {
	elemIdx := r.elemIndex(elem)
	lo, hi := 0, len(list)
	for lo < hi {
		mid := (lo + hi) / 2
		midIdx := r.elemIndex(list[mid])
		if midIdx < elemIdx {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

func (r Introspector) elemIndex(elem Content) int {
	loc := elem.Location()
	if loc != nil {
		return r.locIndex(*loc)
	}
	return int(^uint(0) >> 1)
}

func intersect(a, b []Content) []Content {
	set := make(map[Location]bool)
	for _, c := range b {
		if loc := c.Location(); loc != nil {
			set[*loc] = true
		}
	}
	var result []Content
	for _, c := range a {
		if loc := c.Location(); loc != nil {
			if set[*loc] {
				result = append(result, c)
			}
		}
	}
	return result
}
