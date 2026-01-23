package library

type Routines struct {
	Rules          NativeRuleMap
	EvalString     interface{}
	EvalClosure    interface{}
	Realize        For
	LayoutFrame    interface{}
	HTMLModule     interface{}
	HTMLSpanFilled interface{}
}

type RealizationKind int

type FragmentKind int

type Arenas struct {
	Content Arena
	Styles  Arena
	Bump    Bump
}

type Pair int

func (r RealizationKind) IsHTML() bool { panic("unimplemented") }

func (r RealizationKind) IsFragment() bool { panic("unimplemented") }

func (r RealizationKind) IsDocument() bool { panic("unimplemented") }

func (r RealizationKind) AsDocumentMut() *DocumentInfo { panic("unimplemented") }

func (r RealizationKind) AsFragmentMut() *FragmentKind { panic("unimplemented") }
