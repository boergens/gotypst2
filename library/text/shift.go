package text


type SubElem struct {
	Typographic Settable
	Baseline    Settable
	Size        Settable
	Body        Content
}

type SuperElem struct {
	Typographic Settable
	Baseline    Settable
	Size        Settable
	Body        Content
}

type ShiftSettings struct {
	Typographic bool
	Shift       Smart
	Size        Smart
	Kind        ScriptKind
}

type ScriptKind int

const (
	ScriptKindSub ScriptKind = iota
	ScriptKindSuper
)

var (
	DEFAULTSUBSCRIPTMETRICS   = 0
	DEFAULTSUPERSCRIPTMETRICS = 0
)

func (r ScriptKind) DefaultMetrics() interface{} {
	return nil
}

func (r ScriptKind) ReadMetrics(fontMetrics FontMetrics) ScriptMetrics {
	return ScriptMetrics{}
}

func (r ScriptKind) Feature() Tag {
	switch r {
	case ScriptKindSub:
		return Tag("subs")
	case ScriptKindSuper:
		return Tag("sups")
	default:
		return Tag("")
	}
}

func (r SubElem) New(body Content) SubElem {
	return SubElem{Body: body}
}

func (r *SubElem) WithTypographic(typographic bool) SubElem {
	r.Typographic = Settable{Value: typographic, IsSet: true}
	return *r
}

func (r *SubElem) WithBaseline(baseline Smart) SubElem {
	r.Baseline = Settable{Value: baseline, IsSet: true}
	return *r
}

func (r *SubElem) WithSize(size Smart) SubElem {
	r.Size = Settable{Value: size, IsSet: true}
	return *r
}

func (r SuperElem) New(body Content) SuperElem {
	return SuperElem{Body: body}
}

func (r *SuperElem) WithTypographic(typographic bool) SuperElem {
	r.Typographic = Settable{Value: typographic, IsSet: true}
	return *r
}

func (r *SuperElem) WithBaseline(baseline Smart) SuperElem {
	r.Baseline = Settable{Value: baseline, IsSet: true}
	return *r
}

func (r *SuperElem) WithSize(size Smart) SuperElem {
	r.Size = Settable{Value: size, IsSet: true}
	return *r
}
