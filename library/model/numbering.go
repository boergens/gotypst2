package model

type Numbering int

type NumberingPattern struct {
	PiecesField []interface{}
	Suffix      string
	Trimmed     bool
}

type NumberingKind int

func NewNumbering(engine Engine, context Tracked, numbering Numbering, numbers []uint64) SourceResult {
	panic("unimplemented")
}

func (r Numbering) Data() NativeFuncData { panic("unimplemented") }

func (r Numbering) Apply(engine Engine, context Tracked, numbers []uint64) SourceResult {
	panic("unimplemented")
}

func (r Numbering) Trimmed() Numbering { panic("unimplemented") }

func (r NumberingKind) FromChar(c rune) *NumberingKind { panic("unimplemented") }

func (r NumberingKind) ToChar() rune { panic("unimplemented") }

func (r NumberingKind) Apply(n uint64) string { panic("unimplemented") }

func (r NumberingPattern) Apply(numbers []uint64) string { panic("unimplemented") }

func (r NumberingPattern) ApplyKth(k uint, number uint64) string { panic("unimplemented") }

func (r NumberingPattern) Pieces() uint { panic("unimplemented") }

func (r NumberingPattern) FromStr(pattern string) (NumberingPattern, error) { panic("unimplemented") }
