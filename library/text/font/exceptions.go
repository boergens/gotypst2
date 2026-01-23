package font

type Exception struct {
	Family  interface{}
	Style   *FontStyle
	Weight  *FontWeight
	Stretch *FontStretch
}

func FindException(postscriptName string) interface{} { panic("unimplemented") }
