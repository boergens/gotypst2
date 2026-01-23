package layout


type PlaceElem struct {
	Alignment Settable
	ScopeField Settable
	Float Settable
	Clearance Settable
	Dx Settable
	Dy Settable
	Body Content
}

type PlacementScope int

const (
	PlacementScopeColumn PlacementScope = iota
	PlacementScopeParent
)

type FlushElem struct{}

func (r FlushElem) New() FlushElem {
	return FlushElem{}
}

func (r PlaceElem) New(body Content) PlaceElem {
	return PlaceElem{Body: body}
}

func (r *PlaceElem) WithAlignment(alignment Smart) PlaceElem {
	r.Alignment.Set(alignment)
	return *r
}

func (r *PlaceElem) WithScope(scope PlacementScope) PlaceElem {
	r.ScopeField.Set(scope)
	return *r
}

func (r *PlaceElem) WithFloat(float bool) PlaceElem {
	r.Float.Set(float)
	return *r
}

func (r *PlaceElem) WithClearance(clearance Length) PlaceElem {
	r.Clearance.Set(clearance)
	return *r
}

func (r *PlaceElem) WithDx(dx Rel) PlaceElem {
	r.Dx.Set(dx)
	return *r
}

func (r *PlaceElem) WithDy(dy Rel) PlaceElem {
	r.Dy.Set(dy)
	return *r
}

func (r PlaceElem) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r PlaceElem) Scope() Scope {
	return Scope{}
}
