package text


type SubElem struct {
	Typographic Settable
	Baseline Settable
	Size Settable
	Body Content
}

type SuperElem struct {
	Typographic Settable
	Baseline Settable
	Size Settable
	Body Content
}

type ShiftSettings struct {
	Typographic bool
	Shift Smart
	Size Smart
	Kind ScriptKind
}

type ScriptKind int

const (
	ScriptKindSub ScriptKind = iota
	ScriptKindSuper
)


var (
	DEFAULTSUBSCRIPTMETRICS = 0
	DEFAULTSUPERSCRIPTMETRICS = 0
)

func (r ScriptKind) DefaultMetrics() interface{} { panic("unimplemented") }

func (r ScriptKind) ReadMetrics(fontMetrics FontMetrics) ScriptMetrics { panic("unimplemented") }

func (r ScriptKind) Feature() Tag { panic("unimplemented") }

func (r SubElem) New(body Content) SubElem { panic("unimplemented") }

func (r *SubElem) WithTypographic(typographic bool) SubElem { panic("unimplemented") }

func (r *SubElem) WithBaseline(baseline Smart) SubElem { panic("unimplemented") }

func (r *SubElem) WithSize(size Smart) SubElem { panic("unimplemented") }

func (r SuperElem) New(body Content) SuperElem { panic("unimplemented") }

func (r *SuperElem) WithTypographic(typographic bool) SuperElem { panic("unimplemented") }

func (r *SuperElem) WithBaseline(baseline Smart) SuperElem { panic("unimplemented") }

func (r *SuperElem) WithSize(size Smart) SuperElem { panic("unimplemented") }
