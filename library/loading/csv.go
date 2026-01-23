package loading

type Delimiter struct {
	Field0 rune
}

type RowType int

type Csv struct{}

func NewCsv(engine Engine, source Spanned, delimiter Delimiter, rowType RowType) SourceResult {
	panic("unimplemented")
}

func (r Csv) Data() NativeFuncData { panic("unimplemented") }

func (r Csv) Decode(engine Engine, data Spanned, delimiter Delimiter, rowType RowType) SourceResult {
	panic("unimplemented")
}

func (r Csv) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Csv) Scope() Scope { panic("unimplemented") }
