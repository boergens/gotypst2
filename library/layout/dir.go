package layout


type Dir int

const (
	DirLTR Dir = iota
	DirRTL
	DirTTB
	DirBTT
)

func (r Dir) IsPositive() bool { panic("unimplemented") }

func (r Dir) From(side Side) Dir { panic("unimplemented") }

func (r Dir) To(side Side) Dir { panic("unimplemented") }

func (r Dir) Axis() Axis { panic("unimplemented") }

func (r Dir) Sign() int64 { panic("unimplemented") }

func (r Dir) Start() Side { panic("unimplemented") }

func (r Dir) End() Side { panic("unimplemented") }

func (r Dir) Inv() Dir { panic("unimplemented") }

func (r Dir) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Dir) Scope() Scope { panic("unimplemented") }

func (r Dir) Repr() string { panic("unimplemented") }
