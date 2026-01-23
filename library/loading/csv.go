package loading


type Delimiter struct {
	Field0 rune
}

type RowType int

const (
	RowTypeArray RowType = iota
	RowTypeDict
)

type Csv struct{}

func NewCsv(engine Engine, source Spanned, delimiter Delimiter, rowType RowType) (Array, error) { panic("unimplemented") }

func (r Csv) Data() NativeFuncData { panic("unimplemented") }

func (r Csv) Decode(engine Engine, data Spanned, delimiter Delimiter, rowType RowType) (Array, error) { panic("unimplemented") }

func (r Csv) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Csv) Scope() Scope { panic("unimplemented") }
