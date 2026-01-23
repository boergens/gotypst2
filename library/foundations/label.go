package foundations

import "fmt"

type Label struct {
	Field0 PicoStr
}

type Unlabellable interface{}

func (r Label) New(name PicoStr) *Label {
	empty := PicoStrConstant("")
	if name != empty {
		return &Label{Field0: name}
	}
	return nil
}

func (r Label) Resolve() ResolvedPicoStr {
	return r.Field0.Resolve()
}

func (r Label) IntoInner() PicoStr {
	return r.Field0
}

func (r Label) Construct(name Str) (Label, error) {
	if len(name) == 0 {
		return Label{}, fmt.Errorf("label name must not be empty")
	}
	return Label{Field0: PicoStrIntern(string(name))}, nil
}

func (r Label) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r Label) Scope() Scope {
	return Scope{}
}

func (r Label) Repr() string {
	resolved := r.Resolve()
	s := string(resolved)
	if isValidLabelLiteralID(s) {
		return fmt.Sprintf("<%s>", s)
	}
	return fmt.Sprintf("label(%q)", s)
}

func isValidLabelLiteralID(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, c := range s {
		if !isLabelChar(c) {
			return false
		}
	}
	return true
}

func isLabelChar(c rune) bool {
	return (c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') ||
		c == '_' || c == '-' || c == ':' || c == '.'
}
