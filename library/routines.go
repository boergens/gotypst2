package library


type Routines struct {
	Rules NativeRuleMap
	EvalString interface{}
	EvalClosure interface{}
	Realize For
	LayoutFrame interface{}
	HTMLModule interface{}
	HTMLSpanFilled interface{}
}

type RealizationKind interface { isRealizationKind() }

type RealizationKindLayoutDocument struct {
	Info interface{}
}
type RealizationKindLayoutFragment struct {
	Kind interface{}
}
type RealizationKindLayoutPar struct{}
type RealizationKindHtmlDocument struct {
	Info interface{}
	IsPhrasing interface{}
}
type RealizationKindHtmlFragment struct {
	Kind interface{}
	IsPhrasing interface{}
}
type RealizationKindMath struct{}

func (RealizationKindLayoutDocument) isRealizationKind() {}
func (RealizationKindLayoutFragment) isRealizationKind() {}
func (RealizationKindLayoutPar) isRealizationKind() {}
func (RealizationKindHtmlDocument) isRealizationKind() {}
func (RealizationKindHtmlFragment) isRealizationKind() {}
func (RealizationKindMath) isRealizationKind() {}

type FragmentKind int

const (
	FragmentKindInline FragmentKind = iota
	FragmentKindBlock
)

type Arenas struct {
	Content Arena
	Styles Arena
	Bump Bump
}

type Pair int
