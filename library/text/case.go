package text

import "strings"

type Caseable interface{ isCaseable() }

type CaseableStr struct{ V Str }
type CaseableContent struct{ V Content }

func (CaseableStr) isCaseable()     {}
func (CaseableContent) isCaseable() {}

type Case int

const (
	CaseLower Case = iota
	CaseUpper
)

type Lower struct{}

type Upper struct{}

func NewLower(text Caseable) Caseable {
	switch v := text.(type) {
	case CaseableStr:
		return CaseableStr{V: Str(strings.ToLower(string(v.V)))}
	default:
		return text
	}
}

func NewUpper(text Caseable) Caseable {
	switch v := text.(type) {
	case CaseableStr:
		return CaseableStr{V: Str(strings.ToUpper(string(v.V)))}
	default:
		return text
	}
}

func (r Case) Apply(text string) string {
	switch r {
	case CaseLower:
		return strings.ToLower(text)
	case CaseUpper:
		return strings.ToUpper(text)
	default:
		return text
	}
}

func (r Lower) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r Upper) Data() NativeFuncData {
	return NativeFuncData{}
}
