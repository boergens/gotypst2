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

func (r FlushElem) New() FlushElem { panic("unimplemented") }

func (r PlaceElem) New(body Content) PlaceElem { panic("unimplemented") }

func (r *PlaceElem) WithAlignment(alignment Smart) PlaceElem { panic("unimplemented") }

func (r *PlaceElem) WithScope(scope PlacementScope) PlaceElem { panic("unimplemented") }

func (r *PlaceElem) WithFloat(float bool) PlaceElem { panic("unimplemented") }

func (r *PlaceElem) WithClearance(clearance Length) PlaceElem { panic("unimplemented") }

func (r *PlaceElem) WithDx(dx Rel) PlaceElem { panic("unimplemented") }

func (r *PlaceElem) WithDy(dy Rel) PlaceElem { panic("unimplemented") }

func (r PlaceElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r PlaceElem) Scope() Scope { panic("unimplemented") }
