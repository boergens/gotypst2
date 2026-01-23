package foundations


type Repr interface {
	Repr() string
}


var MINUSSIGN = 0

func NewRepr(value Value) Str { panic("unimplemented") }

func FormatIntWithBase(n int64, base int64) string { panic("unimplemented") }

func FormatFloat(value float64, precision *uint8, forceSeparator bool, unit string) string { panic("unimplemented") }

func FormatFloatComponent(value float64) string { panic("unimplemented") }

func FormatFloatWithUnit(value float64, unit string) string { panic("unimplemented") }

func DisplayFloat(value float64) string { panic("unimplemented") }

func SeparatedList(pieces []ImplAsRef, last string) string { panic("unimplemented") }

func PrettyCommaList(pieces []ImplAsRef, trailingComma bool) string { panic("unimplemented") }

func PrettyArrayLike(parts []ImplAsRef, trailingComma bool) string { panic("unimplemented") }
