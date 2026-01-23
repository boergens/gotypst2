package text


type Caseable interface { isCaseable() }

type CaseableStr struct { V Str }
type CaseableContent struct { V Content }

func (CaseableStr) isCaseable() {}
func (CaseableContent) isCaseable() {}

type Case int

const (
	CaseLower Case = iota
	CaseUpper
)

type Lower struct{}

type Upper struct{}

func NewLower(text Caseable) Caseable { panic("unimplemented") }

func NewUpper(text Caseable) Caseable { panic("unimplemented") }

func (r Case) Apply(text string) string { panic("unimplemented") }

func (r Lower) Data() NativeFuncData { panic("unimplemented") }

func (r Upper) Data() NativeFuncData { panic("unimplemented") }
